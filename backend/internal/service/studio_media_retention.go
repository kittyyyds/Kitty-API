package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const (
	StudioMediaKindImage = "image"
	StudioMediaKindVideo = "video"

	StudioImageDefaultRetentionHours = 2
	StudioVideoDefaultRetentionHours = 12

	StudioImageExtendPricePerDay = 0.01
	StudioVideoExtendPricePerDay = 0.10

	StudioMediaMaxImageBytes int64 = 40 << 20  // 40 MiB
	StudioMediaMaxVideoBytes int64 = 250 << 20 // 250 MiB

	StudioMediaMinExtendDays = 1
	StudioMediaMaxExtendDays = 30

	studioMediaSignDomain         = "kitty-studio-media-v1:"
	studioMediaMaxSignedURLWindow = 24 * time.Hour
	studioMediaSweepInterval      = 5 * time.Minute
	studioMediaSweepInitialDelay  = 30 * time.Second
	studioMediaSweepBatchSize     = 200
	studioMediaListLimit          = 200
	studioMediaMaxRedirects       = 5
	studioMediaDownloadTimeout    = 90 * time.Second
)

var (
	ErrStudioMediaUnavailable    = infraerrors.ServiceUnavailable("STUDIO_MEDIA_UNAVAILABLE", "临时媒体存储服务暂不可用")
	ErrStudioMediaInvalidKind    = infraerrors.BadRequest("STUDIO_MEDIA_INVALID_KIND", "仅支持 image 或 video 类型的媒体")
	ErrStudioMediaInvalidMIME    = infraerrors.BadRequest("STUDIO_MEDIA_INVALID_MIME", "不支持的媒体文件格式")
	ErrStudioMediaTooLarge       = infraerrors.BadRequest("STUDIO_MEDIA_TOO_LARGE", "媒体文件超出大小限制")
	ErrStudioMediaEmptyPayload   = infraerrors.BadRequest("STUDIO_MEDIA_EMPTY_PAYLOAD", "请提供媒体文件、data_url 或 source_url")
	ErrStudioMediaInvalidURL     = infraerrors.BadRequest("STUDIO_MEDIA_INVALID_URL", "无效或不允许的媒体来源链接")
	ErrStudioMediaNotFound       = infraerrors.NotFound("STUDIO_MEDIA_NOT_FOUND", "媒体不存在或已过期")
	ErrStudioMediaExpired        = infraerrors.NotFound("STUDIO_MEDIA_EXPIRED", "媒体已过期并自动清理")
	ErrStudioMediaUnauthorized   = infraerrors.Unauthorized("STUDIO_MEDIA_UNAUTHORIZED", "无权访问该媒体")
	ErrStudioMediaInvalidDays    = infraerrors.BadRequest("STUDIO_MEDIA_INVALID_DAYS", "续期天数需在 1 到 30 天之间")
	ErrStudioInsufficientBalance = infraerrors.BadRequest("STUDIO_MEDIA_INSUFFICIENT_BALANCE", "余额不足")
)

var studioMediaAllowedImageMIMEs = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
	"image/gif":  ".gif",
	"image/avif": ".avif",
}

var studioMediaAllowedVideoMIMEs = map[string]string{
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"video/quicktime": ".mov",
}

var studioMediaBlockedHostnames = map[string]struct{}{
	"localhost":                  {},
	"localhost.localdomain":      {},
	"metadata":                   {},
	"metadata.google.internal":   {},
	"metadata.goog":              {},
	"instance-data":              {},
	"instance-data.ec2.internal": {},
}

var studioMediaBlockedPrefixes = mustParseStudioMediaPrefixes([]string{
	"0.0.0.0/8",
	"10.0.0.0/8",
	"100.64.0.0/10",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"172.16.0.0/12",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"192.168.0.0/16",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"::/128",
	"::1/128",
	"::/96",
	"64:ff9b::/96",
	"64:ff9b:1::/48",
	"100::/64",
	"2001::/32",
	"2001:db8::/32",
	"2002::/16",
	"fc00::/7",
	"fe80::/10",
	"fec0::/10",
	"ff00::/8",
})

func mustParseStudioMediaPrefixes(cidrs []string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, raw := range cidrs {
		pfx, err := netip.ParsePrefix(raw)
		if err != nil {
			panic("studio_media_retention: invalid prefix " + raw + ": " + err.Error())
		}
		out = append(out, pfx)
	}
	return out
}

// StudioMediaAsset represents a temporarily retained studio image or video item.
type StudioMediaAsset struct {
	ID                    string         `json:"id"`
	JobID                 string         `json:"job_id"`
	Kind                  string         `json:"kind"`
	Model                 string         `json:"model"`
	Prompt                string         `json:"prompt"`
	GroupID               int64          `json:"group_id"`
	GroupName             string         `json:"group_name"`
	Params                map[string]any `json:"params"`
	MimeType              string         `json:"mime_type"`
	SizeBytes             int64          `json:"size_bytes"`
	URL                   string         `json:"url"`
	CreatedAt             string         `json:"created_at"`
	ExpiresAt             string         `json:"expires_at"`
	RemainingSeconds      int64          `json:"remaining_seconds"`
	ExtendedDays          int            `json:"extended_days"`
	ExtensionSpent        float64        `json:"extension_spent"`
	ExtendPricePerDay     float64        `json:"extend_price_per_day"`
	DefaultRetentionHours int            `json:"default_retention_hours"`
}

