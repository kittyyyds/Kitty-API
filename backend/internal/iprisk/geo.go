package iprisk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	geoJSURL       = "https://get.geojs.io/v1/ip/geo/"
	geoCachePrefix = "iprisk:geojs:"
)

var geoCountryCodeRe = regexp.MustCompile(`^[A-Z]{2}$`)

type CountryResolver interface {
	Country(context.Context, string) string
}

type GeoJSResolver struct {
	cache  *redis.Client
	client *http.Client
	group  singleflight.Group
	slots  chan struct{}
}

func NewGeoJSResolver(cache *redis.Client) *GeoJSResolver {
	return &GeoJSResolver{
		cache: cache,
		client: &http.Client{
			Timeout: 1500 * time.Millisecond,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		slots: make(chan struct{}, 8),
	}
}

func (g *GeoJSResolver) Country(ctx context.Context, raw string) string {
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		return ""
	}
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return ""
	}
	normalized := ip.String()
	hash := sha256.Sum256([]byte(normalized))
	key := geoCachePrefix + hex.EncodeToString(hash[:])
	if g.cache != nil {
		value, err := g.cache.Get(ctx, key).Result()
		if err == nil {
			if geoCountryCodeRe.MatchString(value) {
				return value
			}
			return ""
		}
	}
	channel := g.group.DoChan(normalized, func() (any, error) {
		select {
		case g.slots <- struct{}{}:
			defer func() { <-g.slots }()
		default:
			return "", nil
		}
		lookupCtx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		country := ""
		request, err := http.NewRequestWithContext(lookupCtx, http.MethodGet, geoJSURL+url.PathEscape(normalized)+".json", nil)
		if err == nil {
			res, e := g.client.Do(request)
			if e == nil {
				body, readErr := io.ReadAll(io.LimitReader(res.Body, 65537))
				_ = res.Body.Close()
				var result struct {
					IP      string `json:"ip"`
					Country string `json:"country_code"`
				}
				if res.StatusCode == 200 && readErr == nil && len(body) <= 65536 && json.Unmarshal(body, &result) == nil {
					resolved, e := netip.ParseAddr(result.IP)
					if e == nil && resolved.Unmap() == ip && geoCountryCodeRe.MatchString(strings.ToUpper(result.Country)) {
						country = strings.ToUpper(result.Country)
					}
				}
			}
		}
		if g.cache != nil {
			ttl := 24 * time.Hour
			value := country
			if country == "" {
				ttl = time.Minute
				value = "unknown"
			}
			cacheCtx, cacheCancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cacheCancel()
			_ = g.cache.Set(cacheCtx, key, value, ttl).Err()
		}
		return country, nil
	})
	select {
	case <-ctx.Done():
		return ""
	case result := <-channel:
		if value, ok := result.Val.(string); ok {
			return value
		}
		return ""
	}
}
