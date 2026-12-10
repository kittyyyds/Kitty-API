package handler

import (
	"strings"
	"sync"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const pendingAccountModerationContextKey = "sub2api.content_moderation.pending_account"

type pendingAccountModeration struct {
	mu             sync.Mutex
	svc            *service.ContentModerationService
	reqLog         *zap.Logger
	input          service.ContentModerationCheckInput
	checkedNonExcl bool
	cachedDecision *service.ContentModerationDecision
}

type accountModerationBlockedError struct {
	decision *service.ContentModerationDecision
}

func (e *accountModerationBlockedError) Error() string {
	if e == nil || e.decision == nil {
		return "Request blocked by content policy"
	}
	return contentModerationDecisionMessage(e.decision)
}

func boundAccountIDFromGinContext(c *gin.Context) int64 {
	if c == nil {
		return 0
	}
	if v, ok := c.Get(opsAccountIDKey); ok {
		if id, valid := v.(int64); valid && id > 0 {
			return id
		}
	}
	return 0
}

func deferAccountModerationIfNeeded(
	c *gin.Context,
	reqLog *zap.Logger,
	svc *service.ContentModerationService,
	input service.ContentModerationCheckInput,
) bool {
	if c == nil || c.Request == nil || svc == nil || input.AccountID > 0 {
		return false
	}
	if !svc.ShouldDeferForAccountExclusion(c.Request.Context(), input) {
		return false
	}
	clonedInput := input
	if input.GroupID != nil {
		gid := *input.GroupID
		clonedInput.GroupID = &gid
	}
	// Copy slice so callers (e.g. async image submit) cannot mutate buffered bytes.
	clonedInput.Body = append([]byte(nil), input.Body...)
	c.Set(pendingAccountModerationContextKey, &pendingAccountModeration{
		svc:    svc,
		reqLog: reqLog,
		input:  clonedInput,
	})
	return true
}

// resetWSRetryAccountModeration rebuilds pending account moderation state when a
// WebSocket subsequent turn fails over and replays as a fresh turn 1 on a new account.
func resetWSRetryAccountModeration(
	c *gin.Context,
	reqLog *zap.Logger,
	svc *service.ContentModerationService,
	apiKey *service.APIKey,
	subject middleware2.AuthSubject,
	protocol string,
	model string,
	payload []byte,
) *service.ContentModerationDecision {
	if c == nil || c.Request == nil {
		return nil
	}
	if c.Keys != nil {
		delete(c.Keys, pendingAccountModerationContextKey)
		delete(c.Keys, contentModerationWSDedupeContextKey)
		delete(c.Keys, opsAccountIDKey)
	}
	if svc == nil {
		return nil
	}
	input := buildContentModerationInput(c, apiKey, subject, protocol, model, payload)
	if trimmedModel := strings.TrimSpace(model); trimmedModel != "" {
		input.Model = trimmedModel
	}
	input.AccountID = 0
	c.Set(contentModerationInputContextKey, input)
	if deferAccountModerationIfNeeded(c, reqLog, svc, input) {
		return nil
	}
	decision := runContentModerationWithInput(c.Request.Context(), reqLog, svc, input)
	if decision != nil && !decision.Allowed {
		return decision
	}
	return nil
}

func checkSelectedAccountModeration(c *gin.Context, accountID int64) *service.ContentModerationDecision {
	if c == nil || c.Request == nil || accountID <= 0 {
		return nil
	}
	raw, exists := c.Get(pendingAccountModerationContextKey)
	if !exists || raw == nil {
		return nil
	}
	pending, ok := raw.(*pendingAccountModeration)
	if !ok || pending == nil || pending.svc == nil {
		return nil
	}

	ctx := c.Request.Context()
	// O(1) in-memory excluded account check (zero DB / Redis lookup).
	if pending.svc.IsAccountExcluded(ctx, accountID) {
		return nil
	}

	pending.mu.Lock()
	defer pending.mu.Unlock()
	if pending.checkedNonExcl {
		return pending.cachedDecision
	}

	checkInput := pending.input
	checkInput.AccountID = accountID
	decision := runContentModerationWithInput(ctx, pending.reqLog, pending.svc, checkInput)
	pending.checkedNonExcl = true
	if decision == nil || decision.Allowed {
		pending.cachedDecision = nil
		return nil
	}
	pending.cachedDecision = decision
	return decision
}

func selectionReleaseFunc(selection *service.AccountSelectionResult) func() {
	if selection != nil && selection.Acquired {
		return selection.ReleaseFunc
	}
	return nil
}

func webSearchContentModerationError(c *gin.Context, decision *service.ContentModerationDecision) {
	if decision == nil {
		return
	}
	applyContentModerationRetryAfter(c, decision)
	c.JSON(contentModerationStatus(decision), gin.H{"error": gin.H{
		"type":    contentModerationDecisionErrorCode(decision),
		"message": contentModerationDecisionMessage(decision),
	}})
}

func rejectSelectedAccountIfModerated(
	c *gin.Context,
	accountID int64,
	releaseFunc func(),
	writeErr func(*gin.Context, *service.ContentModerationDecision),
) bool {
	decision := checkSelectedAccountModeration(c, accountID)
	if decision == nil || decision.Allowed {
		return false
	}
	if releaseFunc != nil {
		releaseFunc()
	}
	if writeErr != nil {
		writeErr(c, decision)
	}
	return true
}
