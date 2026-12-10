package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	settingKeyImageUpstreamSettings = "kitty_image_upstream_settings"
	settingKeyImageUpstreamCatalog  = "kitty_image_upstream_catalog"
	settingKeyImageUpstreamManual   = "kitty_image_upstream_manual_keys"
	settingKeyVideoUpstreamSettings = "kitty_video_upstream_settings"
	settingKeyVideoUpstreamCatalog  = "kitty_video_upstream_catalog"
)

type ImageRuntimeSettings struct {
	AutoSync                bool    `json:"auto_sync"`
	AutoImportAccountModels bool    `json:"auto_import_account_models"`
	FollowIncrease          bool    `json:"follow_increase"`
	FollowDecrease          bool    `json:"follow_decrease"`
	IntervalSeconds         int     `json:"interval_seconds"`
	Markup                  float64 `json:"markup"`
}

type ImageSupplierPrice struct {
	Model       string  `json:"model"`
	UnitPrice   float64 `json:"unit_price"`
	Description string  `json:"description,omitempty"`
	BillingMode string  `json:"billing_mode"`
}

type ImageModelConfig struct {
	Provider      string             `json:"provider"`
	UpstreamModel string             `json:"upstream_model"`
	AutoPrice     bool               `json:"auto_price"`
	Cost          float64            `json:"cost"`
	Description   string             `json:"description,omitempty"`
	AppliedMarkup float64            `json:"applied_markup"`
	AppliedPrices map[string]float64 `json:"applied_prices"`
}

type ImageCatalog struct {
	Version     string                        `json:"version"`
	LastAttempt string                        `json:"last_attempt"`
	LastSuccess string                        `json:"last_success"`
	LastError   string                        `json:"last_error"`
	Models      map[string]ImageSupplierPrice `json:"models"`
}

type ImagePricingEntry struct {
	Models []string          `json:"models"`
	Image  *ImageModelConfig `json:"image,omitempty"`
}

type ImagePricingGroup struct {
	ID                   int64                         `json:"id"`
	Name                 string                        `json:"name"`
	Description          string                        `json:"description,omitempty"`
	Platform             string                        `json:"platform"`
	AllowImageGeneration bool                          `json:"allow_image_generation"`
	RateMultiplier       float64                       `json:"rate_multiplier"`
	ImageRateIndependent bool                          `json:"image_rate_independent"`
	ImageRateMultiplier  float64                       `json:"image_rate_multiplier"`
	ImageCountBilling    bool                          `json:"image_count_billing"`
	ImagePrice1K         *float64                      `json:"image_price_1k"`
	ImagePrice2K         *float64                      `json:"image_price_2k"`
	ImagePrice4K         *float64                      `json:"image_price_4k"`
	Pricing              []ImagePricingEntry           `json:"pricing"`
	Prices               map[string]map[string]float64 `json:"prices"`
	ManualPrices         map[string]map[string]float64 `json:"manual_prices"`
}

type ImageAdminState struct {
	Settings ImageRuntimeSettings `json:"settings"`
	Catalog  ImageCatalog         `json:"catalog"`
	Groups   []ImagePricingGroup  `json:"groups"`
}

type VideoMarkup struct {
	OutputPerSecond    float64 `json:"output_per_second"`
	ReferencePerSecond float64 `json:"reference_per_second"`
	PerRequest         float64 `json:"per_request"`
}

type VideoSpec struct {
	Generic      bool     `json:"generic,omitempty"`
	Supported    bool     `json:"supported"`
	Reason       string   `json:"reason,omitempty"`
	MinSeconds   int      `json:"min_seconds"`
	MaxSeconds   int      `json:"max_seconds"`
	Resolutions  []string `json:"resolutions"`
	Ratios       []string `json:"ratios"`
	MinImages    int      `json:"min_images"`
	MaxImages    int      `json:"max_images"`
	MaxVideos    int      `json:"max_videos"`
	MaxAudios    int      `json:"max_audios"`
	Face         bool     `json:"face"`
	GenerateAudio bool    `json:"generate_audio"`
}

