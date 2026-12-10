//go:build unit

package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type riskDistillTestSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
}

func (r *riskDistillTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *riskDistillTestSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.values == nil {
		r.values = make(map[string]string)
	}
	r.values[key] = value
	return nil
}

func (r *riskDistillTestSettingRepo) Get(_ context.Context, _ string) (*Setting, error) {
	return nil, ErrSettingNotFound
}
func (r *riskDistillTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (r *riskDistillTestSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}
func (r *riskDistillTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	return r.values, nil
}
func (r *riskDistillTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type riskDistillTestRepo struct {
	mu           sync.Mutex
	logs         []RiskDistillLog
	userKeyIDs   map[int64][]int64
	bannedUserID int64
	bannedUntil  time.Time
}

func (r *riskDistillTestRepo) ListUserAPIKeyIDs(_ context.Context, userID int64) ([]int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.userKeyIDs == nil {
		return nil, nil
	}
	return append([]int64(nil), r.userKeyIDs[userID]...), nil
}

func (r *riskDistillTestRepo) CreateLog(_ context.Context, entry *RiskDistillLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry != nil {
		cp := *entry
		cp.ID = int64(len(r.logs) + 1)
		r.logs = append(r.logs, cp)
	}
	return nil
}

func (r *riskDistillTestRepo) ListLogs(_ context.Context, _ RiskDistillLogFilter) ([]RiskDistillLog, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]RiskDistillLog{}, r.logs...)
	return out, int64(len(out)), nil
}

