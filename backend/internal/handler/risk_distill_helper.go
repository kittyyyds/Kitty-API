package handler

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var (
	riskDistillServiceMu sync.RWMutex
	riskDistillService   *service.RiskDistillService
)

func SetRiskDistillService(svc *service.RiskDistillService) {
	riskDistillServiceMu.Lock()
	riskDistillService = svc
	riskDistillServiceMu.Unlock()
}

func currentRiskDistillService() *service.RiskDistillService {
	riskDistillServiceMu.RLock()
	defer riskDistillServiceMu.RUnlock()
	return riskDistillService
}

// checkRiskDistill runs Stage 0 anti-distillation & hard-policy evaluation before
// group security policy and unified content moderation. It operates under its own
// independent switch (risk_distill_config.enabled) and does not depend on risk_control_enabled.
func checkRiskDistill(
	c *gin.Context,
	reqLog *zap.Logger,
	svc *service.RiskDistillService,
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
	input := service.RiskDistillEvaluateInput{
		RequestID: contentModerationRequestID(c.Request.Context()),
		UserID:    subject.UserID,
		Endpoint:  GetInboundEndpoint(c),
		Provider:  contentModerationProvider(apiKey),
		Protocol:  protocol,
		Model:     clientRequestedModel(c, model),
		Stage:     stage,
		Body:      body,
	}
	if apiKey != nil {
		input.APIKeyID = apiKey.ID
		input.APIKeyName = strings.TrimSpace(apiKey.Name)
		if input.UserID <= 0 {
			input.UserID = apiKey.UserID
		}
		if apiKey.User != nil {
			input.UserEmail = strings.TrimSpace(apiKey.User.Email)
		}
		if apiKey.GroupID != nil && *apiKey.GroupID > 0 {
			gid := *apiKey.GroupID
			input.GroupID = &gid
		}
		if apiKey.Group != nil {
			input.GroupName = strings.TrimSpace(apiKey.Group.Name)
		}
	}

	decision := svc.Evaluate(c.Request.Context(), input)
	if decision == nil || decision.Match == nil {
		return nil
	}
	if reqLog != nil {
		reqLog.Info("risk_distill.gateway_match",
			zap.String("request_id", input.RequestID),
			zap.Int64("user_id", input.UserID),
			zap.Int64("api_key_id", input.APIKeyID),
			zap.String("protocol", input.Protocol),
			zap.String("layer", decision.Match.Layer),
			zap.String("category", decision.Match.Category),
			zap.Bool("strike", decision.Match.Strike),
			zap.Bool("blocked", decision.Blocked),
			zap.Bool("observed", decision.Observed),
			zap.Bool("coding_agent", decision.CodingAgent),
			zap.Bool("base64_expanded", decision.Base64Expanded),
		)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		svc.RecordHit(ctx, input, decision)
	}()

	if decision.Allowed {
		return nil
	}
	status := decision.StatusCode
	if status < 400 || status > 599 {
		status = http.StatusForbidden
	}
	exposeKeyword := decision.ExposeBlockKeyword
	return &service.ContentModerationDecision{
		Allowed:            false,
		Blocked:            true,
		Flagged:            true,
		Message:            decision.Message,
		StatusCode:         status,
		Action:             decision.Action,
		HighestCategory:    decision.Match.Category,
		HighestScore:       1.0,
		MatchedKeyword:     decision.Match.Detail,
		BlockReason:        service.FormatRiskDistillRuleReason(decision.Match),
		ExposeBlockKeyword: &exposeKeyword,
	}
}
