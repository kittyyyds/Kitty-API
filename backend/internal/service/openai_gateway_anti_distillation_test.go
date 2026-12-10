//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOpenAIUsageProtectionExcludesRequestMediaWithoutTokenBreakdown(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		ws         bool
	}{
		{"responses image", `{"input":[{"role":"user","content":[{"type":"input_image","image_url":"https://example.invalid/image.png"}]}]}`, false},
		{"responses tool output image", `{"input":[{"role":"function_call_output","call_id":"call_1","output":[{"type":"input_image","file_id":"file_example"}]}]}`, false},
		{"chat image conversion", `{"messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"https://example.invalid/image.png"}}]},{"role":"user","content":"describe it"}]}`, false},
		{"messages image conversion", `{"messages":[{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AA=="}}]}]}`, false},
		{"chat audio input", `{"messages":[{"role":"user","content":[{"type":"input_audio","input_audio":{"data":"AA==","format":"wav"}}]}]}`, false},
		{"audio output", `{"messages":[{"role":"user","content":"hello"}],"modalities":["text","audio"],"audio":{"voice":"alloy","format":"wav"}}`, false},
		{"video input", `{"messages":[{"role":"user","content":[{"type":"video_url","video_url":{"url":"https://example.invalid/video.mp4"}}]}]}`, false},
		{"websocket flat image", `{"type":"response.create","input":[{"role":"user","content":[{"type":"input_image","file_id":"file_example"}]}]}`, true},
		{"responses opaque previous turn", `{"previous_response_id":"resp_example","input":"describe the previous picture"}`, false},
		{"responses opaque conversation", `{"conversation":"conv_example","input":"continue"}`, false},
		{"chat opaque conversation", `{"conversation_id":"conv_example","messages":[{"role":"user","content":"continue"}]}`, false},
		{"opaque thread", `{"thread_id":"thread_example","input":"continue"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			protection, redis := antiDistillationTestService(t)
			ctx := WithGroupAntiDistillationModel(context.Background(), "public-model")
			require.NoError(t, protection.SaveConfig(ctx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
			svc := &OpenAIGatewayService{groupAntiDistillation: protection}
			key := &APIKey{ID: 1, UserID: 7, Group: &Group{ID: 1, Platform: PlatformOpenAI}}
			account := &Account{Platform: PlatformOpenAI}
			usage, ok := extractOpenAIUsageFromJSONBytes([]byte(`{"usage":{"input_tokens":2000,"output_tokens":20,"input_tokens_details":{"cached_tokens":0}}}`))
			require.True(t, ok)
			require.True(t, usage.CacheReadKnown)
			for i := 0; i < 20; i++ {
				result := &OpenAIForwardResult{Model: "public-model", Usage: usage, OpenAIWSMode: tc.ws, UpstreamTerminalEvent: "response.completed"}
				require.True(t, openAIGroupAntiDistillationUsageEligible(result))
				svc.ObserveGroupAntiDistillationUsage(ctx, key, account, result, time.Now(), []byte(tc.body))
			}
			require.Empty(t, redis.Keys(), "media or unknown history must not create protection samples or pause the user")
		})
	}
}

func TestOpenAIUsageProtectionTriggersAfterZeroCacheWindow(t *testing.T) {
	protection, cache := antiDistillationTestService(t)
	ctx := WithGroupAntiDistillationModel(context.Background(), "gpt-5.4")
	require.NoError(t, protection.SaveConfig(ctx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
	svc := &OpenAIGatewayService{groupAntiDistillation: protection}
	key := &APIKey{ID: 1, UserID: 7, Group: &Group{ID: 1, Platform: PlatformOpenAI}}
	account := &Account{Platform: PlatformOpenAI}
	usage, ok := extractOpenAIUsageFromJSONBytes([]byte(`{"usage":{"input_tokens":2000,"output_tokens":20,"input_tokens_details":{"cached_tokens":0}}}`))
	require.True(t, ok)
	require.True(t, usage.CacheReadKnown)

	for i := 0; i < 20; i++ {
		result := &OpenAIForwardResult{Model: "gpt-5.4", Stream: true, Usage: usage, UpstreamTerminalEvent: "response.completed"}
		svc.ObserveGroupAntiDistillationUsage(ctx, key, account, result, time.Now(), []byte(`{"input":"hello"}`))
	}
	require.Empty(t, cache.observations, "streaming requests must be exempt from zero-cache sampling")

	for i := 0; i < 20; i++ {
		result := &OpenAIForwardResult{Model: "gpt-5.4", Stream: false, Usage: usage, UpstreamTerminalEvent: "response.completed"}
		svc.ObserveGroupAntiDistillationUsage(ctx, key, account, result, time.Now(), []byte(`{"input":"hello"}`))
	}
	require.Len(t, cache.observations, 20)
	require.Equal(t, GroupAntiDistillationScope{UserID: 7, GroupID: 1, Model: "gpt-5.4"}, cache.observations[0].scope)
	require.True(t, cache.observations[0].zero)
}
