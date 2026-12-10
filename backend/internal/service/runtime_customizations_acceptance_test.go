package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestRuntimeCustomizationsAcceptance(t *testing.T) {
	t.Run("moderation structured evidence redacts secrets across logs, email and metrics", func(t *testing.T) {
		secret := "sk-acceptance-secret-9876543210abcdef"
		cfg := defaultContentModerationConfig()
		cfg.Enabled = true
		cfg.Mode = ContentModerationModePreBlock
		cfg.KeywordBlockingMode = ContentModerationKeywordModeKeywordOnly
		cfg.BlockedKeywords = []string{"forbidden-canary-phrase"}
		cfg.normalize()
		rawCfg, err := json.Marshal(cfg)
		require.NoError(t, err)

		repo := &contentModerationTestRepo{}
		svc := NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}}, repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

		body := []byte(`{"messages":[{"role":"user","content":"Authorization: Bearer ` + secret + ` forbidden-canary-phrase"}]}`)
		decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
			RequestID: "req-acceptance-redact",
			UserID:    77,
			UserEmail: "acceptance@example.invalid",
			Protocol:  ContentModerationProtocolAnthropicMessages,
			Model:     "claude-sonnet-4-5",
			Body:      body,
		})
		require.NoError(t, err)
		require.NotNil(t, decision)
		require.True(t, decision.Blocked)

		defer svc.Stop()
		logs := requireContentModerationLogCount(t, repo, 1)
		require.Len(t, logs, 1)
		diagnostic := &logs[0]
		diagnostic.GroupName = "GPT acceptance"
		diagnostic.ViolationCount = 1

		ordinaryLog, err := json.Marshal(diagnostic)
		require.NoError(t, err)
		email := buildContentModerationAccountDisabledEmailBody("Acceptance", diagnostic, cfg)
		status, err := svc.GetStatus(context.Background())
		require.NoError(t, err)
		metrics, err := json.Marshal(status)
		require.NoError(t, err)

		for name, surface := range map[string]string{
			"ordinary log and list model": string(ordinaryLog),
			"email":                       email,
			"metrics":                     string(metrics),
		} {
			require.NotContains(t, strings.ToLower(surface), strings.ToLower(secret), "surface=%s", name)
		}
		require.Contains(t, diagnostic.InputExcerpt, "[REDACTED]")
	})

	t.Run("session cache rewrite and edge challenge contracts", func(t *testing.T) {
		metadata := "user_a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2_account__session_123e4567-e89b-12d3-a456-426614174000"
		sessionContext := &SessionContext{ClientIP: "192.0.2.10", UserAgent: "claude-cli/2.1.87", APIKeyID: 408, ClientSessionID: "client-session-acceptance"}
		parsed := &ParsedRequest{MetadataUserID: metadata, SessionContext: sessionContext}
		require.Equal(t, "client-session-acceptance", (&GatewayService{}).GenerateSessionHash(parsed))

		account := &Account{ID: 22094, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Extra: map[string]any{}}
		require.False(t, account.IsAnthropicAPIKeyCacheControlRewriteEnabled())
		account.Extra[AnthropicAPIKeyCacheControlRewriteExtraKey] = true
		body := []byte(`{"metadata":{"user_id":"client-provided","other":"kept"},"messages":[{"role":"user","content":"hello"}]}`)
		injected := injectAnthropicAPIKeyCacheMetadata(body, parsed, account)
		require.Equal(t, "client-provided", gjson.GetBytes(injected, "metadata.user_id").String())
		require.Equal(t, "kept", gjson.GetBytes(injected, "metadata.other").String())
		rewritten := rewriteMessageCacheControlBody(injected)
		require.Equal(t, "ephemeral", gjson.GetBytes(rewritten, "messages.0.content.0.cache_control.type").String())
		require.False(t, gjson.GetBytes(rewritten, "messages.0.content.0.cache_control.ttl").Exists(), "unspecified TTL stays unspecified (5m default)")

		require.True(t, isOpenAIEdgeChallenge403([]byte("<!doctype html><title>Just a moment...</title>")))
		require.False(t, isOpenAIEdgeChallenge403([]byte(`{"error":{"message":"workspace forbidden"}}`)))
	})
}