// StudioMediaListResponse matches the GET /api/v1/studio/media response contract.
type StudioMediaListResponse struct {
	Items                  []StudioMediaAsset `json:"items"`
	ImageRetentionHours    int                `json:"image_retention_hours"`
	ImageExtendPricePerDay float64            `json:"image_extend_price_per_day"`
	VideoRetentionHours    int                `json:"video_retention_hours"`
	VideoExtendPricePerDay float64            `json:"video_extend_price_per_day"`
}

// StudioMediaExtendResult matches the POST /api/v1/studio/media/:id/extend response contract.
type StudioMediaExtendResult struct {
	Asset      StudioMediaAsset `json:"asset"`
	Charged    float64          `json:"charged"`
	Days       int              `json:"days"`
	NewBalance float64          `json:"new_balance"`
}

// StudioMediaArchiveInput holds inputs for archiving a generated image or video.
type StudioMediaArchiveInput struct {
	UserID       int64
	Kind         string
	JobID        string
	Model        string
	Prompt       string
	GroupID      int64
	GroupName    string
	Params       map[string]any
	FileReader   io.Reader
	DeclaredMIME string
	DataURL      string
	SourceURL    string
}

// StudioMediaServeInfo holds verified disk metadata for serving media content.
type StudioMediaServeInfo struct {
	AssetID   string
	FilePath  string
	FileName  string
	MimeType  string
	ModTime   time.Time
	ExpiresAt time.Time
	SizeBytes int64
}

type studioMediaBalanceInvalidator interface {
	InvalidateUserBalance(ctx context.Context, userID int64) error
}

type studioMediaRow struct {
	ID             string
	UserID         int64
	JobID          string
	Kind           string
	Model          string
	Prompt         string
	GroupID        int64
	GroupName      string
	ParamsJSON     []byte
	MimeType       string
	FileName       string
	SizeBytes      int64
	CreatedAt      time.Time
	ExpiresAt      time.Time
	ExtendedDays   int
	ExtensionSpent float64
}

// StudioMediaRetentionService manages server-side temporary retention,
// signed media serving, paid extensions, and background expiration cleanup.
type StudioMediaRetentionService struct {
	db                   *sql.DB
	storageDir           string
	signSecret           []byte
	billingCache         studioMediaBalanceInvalidator
	authCacheInvalidator APIKeyAuthCacheInvalidator

	now           func() time.Time
	lookupIP      func(ctx context.Context, host string) ([]net.IPAddr, error)
	httpClient    *http.Client
	sweepInterval time.Duration
	initialDelay  time.Duration

	schemaMu    sync.Mutex
	schemaReady atomic.Bool

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// NewStudioMediaRetentionService creates a retention service backed by PostgreSQL and local disk storage.
func NewStudioMediaRetentionService(
	sqlDB *sql.DB,
	cfg *config.Config,
	billingCache *BillingCacheService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *StudioMediaRetentionService {
	dataDir := ""
	jwtSecret := ""
	if cfg != nil {
		dataDir = strings.TrimSpace(cfg.Pricing.DataDir)
		jwtSecret = strings.TrimSpace(cfg.JWT.Secret)
	}
	if dataDir == "" {
		dataDir = filepath.Join(".", "data")
	}
	storageDir := filepath.Join(dataDir, "studio-media")

	var balanceInvalidator studioMediaBalanceInvalidator
	if billingCache != nil {
		balanceInvalidator = billingCache
	}

	svc := &StudioMediaRetentionService{
		db:                   sqlDB,
		storageDir:           storageDir,
		signSecret:           deriveStudioMediaSignSecret(jwtSecret),
		billingCache:         balanceInvalidator,
		authCacheInvalidator: authCacheInvalidator,
		now:                  func() time.Time { return time.Now().UTC() },
		lookupIP:             net.DefaultResolver.LookupIPAddr,
		sweepInterval:        studioMediaSweepInterval,
		initialDelay:         studioMediaSweepInitialDelay,
		stopCh:               make(chan struct{}),
	}
	svc.httpClient = svc.newSafeHTTPClient()
	return svc
}

func deriveStudioMediaSignSecret(jwtSecret string) []byte {
	if jwtSecret != "" {
		sum := sha256.Sum256([]byte(studioMediaSignDomain + jwtSecret))
		return sum[:]
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		sum := sha256.Sum256([]byte(studioMediaSignDomain + time.Now().UTC().String()))
		return sum[:]
	}
	return buf
}

// StorageDir returns the configured disk storage directory.
func (s *StudioMediaRetentionService) StorageDir() string {
	if s == nil {
		return ""
	}
	return s.storageDir
}

// DefaultRetentionHours returns the default retention duration in hours for a media kind.
func StudioMediaDefaultRetentionHours(kind string) int {
	if strings.EqualFold(strings.TrimSpace(kind), StudioMediaKindVideo) {
		return StudioVideoDefaultRetentionHours
	}
	return StudioImageDefaultRetentionHours
}

// DefaultRetentionDuration returns the default retention duration for a media kind.
func StudioMediaDefaultRetentionDuration(kind string) time.Duration {
	return time.Duration(StudioMediaDefaultRetentionHours(kind)) * time.Hour
}

// ExtendPricePerDay returns the daily paid extension price in USD for a media kind.
func StudioMediaExtendPricePerDay(kind string) float64 {
	if strings.EqualFold(strings.TrimSpace(kind), StudioMediaKindVideo) {
		return StudioVideoExtendPricePerDay
	}
	return StudioImageExtendPricePerDay
}

// MaxBytesForKind returns the maximum allowed upload/download size for a media kind.
func StudioMediaMaxBytesForKind(kind string) int64 {
	if strings.EqualFold(strings.TrimSpace(kind), StudioMediaKindVideo) {
		return StudioMediaMaxVideoBytes
	}
	return StudioMediaMaxImageBytes
}

func normalizeStudioMediaKind(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case StudioMediaKindImage:
		return StudioMediaKindImage, nil
	case StudioMediaKindVideo:
		return StudioMediaKindVideo, nil
	default:
		return "", ErrStudioMediaInvalidKind
	}
}

func roundUSD(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

// EnsureSchema creates the studio_media_assets table and indexes if they do not exist.
func (s *StudioMediaRetentionService) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrStudioMediaUnavailable
	}
	if s.schemaReady.Load() {
		return nil
	}
	s.schemaMu.Lock()
	defer s.schemaMu.Unlock()
	if s.schemaReady.Load() {
		return nil
	}

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS studio_media_assets (
			id TEXT PRIMARY KEY,
			user_id BIGINT NOT NULL,
			job_id TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL,
			model TEXT NOT NULL DEFAULT '',
			prompt TEXT NOT NULL DEFAULT '',
			group_id BIGINT NOT NULL DEFAULT 0,
			group_name TEXT NOT NULL DEFAULT '',
			params_json JSONB NOT NULL DEFAULT '{}'::jsonb,
			mime_type TEXT NOT NULL,
			file_name TEXT NOT NULL,
			size_bytes BIGINT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			expires_at TIMESTAMPTZ NOT NULL,
			extended_days INT NOT NULL DEFAULT 0,
			extension_spent DOUBLE PRECISION NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_user_kind_created ON studio_media_assets (user_id, kind, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_expires_at ON studio_media_assets (expires_at)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			slog.Error("studio_media_ensure_schema_failed", "error", err)
			return err
		}
	}
	s.schemaReady.Store(true)
	return nil
}

