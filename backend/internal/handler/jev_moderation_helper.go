package handler

import (
	"net/http"
	"strings"
	"sync"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var (
	jevModerationServiceMu sync.RWMutex
	jevModerationService   *service.JevModerationService
)

// SetJevModerationService 注册全局风控内容1（JEV）服务供统一网关审核链路调用。
func SetJevModerationService(svc *service.JevModerationService) {
	jevModerationServiceMu.Lock()
	jevModerationService = svc
	jevModerationServiceMu.Unlock()
}

func currentJevModerationService() *service.JevModerationService {
	jevModerationServiceMu.RLock()
	svc := jevModerationService
	jevModerationServiceMu.RUnlock()
	return svc
}

func checkJevModeration(
	c *gin.Context,
	reqLog *zap.Logger,
	svc *service.JevModerationService,
	apiKey *service.APIKey,
	subject middleware2.AuthSubject,
	protocol string,
	model string,
	body []byte,
	stage string,
) *service.ContentModerationDecision {
	if svc == nil || c == nil || c.Request == nil || len(body) == 0 {
		return nil
	}
	input := buildContentModerationInput(c, apiKey, subject, protocol, model, body)
	decision := svc.Check(c.Request.Context(), input)
	if decision == nil || decision.Allowed {
		return nil
	}
	if decision.StatusCode == http.StatusBadRequest {
		c.Header("X-Should-Retry", "false")
	}
	if reqLog != nil {
		reqLog.Warn("gateway request blocked by jev content moderation 1",
			zap.String("stage", strings.TrimSpace(stage)),
			zap.String("action", decision.Action),
			zap.String("category", decision.HighestCategory),
			zap.Float64("lowest_score", decision.HighestScore),
			zap.Int("status_code", decision.StatusCode),
			zap.String("model", input.Model),
			zap.String("protocol", input.Protocol),
		)
	}
	return decision
}