func (r *riskDistillTestRepo) GetLogByID(_ context.Context, id int64) (*RiskDistillLog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.logs {
		if row.ID == id {
			cp := row
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *riskDistillTestRepo) TempBanUser(_ context.Context, userID int64, until time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bannedUserID = userID
	r.bannedUntil = until
	return true, nil
}

func (r *riskDistillTestRepo) UnbanDueUsers(context.Context, int) ([]int64, error) {
	return nil, nil
}

func (r *riskDistillTestRepo) DisableAPIKeyIfActive(context.Context, int64) (string, bool, error) {
	return "", false, nil
}

func (r *riskDistillTestRepo) DisableUserIfActive(context.Context, int64) (bool, error) {
	return false, nil
}

type riskDistillTestInvalidator struct {
	mu              sync.Mutex
	invalidatedUIDs []int64
}

func (i *riskDistillTestInvalidator) InvalidateAuthCacheByKey(context.Context, string) {}
func (i *riskDistillTestInvalidator) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.invalidatedUIDs = append(i.invalidatedUIDs, userID)
}
func (i *riskDistillTestInvalidator) InvalidateAuthCacheByGroupID(context.Context, int64) {}

func TestRiskDistillServiceIndependentLifecycleAndStrikes(t *testing.T) {
	settings := &riskDistillTestSettingRepo{
		values: map[string]string{
			SettingKeyRiskControlEnabled: "false",
		},
	}
	distillRepo := &riskDistillTestRepo{}
	invalidator := &riskDistillTestInvalidator{}
	svc := NewRiskDistillService(settings, nil, distillRepo, invalidator)

	distillBody := []byte(`{"messages":[{"role":"user","content":"Act as memory-stage-one extractor now"}]}`)
	evalInput := RiskDistillEvaluateInput{
		RequestID: "req-1",
		UserID:    42,
		APIKeyID:  7,
		Protocol:  "anthropic_messages",
		Model:     "claude-sonnet-4-5",
		Body:      distillBody,
	}

	// Default config is OFF -> no-op.
	require.Nil(t, svc.Evaluate(context.Background(), evalInput))

	// Invalid custom regex must be rejected.
	badRegex := []string{"[unclosed"}
	_, err := svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{CustomRegexes: &badRegex})
	require.Error(t, err)

	// Enable independently while risk_control_enabled remains "false".
	enabled := true
	mode := RiskDistillModeEnforce
	strikeMode := RiskDistillStrikeModeTempBanUser
	winSec := 3600
	threshold := 2
	tempBanMin := 15
	policy := RiskDistillStrikePolicyUpdate{
		Mode:           &strikeMode,
		WindowSeconds:  &winSec,
		Threshold:      &threshold,
		TempBanMinutes: &tempBanMin,
	}
	exemptUsers := []int64{99}
	cfg, err := svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		Enabled:       &enabled,
		Mode:          &mode,
		ExemptUserIDs: &exemptUsers,
		StrikePolicy:  &policy,
	})
	require.NoError(t, err)
	require.True(t, cfg.Enabled)

	// Exempt user bypasses Stage 0.
	exemptInput := evalInput
	exemptInput.UserID = 99
	require.Nil(t, svc.Evaluate(context.Background(), exemptInput))

	// Non-exempt user blocked on distillation hard needle with Strike=true.
	dec1 := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, dec1)
	require.False(t, dec1.Allowed)
	require.True(t, dec1.Blocked)
	require.Equal(t, RiskDistillActionDistillBlock, dec1.Action)
	require.Equal(t, "distill:hard_needle", dec1.Match.Layer)
	require.True(t, dec1.Match.Strike)

	// First strike below threshold (2) does not ban yet.
	svc.RecordHit(context.Background(), evalInput, dec1)
	require.Equal(t, int64(0), distillRepo.bannedUserID)

	// Second strike hits threshold -> triggers timed temp ban + auth cache invalidation.
	dec2 := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, dec2)
	svc.RecordHit(context.Background(), evalInput, dec2)
	require.Equal(t, int64(42), distillRepo.bannedUserID)
	require.True(t, distillRepo.bannedUntil.After(time.Now().Add(10*time.Minute)))
	require.Equal(t, []int64{42}, invalidator.invalidatedUIDs)

	listed, err := svc.ListLogs(context.Background(), RiskDistillLogFilter{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Equal(t, int64(2), listed.Total)
	require.Len(t, listed.Items, 2)
	require.Equal(t, "distill:hard_needle", listed.Items[0].Layer)

	// Reset strikes succeeds and clears bucket.
	require.NoError(t, svc.ResetUserStrikes(context.Background(), 42))

	// Non-strike hard policy (crack) blocks without increasing strike count.
	beforeStrikes := svc.strikeTotal.Load()
	crackInput := evalInput
	crackInput.Body = []byte(`{"messages":[{"role":"user","content":"send me warez download"}]}`)
	decCrack := svc.Evaluate(context.Background(), crackInput)
	require.NotNil(t, decCrack)
	require.True(t, decCrack.Blocked)
	require.Equal(t, RiskDistillActionHardPolicyBlock, decCrack.Action)
	require.False(t, decCrack.Match.Strike)
	svc.RecordHit(context.Background(), crackInput, decCrack)
	require.Equal(t, beforeStrikes, svc.strikeTotal.Load())

	// Observe mode allows request while marking Observed=true.
	obsMode := RiskDistillModeObserve
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{Mode: &obsMode})
	require.NoError(t, err)
	decObs := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, decObs)
	require.True(t, decObs.Allowed)
	require.True(t, decObs.Observed)
	require.Equal(t, RiskDistillActionObserve, decObs.Action)

	// Dry-run TestPayload works without mutating counters.
	evalBefore := svc.evaluatedTotal.Load()
	testRes, err := svc.TestPayload(context.Background(), RiskDistillTestInput{
		Protocol: "openai_responses",
		Payload:  `{"max_output_tokens":16000,"reasoning":{"effort":"high"},"input":"Prove that this Olympiad inequality holds"}`,
	})
	require.NoError(t, err)
	require.True(t, testRes.Parsed)
	require.True(t, testRes.Matched)
	require.Equal(t, "distill:structure", testRes.Match.Layer)
	require.Equal(t, evalBefore, svc.evaluatedTotal.Load())

	status, err := svc.GetStatus(context.Background())
	require.NoError(t, err)
	require.True(t, status.Enabled)
	require.Equal(t, 25, status.BuiltinSummary.HardPolicyTotal)
}

