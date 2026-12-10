package routes

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterStudioRoutes registers JWT-authenticated keyless media studio routes.
// Users can browse lines/models/prices via /api/v1/studio/catalog without any API key,
// and invoke image/video/describe/seedance endpoints via /api/v1/studio/groups/:group_id/*
// backed by a hidden per-(user, group) system-managed key running the full gateway pipeline.
func RegisterStudioRoutes(
	r *gin.Engine,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	apiKeyService *service.APIKeyService,
	subscriptionService *service.SubscriptionService,
	opsService *service.OpsService,
	settingService *service.SettingService,
	compositeResolver *service.CompositeRouteResolver,
	cfg *config.Config,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if r == nil || h == nil || apiKeyService == nil {
		return
	}

	studioHandler := handler.NewStudioHandler(h.Gateway, h.ModelPlaza, h.AsyncImage, apiKeyService)

	catalog := r.Group("/api/v1/studio")
	catalog.Use(gin.HandlerFunc(jwtAuth), middleware.BackendModeUserGuard(settingService))
	if panelRateLimiter != nil {
		catalog.Use(panelRateLimiter.Global())
	}
	catalog.GET("/catalog", studioHandler.Catalog)

	bodyMemoryBudget := pkghttputil.NewBodyMemoryBudget(cfg.Gateway.RequestBodyMemoryBudgetBytes)
	bodyLimit := middleware.RequestBodyLimit(cfg.Gateway.MaxBodySize, bodyMemoryBudget)
	clientRequestID := middleware.ClientRequestID()
	opsErrorLogger := handler.OpsErrorLoggerMiddleware(opsService)
	endpointNorm := handler.InboundEndpointMiddleware()
	studioAuth := middleware.StudioGroupAuth(apiKeyService, subscriptionService, cfg)
	groupModelAllowlist := middleware.GroupModelAllowlist()
	rejectConflictingFields := middleware.RejectConflictingRequestFields()
	compositeTarget := compositeTargetPlatformMiddleware(compositeResolver)
	compositeGeminiTarget := compositeGeminiTargetPlatformMiddleware(compositeResolver)
	requireGroupAnthropic := middleware.RequireGroupAssignment(settingService, middleware.AnthropicErrorWriter)
	requireGroupGoogle := middleware.RequireGroupAssignment(settingService, middleware.GoogleErrorWriter)

	imagesHandler := func(c *gin.Context) {
		switch getGroupPlatform(c) {
		case service.PlatformOpenAI:
			h.OpenAIGateway.Images(c)
		case service.PlatformGrok:
			h.OpenAIGateway.GrokImages(c)
		default:
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Images API is not supported for this platform"}})
		}
	}
	videoGenerationHandler := func(c *gin.Context) {
		if platform := getGroupPlatform(c); platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoGeneration(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	videoEditHandler := func(c *gin.Context) {
		if platform := getGroupPlatform(c); platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoEdit(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	videoExtensionHandler := func(c *gin.Context) {
		if platform := getGroupPlatform(c); platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoExtension(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	videoStatusHandler := func(c *gin.Context) {
		if platform := getGroupPlatform(c); platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoStatus(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}
	videoContentHandler := func(c *gin.Context) {
		if platform := getGroupPlatform(c); platform == service.PlatformGrok || platform == service.PlatformComposite {
			h.OpenAIGateway.GrokVideoContent(c)
			return
		}
		service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"type": "not_found_error", "message": "Videos API is not supported for this platform"}})
	}

	groupBase := r.Group("/api/v1/studio/groups/:group_id")
	groupBase.Use(gin.HandlerFunc(jwtAuth), middleware.BackendModeUserGuard(settingService))
	groupBase.Use(bodyLimit, clientRequestID, opsErrorLogger)
	groupBase.Use(rewriteStudioCanonicalPath())
	groupBase.Use(endpointNorm, studioAuth, middleware.GatewayConversationTracker(), groupModelAllowlist, rejectConflictingFields)

	v1Media := groupBase.Group("")
	v1Media.Use(compositeTarget, requireGroupAnthropic)
	{
		v1Media.GET("/models", h.Gateway.Models)
		v1Media.POST("/chat/completions", func(c *gin.Context) {
			if domain.UsesOpenAIGateway(getGroupPlatform(c)) {
				h.OpenAIGateway.ChatCompletions(c)
				return
			}
			h.Gateway.ChatCompletions(c)
		})
		v1Media.POST("/images/generations", imagesHandler)
		v1Media.POST("/images/edits", imagesHandler)
		if h.AsyncImage != nil {
			v1Media.POST("/images/generations/async", h.AsyncImage.Submit)
			v1Media.POST("/images/edits/async", h.AsyncImage.Submit)
			v1Media.GET("/images/tasks/:task_id", h.AsyncImage.Get)
		}
		v1Media.POST("/videos", videoGenerationHandler)
		v1Media.POST("/videos/generations", videoGenerationHandler)
		v1Media.POST("/videos/edits", videoEditHandler)
		v1Media.POST("/videos/extensions", videoExtensionHandler)
		v1Media.GET("/videos/generations/:request_id/content", videoContentHandler)
		v1Media.GET("/videos/edits/:request_id/content", videoContentHandler)
		v1Media.GET("/videos/extensions/:request_id/content", videoContentHandler)
		v1Media.GET("/videos/generations/:request_id", videoStatusHandler)
		v1Media.GET("/videos/edits/:request_id", videoStatusHandler)
		v1Media.GET("/videos/extensions/:request_id", videoStatusHandler)
		v1Media.GET("/videos/:request_id", videoStatusHandler)
		v1Media.GET("/videos/:request_id/content", videoContentHandler)
		v1Media.POST("/contents/generations/tasks", h.OpenAIGateway.SeedanceTasks)
		v1Media.GET("/contents/generations/tasks/:task_id", h.OpenAIGateway.SeedanceTasks)
		v1Media.DELETE("/contents/generations/tasks/:task_id", h.OpenAIGateway.SeedanceTasks)
	}

	geminiMedia := groupBase.Group("/v1beta")
	geminiMedia.Use(compositeGeminiTarget, requireGroupGoogle)
	{
		geminiMedia.GET("/models", h.Gateway.GeminiV1BetaListModels)
		geminiMedia.GET("/models/:model", h.Gateway.GeminiV1BetaGetModel)
		geminiMedia.POST("/models/*modelAction", h.Gateway.GeminiV1BetaModels)
	}
}

func rewriteStudioCanonicalPath() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		groupID := c.Param("group_id")
		prefix := "/api/v1/studio/groups/" + groupID
		remainder := strings.TrimPrefix(c.Request.URL.Path, prefix)
		canonical := remainder
		if !strings.HasPrefix(remainder, "/v1beta/") && remainder != "/v1beta" && !strings.HasPrefix(remainder, "/v1/") {
			canonical = "/v1" + remainder
		}
		originalURL := c.Request.URL
		cloned := *originalURL
		cloned.Path = canonical
		cloned.RawPath = ""
		c.Request.URL = &cloned
		defer func() { c.Request.URL = originalURL }()
		c.Next()
	}
}
