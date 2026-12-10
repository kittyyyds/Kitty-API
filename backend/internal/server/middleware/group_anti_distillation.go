package middleware

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

var antiDistillationJSONRoutes = map[string]bool{
	"/v1/messages":                 true,
	"/antigravity/v1/messages":     true,
	"/v1/chat/completions":         true,
	"/chat/completions":            true,
	"/v1/responses":                true,
	"/responses":                   true,
	"/backend-api/codex/responses": true,
}

func readAntiDistillationRequestBody(c *gin.Context) ([]byte, bool) {
	body, err := httputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		if RejectRequestBodyReadError(c, "group_anti_distillation", err) {
			return nil, false
		}
		AbortWithRequestBodyReadFailure(c, "group_anti_distillation", err)
		return nil, false
	}
	requestmodel.ResetRequestBody(c.Request, body)
	return body, true
}

func jsonBodyRequestsStream(body []byte) bool {
	if !gjson.ValidBytes(body) {
		return false
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return false
	}
	found, streaming := false, true
	root.ForEach(func(key, value gjson.Result) bool {
		if !strings.EqualFold(key.String(), "stream") {
			return true
		}
		found = true
		if value.Type != gjson.True {
			streaming = false
			return false
		}
		return true
	})
	return found && streaming
}

type groupAntiDistillationChecker func(context.Context, *service.APIKey) (time.Duration, error)

func GroupAntiDistillation(check groupAntiDistillationChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, ok := GetAPIKeyFromContext(c)
		if !ok || key == nil || key.Group == nil || !service.SupportsGroupAntiDistillation(key.Group.Platform) || check == nil || !isAntiDistillationGeneration(c) {
			c.Next()
			return
		}
		body, ok := readAntiDistillationRequestBody(c)
		if !ok {
			return
		}
		if !gjson.ValidBytes(body) || jsonBodyRequestsStream(body) {
			c.Next()
			return
		}
		model := gjson.GetBytes(body, "model")
		if model.Type != gjson.String || strings.TrimSpace(model.String()) == "" {
			c.Next()
			return
		}
		ctx := service.WithGroupAntiDistillationRequestStart(c.Request.Context(), time.Now())
		ctx = service.WithGroupAntiDistillationModel(ctx, model.String())
		boundedCheck := func(ctx context.Context) (time.Duration, error) {
			bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			return check(bounded, key)
		}
		remaining, err := boundedCheck(ctx)
		if err != nil {
			slog.Warn("group anti-distillation admission unavailable", "group_id", key.Group.ID)
		}
		if err == nil && remaining > 0 {
			service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalPolicyDenied)
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(remaining.Seconds()))))
			payload := gin.H{"error": gin.H{
				"type":    "rate_limit_error",
				"code":    "group_anti_distillation_paused",
				"message": "此分组和模型的零缓存保护已暂停非流式新请求，流式请求仍可使用；请按 Retry-After 等待恢复，此信号不代表已认定蒸馏。",
			}}
			if strings.HasSuffix(strings.TrimSuffix(c.Request.URL.Path, "/"), "/messages") {
				payload["type"] = "error"
			}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, payload)
			return
		}
		ctx = service.WithGroupAntiDistillationAdmission(ctx, boundedCheck)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func isAntiDistillationGeneration(c *gin.Context) bool {
	if c.Request == nil {
		return false
	}
	return c.Request.Method == http.MethodPost && antiDistillationJSONRoutes[c.FullPath()]
}
