//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestIQNewAccountDefaultsOnly(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 34, 56, 0, time.UTC)
	p := NewOpenAIIntelligenceSchedule(41, now)
	require.True(t, p.Enabled)
	require.Equal(t, "candy", p.Kind)
	require.Equal(t, "gpt-6.1-sol", p.Model)
	require.Equal(t, "low", p.ReasoningEffort)
	require.Equal(t, "* * * * *", p.CronExpression)
	require.Equal(t, 20, p.MaxResults)
	require.True(t, p.AutoPauseEnabled)
	require.Equal(t, 4, p.PauseThreshold)
	require.Equal(t, 4, p.ResumeThreshold)
	require.Equal(t, now.Truncate(time.Minute).Add(time.Minute), *p.NextRunAt)
	old := defaultIntelligenceSchedule(42)
	require.False(t, old.Enabled)
	require.Empty(t, old.Model)
	require.Equal(t, "*/30 * * * *", old.CronExpression)
}

func TestIQEffectiveEffortMatching(t *testing.T) {
	for _, tc := range []struct {
		name, planned, actual string
		counted               bool
	}{
		{"legacy default", "", "", true}, {"explicit low", "low", "low", true},
		{"normalized minimal", "minimal", "low", true}, {"different explicit effort", "high", "low", false},
		{"default is not forced low", "", "low", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewOpenAIIntelligenceSchedule(1, time.Now())
			p.ReasoningEffort = tc.planned
			a := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true}
			AdvanceIntelligenceCircuit(p, a, &AccountIntelligenceTest{Kind: "candy", Model: p.Model, ReasoningEffort: tc.actual, Status: "incorrect"}, time.Now())
			if tc.counted {
				require.Equal(t, 1, p.ConsecutiveIncorrect)
			} else {
				require.Zero(t, p.ConsecutiveIncorrect)
			}
		})
	}
}

func TestIQNeverTakesOwnershipOfManualStops(t *testing.T) {
	for _, status := range []string{"correct", "incorrect", "error"} {
		p := NewOpenAIIntelligenceSchedule(1, time.Now())
		p.ConsecutiveIncorrect = 50
		a := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: false}
		for n := 0; n < 6; n++ {
			action := AdvanceIntelligenceCircuit(p, a, &AccountIntelligenceTest{Kind: "candy", Model: p.Model, ReasoningEffort: "low", Status: status, Error: "balance_or_quota"}, time.Now())
			require.Nil(t, action)
			require.False(t, p.AutoPausedByIntelligence)
		}
	}
}

func TestIQFreeRecoveryUsesSharedPlanPolicy(t *testing.T) {
	for _, accountType := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
		p := NewOpenAIIntelligenceSchedule(1, time.Now())
		p.AutoPausedByIntelligence, p.ConsecutiveCorrect = true, 3
		a := &Account{Platform: PlatformOpenAI, Type: accountType, Status: StatusActive, Schedulable: false, Credentials: map[string]any{"plan_type": "FREE"}}
		require.True(t, a.IsOpenAIFreePlan())
		require.Nil(t, AdvanceIntelligenceCircuit(p, a, &AccountIntelligenceTest{Kind: "candy", Model: p.Model, ReasoningEffort: "low", Status: "correct"}, time.Now()))
		require.True(t, p.AutoPausedByIntelligence)
	}
}

func TestIQErrorsDoNotContributeOrBreakScoredStreaks(t *testing.T) {
	p := NewOpenAIIntelligenceSchedule(1, time.Now())
	p.ConsecutiveIncorrect = 3
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true}
	for _, message := range []string{"balance_or_quota", "timeout", "authentication"} {
		require.Nil(t, AdvanceIntelligenceCircuit(p, a, &AccountIntelligenceTest{Kind: "candy", Model: p.Model, ReasoningEffort: "low", Status: "error", Error: message}, time.Now()))
		require.Equal(t, 3, p.ConsecutiveIncorrect)
		require.False(t, p.AutoPausedByIntelligence)
	}
}

func TestIQSchedulerStopCancelsAndWaitsForOwnedRuns(t *testing.T) {
	s := NewKittyIntelligenceScheduler(&AccountTestService{})
	ctx, finish, err := s.beginRunContext(context.Background())
	require.NoError(t, err)
	stopped := make(chan struct{})
	go func() { s.Stop(); close(stopped) }()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("Stop did not cancel the active execution")
	}
	select {
	case <-stopped:
		t.Fatal("Stop returned before the active execution finished")
	default:
	}
	finish()
	finish()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not drain the finished execution")
	}
	_, _, err = s.beginRunContext(context.Background())
	require.ErrorIs(t, err, context.Canceled)
}

func TestIQNewDefaultLowReachesActualProbePayload(t *testing.T) {
	for _, accountType := range []string{AccountTypeOAuth, AccountTypeAPIKey} {
		t.Run(accountType, func(t *testing.T) {
			svc, repo, upstream := accountIntelligenceRegressionService(newJSONResponse(200, accountIntelligenceRegressionAnswer))
			if accountType == AccountTypeAPIKey {
				svc.cfg = &config.Config{Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{Enabled: false}}}
			}
			account := repo.accountsByID[27]
			account.Type = accountType
			account.Credentials["api_key"] = "test-key"
			p := NewOpenAIIntelligenceSchedule(27, time.Now())
			_, err := svc.runScheduledAccountIntelligence(context.Background(), 27, AccountIntelligenceInput{RequestID: uuid.NewString(), Kind: p.Kind, Model: p.Model, ReasoningEffort: p.ReasoningEffort})
			require.NoError(t, err)
			require.Len(t, upstream.requests, 1)
			body := decodeCodexProbeTestBody(t, upstream.requests[0])
			require.Equal(t, p.Model, gjson.GetBytes(body, "model").String())
			if gjson.GetBytes(body, "messages").Exists() {
				require.Equal(t, "low", gjson.GetBytes(body, "reasoning_effort").String())
			} else {
				require.Equal(t, "low", gjson.GetBytes(body, "reasoning.effort").String())
			}
		})
	}
}
