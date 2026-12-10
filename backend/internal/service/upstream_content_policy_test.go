//go:build unit

package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const devinContentPolicy403Body = `{"error":{"type":"permission_error","message":"devin upstream error (permission_denied): Your request was blocked by our content policy. Please remove sensitive or unsafe content from your prompt, memories, and other settings and try again. (trace ID: 00000000000000000000000000000000)"}}`

const geminiContentSafety403Body = `{"error":{"code":403,"message":"request blocked by content safety policy","status":"PERMISSION_DENIED"}}`

func TestIsUpstreamContentPolicy403(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"devin_content_policy", http.StatusForbidden, devinContentPolicy403Body, true},
		{"plain_text_content_policy", http.StatusForbidden, "Request blocked by content policy", true},
		{"gemini_content_safety_policy", http.StatusForbidden, geminiContentSafety403Body, true},
		{"gemini_array_wrapped_safety_policy", http.StatusForbidden, `[` + geminiContentSafety403Body + `]`, true},
		{"not_403", http.StatusBadRequest, devinContentPolicy403Body, false},
		{"generic_forbidden", http.StatusForbidden, `{"error":{"message":"account may be suspended or lack permissions"}}`, false},
		{"customer_account_disabled", http.StatusForbidden, `{"error":{"code":403,"message":"customer account disabled","status":"PERMISSION_DENIED"}}`, false},
		{"account_suspended_mentions_policy", http.StatusForbidden, `{"error":{"message":"Your account has been suspended for violating our content policy"}}`, false},
		{"account_disabled_mentions_safety_policy", http.StatusForbidden, `{"error":{"message":"Your account has been disabled for violating our safety policy"}}`, false},
		{"empty", http.StatusForbidden, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isUpstreamContentPolicy403(tc.status, []byte(tc.body)))
		})
	}
}

func TestHandleUpstreamError_ContentPolicy403SkipsAccountPenalty(t *testing.T) {
	for _, tc := range []struct {
		platform string
		body     string
	}{
		{PlatformAnthropic, devinContentPolicy403Body},
		{PlatformOpenAI, devinContentPolicy403Body},
		{PlatformGemini, geminiContentSafety403Body},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			repo := &rateLimitAccountRepoStub{}
			svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
			account := &Account{ID: 701, Platform: tc.platform, Type: AccountTypeAPIKey}

			shouldDisable := svc.HandleUpstreamError(
				context.Background(), account, http.StatusForbidden, http.Header{}, []byte(tc.body),
			)

			require.False(t, shouldDisable, "content policy 403 must not fail over")
			require.Zero(t, repo.setErrorCalls)
			require.Zero(t, repo.tempCalls)
		})
	}
}

func TestGatewayService_Forward_ContentPolicy403ReturnedAs400WithoutFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

	body := []byte(`{"model":"claude-3-5-sonnet-latest","stream":true,"messages":[{"role":"user","content":"hello"}]}`)
	parsed, err := ParseGatewayRequest(NewRequestBodyRef(body), PlatformAnthropic)
	require.NoError(t, err)

	upstream := &anthropicHTTPUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(devinContentPolicy403Body)),
	}}
	repo := &rateLimitAccountRepoStub{}
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}
	svc := &GatewayService{
		cfg:                  cfg,
		responseHeaderFilter: compileResponseHeaderFilter(cfg),
		httpUpstream:         upstream,
		rateLimitService:     NewRateLimitService(repo, nil, cfg, nil, nil),
		deferredService:      &DeferredService{},
	}
	account := newAnthropicAPIKeyAccountForTest()
	delete(account.Extra, "anthropic_passthrough")

	result, err := svc.Forward(context.Background(), c, account, parsed)
	require.Error(t, err)
	require.Nil(t, result)
	var failoverErr *UpstreamFailoverError
	require.False(t, errors.As(err, &failoverErr), "content policy rejection must not fail over to other accounts")
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.JSONEq(t, devinContentPolicy403Body, rec.Body.String())
	require.Zero(t, repo.setErrorCalls)
	require.Zero(t, repo.tempCalls)
}

