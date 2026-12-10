package service

import (
	"strings"
	"time"
)

// NewOpenAIIntelligenceSchedule is used only while inserting a new account.
// Reading an older account without a plan must not enable one implicitly.
func NewOpenAIIntelligenceSchedule(id int64, now time.Time) *AccountIntelligenceSchedule {
	next := now.Truncate(time.Minute).Add(time.Minute)
	return &AccountIntelligenceSchedule{
		AccountID: id, Revision: 1, Enabled: true, Kind: "candy",
		Model: "gpt-6.1-sol", ReasoningEffort: "low", CronExpression: "* * * * *",
		Timezone: time.Local.String(), MaxResults: 20, NextRunAt: &next,
		AutoPauseEnabled: true, PauseThreshold: 4, ResumeThreshold: 4,
	}
}

// PreserveIntelligenceRuntime merges a user save with the latest locked state.
// User input cannot forge ownership, counters or an execution lease.
func PreserveIntelligenceRuntime(plan *AccountIntelligenceSchedule, current *AccountIntelligenceSchedule, account *Account) {
	plan.LeaseID, plan.LeaseUntil = "", nil
	plan.ConsecutiveIncorrect, plan.ConsecutiveCorrect = 0, 0
	plan.AutoPausedByIntelligence, plan.AutoPausedAt = false, nil
	plan.LastAttemptAt, plan.AutoResumedAt = nil, nil
	if current == nil {
		return
	}
	plan.LastAttemptAt, plan.AutoResumedAt = current.LastAttemptAt, current.AutoResumedAt
	if !plan.AutoPauseEnabled {
		return
	}
	if current.AutoPausedByIntelligence && account.Schedulable {
		return
	}
	plan.AutoPausedByIntelligence, plan.AutoPausedAt = current.AutoPausedByIntelligence, current.AutoPausedAt
	if plan.Kind == current.Kind && plan.Model == current.Model &&
		EffectiveIntelligenceEffort(account, plan.Model, plan.ReasoningEffort) == EffectiveIntelligenceEffort(account, current.Model, current.ReasoningEffort) &&
		(plan.Kind == "candy" || plan.Prompt == current.Prompt) {
		plan.ConsecutiveIncorrect, plan.ConsecutiveCorrect = current.ConsecutiveIncorrect, current.ConsecutiveCorrect
	}
}

// An empty effort stays empty (provider default), including for old plans.
func EffectiveIntelligenceEffort(account *Account, model, effort string) string {
	in := AccountIntelligenceInput{Model: model, ReasoningEffort: strings.ToLower(strings.TrimSpace(effort))}
	normalizeAccountIntelligenceReasoning(account, &in)
	return in.ReasoningEffort
}

// AdvanceIntelligenceCircuit is a pure transition. The repository applies it
// under account + settings row locks, together with the unique result write.
// A non-nil action is the only permission to change accounts.schedulable.
func AdvanceIntelligenceCircuit(plan *AccountIntelligenceSchedule, account *Account, item *AccountIntelligenceTest, now time.Time) *bool {
	if plan == nil || account == nil || item == nil || !plan.Enabled || !plan.AutoPauseEnabled ||
		plan.Kind != "candy" || item.Kind != "candy" || (item.Status != "correct" && item.Status != "incorrect") ||
		plan.Model != item.Model || EffectiveIntelligenceEffort(account, plan.Model, plan.ReasoningEffort) != EffectiveIntelligenceEffort(account, item.Model, item.ReasoningEffort) {
		return nil
	}
	normalizeIntelligenceScheduleThresholds(plan)
	if plan.AutoPausedByIntelligence && account.Schedulable {
		plan.AutoPausedByIntelligence, plan.AutoPausedAt = false, nil
		plan.ConsecutiveIncorrect, plan.ConsecutiveCorrect = 0, 0
	}
	if item.Status == "incorrect" {
		plan.ConsecutiveIncorrect++
		plan.ConsecutiveCorrect = 0
		if !plan.AutoPausedByIntelligence && account.Schedulable && plan.ConsecutiveIncorrect >= plan.PauseThreshold {
			plan.AutoPausedByIntelligence, plan.AutoPausedAt = true, &now
			paused := false
			return &paused
		}
		return nil
	}
	plan.ConsecutiveIncorrect = 0
	if !plan.AutoPausedByIntelligence {
		plan.ConsecutiveCorrect = 0
		return nil // Never infer ownership from a disabled account or its counters.
	}
	plan.ConsecutiveCorrect++
	// Free-plan enforcement is an independent stop reason. IQ cannot release it.
	free := account.IsOpenAIFreePlan()
	if account.Schedulable || !account.IsActive() || free ||
		(account.AutoPauseOnExpired && account.ExpiresAt != nil && !now.Before(*account.ExpiresAt)) ||
		plan.ConsecutiveCorrect < plan.ResumeThreshold {
		return nil
	}
	plan.AutoPausedByIntelligence, plan.AutoPausedAt = false, nil
	plan.AutoResumedAt, plan.ConsecutiveCorrect = &now, 0
	resumed := true
	return &resumed
}
