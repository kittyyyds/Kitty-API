package handler

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

func contentModerationDecisionErrorCode(_ *service.ContentModerationDecision) string {
	return "content_policy_violation"
}

func contentModerationDecisionMessage(decision *service.ContentModerationDecision) string {
	return service.FormatContentModerationBlockMessage(decision)
}

func applyContentModerationRetryAfter(c *gin.Context, decision *service.ContentModerationDecision) {
	if c == nil || decision == nil || decision.RetryAfter <= 0 {
		return
	}
	c.Header("Retry-After", strconv.Itoa(decision.RetryAfter))
}

func (h *OpenAIGatewayHandler) openAIContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	if decision.Blocked {
		h.errorResponse(c, contentModerationStatus(decision), contentModerationDecisionErrorCode(decision), contentModerationDecisionMessage(decision))
		return
	}
	c.JSON(contentModerationStatus(decision), gin.H{"error": gin.H{
		"type": "api_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision),
	}})
}

func (h *GatewayHandler) openAIContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	if decision.Blocked {
		h.chatCompletionsErrorResponse(c, contentModerationStatus(decision), contentModerationDecisionErrorCode(decision), contentModerationDecisionMessage(decision))
		return
	}
	c.JSON(contentModerationStatus(decision), gin.H{"error": gin.H{
		"type": "api_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision),
	}})
}

func (h *GatewayHandler) responsesContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	if decision.Blocked {
		h.responsesErrorResponse(c, contentModerationStatus(decision), contentModerationDecisionErrorCode(decision), contentModerationDecisionMessage(decision))
		return
	}
	c.JSON(contentModerationStatus(decision), gin.H{"error": gin.H{
		"type": "api_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision),
	}})
}

func (h *GatewayHandler) anthropicContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	if decision.Blocked {
		h.errorResponse(c, contentModerationStatus(decision), contentModerationDecisionErrorCode(decision), contentModerationDecisionMessage(decision))
		return
	}
	c.JSON(contentModerationStatus(decision), gin.H{"type": "error", "error": gin.H{
		"type": "api_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision),
	}})
}

func (h *OpenAIGatewayHandler) anthropicContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	if decision.Blocked {
		h.anthropicErrorResponse(c, contentModerationStatus(decision), contentModerationDecisionErrorCode(decision), contentModerationDecisionMessage(decision))
		return
	}
	c.JSON(contentModerationStatus(decision), gin.H{"type": "error", "error": gin.H{
		"type": "api_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision),
	}})
}

func (h *GatewayHandler) googleContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	status := contentModerationStatus(decision)
	code := contentModerationDecisionErrorCode(decision)
	errType := "api_error"
	if decision.Blocked {
		errType = googleClientErrorType(status)
		if errType == "" {
			errType = "permission_error"
		}
	}
	googleErrorWithType(c, status, errType, code, contentModerationDecisionMessage(decision))
}

func writeContentModerationGateWSError(ctx context.Context, conn *coderws.Conn, decision *service.ContentModerationDecision) {
	if conn == nil || decision == nil {
		return
	}
	if decision.Blocked {
		writeContentModerationWSError(ctx, conn, decision)
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	payload, err := json.Marshal(gin.H{
		"event_id": "evt_risk_control_rejected", "type": "error",
		"error": gin.H{"type": "invalid_request_error", "code": contentModerationDecisionErrorCode(decision), "message": contentModerationDecisionMessage(decision)},
	})
	if err != nil {
		return
	}
	writeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_ = conn.Write(writeCtx, coderws.MessageText, payload)
}

func contentModerationWSCloseStatus(decision *service.ContentModerationDecision) coderws.StatusCode {
	if decision == nil {
		return coderws.StatusInternalError
	}
	if decision.Blocked {
		return coderws.StatusPolicyViolation
	}
	return coderws.StatusTryAgainLater
}

func contentModerationWSCloseReason(decision *service.ContentModerationDecision) string {
	if decision == nil {
		return contentModerationDecisionErrorCode(nil)
	}
	if decision.Blocked {
		return truncateString(contentModerationDecisionMessage(decision), 120)
	}
	return contentModerationDecisionErrorCode(decision)
}
