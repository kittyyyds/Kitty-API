package handler

import (
	"context"
	"log/slog"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// IsEnabled exposes whether async image tasks are enabled (object storage configured).
func (h *AsyncImageHandler) IsEnabled() bool {
	return h.enabled()
}

// ListAvailableModelIDsForGroup resolves the exact visible model IDs for a group
// using the same allowlist, composite, and platform-default rules as GatewayHandler.Models.
func (h *GatewayHandler) ListAvailableModelIDsForGroup(ctx context.Context, user *service.User, group *service.Group) []string {
	if h == nil || h.gatewayService == nil || group == nil {
		return []string{}
	}
	filterAccessible := func(models []string) []string {
		return service.FilterUserAccessibleModels(user, models)
	}
	gid := group.ID
	groupID := &gid
	platform := strings.TrimSpace(group.Platform)

	if platform == service.PlatformComposite {
		available := h.compositeAvailableModels(ctx, groupID, "", true)
		if group.ModelAllowlistEnabled() {
			source := available
			if len(source) == 0 {
				source = filterAccessible(defaultModelIDsForPlatform(service.PlatformComposite))
			}
			return dedupeStrings(group.EffectiveModelAllowlist().FilterForListing(source))
		}
		if len(available) > 0 {
			return dedupeStrings(available)
		}
		return dedupeStrings(filterAccessible(defaultModelIDsForPlatform(service.PlatformComposite)))
	}

	available := h.gatewayService.GetAvailableModels(ctx, groupID, platform)
	available = filterAccessible(available)
	if group.ModelAllowlistEnabled() {
		source := modelListingSource(platform, available, filterAccessible(defaultModelIDsForPlatform(platform)))
		return dedupeStrings(group.EffectiveModelAllowlist().FilterForListing(source))
	}
	if len(available) > 0 || (platform == service.PlatformOpenAI && available != nil) {
		return dedupeStrings(available)
	}
	return dedupeStrings(filterAccessible(defaultModelIDsForPlatform(platform)))
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, raw := range items {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// ListVisiblePlazaGroupsForStudio returns localized plaza groups keyed by group ID when available.
func (h *ModelPlazaHandler) ListVisiblePlazaGroupsForStudio(ctx context.Context, userID int64, userRates map[int64]float64, acceptLanguage string) map[int64]modelPlazaGroup {
	if h == nil || h.plazaService == nil {
		return nil
	}
	groups, err := h.plazaService.ListGroups(ctx)
	if err != nil || len(groups) == 0 {
		return nil
	}
	allowedGroups, restrictPublic, err := h.apiKeyService.GetUserGroupVisibility(ctx, userID)
	if err != nil {
		return nil
	}
	visible := filterPlazaVisibleGroups(groups, allowedGroups, restrictPublic)
	localized := toLocalizedModelPlazaGroups(visible, userRates, acceptLanguage)
	byID := make(map[int64]modelPlazaGroup, len(localized))
	for _, item := range localized {
		byID[item.ID] = item
	}
	return byID
}

type StudioCatalogGroup struct {
	ID                   int64                         `json:"id"`
	Name                 string                        `json:"name"`
	Description          string                        `json:"description"`
	Platform             string                        `json:"platform"`
	SubscriptionType     string                        `json:"subscription_type"`
	IsExclusive          bool                          `json:"is_exclusive"`
	StudioOnly           bool                          `json:"studio_only"`
	AllowImageGeneration bool                          `json:"allow_image_generation"`
	RateMultiplier       float64                       `json:"rate_multiplier"`
	UserRateMultiplier   *float64                      `json:"user_rate_multiplier,omitempty"`
	ImageRateIndependent bool                          `json:"image_rate_independent"`
	ImageRateMultiplier  float64                       `json:"image_rate_multiplier"`
	ImagePrice1K         *float64                      `json:"image_price_1k,omitempty"`
	ImagePrice2K         *float64                      `json:"image_price_2k,omitempty"`
	ImagePrice4K         *float64                      `json:"image_price_4k,omitempty"`
	ImageModelPrices     map[string]map[string]float64 `json:"image_model_prices,omitempty"`
	VideoRateIndependent bool                          `json:"video_rate_independent"`
	VideoRateMultiplier  float64                       `json:"video_rate_multiplier"`
	VideoPrice480P       *float64                      `json:"video_price_480p,omitempty"`
	VideoPrice720P       *float64                      `json:"video_price_720p,omitempty"`
	VideoPrice1080P      *float64                      `json:"video_price_1080p,omitempty"`
	VideoModelPrices     map[string]map[string]float64 `json:"video_model_prices,omitempty"`
	Models               []string                      `json:"models"`
	PlazaModels          []modelPlazaModel             `json:"plaza_models,omitempty"`
}

type StudioCatalogResponse struct {
	AsyncImageEnabled bool                 `json:"async_image_enabled"`
	UserBalance       float64              `json:"user_balance"`
	Groups            []StudioCatalogGroup `json:"groups"`
}

// StudioHandler serves keyless JWT-authenticated metadata for the media creation studios.
type StudioHandler struct {
	gateway       *GatewayHandler
	modelPlaza    *ModelPlazaHandler
	asyncImage    *AsyncImageHandler
	apiKeyService *service.APIKeyService
}

func NewStudioHandler(
	gateway *GatewayHandler,
	modelPlaza *ModelPlazaHandler,
	asyncImage *AsyncImageHandler,
	apiKeyService *service.APIKeyService,
) *StudioHandler {
	return &StudioHandler{
		gateway:       gateway,
		modelPlaza:    modelPlaza,
		asyncImage:    asyncImage,
		apiKeyService: apiKeyService,
	}
}

// Catalog returns every group accessible to the logged-in user along with its actual
// available model IDs, media permissions, and pricing metadata — without requiring any API key.
// GET /api/v1/studio/catalog
func (h *StudioHandler) Catalog(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h == nil || h.apiKeyService == nil {
		response.InternalError(c, "Studio service unavailable")
		return
	}

	ctx := c.Request.Context()
	user, err := h.apiKeyService.GetUserByIDForStudio(ctx, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	groups, err := h.apiKeyService.GetStudioGroups(ctx, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	userRates, err := h.apiKeyService.GetUserGroupRates(ctx, subject.UserID)
	if err != nil {
		slog.Warn("studio_catalog_user_rates_failed", "error", err, "user_id", subject.UserID)
		userRates = nil
	}

	acceptLang := c.GetHeader("Accept-Language")
	plazaByID := h.modelPlaza.ListVisiblePlazaGroupsForStudio(ctx, subject.UserID, userRates, acceptLang)

	out := make([]StudioCatalogGroup, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		name, desc := g.I18n.Localize(acceptLang, g.Name, g.Description)
		models := h.gateway.ListAvailableModelIDsForGroup(ctx, user, g)

		item := StudioCatalogGroup{
			ID:                   g.ID,
			Name:                 name,
			Description:          desc,
			Platform:             g.Platform,
			SubscriptionType:     g.SubscriptionType,
			IsExclusive:          g.IsExclusive,
			StudioOnly:           g.StudioOnly,
			AllowImageGeneration: service.GroupAllowsImageGeneration(g),
			RateMultiplier:       g.RateMultiplier,
			ImageRateIndependent: g.ImageRateIndependent,
			ImageRateMultiplier:  g.ImageRateMultiplier,
			ImagePrice1K:         g.ImagePrice1K,
			ImagePrice2K:         g.ImagePrice2K,
			ImagePrice4K:         g.ImagePrice4K,
			ImageModelPrices:     g.ImageModelPrices,
			VideoRateIndependent: g.VideoRateIndependent,
			VideoRateMultiplier:  g.VideoRateMultiplier,
			VideoPrice480P:       g.VideoPrice480P,
			VideoPrice720P:       g.VideoPrice720P,
			VideoPrice1080P:      g.VideoPrice1080P,
			VideoModelPrices:     g.VideoModelPrices,
			Models:               models,
		}
		if rate, exists := userRates[g.ID]; exists {
			r := rate
			item.UserRateMultiplier = &r
		}
		if pg, exists := plazaByID[g.ID]; exists && len(pg.Models) > 0 {
			item.PlazaModels = pg.Models
		}
		out = append(out, item)
	}

	c.Header("Cache-Control", "private, no-store")
	response.Success(c, StudioCatalogResponse{
		AsyncImageEnabled: h.asyncImage != nil && h.asyncImage.IsEnabled(),
		UserBalance:       user.Balance,
		Groups:            out,
	})
}
