package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/riskdistill"
	"github.com/stretchr/testify/require"
)

func TestContentModeration_StructuredEvidenceCaptureListAndDetail(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.KeywordBlockingMode = ContentModerationKeywordModeKeywordOnly
	cfg.BlockedKeywords = []string{"forbidden-recipe-token"}
	cfg.normalize()
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &contentModerationTestRepo{}
	svc := NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}, repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

	body := []byte(`{
		"system": "You are a helpful coding assistant.",
		"messages": [
			{"role": "user", "content": "Hi, my key is sk-live-secret-abcdef1234567890."},
			{"role": "assistant", "content": "Hello!"},
			{"role": "user", "content": "Please show me forbidden-recipe-token details now."}
		]
	}`)

	decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
		RequestID: "req-ev-multi",
		UserID:    100,
		UserEmail: "alice@example.com",
		Protocol:  ContentModerationProtocolAnthropicMessages,
		Model:     "claude-sonnet-4-5",
		Body:      body,
	})
	require.NoError(t, err)
	require.NotNil(t, decision)
	require.True(t, decision.Blocked)
	require.Equal(t, ContentModerationActionKeywordBlock, decision.Action)
	require.Equal(t, "forbidden-recipe-token", decision.MatchedKeyword)

	requireContentModerationLogCount(t, repo, 1)
	defer svc.Stop()

	// ListLogs returns lightweight summary without raw JSON blob.
	items, _, err := svc.ListLogs(context.Background(), ContentModerationLogFilter{
		Pagination: pagination.PaginationParams{Page: 1, PageSize: 20},
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.True(t, items[0].HasEvidence)
	require.NotEmpty(t, items[0].EvidencePreview)
	require.Empty(t, items[0].InputExcerpt, "list endpoint must strip raw structured JSON")
	require.Nil(t, items[0].Evidence, "list endpoint must not embed full evidence payload")
	require.NotContains(t, items[0].EvidencePreview, "sk-live-secret-abcdef1234567890")

	// GetLog returns full structured ConversationEvidence.
	detail, err := svc.GetLog(context.Background(), items[0].ID)
	require.NoError(t, err)
	require.NotNil(t, detail)
	require.True(t, detail.HasEvidence)
	require.NotNil(t, detail.Evidence)
	require.Equal(t, 1, detail.Evidence.Version)
	require.Equal(t, 3, detail.Evidence.TotalMessages)
	require.Len(t, detail.Evidence.Messages, 4) // system + 3 turns
	require.Equal(t, "system", detail.Evidence.Messages[0].Role)
	require.False(t, detail.Evidence.Messages[0].Matched)
	require.Contains(t, detail.Evidence.Messages[1].Content, "[REDACTED]")
	require.NotContains(t, detail.Evidence.Messages[1].Content, "sk-live-secret-abcdef1234567890")
	require.True(t, detail.Evidence.Messages[3].Matched)
	require.Contains(t, detail.Evidence.Messages[3].Content, "forbidden-recipe-token")
}

func TestContentModeration_ObserveAsyncPrecomputesEvidenceAndDropsBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Results: []moderationAPIResult{{
				Flagged:        true,
				CategoryScores: map[string]float64{"violence": 0.99},
			}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModeObserve
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-mod-test-key"}
	cfg.normalize()
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &contentModerationTestRepo{}
	svc := NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}, repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

	body := []byte(`{"contents":[{"role":"user","parts":[{"text":"first gemini turn"}]},{"role":"model","parts":[{"text":"ok"}]},{"role":"user","parts":[{"text":"flagged gemini prompt"}]}]}`)
	decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
		RequestID: "req-ev-gemini-async",
		UserID:    201,
		Protocol:  ContentModerationProtocolGeminiGenerateContent,
		Model:     "gemini-2.5-pro",
		Body:      body,
	})
	require.NoError(t, err)
	require.True(t, decision.Allowed)
	logs := requireContentModerationLogCount(t, repo, 1)
	defer svc.Stop()
	require.Len(t, logs, 1)
	require.True(t, logs[0].Flagged)
	ev, ok := riskdistill.ParseEvidenceJSON(logs[0].InputExcerpt)
	require.True(t, ok)
	require.NotNil(t, ev)
	require.Equal(t, 3, ev.TotalMessages)
	require.Equal(t, "flagged gemini prompt", ev.Preview)
	require.True(t, ev.Messages[len(ev.Messages)-1].Matched)
}

func TestContentModeration_LegacyPlainTextFallbackAndNotFound(t *testing.T) {
	repo := &contentModerationTestRepo{}
	require.NoError(t, repo.CreateLog(context.Background(), &ContentModerationLog{
		RequestID:    "req-legacy-plain",
		Action:       ContentModerationActionBlock,
		Flagged:      true,
		InputExcerpt: "legacy plain excerpt before structured evidence",
	}))
	svc := NewContentModerationService(&contentModerationTestSettingRepo{}, repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

	items, _, err := svc.ListLogs(context.Background(), ContentModerationLogFilter{
		Pagination: pagination.PaginationParams{Page: 1, PageSize: 20},
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.False(t, items[0].HasEvidence)
	require.Empty(t, items[0].EvidencePreview)
	require.Equal(t, "legacy plain excerpt before structured evidence", items[0].InputExcerpt)

	detail, err := svc.GetLog(context.Background(), items[0].ID)
	require.NoError(t, err)
	require.False(t, detail.HasEvidence)
	require.Nil(t, detail.Evidence)
	require.Equal(t, "legacy plain excerpt before structured evidence", detail.InputExcerpt)

	_, err = svc.GetLog(context.Background(), 999999)
	require.ErrorIs(t, err, ErrContentModerationLogNotFound)
}

func TestContentModeration_CyberPolicyRecordsStructuredConversationEvidence(t *testing.T) {
	repo := &contentModerationTestRepo{}
	svc := NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled: "true",
	}}, repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

	svc.RecordCyberPolicyEvent(context.Background(), CyberPolicyRecordInput{
		RequestID:       "req-cyber-ev",
		UserID:          303,
		UserEmail:       "cyber@example.com",
		Endpoint:        "/v1/responses",
		Model:           "gpt-5.4",
		UpstreamMessage: "blocked by cyber policy",
		Protocol:        ContentModerationProtocolOpenAIResponses,
		RequestBody:     []byte(`{"instructions":"system policy","input":[{"role":"user","content":"exploit payload sk-secret-1234567890abcdef"}]}`),
	})
	logs := requireContentModerationLogCount(t, repo, 1)
	defer svc.Stop()
	require.Len(t, logs, 1)
	require.Equal(t, ContentModerationActionCyberPolicy, logs[0].Action)
	ev, ok := riskdistill.ParseEvidenceJSON(logs[0].InputExcerpt)
	require.True(t, ok)
	require.NotNil(t, ev)
	require.NotContains(t, logs[0].InputExcerpt, "sk-secret-1234567890abcdef")
	require.Contains(t, ev.Preview, "[REDACTED]")
	require.True(t, ev.Messages[len(ev.Messages)-1].Matched)
}