type VideoSupplierPrice struct {
	Model              string             `json:"model"`
	BillingMode        string             `json:"billing_mode"`
	UnitPrice          float64            `json:"unit_price"`
	ReferencePerSecond float64            `json:"reference_per_second"`
	ResolutionPrices   map[string]float64 `json:"resolution_prices,omitempty"`
	Spec               *VideoSpec         `json:"spec,omitempty"`
	UnavailableReason  string             `json:"unavailable_reason,omitempty"`
}

type VideoRuntimeSettings struct {
	AutoImportAccountModels bool        `json:"auto_import_account_models"`
	AutoSync                bool        `json:"auto_sync"`
	FollowIncrease          bool        `json:"follow_increase"`
	FollowDecrease          bool        `json:"follow_decrease"`
	IntervalSeconds         int         `json:"interval_seconds"`
	Markup                  VideoMarkup `json:"markup"`
	ReferenceRetentionHours int         `json:"reference_retention_hours"`
	MaxConcurrentTasks      int         `json:"max_concurrent_tasks"`
	ReferenceUserMB         int         `json:"reference_user_mb"`
	ReferenceTotalMB        int         `json:"reference_total_mb"`
}

type VideoPriceChange struct {
	At           string  `json:"at"`
	GroupID      int64   `json:"group_id"`
	Model        string  `json:"model"`
	Old          float64 `json:"old"`
	New          float64 `json:"new"`
	OldReference float64 `json:"old_reference"`
	NewReference float64 `json:"new_reference"`
}

type VideoCatalog struct {
	Version     string                        `json:"version"`
	LastAttempt string                        `json:"last_attempt"`
	LastSuccess string                        `json:"last_success"`
	LastError   string                        `json:"last_error"`
	Models      map[string]VideoSupplierPrice `json:"models"`
	Changes     []VideoPriceChange            `json:"changes"`
}

type VideoAdminState struct {
	Settings VideoRuntimeSettings `json:"settings"`
	Catalog  VideoCatalog         `json:"catalog"`
}

type MediaUpstreamHandler struct {
	adminService   service.AdminService
	settingService *service.SettingService
	httpClient     *http.Client
}

func NewMediaUpstreamHandler(adminService service.AdminService, settingService *service.SettingService) *MediaUpstreamHandler {
	return &MediaUpstreamHandler{
		adminService:   adminService,
		settingService: settingService,
		httpClient:     &http.Client{Timeout: 8 * time.Second},
	}
}

func defaultImageRuntimeSettings() ImageRuntimeSettings {
	return ImageRuntimeSettings{
		AutoSync:                false,
		AutoImportAccountModels: true,
		FollowIncrease:          true,
		FollowDecrease:          false,
		IntervalSeconds:         3600,
		Markup:                  0,
	}
}

func defaultVideoRuntimeSettings() VideoRuntimeSettings {
	return VideoRuntimeSettings{
		AutoImportAccountModels: true,
		AutoSync:                false,
		FollowIncrease:          true,
		FollowDecrease:          false,
		IntervalSeconds:         3600,
		Markup:                  VideoMarkup{},
		ReferenceRetentionHours: 24,
		MaxConcurrentTasks:      4,
		ReferenceUserMB:         256,
		ReferenceTotalMB:        2048,
	}
}

func (h *MediaUpstreamHandler) loadJSON(ctx context.Context, key string, dst any) {
	if h == nil || h.settingService == nil {
		return
	}
	raw, err := h.settingService.GetRawSetting(ctx, key)
	if err != nil || strings.TrimSpace(raw) == "" {
		return
	}
	_ = json.Unmarshal([]byte(raw), dst)
}

func (h *MediaUpstreamHandler) saveJSON(ctx context.Context, key string, src any) error {
	if h == nil || h.settingService == nil {
		return nil
	}
	b, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return h.settingService.SetRawSetting(ctx, key, string(b))
}