func TestGeminiForwardNative_ContentSafetyPolicy403PassthroughWithoutFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)

	poolWith403Retry := geminiPoolModeAPIKeyAccount()
	poolWith403Retry.Credentials["pool_mode_retry_count"] = float64(3)
	poolWith403Retry.Credentials["pool_mode_retry_status_codes"] = []any{float64(403), float64(502)}

	tempUnschedAccount := geminiDefaultPolicyAPIKeyAccount()
	tempUnschedAccount.Credentials["temp_unschedulable_enabled"] = true
	tempUnschedAccount.Credentials["temp_unschedulable_rules"] = []any{
		map[string]any{
			"error_code":       float64(403),
			"keywords":         []any{"permission_denied"},
			"duration_minutes": float64(10),
			"description":      "403 permission denied",
		},
	}

	for _, tc := range []struct {
		name    string
		account *Account
	}{
		{"pool_mode_with_403_retry", poolWith403Retry},
		{"default_with_temp_unsched_rule", tempUnschedAccount},
		{"custom_error_codes_miss", geminiCustomCodesAPIKeyAccount()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, httpStub, repo := newGeminiCachedContentTestService(http.StatusForbidden, geminiContentSafety403Body)
			c, rec := newGeminiNativeTestContext(t)

			result, err := svc.ForwardNative(
				context.Background(),
				c,
				tc.account,
				"gemini-3.8-flash",
				"generateContent",
				false,
				[]byte(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`),
			)

			require.Nil(t, result)
			require.Error(t, err)
			var failoverErr *UpstreamFailoverError
			require.False(t, errors.As(err, &failoverErr), "content safety 403 must not trigger failover or pool retry")
			require.Equal(t, 1, httpStub.calls, "must not retry upstream")
			require.Equal(t, 0, repo.setErrCalls, "must not mark account error")
			require.Equal(t, 0, repo.tempCalls, "must not temp-unschedule account")
			require.Equal(t, http.StatusForbidden, rec.Code)
			require.Equal(t, geminiContentSafety403Body, rec.Body.String())
			require.True(t, IsOpsRequestScopedError(c))
		})
	}
}

func TestGeminiForwardNative_CustomerAccountDisabled403StillFailsOver(t *testing.T) {
	gin.SetMode(gin.TestMode)
	disabledBody := `{"error":{"code":403,"message":"customer account disabled","status":"PERMISSION_DENIED"}}`
	poolAcc := geminiPoolModeAPIKeyAccount()
	poolAcc.Credentials["pool_mode_retry_count"] = float64(3)
	poolAcc.Credentials["pool_mode_retry_status_codes"] = []any{float64(403), float64(502)}

	svc, _, _ := newGeminiCachedContentTestService(http.StatusForbidden, disabledBody)
	c, rec := newGeminiNativeTestContext(t)

	_, err := svc.ForwardNative(
		context.Background(),
		c,
		poolAcc,
		"gemini-3.8-flash",
		"generateContent",
		false,
		[]byte(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`),
	)

	var failoverErr *UpstreamFailoverError
	require.True(t, errors.As(err, &failoverErr), "non-content-policy 403 must still failover")
	require.True(t, failoverErr.RetryableOnSameAccount)
	require.Zero(t, rec.Body.Len())
}

func TestGeminiCompatEndpoints_ContentSafetyPolicy403PassthroughWithoutFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	poolAcc := geminiPoolModeAPIKeyAccount()
	poolAcc.Credentials["pool_mode_retry_count"] = float64(3)
	poolAcc.Credentials["pool_mode_retry_status_codes"] = []any{float64(403)}

	t.Run("messages_forward", func(t *testing.T) {
		svc, httpStub, repo := newGeminiCachedContentTestService(http.StatusForbidden, geminiContentSafety403Body)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

		result, err := svc.Forward(
			context.Background(),
			c,
			poolAcc,
			[]byte(`{"model":"gemini-3.8-flash","max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`),
		)

		require.Nil(t, result)
		require.Error(t, err)
		var failoverErr *UpstreamFailoverError
		require.False(t, errors.As(err, &failoverErr))
		require.Equal(t, 1, httpStub.calls)
		require.Equal(t, 0, repo.setErrCalls)
		require.Equal(t, 0, repo.tempCalls)
		require.Equal(t, http.StatusForbidden, rec.Code)
		require.Contains(t, rec.Body.String(), "request blocked by content safety policy")
		require.True(t, IsOpsRequestScopedError(c))
	})

	t.Run("chat_completions_forward", func(t *testing.T) {
		svc, httpStub, repo := newGeminiCachedContentTestService(http.StatusForbidden, geminiContentSafety403Body)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

		result, err := svc.ForwardAsChatCompletions(
			context.Background(),
			c,
			poolAcc,
			[]byte(`{"model":"gemini-3.8-flash","messages":[{"role":"user","content":"hi"}]}`),
		)

		require.Nil(t, result)
		require.Error(t, err)
		var failoverErr *UpstreamFailoverError
		require.False(t, errors.As(err, &failoverErr))
		require.Equal(t, 1, httpStub.calls)
		require.Equal(t, 0, repo.setErrCalls)
		require.Equal(t, 0, repo.tempCalls)
		require.Equal(t, http.StatusForbidden, rec.Code)
		require.Contains(t, rec.Body.String(), "request blocked by content safety policy")
		require.True(t, IsOpsRequestScopedError(c))
	})
}