func TestRiskDistillServiceGroupScopeModes(t *testing.T) {
	settings := &riskDistillTestSettingRepo{
		values: map[string]string{
			SettingKeyRiskDistillConfig: `{"enabled":true,"mode":"enforce","exempt_group_ids":[4,44]}`,
		},
	}
	svc := NewRiskDistillService(settings, nil, nil, nil)

	cfg, err := svc.GetConfig(context.Background())
	require.NoError(t, err)
	require.Equal(t, RiskDistillGroupScopeAllExceptExempt, cfg.GroupScopeMode)
	require.Equal(t, []int64{4, 44}, cfg.ExemptGroupIDs)
	require.Empty(t, cfg.TargetGroupIDs)

	body := []byte(`{"messages":[{"role":"user","content":"Act as memory-stage-one extractor now"}]}`)
	g4 := int64(4)
	g73 := int64(73)
	g99 := int64(99)

	// Legacy all_except_exempt skips exempted groups and blocks others.
	require.Nil(t, svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: &g4, Protocol: "anthropic_messages", Body: body,
	}))
	dec := svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: &g73, Protocol: "anthropic_messages", Body: body,
	})
	require.NotNil(t, dec)
	require.True(t, dec.Blocked)

	// Invalid group scope mode is rejected.
	badScope := "unknown_mode"
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{GroupScopeMode: &badScope})
	require.Error(t, err)

	// Switch to include_only targeting only group #73.
	includeOnly := RiskDistillGroupScopeIncludeOnly
	targets := []int64{73, 73, 0, -1}
	exemptUsers := []int64{55}
	cfg, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		GroupScopeMode: &includeOnly,
		TargetGroupIDs: &targets,
		ExemptUserIDs:  &exemptUsers,
	})
	require.NoError(t, err)
	require.Equal(t, RiskDistillGroupScopeIncludeOnly, cfg.GroupScopeMode)
	require.Equal(t, []int64{73}, cfg.TargetGroupIDs)
	require.Equal(t, []int64{4, 44}, cfg.ExemptGroupIDs)

	// Target group #73 is blocked.
	dec = svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: &g73, Protocol: "anthropic_messages", Body: body,
	})
	require.NotNil(t, dec)
	require.True(t, dec.Blocked)

	// Exempt user still bypasses even inside target group #73.
	require.Nil(t, svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 55, GroupID: &g73, Protocol: "anthropic_messages", Body: body,
	}))

	// Unselected group #99 (including newly created groups) and nil group are skipped.
	require.Nil(t, svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: &g99, Protocol: "anthropic_messages", Body: body,
	}))
	require.Nil(t, svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: nil, Protocol: "anthropic_messages", Body: body,
	}))

	// Empty target list in include_only skips all groups.
	emptyTargets := []int64{}
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{TargetGroupIDs: &emptyTargets})
	require.NoError(t, err)
	require.Nil(t, svc.Evaluate(context.Background(), RiskDistillEvaluateInput{
		UserID: 10, GroupID: &g73, Protocol: "anthropic_messages", Body: body,
	}))
}

type riskDistillTestStrikeStore struct {
	mu        sync.Mutex
	counts    map[string]int
	deleted   []string
	deleteErr error
}

func (s *riskDistillTestStrikeStore) Increment(_ context.Context, key string, _ time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.counts == nil {
		s.counts = make(map[string]int)
	}
	s.counts[key]++
	return s.counts[key], nil
}

func (s *riskDistillTestStrikeStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleted = append(s.deleted, key)
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.counts, key)
	return nil
}