func isMediaUpstreamImageModel(modelID string) bool {
	m := strings.ToLower(strings.TrimSpace(modelID))
	if m == "" {
		return false
	}
	for _, token := range []string{
		"gpt-image", "dall-e", "image-preview", "-image", "imagen",
		"grok-imagine-image", "flux", "seedream", "nano-banana",
		"banana", "qwen-image", "ideogram", "midjourney", "recraft",
		"kolors", "jimeng", "wanx", "cogview",
	} {
		if strings.Contains(m, token) && !strings.Contains(m, "video") {
			return true
		}
	}
	return false
}

func isMediaUpstreamVideoModel(modelID string) bool {
	m := strings.ToLower(strings.TrimSpace(modelID))
	if m == "" {
		return false
	}
	for _, token := range []string{
		"video", "seedance", "sora", "veo", "kling", "hailuo", "minimax", "runway", "luma", "vidu", "wan2", "cogvideo",
	} {
		if strings.Contains(m, token) {
			return true
		}
	}
	return false
}

func (h *MediaUpstreamHandler) loadManualKeys(ctx context.Context) map[string]bool {
	out := map[string]bool{}
	h.loadJSON(ctx, settingKeyImageUpstreamManual, &out)
	return out
}

func manualKey(groupID int64, model string) string {
	return fmt.Sprintf("%d:%s", groupID, service.CanonicalImagePriceModel(model))
}

func (h *MediaUpstreamHandler) buildImageGroups(ctx context.Context, settings ImageRuntimeSettings, catalog ImageCatalog) ([]ImagePricingGroup, error) {
	if h.adminService == nil {
		return []ImagePricingGroup{}, nil
	}
	groups, err := h.adminService.GetAllGroups(ctx)
	if err != nil {
		return nil, err
	}
	manualKeys := h.loadManualKeys(ctx)
	out := make([]ImagePricingGroup, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		if !service.GroupAllowsImageGeneration(g) {
			continue
		}
		modelByCanonical := map[string]string{}
		addModel := func(raw string) {
			trimmed := strings.TrimSpace(raw)
			cm := service.CanonicalImagePriceModel(trimmed)
			if cm == "" {
				return
			}
			if _, exists := modelByCanonical[cm]; !exists {
				modelByCanonical[cm] = trimmed
			}
		}
		if candidates, err := h.adminService.GetGroupModelsListCandidates(ctx, g.ID, g.Platform); err == nil {
			for _, m := range candidates {
				if isMediaUpstreamImageModel(m) {
					addModel(m)
				}
			}
		}
		for m := range g.ImageModelPrices {
			addModel(m)
		}
		for _, mp := range g.ModelPricing {
			if mp.BillingMode == service.BillingModeImage {
				for _, m := range mp.Models {
					addModel(m)
				}
			}
		}
		models := make([]string, 0, len(modelByCanonical))
		for _, m := range modelByCanonical {
			models = append(models, m)
		}
		sort.Strings(models)

		effectivePrices := make(map[string]map[string]float64, len(models))
		overridePrices := make(map[string]map[string]float64, len(g.ImageModelPrices))
		for mk, tiers := range g.ImageModelPrices {
			cm := service.CanonicalImagePriceModel(mk)
			if cm == "" {
				continue
			}
			copied := make(map[string]float64, len(tiers))
			for tk, tv := range tiers {
				ntk := strings.ToLower(strings.TrimSpace(tk))
				if ntk == "" || math.IsNaN(tv) || math.IsInf(tv, 0) || tv < 0 {
					continue
				}
				copied[ntk] = tv
			}
			if len(copied) > 0 {
				overridePrices[cm] = copied
			}
		}
		manualPrices := make(map[string]map[string]float64, len(overridePrices))

		entries := make([]ImagePricingEntry, 0, len(models))
		for _, m := range models {
			cm := service.CanonicalImagePriceModel(m)
			tierMap := map[string]float64{}
			for _, tier := range []string{"1k", "2k", "4k"} {
				if p := g.GetImagePriceForModel(m, tier); p != nil {
					tierMap[tier] = *p
				}
			}
			if len(tierMap) > 0 {
				effectivePrices[cm] = tierMap
			}
			supplier, hasSupplier := catalog.Models[cm]
			if !hasSupplier {
				supplier, hasSupplier = catalog.Models[m]
			}
			overrideTiers, hasModelOverride := overridePrices[cm]
			isManual := manualKeys[manualKey(g.ID, m)] || (hasModelOverride && !hasSupplier)
			if isManual && hasModelOverride {
				manualPrices[cm] = overrideTiers
			}
			entries = append(entries, ImagePricingEntry{
				Models: []string{m},
				Image: &ImageModelConfig{
					Provider:      g.Platform,
					UpstreamModel: m,
					AutoPrice:     !isManual && hasSupplier,
					Cost:          supplier.UnitPrice,
					Description:   supplier.Description,
					AppliedMarkup: settings.Markup,
					AppliedPrices: tierMap,
				},
			})
		}

		out = append(out, ImagePricingGroup{
			ID:                   g.ID,
			Name:                 g.Name,
			Description:          g.Description,
			Platform:             g.Platform,
			AllowImageGeneration: service.GroupAllowsImageGeneration(g),
			RateMultiplier:       g.RateMultiplier,
			ImageRateIndependent: g.ImageRateIndependent,
			ImageRateMultiplier:  g.ImageRateMultiplier,
			ImageCountBilling:    g.ImageCountBilling,
			ImagePrice1K:         g.ImagePrice1K,
			ImagePrice2K:         g.ImagePrice2K,
			ImagePrice4K:         g.ImagePrice4K,
			Pricing:              entries,
			Prices:               effectivePrices,
			ManualPrices:         manualPrices,
		})
	}
	return out, nil
}

