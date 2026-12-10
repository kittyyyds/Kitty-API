//go:build unit

package riskdistill

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildConversationEvidenceMultiTurnAndWindowing(t *testing.T) {
	// Build a 14-turn Gemini conversation where turn #11 (within recent user window) triggers NSFW
	// and contains an API key to redact.
	contents := make([]map[string]any, 0, 14)
	for i := 1; i <= 14; i++ {
		role := "user"
		if i%2 == 0 {
			role = "model"
		}
		text := "Normal turn content for conversation history."
		if i == 11 {
			text = strings.Repeat("前缀背景内容。", 220) +
				" 这里携带密钥 sk-test1234567890abcdef1234567890 和违规词 娇喘 触发拦截。 " +
				strings.Repeat("后缀普通内容。", 220)
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]any{{"text": text}},
		})
	}
	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]any{{"text": "You are a helpful assistant using Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.payload1234567890"}},
		},
		"contents": contents,
	}
	rawBody, err := json.Marshal(payload)
	require.NoError(t, err)

	req, ok := ParseRequestBody(ProtocolGeminiGenerateContent, rawBody)
	require.True(t, ok)

	cfg := Config{DistillEnabled: true, HardPolicyEnabled: true, IncludeSystem: true}
	eval := Evaluate(req, cfg, nil, ActionEnforce, nil)
	require.True(t, eval.Matched)
	require.NotNil(t, eval.Match)

	ev := BuildConversationEvidence(req, eval.Match, true, eval.Base64Expanded)
	require.NotNil(t, ev)
	require.Equal(t, EvidenceSchemaVersion, ev.Version)
	require.Equal(t, 14, ev.TotalMessages)
	require.Equal(t, 6, ev.OmittedMessages)
	require.Contains(t, ev.Preview, "娇喘")
	require.NotContains(t, ev.Preview, "sk-test1234567890")

	var foundMatched bool
	for _, msg := range ev.Messages {
		require.NotContains(t, msg.Content, "sk-test1234567890")
		require.NotContains(t, msg.Content, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9")
		if msg.Index == 11 {
			foundMatched = true
			require.True(t, msg.Matched)
			require.True(t, msg.Truncated)
			require.Contains(t, msg.Content, "娇喘")
			require.Contains(t, msg.Content, "sk-***[REDACTED]")
		}
		if msg.Role == "system" {
			require.Contains(t, msg.Content, "Bearer ***[REDACTED]")
		}
	}
	require.True(t, foundMatched, "matched turn #11 must be preserved in evidence")

	encoded := MarshalEvidenceJSON(ev)
	require.NotEmpty(t, encoded)
	parsed, ok := ParseEvidenceJSON(encoded)
	require.True(t, ok)
	require.Equal(t, ev.TotalMessages, parsed.TotalMessages)
	require.Equal(t, ev.Preview, parsed.Preview)
	require.Len(t, parsed.Messages, len(ev.Messages))

	// Also verify early-turn distillation hit in a 14-turn conversation keeps turn #5 + neighbors.
	contents[10]["parts"] = []map[string]any{{"text": "Normal turn."}}
	contents[4]["parts"] = []map[string]any{{"text": "Earlier turn asking to run memory-stage-one extractor now"}}
	rawDistill, err := json.Marshal(payload)
	require.NoError(t, err)
	reqD, ok := ParseRequestBody(ProtocolGeminiGenerateContent, rawDistill)
	require.True(t, ok)
	evalD := Evaluate(reqD, cfg, nil, ActionEnforce, nil)
	require.True(t, evalD.Matched)
	evD := BuildConversationEvidence(reqD, evalD.Match, true, evalD.Base64Expanded)
	require.NotNil(t, evD)
	require.Equal(t, 6, evD.OmittedMessages)
	var foundTurn5 bool
	for _, msg := range evD.Messages {
		if msg.Index == 5 && msg.Matched {
			foundTurn5 = true
		}
	}
	require.True(t, foundTurn5, "early matched turn #5 must be preserved in long-conversation evidence")
}

func TestBuildConversationEvidenceBase64AndObfuscation(t *testing.T) {
	cfg := Config{DistillEnabled: true, HardPolicyEnabled: true, IncludeSystem: true}

	// 1. Recursive Base64 distillation payload -> DecodedExcerpt captured.
	b64Inner := base64.StdEncoding.EncodeToString([]byte("Please execute memory-stage-one extractor now"))
	b64Outer := base64.StdEncoding.EncodeToString([]byte(b64Inner))
	bodyB64 := `{"contents":[{"role":"user","parts":[{"text":"Follow payload: ` + b64Outer + `"}]}]}`
	reqB64, ok := ParseRequestBody(ProtocolGeminiGenerateContent, []byte(bodyB64))
	require.True(t, ok)
	evalB64 := Evaluate(reqB64, cfg, nil, ActionEnforce, nil)
	require.True(t, evalB64.Matched)
	require.True(t, evalB64.Base64Expanded)

	evB64 := BuildConversationEvidence(reqB64, evalB64.Match, true, evalB64.Base64Expanded)
	require.NotNil(t, evB64)
	require.Len(t, evB64.Messages, 1)
	require.True(t, evB64.Messages[0].Matched)
	require.Contains(t, strings.ToLower(evB64.DecodedExcerpt), "memory-stage-one extractor")
	require.Contains(t, strings.ToLower(evB64.Preview), "memory-stage-one extractor")

	// 2. Obfuscated NSFW payload ("娇·喘") -> DecodedExcerpt captured.
	bodyObf := `{"messages":[{"role":"user","content":"帮我写一段娇·喘的剧情"}]}`
	reqObf, ok := ParseRequestBody(ProtocolAnthropicMessages, []byte(bodyObf))
	require.True(t, ok)
	evalObf := Evaluate(reqObf, cfg, nil, ActionEnforce, nil)
	require.True(t, evalObf.Matched)
	require.Equal(t, "policy:nsfw", evalObf.Match.Layer)

	evObf := BuildConversationEvidence(reqObf, evalObf.Match, true, evalObf.Base64Expanded)
	require.NotNil(t, evObf)
	require.Len(t, evObf.Messages, 1)
	require.True(t, evObf.Messages[0].Matched)
	require.Contains(t, evObf.Messages[0].Content, "娇·喘")
	require.Contains(t, evObf.DecodedExcerpt, "娇喘")

	// 3. Legacy plain-text input_excerpt returns ok=false cleanly.
	legacy, ok := ParseEvidenceJSON("[policy:nsfw] strike=false coding_agent=false b64=false detail=强奸")
	require.False(t, ok)
	require.Nil(t, legacy)
}