// SignContentURL generates a signed relative URL for serving the given media asset.
func (s *StudioMediaRetentionService) SignContentURL(assetID string, userID int64, expiresAt time.Time) string {
	now := s.now().UTC()
	expTime := expiresAt.UTC()
	maxExp := now.Add(studioMediaMaxSignedURLWindow)
	if expTime.After(maxExp) {
		expTime = maxExp
	}
	exp := expTime.Unix()
	sig := s.computeSignature(assetID, userID, exp)
	return fmt.Sprintf("/api/v1/studio/media/%s/content?exp=%d&sig=%s", url.PathEscape(assetID), exp, sig)
}

func (s *StudioMediaRetentionService) computeSignature(assetID string, userID int64, exp int64) string {
	mac := hmac.New(sha256.New, s.signSecret)
	payload := assetID + ":" + strconv.FormatInt(userID, 10) + ":" + strconv.FormatInt(exp, 10)
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyContentSignature checks an HMAC-SHA256 query signature and its expiration timestamp.
func (s *StudioMediaRetentionService) VerifyContentSignature(assetID string, userID int64, exp int64, sig string, now time.Time) bool {
	if s == nil || assetID == "" || userID <= 0 || exp <= 0 || sig == "" {
		return false
	}
	if exp <= now.UTC().Unix() {
		return false
	}
	got, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil || len(got) == 0 {
		return false
	}
	expectedHex := s.computeSignature(assetID, userID, exp)
	expected, err := hex.DecodeString(expectedHex)
	if err != nil {
		return false
	}
	return hmac.Equal(got, expected)
}

// List returns active (non-expired) media assets for a user, optionally filtered by kind.
func (s *StudioMediaRetentionService) List(ctx context.Context, userID int64, kind string) (*StudioMediaListResponse, error) {
	if userID <= 0 {
		return nil, ErrStudioMediaUnauthorized
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return nil, err
	}

	var normalizedKind string
	if strings.TrimSpace(kind) != "" {
		var err error
		normalizedKind, err = normalizeStudioMediaKind(kind)
		if err != nil {
			return nil, err
		}
	}

	var (
		rows *sql.Rows
		err  error
	)
	if normalizedKind != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name,
			       params_json, mime_type, file_name, size_bytes, created_at, expires_at,
			       extended_days, extension_spent
			FROM studio_media_assets
			WHERE user_id = $1 AND kind = $2 AND expires_at > NOW()
			ORDER BY created_at DESC
			LIMIT $3
		`, userID, normalizedKind, studioMediaListLimit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name,
			       params_json, mime_type, file_name, size_bytes, created_at, expires_at,
			       extended_days, extension_spent
			FROM studio_media_assets
			WHERE user_id = $1 AND expires_at > NOW()
			ORDER BY created_at DESC
			LIMIT $2
		`, userID, studioMediaListLimit)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	now := s.now().UTC()
	items := make([]StudioMediaAsset, 0)
	for rows.Next() {
		var row studioMediaRow
		if scanErr := scanStudioMediaRow(rows, &row); scanErr != nil {
			return nil, scanErr
		}
		if !row.ExpiresAt.After(now) {
			continue
		}
		items = append(items, s.toAsset(row, now))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &StudioMediaListResponse{
		Items:                  items,
		ImageRetentionHours:    StudioImageDefaultRetentionHours,
		ImageExtendPricePerDay: StudioImageExtendPricePerDay,
		VideoRetentionHours:    StudioVideoDefaultRetentionHours,
		VideoExtendPricePerDay: StudioVideoExtendPricePerDay,
	}, nil
}

// Archive persists a generated image or video to local disk and records metadata in PostgreSQL.
func (s *StudioMediaRetentionService) Archive(ctx context.Context, input StudioMediaArchiveInput) (*StudioMediaAsset, error) {
	if input.UserID <= 0 {
		return nil, ErrStudioMediaUnauthorized
	}
	kind, err := normalizeStudioMediaKind(input.Kind)
	if err != nil {
		return nil, err
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return nil, err
	}

	maxBytes := StudioMediaMaxBytesForKind(kind)
	reader, declaredMIME, cleanup, err := s.openArchiveSource(ctx, input, maxBytes)
	if err != nil {
		return nil, err
	}
	if cleanup != nil {
		defer cleanup()
	}

	// Sniff initial header bytes without buffering the entire payload in memory.
	headBuf := make([]byte, 512)
	n, readErr := io.ReadFull(reader, headBuf)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, readErr
	}
	head := headBuf[:n]
	if len(head) == 0 {
		return nil, ErrStudioMediaEmptyPayload
	}

	mimeType, ext, err := ValidateStudioMediaMIME(kind, declaredMIME, head)
	if err != nil {
		return nil, err
	}

	assetID := uuid.NewString()
	fileName := assetID + ext
	fullReader := io.MultiReader(bytes.NewReader(head), reader)

	sizeBytes, err := s.writeFileAtomic(fileName, fullReader, maxBytes)
	if err != nil {
		return nil, err
	}

	params := input.Params
	if params == nil {
		params = map[string]any{}
	}
	paramsBytes, err := json.Marshal(params)
	if err != nil {
		s.removeFileQuietly(fileName)
		return nil, infraerrors.BadRequest("STUDIO_MEDIA_INVALID_PARAMS", "无效的 params 参数")
	}

	now := s.now().UTC()
	expiresAt := now.Add(StudioMediaDefaultRetentionDuration(kind))

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO studio_media_assets (
			id, user_id, job_id, kind, model, prompt, group_id, group_name,
			params_json, mime_type, file_name, size_bytes, created_at, expires_at,
			extended_days, extension_spent
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9::jsonb, $10, $11, $12, $13, $14,
			0, 0
		)
	`,
		assetID,
		input.UserID,
		strings.TrimSpace(input.JobID),
		kind,
		strings.TrimSpace(input.Model),
		input.Prompt,
		input.GroupID,
		strings.TrimSpace(input.GroupName),
		string(paramsBytes),
		mimeType,
		fileName,
		sizeBytes,
		now,
		expiresAt,
	)
	if err != nil {
		s.removeFileQuietly(fileName)
		return nil, err
	}

	row := studioMediaRow{
		ID:             assetID,
		UserID:         input.UserID,
		JobID:          strings.TrimSpace(input.JobID),
		Kind:           kind,
		Model:          strings.TrimSpace(input.Model),
		Prompt:         input.Prompt,
		GroupID:        input.GroupID,
		GroupName:      strings.TrimSpace(input.GroupName),
		ParamsJSON:     paramsBytes,
		MimeType:       mimeType,
		FileName:       fileName,
		SizeBytes:      sizeBytes,
		CreatedAt:      now,
		ExpiresAt:      expiresAt,
		ExtendedDays:   0,
		ExtensionSpent: 0,
	}
	asset := s.toAsset(row, now)
	return &asset, nil
}

// Extend atomically charges the user's balance and extends an active media asset's retention by `days` (1..30).
func (s *StudioMediaRetentionService) Extend(ctx context.Context, userID int64, assetID string, days int) (*StudioMediaExtendResult, error) {
	if userID <= 0 {
		return nil, ErrStudioMediaUnauthorized
	}
	assetID = strings.TrimSpace(assetID)
	if assetID == "" {
		return nil, ErrStudioMediaNotFound
	}
	if days == 0 {
		days = 1
	}
	if days < StudioMediaMinExtendDays || days > StudioMediaMaxExtendDays {
		return nil, ErrStudioMediaInvalidDays
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var row studioMediaRow
	err = scanStudioMediaRow(tx.QueryRowContext(ctx, `
		SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name,
		       params_json, mime_type, file_name, size_bytes, created_at, expires_at,
		       extended_days, extension_spent
		FROM studio_media_assets
		WHERE id = $1 AND user_id = $2
		FOR UPDATE
	`, assetID, userID), &row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStudioMediaNotFound
	}
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	if !row.ExpiresAt.After(now) {
		return nil, ErrStudioMediaExpired
	}

	filePath, err := s.resolveSafeFilePath(row.FileName)
	if err != nil {
		return nil, ErrStudioMediaExpired
	}
	fi, statErr := os.Lstat(filePath)
	if statErr != nil || fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, ErrStudioMediaExpired
	}

	cost := roundUSD(StudioMediaExtendPricePerDay(row.Kind) * float64(days))

	var newBalance float64
	err = tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance - $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL AND balance >= $1
		RETURNING balance
	`, cost, userID).Scan(&newBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, infraerrors.BadRequest(
			ErrStudioInsufficientBalance.Reason,
			fmt.Sprintf("余额不足，续期需要 $%.2f", cost),
		)
	}
	if err != nil {
		return nil, err
	}

	err = tx.QueryRowContext(ctx, `
		UPDATE studio_media_assets
		SET expires_at = GREATEST(expires_at, NOW()) + ($1 * INTERVAL '1 day'),
		    extended_days = extended_days + $1,
		    extension_spent = extension_spent + $2
		WHERE id = $3 AND user_id = $4
		RETURNING expires_at, extended_days, extension_spent
	`, days, cost, assetID, userID).Scan(&row.ExpiresAt, &row.ExtendedDays, &row.ExtensionSpent)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if s.billingCache != nil {
		if cacheErr := s.billingCache.InvalidateUserBalance(ctx, userID); cacheErr != nil {
			slog.Warn("studio_media_invalidate_balance_cache_failed", "user_id", userID, "error", cacheErr)
		}
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}

	return &StudioMediaExtendResult{
		Asset:      s.toAsset(row, now),
		Charged:    cost,
		Days:       days,
		NewBalance: newBalance,
	}, nil
}