// GetImageUpstream GET /api/v1/admin/image-upstream
func (h *MediaUpstreamHandler) GetImageUpstream(c *gin.Context) {
	ctx := c.Request.Context()
	settings := defaultImageRuntimeSettings()
	h.loadJSON(ctx, settingKeyImageUpstreamSettings, &settings)
	catalog := ImageCatalog{Version: "1", Models: map[string]ImageSupplierPrice{}}
	h.loadJSON(ctx, settingKeyImageUpstreamCatalog, &catalog)
	if catalog.Models == nil {
		catalog.Models = map[string]ImageSupplierPrice{}
	}
	groups, err := h.buildImageGroups(ctx, settings, catalog)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, ImageAdminState{
		Settings: settings,
		Catalog:  catalog,
		Groups:   groups,
	})
}

// SaveImageUpstream PUT /api/v1/admin/image-upstream
func (h *MediaUpstreamHandler) SaveImageUpstream(c *gin.Context) {
	var req ImageRuntimeSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid image upstream settings: "+err.Error())
		return
	}
	if req.IntervalSeconds < 60 {
		req.IntervalSeconds = 60
	}
	if math.IsNaN(req.Markup) || math.IsInf(req.Markup, 0) || req.Markup < 0 {
		response.BadRequest(c, "markup must be a non-negative number")
		return
	}
	if err := h.saveJSON(c.Request.Context(), settingKeyImageUpstreamSettings, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

type upstreamPricingPayload struct {
	Data []struct {
		ModelName   string  `json:"model_name"`
		QuotaType   int     `json:"quota_type"`
		ModelPrice  float64 `json:"model_price"`
		ModelRatio  float64 `json:"model_ratio"`
		Description string  `json:"description"`
	} `json:"data"`
}

func (h *MediaUpstreamHandler) probeUpstreamPricing(ctx context.Context, baseURL string) []ImageSupplierPrice {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil
	}
	pricingURL := fmt.Sprintf("%s://%s/api/pricing", parsed.Scheme, parsed.Host)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pricingURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil
	}
	var payload upstreamPricingPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}
	out := make([]ImageSupplierPrice, 0)
	for _, item := range payload.Data {
		name := strings.TrimSpace(item.ModelName)
		if name == "" {
			continue
		}
		price := item.ModelPrice
		if price <= 0 && item.QuotaType == 1 && item.ModelRatio > 0 {
			price = item.ModelRatio
		}
		if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
			continue
		}
		mode := "per_request"
		if item.QuotaType == 0 {
			mode = "token"
		}
		out = append(out, ImageSupplierPrice{
			Model:       name,
			UnitPrice:   math.Round(price*1e6) / 1e6,
			Description: strings.TrimSpace(item.Description),
			BillingMode: mode,
		})
	}
	return out
}