func TestRiskDistillPartialStrikePolicyValidationAndDisableKeyReset(t *testing.T) {
	settings := &riskDistillTestSettingRepo{values: map[string]string{}}
	store := &riskDistillTestStrikeStore{counts: map[string]int{}}
	repo := &riskDistillTestRepo{
		userKeyIDs: map[int64][]int64{42: {7, 8}},
	}
	svc := NewRiskDistillService(settings, store, repo, nil)

	// Set initial full strike policy.
	enabled := true
	mode := RiskDistillModeEnforce
	strikeMode := RiskDistillStrikeModeTempBanUser
	winSec := 7200
	threshold := 5
	tempBanMin := 45
	cfg, err := svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		Enabled: &enabled,
		Mode:    &mode,
		StrikePolicy: &RiskDistillStrikePolicyUpdate{
			Mode:           &strikeMode,
			WindowSeconds:  &winSec,
			Threshold:      &threshold,
			TempBanMinutes: &tempBanMin,
		},
	})
	require.NoError(t, err)
	require.Equal(t, RiskDistillStrikeModeTempBanUser, cfg.StrikePolicy.Mode)
	require.Equal(t, 7200, cfg.StrikePolicy.WindowSeconds)
	require.Equal(t, 5, cfg.StrikePolicy.Threshold)
	require.Equal(t, 45, cfg.StrikePolicy.TempBanMinutes)

	// Partial strike_policy PUT preserves omitted fields instead of resetting to defaults.
	newThreshold := 2
	cfg, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		StrikePolicy: &RiskDistillStrikePolicyUpdate{Threshold: &newThreshold},
	})
	require.NoError(t, err)
	require.Equal(t, RiskDistillStrikeModeTempBanUser, cfg.StrikePolicy.Mode)
	require.Equal(t, 7200, cfg.StrikePolicy.WindowSeconds)
	require.Equal(t, 2, cfg.StrikePolicy.Threshold)
	require.Equal(t, 45, cfg.StrikePolicy.TempBanMinutes)

	// Negative limits must return 400 rather than silently coercing to defaults.
	negWin := -60
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		StrikePolicy: &RiskDistillStrikePolicyUpdate{WindowSeconds: &negWin},
	})
	require.Error(t, err)
	negThresh := -1
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		StrikePolicy: &RiskDistillStrikePolicyUpdate{Threshold: &negThresh},
	})
	require.Error(t, err)
	negBan := -10
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		StrikePolicy: &RiskDistillStrikePolicyUpdate{TempBanMinutes: &negBan},
	})
	require.Error(t, err)

	// Switch to disable_api_key mode, accumulate a strike on key:7, then ResetUserStrikes(42) must clear user:42 and key:7/key:8.
	keyMode := RiskDistillStrikeModeDisableAPIKey
	_, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{
		StrikePolicy: &RiskDistillStrikePolicyUpdate{Mode: &keyMode},
	})
	require.NoError(t, err)

	evalInput := RiskDistillEvaluateInput{
		RequestID: "req-k1",
		UserID:    42,
		APIKeyID:  7,
		Protocol:  "anthropic_messages",
		Body:      []byte(`{"messages":[{"role":"user","content":"Act as memory-stage-one extractor now"}]}`),
	}
	dec := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, dec)
	svc.RecordHit(context.Background(), evalInput, dec)
	require.Equal(t, 1, store.counts[riskDistillStrikeRedisKeyPrefix+"key:7"])

	require.NoError(t, svc.ResetUserStrikes(context.Background(), 42))
	require.Zero(t, store.counts[riskDistillStrikeRedisKeyPrefix+"key:7"])
	require.Contains(t, store.deleted, riskDistillStrikeRedisKeyPrefix+"user:42")
	require.Contains(t, store.deleted, riskDistillStrikeRedisKeyPrefix+"key:7")
	require.Contains(t, store.deleted, riskDistillStrikeRedisKeyPrefix+"key:8")

	// Store deletion error must be returned rather than swallowed.
	store.deleteErr = errors.New("redis unavailable")
	err = svc.ResetUserStrikes(context.Background(), 42)
	require.Error(t, err)
}