// Delete removes an owned media asset from PostgreSQL and disk.
func (s *StudioMediaRetentionService) Delete(ctx context.Context, userID int64, assetID string) error {
	if userID <= 0 {
		return ErrStudioMediaUnauthorized
	}
	assetID = strings.TrimSpace(assetID)
	if assetID == "" {
		return ErrStudioMediaNotFound
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return err
	}

	var fileName string
	err := s.db.QueryRowContext(ctx, `
		DELETE FROM studio_media_assets
		WHERE id = $1 AND user_id = $2
		RETURNING file_name
	`, assetID, userID).Scan(&fileName)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStudioMediaNotFound
	}
	if err != nil {
		return err
	}

	s.removeFileQuietly(fileName)
	return nil
}

// GetContentForServe verifies ownership (via signed URL or JWT subject), expiry, and disk file safety.
func (s *StudioMediaRetentionService) GetContentForServe(
	ctx context.Context,
	assetID string,
	authUserID int64,
	exp int64,
	sig string,
) (*StudioMediaServeInfo, error) {
	assetID = strings.TrimSpace(assetID)
	if assetID == "" {
		return nil, ErrStudioMediaNotFound
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return nil, err
	}

	var (
		id        string
		ownerID   int64
		mimeType  string
		fileName  string
		sizeBytes int64
		createdAt time.Time
		expiresAt time.Time
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, mime_type, file_name, size_bytes, created_at, expires_at
		FROM studio_media_assets
		WHERE id = $1
	`, assetID).Scan(&id, &ownerID, &mimeType, &fileName, &sizeBytes, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStudioMediaNotFound
	}
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	ownerAuthorized := authUserID > 0 && authUserID == ownerID
	sigAuthorized := sig != "" && s.VerifyContentSignature(id, ownerID, exp, sig, now)
	if !ownerAuthorized && !sigAuthorized {
		return nil, ErrStudioMediaUnauthorized
	}

	if !expiresAt.After(now) {
		return nil, ErrStudioMediaExpired
	}

	filePath, err := s.resolveSafeFilePath(fileName)
	if err != nil {
		return nil, ErrStudioMediaNotFound
	}
	fi, statErr := os.Lstat(filePath)
	if statErr != nil || fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, ErrStudioMediaNotFound
	}

	modTime := fi.ModTime()
	if modTime.IsZero() {
		modTime = createdAt
	}
	return &StudioMediaServeInfo{
		AssetID:   id,
		FilePath:  filePath,
		FileName:  fileName,
		MimeType:  mimeType,
		ModTime:   modTime,
		ExpiresAt: expiresAt,
		SizeBytes: fi.Size(),
	}, nil
}

// Start launches the periodic expired-media sweeper goroutine.
func (s *StudioMediaRetentionService) Start() {
	if s == nil || s.db == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		if s.initialDelay > 0 {
			timer := time.NewTimer(s.initialDelay)
			select {
			case <-timer.C:
				s.runSweepOnce()
			case <-s.stopCh:
				timer.Stop()
				return
			}
		} else {
			s.runSweepOnce()
		}

		interval := s.sweepInterval
		if interval <= 0 {
			interval = studioMediaSweepInterval
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.runSweepOnce()
			case <-s.stopCh:
				return
			}
		}
	}()
}

// Stop gracefully stops the background sweeper goroutine.
func (s *StudioMediaRetentionService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() { close(s.stopCh) })
	s.wg.Wait()
}

func (s *StudioMediaRetentionService) runSweepOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	removed, err := s.SweepExpired(ctx)
	if err != nil {
		slog.Warn("studio_media_sweep_failed", "error", err)
		return
	}
	if removed > 0 {
		slog.Info("studio_media_sweep_completed", "removed", removed)
	}
}

// SweepExpired deletes expired DB rows (expires_at <= NOW()) and unlinks their disk files.
func (s *StudioMediaRetentionService) SweepExpired(ctx context.Context) (int, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	if err := s.EnsureSchema(ctx); err != nil {
		return 0, err
	}

	total := 0
	for {
		rows, err := s.db.QueryContext(ctx, `
			DELETE FROM studio_media_assets
			WHERE id IN (
				SELECT id
				FROM studio_media_assets
				WHERE expires_at <= NOW()
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			)
			AND expires_at <= NOW()
			RETURNING file_name
		`, studioMediaSweepBatchSize)
		if err != nil {
			return total, err
		}

		batchFiles := make([]string, 0)
		for rows.Next() {
			var fileName string
			if scanErr := rows.Scan(&fileName); scanErr != nil {
				_ = rows.Close()
				return total, scanErr
			}
			batchFiles = append(batchFiles, fileName)
		}
		rowsErr := rows.Err()
		_ = rows.Close()
		if rowsErr != nil {
			return total, rowsErr
		}

		for _, fileName := range batchFiles {
			s.removeFileQuietly(fileName)
		}

		total += len(batchFiles)
		if len(batchFiles) < studioMediaSweepBatchSize {
			break
		}
	}
	return total, nil
}

func (s *StudioMediaRetentionService) toAsset(row studioMediaRow, now time.Time) StudioMediaAsset {
	params := map[string]any{}
	if len(row.ParamsJSON) > 0 {
		_ = json.Unmarshal(row.ParamsJSON, &params)
		if params == nil {
			params = map[string]any{}
		}
	}

	rem := int64(row.ExpiresAt.Sub(now).Seconds())
	if rem < 0 {
		rem = 0
	}

	return StudioMediaAsset{
		ID:                    row.ID,
		JobID:                 row.JobID,
		Kind:                  row.Kind,
		Model:                 row.Model,
		Prompt:                row.Prompt,
		GroupID:               row.GroupID,
		GroupName:             row.GroupName,
		Params:                params,
		MimeType:              row.MimeType,
		SizeBytes:             row.SizeBytes,
		URL:                   s.SignContentURL(row.ID, row.UserID, row.ExpiresAt),
		CreatedAt:             row.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:             row.ExpiresAt.UTC().Format(time.RFC3339),
		RemainingSeconds:      rem,
		ExtendedDays:          row.ExtendedDays,
		ExtensionSpent:        roundUSD(row.ExtensionSpent),
		ExtendPricePerDay:     StudioMediaExtendPricePerDay(row.Kind),
		DefaultRetentionHours: StudioMediaDefaultRetentionHours(row.Kind),
	}
}

type studioMediaScanner interface {
	Scan(dest ...any) error
}

func scanStudioMediaRow(sc studioMediaScanner, out *studioMediaRow) error {
	return sc.Scan(
		&out.ID,
		&out.UserID,
		&out.JobID,
		&out.Kind,
		&out.Model,
		&out.Prompt,
		&out.GroupID,
		&out.GroupName,
		&out.ParamsJSON,
		&out.MimeType,
		&out.FileName,
		&out.SizeBytes,
		&out.CreatedAt,
		&out.ExpiresAt,
		&out.ExtendedDays,
		&out.ExtensionSpent,
	)
}

func (s *StudioMediaRetentionService) openArchiveSource(
	ctx context.Context,
	input StudioMediaArchiveInput,
	maxBytes int64,
) (io.Reader, string, func(), error) {
	if input.FileReader != nil {
		return input.FileReader, strings.TrimSpace(input.DeclaredMIME), nil, nil
	}
	if dataURL := strings.TrimSpace(input.DataURL); dataURL != "" {
		r, declared, err := decodeStudioMediaDataURL(dataURL, maxBytes)
		if err != nil {
			return nil, "", nil, err
		}
		return r, declared, nil, nil
	}
	if sourceURL := strings.TrimSpace(input.SourceURL); sourceURL != "" {
		return s.downloadStudioMediaSourceURL(ctx, sourceURL, maxBytes)
	}
	return nil, "", nil, ErrStudioMediaEmptyPayload
}

func decodeStudioMediaDataURL(raw string, maxBytes int64) (io.Reader, string, error) {
	if !strings.HasPrefix(strings.ToLower(raw), "data:") {
		return nil, "", ErrStudioMediaInvalidURL
	}
	commaIdx := strings.IndexByte(raw, ',')
	if commaIdx < 5 {
		return nil, "", ErrStudioMediaInvalidURL
	}
	meta := raw[5:commaIdx]
	payload := strings.TrimSpace(raw[commaIdx+1:])
	if payload == "" {
		return nil, "", ErrStudioMediaEmptyPayload
	}

	parts := strings.Split(meta, ";")
	declaredMIME := strings.TrimSpace(parts[0])
	isBase64 := false
	for _, p := range parts[1:] {
		if strings.EqualFold(strings.TrimSpace(p), "base64") {
			isBase64 = true
			break
		}
	}
	if !isBase64 {
		return nil, "", ErrStudioMediaInvalidURL
	}

	// Quick upper bound check before decoding (base64 expands 4/3).
	maxEncodedLen := ((maxBytes + 2) / 3) * 4 + 1024
	if int64(len(payload)) > maxEncodedLen {
		return nil, "", ErrStudioMediaTooLarge
	}

	// Strip ASCII whitespace/newlines if present.
	cleaned := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, payload)

	decoded, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(cleaned)
		if err != nil {
			return nil, "", ErrStudioMediaInvalidURL
		}
	}
	if len(decoded) == 0 {
		return nil, "", ErrStudioMediaEmptyPayload
	}
	if int64(len(decoded)) > maxBytes {
		return nil, "", ErrStudioMediaTooLarge
	}
	return bytes.NewReader(decoded), declaredMIME, nil
}

func (s *StudioMediaRetentionService) newSafeHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy:                 nil, // Direct connect only so DialContext enforces IP checks
		DialContext:           s.makeSafeDialContext(dialer),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   studioMediaDownloadTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= studioMediaMaxRedirects {
				return ErrStudioMediaInvalidURL
			}
			if err := s.ValidateSourceURL(req.Context(), req.URL.String()); err != nil {
				return err
			}
			return nil
		},
	}
}

func (s *StudioMediaRetentionService) makeSafeDialContext(dialer *net.Dialer) func(ctx context.Context, network, address string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, ErrStudioMediaInvalidURL
		}
		if studioMediaIsBlockedHostname(host) {
			return nil, ErrStudioMediaInvalidURL
		}
		trimmedHost := strings.Trim(host, "[]")
		if addr, parseErr := netip.ParseAddr(trimmedHost); parseErr == nil {
			if addr.Zone() != "" || StudioMediaIsBlockedIP(net.IP(addr.AsSlice())) {
				return nil, ErrStudioMediaInvalidURL
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(addr.Unmap().String(), port))
		}

		lookup := s.lookupIP
		if lookup == nil {
			lookup = net.DefaultResolver.LookupIPAddr
		}
		addrs, err := lookup(ctx, host)
		if err != nil || len(addrs) == 0 {
			return nil, ErrStudioMediaInvalidURL
		}
		for _, a := range addrs {
			if StudioMediaIsBlockedIP(a.IP) {
				return nil, ErrStudioMediaInvalidURL
			}
		}

		var lastErr error
		for _, a := range addrs {
			conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(a.IP.String(), port))
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, ErrStudioMediaInvalidURL
	}
}

// StudioMediaIsBlockedIP reports whether an IP falls into loopback, private, link-local,
// CGNAT, multicast, unspecified, or reserved ranges.
func StudioMediaIsBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if !addr.IsValid() {
		return true
	}
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() {
		return true
	}
	for _, pfx := range studioMediaBlockedPrefixes {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

func studioMediaIsBlockedHostname(host string) bool {
	h := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(host, ".")))
	if h == "" {
		return true
	}
	if _, blocked := studioMediaBlockedHostnames[h]; blocked {
		return true
	}
	if strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	return false
}

// ValidateSourceURL validates an external source_url strictly against SSRF rules (HTTPS only, public IPs only).
func (s *StudioMediaRetentionService) ValidateSourceURL(ctx context.Context, rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u == nil {
		return ErrStudioMediaInvalidURL
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return ErrStudioMediaInvalidURL
	}
	if u.User != nil {
		return ErrStudioMediaInvalidURL
	}
	host := strings.TrimSpace(u.Hostname())
	if studioMediaIsBlockedHostname(host) {
		return ErrStudioMediaInvalidURL
	}
	if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
		if addr.Zone() != "" || StudioMediaIsBlockedIP(net.IP(addr.AsSlice())) {
			return ErrStudioMediaInvalidURL
		}
		return nil
	}

	lookup := net.DefaultResolver.LookupIPAddr
	if s != nil && s.lookupIP != nil {
		lookup = s.lookupIP
	}
	addrs, err := lookup(ctx, host)
	if err != nil || len(addrs) == 0 {
		return ErrStudioMediaInvalidURL
	}
	for _, a := range addrs {
		if StudioMediaIsBlockedIP(a.IP) {
			return ErrStudioMediaInvalidURL
		}
	}
	return nil
}

func (s *StudioMediaRetentionService) downloadStudioMediaSourceURL(
	ctx context.Context,
	rawURL string,
	maxBytes int64,
) (io.Reader, string, func(), error) {
	if err := s.ValidateSourceURL(ctx, rawURL); err != nil {
		return nil, "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", nil, ErrStudioMediaInvalidURL
	}
	client := s.httpClient
	if client == nil {
		client = s.newSafeHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrStudioMediaInvalidURL) {
			return nil, "", nil, ErrStudioMediaInvalidURL
		}
		return nil, "", nil, ErrStudioMediaInvalidURL.WithCause(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = resp.Body.Close()
		return nil, "", nil, ErrStudioMediaInvalidURL
	}
	if resp.ContentLength > maxBytes {
		_ = resp.Body.Close()
		return nil, "", nil, ErrStudioMediaTooLarge
	}
	cleanup := func() { _ = resp.Body.Close() }
	return resp.Body, strings.TrimSpace(resp.Header.Get("Content-Type")), cleanup, nil
}

// ValidateStudioMediaMIME validates media content against the strict allowlist for the given kind.
func ValidateStudioMediaMIME(kind, declaredMIME string, head []byte) (string, string, error) {
	normalizedKind, err := normalizeStudioMediaKind(kind)
	if err != nil {
		return "", "", err
	}

	declared := normalizeMIME(declaredMIME)
	if declared == "image/jpg" {
		declared = "image/jpeg"
	}
	if isDangerousMIME(declared) || looksLikeTextMarkupOrScript(head) {
		return "", "", ErrStudioMediaInvalidMIME
	}

	sniffed := detectStudioMediaMIME(head)
	if isDangerousMIME(sniffed) {
		return "", "", ErrStudioMediaInvalidMIME
	}

	allowed := studioMediaAllowedImageMIMEs
	if normalizedKind == StudioMediaKindVideo {
		allowed = studioMediaAllowedVideoMIMEs
	}

	// Require detected magic/sniffed MIME to be in the strict allowlist.
	// Never trust attacker-supplied declared MIME for unrecognized binary payloads.
	if ext, ok := allowed[sniffed]; ok {
		return sniffed, ext, nil
	}

	return "", "", ErrStudioMediaInvalidMIME
}

func normalizeMIME(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err == nil && mediaType != "" {
		return strings.ToLower(strings.TrimSpace(mediaType))
	}
	if idx := strings.IndexByte(raw, ';'); idx >= 0 {
		raw = raw[:idx]
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

func isDangerousMIME(mt string) bool {
	if mt == "" {
		return false
	}
	if strings.HasPrefix(mt, "text/") {
		return true
	}
	return strings.Contains(mt, "svg") ||
		strings.Contains(mt, "html") ||
		strings.Contains(mt, "javascript") ||
		strings.Contains(mt, "ecmascript") ||
		strings.Contains(mt, "xml")
}

func looksLikeTextMarkupOrScript(head []byte) bool {
	trimmed := bytes.TrimPrefix(head, []byte{0xEF, 0xBB, 0xBF})
	trimmed = bytes.TrimSpace(trimmed)
	if len(trimmed) == 0 {
		return false
	}
	lower := bytes.ToLower(trimmed)
	prefixes := [][]byte{
		[]byte("<!doctype"),
		[]byte("<html"),
		[]byte("<svg"),
		[]byte("<?xml"),
		[]byte("<script"),
		[]byte("<head"),
		[]byte("<body"),
		[]byte("<!--"),
		[]byte("<iframe"),
		[]byte("<object"),
		[]byte("<embed"),
		[]byte("<style"),
		[]byte("<math"),
		[]byte("<form"),
	}
	for _, p := range prefixes {
		if bytes.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func detectStudioMediaMIME(head []byte) string {
	if len(head) == 0 {
		return ""
	}
	// WebM EBML header: 0x1A 0x45 0xDF 0xA3
	if len(head) >= 4 && head[0] == 0x1A && head[1] == 0x45 && head[2] == 0xDF && head[3] == 0xA3 {
		return "video/webm"
	}
	// ISO Base Media File Format (ftyp box at offset 4) for AVIF / MP4 / QuickTime
	if len(head) >= 12 && bytes.Equal(head[4:8], []byte("ftyp")) {
		boxSize := binary.BigEndian.Uint32(head[0:4])
		if boxSize >= 12 && boxSize <= 1<<20 {
			major := string(head[8:12])
			switch major {
			case "avif", "avis":
				return "image/avif"
			case "qt  ":
				return "video/quicktime"
			case "isom", "iso2", "iso3", "iso4", "iso5", "iso6", "mp41", "mp42", "mp4 ", "avc1", "hev1", "hvc1", "M4V ", "M4A ", "dash", "msnv", "f4v ", "mp71", "3gp4", "3gp5":
				return "video/mp4"
			default:
				// Inspect compatible brands if present
				brandEnd := int(boxSize)
				if brandEnd > len(head) {
					brandEnd = len(head)
				}
				brands := head[8:brandEnd]
				if bytes.Contains(brands, []byte("avif")) || bytes.Contains(brands, []byte("avis")) {
					return "image/avif"
				}
				if bytes.Contains(brands, []byte("qt  ")) {
					return "video/quicktime"
				}
				if bytes.Contains(brands, []byte("mp41")) || bytes.Contains(brands, []byte("mp42")) || bytes.Contains(brands, []byte("isom")) || bytes.Contains(brands, []byte("iso2")) || bytes.Contains(brands, []byte("avc1")) {
					return "video/mp4"
				}
			}
		}
	}
	// QuickTime files sometimes start with wide/mdat/moov/free atoms (with valid binary big-endian box size)
	if len(head) >= 8 {
		boxSize := binary.BigEndian.Uint32(head[0:4])
		atom := string(head[4:8])
		// Reject ASCII text prefixes like "1234free" (boxSize >= 0x20000000) while allowing standard binary atom sizes
		if (boxSize == 0 || boxSize == 1 || (boxSize >= 8 && boxSize < 0x20000000)) &&
			(atom == "moov" || atom == "wide" || atom == "mdat" || atom == "free") {
			return "video/quicktime"
		}
	}

	return normalizeMIME(http.DetectContentType(head))
}

func (s *StudioMediaRetentionService) validateSafeFileName(fileName string) error {
	if fileName == "" {
		return ErrStudioMediaNotFound
	}
	if strings.Contains(fileName, "/") || strings.Contains(fileName, "\\") || strings.Contains(fileName, "..") {
		return ErrStudioMediaNotFound
	}
	if filepath.Base(fileName) != fileName {
		return ErrStudioMediaNotFound
	}
	return nil
}

func (s *StudioMediaRetentionService) resolveSafeFilePath(fileName string) (string, error) {
	if err := s.validateSafeFileName(fileName); err != nil {
		return "", err
	}
	absDir, err := filepath.Abs(s.storageDir)
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(filepath.Join(absDir, fileName))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || strings.Contains(rel, string(filepath.Separator)) {
		return "", ErrStudioMediaNotFound
	}
	return absPath, nil
}

func (s *StudioMediaRetentionService) writeFileAtomic(fileName string, r io.Reader, maxBytes int64) (int64, error) {
	finalPath, err := s.resolveSafeFilePath(fileName)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(s.storageDir, 0o750); err != nil {
		return 0, err
	}

	tmpFile, err := os.CreateTemp(s.storageDir, ".studio-media-*.tmp")
	if err != nil {
		return 0, err
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	written, copyErr := io.Copy(tmpFile, io.LimitReader(r, maxBytes+1))
	if copyErr != nil {
		return 0, copyErr
	}
	if written == 0 {
		return 0, ErrStudioMediaEmptyPayload
	}
	if written > maxBytes {
		return 0, ErrStudioMediaTooLarge
	}
	if err := tmpFile.Sync(); err != nil {
		return 0, err
	}
	if err := tmpFile.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return 0, err
	}
	cleanupTmp = false
	return written, nil
}

func (s *StudioMediaRetentionService) removeFileQuietly(fileName string) {
	filePath, err := s.resolveSafeFilePath(fileName)
	if err != nil {
		return
	}
	if rmErr := os.Remove(filePath); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
		slog.Warn("studio_media_remove_file_failed", "file", fileName, "error", rmErr)
	}
}
