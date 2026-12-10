package handler

import (
	"crypto/sha256"
	"strings"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const contentModerationCompletedContextKey = "sub2api.content_moderation.completed"
const contentModerationWSTurnContextKey = "sub2api.content_moderation.ws_turn"
const contentModerationWSDedupeContextKey = "sub2api.content_moderation.ws_dedupe"

type contentModerationWSDedupeEntry struct {
	stage    string
	turn     int
	bodyHash [sha256.Size]byte
	decision service.ContentModerationDecision
}

func cachesContentModerationCompletion(stage string) bool {
	switch strings.TrimSpace(stage) {
	case "", "http":
		return true
	default:
		return false
	}
}

func isContentModerationWebSocketStage(stage string) bool {
	switch strings.TrimSpace(stage) {
	case "first_turn", "subsequent_turn":
		return true
	default:
		return false
	}
}

func (h *GatewayHandler) checkContentModeration(c *gin.Context, reqLog *zap.Logger, apiKey *service.APIKey, subject middleware2.AuthSubject, protocol, model string, body []byte) *service.ContentModerationDecision {
	if h == nil {
		return nil
	}
	return runUnifiedContentModeration(c, reqLog, h.contentModerationService, apiKey, subject, protocol, model, body, "http")
}

func (h *OpenAIGatewayHandler) checkContentModeration(c *gin.Context, reqLog *zap.Logger, apiKey *service.APIKey, subject middleware2.AuthSubject, protocol, model string, body []byte) *service.ContentModerationDecision {
	if h == nil {
		return nil
	}
	return runUnifiedContentModeration(c, reqLog, h.contentModerationService, apiKey, subject, protocol, model, body, "http")
}

func (h *OpenAIGatewayHandler) checkContentModerationStage(c *gin.Context, reqLog *zap.Logger, apiKey *service.APIKey, subject middleware2.AuthSubject, protocol, model string, body []byte, stage string) *service.ContentModerationDecision {
	if h == nil {
		return nil
	}
	return runUnifiedContentModeration(c, reqLog, h.contentModerationService, apiKey, subject, protocol, model, body, stage)
}

func runUnifiedContentModeration(c *gin.Context, reqLog *zap.Logger, svc *service.ContentModerationService, apiKey *service.APIKey, subject middleware2.AuthSubject, protocol, model string, body []byte, stage string) *service.ContentModerationDecision {
	if c == nil || c.Request == nil {
		return nil
	}
	// Preserve current request input on context so downstream cyber_policy evidence recording
	// can capture structured conversation turns even if content moderation is skipped or deferred.
	input := buildContentModerationInput(c, apiKey, subject, protocol, model, body)
	if boundID := boundAccountIDFromGinContext(c); boundID > 0 {
		input.AccountID = boundID
	}
	c.Set(contentModerationInputContextKey, input)

	// Stage 0: Standalone anti-distillation & hard-policy engine (always runs first under
	// its own independent risk_distill_config.enabled switch).
	if decision := checkRiskDistill(c, reqLog, currentRiskDistillService(), apiKey, subject, protocol, model, body, stage); decision != nil && !decision.Allowed {
		return decision
	}

	// Stage 0.5: 风控内容1（移植自 vm2api JEV 问答库 + Prescreen + 人性化硬规则引擎）。
	if decision := checkJevModeration(c, reqLog, currentJevModerationService(), apiKey, subject, protocol, model, body, stage); decision != nil && !decision.Allowed {
		return decision
	}

	// Stage 1: Ported Wei-Shaw v0.2.27 Content Moderation (controlled by risk_control_enabled
	// + content_moderation_config.enabled, with O(1) excluded-account deferral support).
	if svc == nil {
		return nil
	}
	if cachesContentModerationCompletion(stage) && c.GetBool(contentModerationCompletedContextKey) {
		return nil
	}

	wsTurn, hasWSTurn := contentModerationWSTurn(c)
	var wsBodyHash [sha256.Size]byte
	useWSDedupe := isContentModerationWebSocketStage(stage) && hasWSTurn
	if useWSDedupe {
		wsBodyHash = sha256.Sum256(body)
		if raw, exists := c.Get(contentModerationWSDedupeContextKey); exists {
			if entry, ok := raw.(contentModerationWSDedupeEntry); ok &&
				entry.stage == stage && entry.turn == wsTurn && entry.bodyHash == wsBodyHash {
				dec := entry.decision
				logContentModerationCachedDecision(c, reqLog, stage, &dec)
				if !dec.Allowed {
					return &dec
				}
				return nil
			}
		}
	}

	if deferAccountModerationIfNeeded(c, reqLog, svc, input) {
		if cachesContentModerationCompletion(stage) {
			c.Set(contentModerationCompletedContextKey, true)
		}
		return nil
	}

	decision := runContentModerationWithInput(c.Request.Context(), reqLog, svc, input)
	if cachesContentModerationCompletion(stage) {
		c.Set(contentModerationCompletedContextKey, true)
	}
	if useWSDedupe && decision != nil {
		c.Set(contentModerationWSDedupeContextKey, contentModerationWSDedupeEntry{
			stage:    stage,
			turn:     wsTurn,
			bodyHash: wsBodyHash,
			decision: *decision,
		})
	}
	if decision != nil && !decision.Allowed {
		return decision
	}
	return nil
}

// logContentModerationCachedDecision restores audit visibility for websocket
// turns served from the per-connection dedupe cache.
func logContentModerationCachedDecision(c *gin.Context, reqLog *zap.Logger, stage string, decision *service.ContentModerationDecision) {
	if reqLog == nil || decision == nil {
		return
	}
	requestID := ""
	if c != nil && c.Request != nil {
		requestID = contentModerationRequestID(c.Request.Context())
	}
	reqLog.Info("content_moderation.gateway_check_done",
		zap.String("request_id", requestID),
		zap.Bool("allowed", decision.Allowed),
		zap.Bool("blocked", decision.Blocked),
		zap.Bool("flagged", decision.Flagged),
		zap.String("action", decision.Action),
		zap.Int("status_code", decision.StatusCode),
		zap.String("highest_category", decision.HighestCategory),
		zap.Float64("highest_score", decision.HighestScore),
		zap.Bool("cached", true),
		zap.String("stage", stage),
	)
}

func contentModerationWSTurn(c *gin.Context) (int, bool) {
	turn, exists := c.Get(contentModerationWSTurnContextKey)
	if !exists {
		return 0, false
	}
	turnNo, ok := turn.(int)
	return turnNo, ok
}