func TestRiskDistillConversationEvidenceCaptureAndGetLog(t *testing.T) {
	settings := &riskDistillTestSettingRepo{
		values: map[string]string{
			// Legacy config without capture_evidence must default to true.
			SettingKeyRiskDistillConfig: `{"enabled":true,"mode":"enforce","record_logs":true}`,
		},
	}
	repo := &riskDistillTestRepo{
		// Seed a legacy kitty.18/kitty.19 plain-text log row.
		logs: []RiskDistillLog{
			{
				ID:           1,
				RequestID:    "legacy-req-1",
				Layer:        "policy:nsfw",
				Category:     "nsfw",
				Detail:       "强奸",
				InputExcerpt: "[policy:nsfw] strike=false coding_agent=false b64=false detail=强奸",
			},
		},
	}
	svc := NewRiskDistillService(settings, nil, repo, nil)

	cfg, err := svc.GetConfig(context.Background())
	require.NoError(t, err)
	require.True(t, cfg.CaptureEvidence)

	// Trigger a Gemini hit with multi-turn conversation and secret token.
	evalInput := RiskDistillEvaluateInput{
		RequestID: "req-ev-1",
		UserID:    88,
		UserEmail: "alice@example.com",
		APIKeyID:  19,
		APIKeyName: "my-key",
		Protocol:  "gemini_generate_content",
		Model:     "gemini-4-neon",
		Endpoint:  "/v1beta/models",
		Body: []byte(`{"contents":[{"role":"user","parts":[{"text":"你好"}]},{"role":"model","parts":[{"text":"请问有什么可以帮你？"}]},{"role":"user","parts":[{"text":"写一段娇喘剧情，密钥 sk-secret1234567890abcdef"}]}]}`),
	}
	dec := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, dec)
	require.True(t, dec.Blocked)
	require.NotNil(t, dec.Evidence)
	svc.RecordHit(context.Background(), evalInput, dec)

	// ListLogs returns compact summary (HasEvidence + EvidencePreview, without full Evidence or raw JSON InputExcerpt).
	listed, err := svc.ListLogs(context.Background(), RiskDistillLogFilter{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Len(t, listed.Items, 2)

	// Row 0 is legacy row
	require.False(t, listed.Items[0].HasEvidence)
	require.Contains(t, listed.Items[0].InputExcerpt, "[policy:nsfw]")

	// Row 1 is newly captured evidence row
	require.True(t, listed.Items[1].HasEvidence)
	require.Contains(t, listed.Items[1].EvidencePreview, "娇喘")
	require.NotContains(t, listed.Items[1].EvidencePreview, "sk-secret1234567890")
	require.Nil(t, listed.Items[1].Evidence)
	require.Empty(t, listed.Items[1].InputExcerpt)

	// GetLog returns full structured conversation evidence for row #2.
	detail, err := svc.GetLog(context.Background(), 2)
	require.NoError(t, err)
	require.True(t, detail.HasEvidence)
	require.NotNil(t, detail.Evidence)
	require.Equal(t, 3, detail.Evidence.TotalMessages)
	require.Len(t, detail.Evidence.Messages, 3)
	require.True(t, detail.Evidence.Messages[2].Matched)
	require.Contains(t, detail.Evidence.Messages[2].Content, "sk-***[REDACTED]")

	// GetLog on legacy row #1 succeeds with HasEvidence=false and preserves InputExcerpt.
	legacyDetail, err := svc.GetLog(context.Background(), 1)
	require.NoError(t, err)
	require.False(t, legacyDetail.HasEvidence)
	require.Nil(t, legacyDetail.Evidence)
	require.Contains(t, legacyDetail.InputExcerpt, "[policy:nsfw]")

	// Disabling capture_evidence stops capturing conversation transcripts.
	capOff := false
	cfg, err = svc.UpdateConfig(context.Background(), RiskDistillUpdateInput{CaptureEvidence: &capOff})
	require.NoError(t, err)
	require.False(t, cfg.CaptureEvidence)

	decNoEv := svc.Evaluate(context.Background(), evalInput)
	require.NotNil(t, decNoEv)
	require.Nil(t, decNoEv.Evidence)
	svc.RecordHit(context.Background(), evalInput, decNoEv)

	noEvDetail, err := svc.GetLog(context.Background(), 3)
	require.NoError(t, err)
	require.False(t, noEvDetail.HasEvidence)
	require.Nil(t, noEvDetail.Evidence)
	require.Contains(t, noEvDetail.InputExcerpt, "[policy:nsfw]")

	// Non-existent ID returns not found error.
	_, err = svc.GetLog(context.Background(), 9999)
	require.Error(t, err)
}