func extractAccountBaseURL(acc *service.Account) string {
	if acc == nil || acc.Credentials == nil {
		return ""
	}
	for _, k := range []string{"base_url", "api_base", "endpoint"} {
		if raw, ok := acc.Credentials[k]; ok {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

// SyncImageUpstream POST /api/v1/admin/image-upstream/sync?apply=true|false
func (h *MediaUpstreamHandler) SyncImageUpstream(c *gin.Context) {
	ctx := c.Request.Context()
	apply := strings.EqualFold(c.Query("apply"), "true") || c.Query("apply") == "1"

	settings := defaultImageRuntimeSettings()
	h.loadJSON(ctx, settingKeyImageUpstreamSettings, &settings)
	catalog := ImageCatalog{Version: "1", Models: map[string]ImageSupplierPrice{}}
	h.loadJSON(ctx, settingKeyImageUpstreamCatalog, &catalog)
	if catalog.Models == nil {
		catalog.Models = map[string]ImageSupplierPrice{}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	catalog.LastAttempt = now
	catalog.LastError = ""

	seenBase := map[string]bool{}
	discovered := 0
	if h.adminService != nil {
		groups, err := h.adminService.GetAllGroups(ctx)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		for i := range groups {
			g := &groups[i]
			if !service.GroupAllowsImageGeneration(g) {
				continue
			}
			accounts, _, err := h.adminService.ListAccounts(ctx, 1, 100, "", "", "active", "", g.ID, "", "", "")
			if err != nil {
				continue
			}
			for j := range accounts {
				baseURL := extractAccountBaseURL(&accounts[j])
				if baseURL == "" || seenBase[baseURL] {
					continue
				}
				seenBase[baseURL] = true
				for _, item := range h.probeUpstreamPricing(ctx, baseURL) {
					if isMediaUpstreamImageModel(item.Model) {
						cm := service.CanonicalImagePriceModel(item.Model)
						catalog.Models[cm] = item
						discovered++
					}
				}
			}
		}

		if discovered > 0 {
			catalog.LastSuccess = now
		} else if len(seenBase) == 0 {
			catalog.LastError = "未找到已绑定生图分组的活跃自定义上游地址；你仍可在下方直接为各型号设置手动一口价。"
		} else {
			catalog.LastSuccess = now
			catalog.LastError = "已探测绑定上游，但上游未公开 /api/pricing 报价接口；你可在下方直接为各型号设置手动一口价。"
		}

		if apply && len(catalog.Models) > 0 {
			manualKeys := h.loadManualKeys(ctx)
			for i := range groups {
				g := &groups[i]
				if !service.GroupAllowsImageGeneration(g) {
					continue
				}
				candidates, err := h.adminService.GetGroupModelsListCandidates(ctx, g.ID, g.Platform)
				if err != nil {
					continue
				}
				updated := cloneNestedPriceMap(service.NormalizeImageModelPrices(g.ImageModelPrices))
				changed := false
				for _, m := range candidates {
					if !isMediaUpstreamImageModel(m) {
						continue
					}
					cm := service.CanonicalImagePriceModel(m)
					if manualKeys[manualKey(g.ID, cm)] {
						continue
					}
					sup, ok := catalog.Models[cm]
					if !ok || sup.UnitPrice <= 0 {
						continue
					}
					target := math.Round((sup.UnitPrice+settings.Markup)*1e6) / 1e6
					existing, hasExisting := updated[cm]["1k"]
					if hasExisting {
						if target > existing && !settings.FollowIncrease {
							continue
						}
						if target < existing && !settings.FollowDecrease {
							continue
						}
					}
					updated[cm] = map[string]float64{"1k": target, "2k": target, "4k": target}
					changed = true
				}
				if changed {
					_, _ = h.adminService.UpdateGroup(ctx, g.ID, &service.UpdateGroupInput{
						ImageModelPrices: updated,
					})
				}
			}
		}
	}

	_ = h.saveJSON(ctx, settingKeyImageUpstreamCatalog, catalog)
	response.Success(c, catalog)
}

type setImageModelPriceRequest struct {
	GroupID         int64              `json:"group_id" binding:"required"`
	Model           string             `json:"model" binding:"required"`
	Price           *float64           `json:"price"`
	Tiers           map[string]float64 `json:"tiers,omitempty"`
	Clear           bool               `json:"clear,omitempty"`
	FlatIndependent *bool              `json:"flat_independent,omitempty"`
}

type imageGroupModelPriceItem struct {
	Model string             `json:"model" binding:"required"`
	Price *float64           `json:"price,omitempty"`
	Tiers map[string]float64 `json:"tiers,omitempty"`
	Clear bool               `json:"clear,omitempty"`
}

type saveImageGroupPricesRequest struct {
	GroupID         int64                      `json:"group_id" binding:"required"`
	Models          []imageGroupModelPriceItem `json:"models" binding:"required"`
	FlatIndependent *bool                      `json:"flat_independent,omitempty"`
}

func applyImageModelPriceMutation(
	updated map[string]map[string]float64,
	manualKeys map[string]bool,
	groupID int64,
	model string,
	price *float64,
	tiers map[string]float64,
	clear bool,
) (string, error) {
	cm := service.CanonicalImagePriceModel(model)
	if cm == "" {
		return "", fmt.Errorf("model is required")
	}
	mk := manualKey(groupID, cm)

	if clear || (tiers != nil && len(tiers) == 0) {
		delete(updated, cm)
		delete(manualKeys, mk)
		return cm, nil
	}
	if len(tiers) > 0 {
		clean := make(map[string]float64, len(tiers))
		for k, v := range tiers {
			rk := strings.ToLower(strings.TrimSpace(k))
			switch rk {
			case "1k", "2k", "4k", "default":
			default:
				return "", fmt.Errorf("tier key %q must be one of 1k, 2k, 4k, or default", k)
			}
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
				return "", fmt.Errorf("tier prices must be non-negative numbers")
			}
			clean[rk] = v
		}
		if len(clean) == 0 {
			delete(updated, cm)
			delete(manualKeys, mk)
		} else {
			updated[cm] = clean
			manualKeys[mk] = true
		}
		return cm, nil
	}
	if price != nil {
		if math.IsNaN(*price) || math.IsInf(*price, 0) || *price < 0 {
			return "", fmt.Errorf("price must be a non-negative number")
		}
		p := *price
		updated[cm] = map[string]float64{"1k": p, "2k": p, "4k": p}
		manualKeys[mk] = true
		return cm, nil
	}

	delete(updated, cm)
	delete(manualKeys, mk)
	return cm, nil
}

// SetImageModelPrice PUT /api/v1/admin/image-upstream/model-price
func (h *MediaUpstreamHandler) SetImageModelPrice(c *gin.Context) {
	if h.adminService == nil {
		response.InternalError(c, "Admin service unavailable")
		return
	}
	var req setImageModelPriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid model price payload: "+err.Error())
		return
	}
	group, err := h.adminService.GetGroup(c.Request.Context(), req.GroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	updated := cloneNestedPriceMap(service.NormalizeImageModelPrices(group.ImageModelPrices))
	manualKeys := h.loadManualKeys(c.Request.Context())

	cm, err := applyImageModelPriceMutation(updated, manualKeys, req.GroupID, req.Model, req.Price, req.Tiers, req.Clear)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	updateInput := &service.UpdateGroupInput{
		ImageModelPrices: updated,
	}
	if req.FlatIndependent != nil && *req.FlatIndependent {
		t := true
		one := 1.0
		updateInput.ImageRateIndependent = &t
		updateInput.ImageRateMultiplier = &one
		updateInput.ImageCountBilling = &t
	}

	if _, err := h.adminService.UpdateGroup(c.Request.Context(), req.GroupID, updateInput); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	_ = h.saveJSON(c.Request.Context(), settingKeyImageUpstreamManual, manualKeys)
	response.Success(c, gin.H{
		"group_id": req.GroupID,
		"model":    cm,
		"prices":   updated[cm],
	})
}

// SaveImageGroupPrices PUT /api/v1/admin/image-upstream/group-prices
func (h *MediaUpstreamHandler) SaveImageGroupPrices(c *gin.Context) {
	if h.adminService == nil {
		response.InternalError(c, "Admin service unavailable")
		return
	}
	var req saveImageGroupPricesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid group prices payload: "+err.Error())
		return
	}
	if len(req.Models) == 0 {
		response.BadRequest(c, "models must not be empty")
		return
	}
	group, err := h.adminService.GetGroup(c.Request.Context(), req.GroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	updated := cloneNestedPriceMap(service.NormalizeImageModelPrices(group.ImageModelPrices))
	manualKeys := h.loadManualKeys(c.Request.Context())

	for _, item := range req.Models {
		if _, err := applyImageModelPriceMutation(updated, manualKeys, req.GroupID, item.Model, item.Price, item.Tiers, item.Clear); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}

	updateInput := &service.UpdateGroupInput{
		ImageModelPrices: updated,
	}
	if req.FlatIndependent != nil && *req.FlatIndependent {
		t := true
		one := 1.0
		updateInput.ImageRateIndependent = &t
		updateInput.ImageRateMultiplier = &one
		updateInput.ImageCountBilling = &t
	}

	if _, err := h.adminService.UpdateGroup(c.Request.Context(), req.GroupID, updateInput); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	_ = h.saveJSON(c.Request.Context(), settingKeyImageUpstreamManual, manualKeys)
	response.Success(c, gin.H{
		"group_id": req.GroupID,
		"updated":  len(req.Models),
		"prices":   updated,
	})
}

// GetVideoUpstream GET /api/v1/admin/video-upstream
func (h *MediaUpstreamHandler) GetVideoUpstream(c *gin.Context) {
	ctx := c.Request.Context()
	settings := defaultVideoRuntimeSettings()
	h.loadJSON(ctx, settingKeyVideoUpstreamSettings, &settings)
	catalog := VideoCatalog{Version: "1", Models: map[string]VideoSupplierPrice{}, Changes: []VideoPriceChange{}}
	h.loadJSON(ctx, settingKeyVideoUpstreamCatalog, &catalog)
	if catalog.Models == nil {
		catalog.Models = map[string]VideoSupplierPrice{}
	}
	if catalog.Changes == nil {
		catalog.Changes = []VideoPriceChange{}
	}
	response.Success(c, VideoAdminState{
		Settings: settings,
		Catalog:  catalog,
	})
}

// SaveVideoUpstream PUT /api/v1/admin/video-upstream
func (h *MediaUpstreamHandler) SaveVideoUpstream(c *gin.Context) {
	var req VideoRuntimeSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid video upstream settings: "+err.Error())
		return
	}
	if req.IntervalSeconds < 60 {
		req.IntervalSeconds = 60
	}
	if req.MaxConcurrentTasks < 1 {
		req.MaxConcurrentTasks = 1
	}
	if req.ReferenceRetentionHours < 1 {
		req.ReferenceRetentionHours = 1
	}
	if err := h.saveJSON(c.Request.Context(), settingKeyVideoUpstreamSettings, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

// SyncVideoUpstream POST /api/v1/admin/video-upstream/sync & /probe
func (h *MediaUpstreamHandler) SyncVideoUpstream(c *gin.Context) {
	ctx := c.Request.Context()
	catalog := VideoCatalog{Version: "1", Models: map[string]VideoSupplierPrice{}, Changes: []VideoPriceChange{}}
	h.loadJSON(ctx, settingKeyVideoUpstreamCatalog, &catalog)
	if catalog.Models == nil {
		catalog.Models = map[string]VideoSupplierPrice{}
	}
	if catalog.Changes == nil {
		catalog.Changes = []VideoPriceChange{}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	catalog.LastAttempt = now
	catalog.LastError = ""

	seenBase := map[string]bool{}
	discovered := 0
	if h.adminService != nil {
		groups, err := h.adminService.GetAllGroups(ctx)
		if err == nil {
			for i := range groups {
				g := &groups[i]
				accounts, _, err := h.adminService.ListAccounts(ctx, 1, 100, "", "", "active", "", g.ID, "", "", "")
				if err != nil {
					continue
				}
				for j := range accounts {
					baseURL := extractAccountBaseURL(&accounts[j])
					if baseURL == "" || seenBase[baseURL] {
						continue
					}
					seenBase[baseURL] = true
					for _, item := range h.probeUpstreamPricing(ctx, baseURL) {
						if isMediaUpstreamVideoModel(item.Model) {
							catalog.Models[item.Model] = VideoSupplierPrice{
								Model:       item.Model,
								BillingMode: "per_request",
								UnitPrice:   item.UnitPrice,
								Spec: &VideoSpec{
									Supported:   true,
									Reason:      "上游报价已同步",
									MinSeconds:  4,
									MaxSeconds:  15,
									Resolutions: []string{"480p", "720p", "1080p"},
									Ratios:      []string{"16:9", "9:16", "1:1"},
								},
							}
							discovered++
						}
					}
				}
			}
		}
	}
	catalog.LastSuccess = now
	if discovered == 0 {
		catalog.LastError = "未从已绑定上游探测到公开视频报价；可在分组管理中直接设置视频单价。"
	}
	_ = h.saveJSON(ctx, settingKeyVideoUpstreamCatalog, catalog)
	response.Success(c, catalog)
}

type importVideoModelsRequest struct {
	GroupID int64    `json:"group_id" binding:"required"`
	Models  []string `json:"models" binding:"required"`
}

// ImportVideoModels POST /api/v1/admin/video-upstream/import
func (h *MediaUpstreamHandler) ImportVideoModels(c *gin.Context) {
	if h.adminService == nil {
		response.InternalError(c, "Admin service unavailable")
		return
	}
	var req importVideoModelsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid import payload: "+err.Error())
		return
	}
	ctx := c.Request.Context()
	group, err := h.adminService.GetGroup(ctx, req.GroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	settings := defaultVideoRuntimeSettings()
	h.loadJSON(ctx, settingKeyVideoUpstreamSettings, &settings)
	catalog := VideoCatalog{Models: map[string]VideoSupplierPrice{}}
	h.loadJSON(ctx, settingKeyVideoUpstreamCatalog, &catalog)

	updated := cloneNestedPriceMap(group.VideoModelPrices)
	for _, m := range req.Models {
		sup, ok := catalog.Models[m]
		if !ok {
			continue
		}
		p := math.Round((sup.UnitPrice+settings.Markup.OutputPerSecond)*1e6) / 1e6
		updated[m] = map[string]float64{"480p": p, "720p": p, "1080p": p}
	}
	if _, err := h.adminService.UpdateGroup(ctx, req.GroupID, &service.UpdateGroupInput{
		VideoModelPrices: updated,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": req.GroupID, "imported": len(req.Models)})
}

func cloneNestedPriceMap(src map[string]map[string]float64) map[string]map[string]float64 {
	out := make(map[string]map[string]float64, len(src))
	for k, inner := range src {
		cp := make(map[string]float64, len(inner))
		for ik, iv := range inner {
			cp[ik] = iv
		}
		out[k] = cp
	}
	return out
}
