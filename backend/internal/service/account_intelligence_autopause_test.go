//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type intelligenceAutoPauseTestRepo struct {
	accountIntelligenceRegressionRepo
	schedulableCalls []bool
}

func (r *intelligenceAutoPauseTestRepo) SetSchedulable(_ context.Context, id int64, schedulable bool) error {
	r.schedulableCalls = append(r.schedulableCalls, schedulable)
	if a, ok := r.accountsByID[id]; ok && a != nil {
		a.Schedulable = schedulable
	}
	return nil
}

func evaluateTestIntelligenceCircuit(s *AccountTestService, _ context.Context, id, revision int64, item *AccountIntelligenceTest) {
	r := s.accountRepo.(*intelligenceAutoPauseTestRepo)
	if r.plan == nil || r.plan.Revision != revision {
		return
	}
	plan := *r.plan
	action := AdvanceIntelligenceCircuit(&plan, r.accountsByID[id], item, time.Now())
	r.plan = &plan
	if action != nil {
		_ = r.SetSchedulable(context.Background(), id, *action)
	}
}

func newAutoPauseTestSetup() (*AccountTestService, *intelligenceAutoPauseTestRepo, *Account) {
	account := &Account{
		ID:          27,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{"access_token": "tok"},
	}
	repo := &intelligenceAutoPauseTestRepo{}
	repo.accountsByID = map[int64]*Account{27: account}
	repo.plan = &AccountIntelligenceSchedule{
		AccountID:        27,
		Revision:         1,
		Enabled:          true,
		Kind:             "candy",
		Model:            "gpt-6-astra",
		ReasoningEffort:  "low",
		CronExpression:   "*/5 * * * *",
		MaxResults:       100,
		AutoPauseEnabled: true,
		PauseThreshold:   4,
		ResumeThreshold:  4,
	}
	svc := &AccountTestService{accountRepo: repo}
	return svc, repo, account
}

func testCandyItem(status string) *AccountIntelligenceTest {
	return &AccountIntelligenceTest{
		AccountID:       27,
		Source:          "scheduled",
		Kind:            "candy",
		Model:           "gpt-6-astra",
		ReasoningEffort: "low",
		Status:          status,
	}
}

func TestEvaluateIntelligenceAutoPause_FourIncorrectPausesAndFourCorrectResumes(t *testing.T) {
	svc, repo, account := newAutoPauseTestSetup()
	ctx := context.Background()

	// 前 3 次答错不触发暂停；中间夹杂请求异常不增加也不清零计数
	for i := 0; i < 3; i++ {
		evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("incorrect"))
		require.True(t, account.Schedulable)
		require.False(t, repo.plan.AutoPausedByIntelligence)
	}
	require.Equal(t, 3, repo.plan.ConsecutiveIncorrect)

	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("error"))
	require.Equal(t, 3, repo.plan.ConsecutiveIncorrect)
	require.True(t, account.Schedulable)

	// 第 4 次答错触发自动暂停调度
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("incorrect"))
	require.False(t, account.Schedulable)
	require.True(t, repo.plan.AutoPausedByIntelligence)
	require.NotNil(t, repo.plan.AutoPausedAt)
	require.Equal(t, 4, repo.plan.ConsecutiveIncorrect)
	require.Equal(t, []bool{false}, repo.schedulableCalls)

	// 暂停期间累计 3 次答对后突然出现 1 次答错，恢复进度应归零
	for i := 0; i < 3; i++ {
		evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("correct"))
		require.False(t, account.Schedulable)
		require.True(t, repo.plan.AutoPausedByIntelligence)
	}
	require.Equal(t, 3, repo.plan.ConsecutiveCorrect)

	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("incorrect"))
	require.Equal(t, 0, repo.plan.ConsecutiveCorrect)
	require.False(t, account.Schedulable)

	// 夹杂请求异常不打断连续答对计数
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("correct"))
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("error"))
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("correct"))
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("correct"))
	require.Equal(t, 3, repo.plan.ConsecutiveCorrect)
	require.False(t, account.Schedulable)

	// 第 4 次连续答对自动恢复调度
	evaluateTestIntelligenceCircuit(svc, ctx, 27, 1, testCandyItem("correct"))
	require.True(t, account.Schedulable)
	require.False(t, repo.plan.AutoPausedByIntelligence)
	require.Nil(t, repo.plan.AutoPausedAt)
	require.NotNil(t, repo.plan.AutoResumedAt)
	require.Equal(t, 0, repo.plan.ConsecutiveCorrect)
	require.Equal(t, []bool{false, true}, repo.schedulableCalls)
}

func TestEvaluateIntelligenceAutoPause_NeverResumesManualDisabledOrExpiredOrInactive(t *testing.T) {
	t.Run("manually paused account", func(t *testing.T) {
		svc, repo, account := newAutoPauseTestSetup()
		account.Schedulable = false
		repo.plan.AutoPausedByIntelligence = false
		for i := 0; i < 5; i++ {
			evaluateTestIntelligenceCircuit(svc, context.Background(), 27, 1, testCandyItem("correct"))
		}
		require.False(t, account.Schedulable)
		require.Empty(t, repo.schedulableCalls)
	})

	t.Run("inactive status", func(t *testing.T) {
		svc, repo, account := newAutoPauseTestSetup()
		account.Schedulable = false
		account.Status = StatusDisabled
		repo.plan.AutoPausedByIntelligence = true
		for i := 0; i < 4; i++ {
			evaluateTestIntelligenceCircuit(svc, context.Background(), 27, 1, testCandyItem("correct"))
		}
		require.False(t, account.Schedulable)
		require.True(t, repo.plan.AutoPausedByIntelligence)
		require.Empty(t, repo.schedulableCalls)
	})

	t.Run("expired account", func(t *testing.T) {
		svc, repo, account := newAutoPauseTestSetup()
		past := time.Now().Add(-time.Hour)
		account.Schedulable = false
		account.AutoPauseOnExpired = true
		account.ExpiresAt = &past
		repo.plan.AutoPausedByIntelligence = true
		for i := 0; i < 4; i++ {
			evaluateTestIntelligenceCircuit(svc, context.Background(), 27, 1, testCandyItem("correct"))
		}
		require.False(t, account.Schedulable)
		require.True(t, repo.plan.AutoPausedByIntelligence)
		require.Empty(t, repo.schedulableCalls)
	})
}

func TestClearIntelligenceAutoPauseAndValidation(t *testing.T) {
	svc, repo, _ := newAutoPauseTestSetup()
	now := time.Now()
	repo.plan.AutoPausedByIntelligence = true
	repo.plan.AutoPausedAt = &now
	repo.plan.ConsecutiveIncorrect = 4
	repo.plan.ConsecutiveCorrect = 2

	svc.ClearIntelligenceAutoPause(context.Background(), 27)
	require.False(t, repo.plan.AutoPausedByIntelligence)
	require.Nil(t, repo.plan.AutoPausedAt)
	require.Equal(t, 0, repo.plan.ConsecutiveIncorrect)
	require.Equal(t, 0, repo.plan.ConsecutiveCorrect)

	err := validateIntelligenceSchedule(&AccountIntelligenceSchedule{
		Kind:             "candy",
		Model:            "gpt-6-astra",
		CronExpression:   "*/5 * * * *",
		MaxResults:       50,
		AutoPauseEnabled: true,
		PauseThreshold:   21,
		ResumeThreshold:  4,
	}, now, time.UTC)
	require.Error(t, err)

	plan := AccountIntelligenceSchedule{
		Kind:           "candy",
		Model:          "gpt-6-astra",
		CronExpression: "*/5 * * * *",
		MaxResults:     50,
	}
	require.NoError(t, validateIntelligenceSchedule(&plan, now, time.UTC))
	require.Equal(t, 4, plan.PauseThreshold)
	require.Equal(t, 4, plan.ResumeThreshold)
}

func TestSaveIntelligenceScheduleWithOptions_RunNowAndBatch(t *testing.T) {
	svc, repo, _ := newAutoPauseTestSetup()
	repo.finished = make(chan AccountIntelligenceTest, 1)
	repo.plan.Revision = 2
	repo.plan.Prompt = CandyPrompt + "\n只输出最终整数，不要解释。"
	repo.plan.ConsecutiveIncorrect = 3

	// 仅改周期时不重置连续计数
	saved, err := svc.SaveIntelligenceScheduleWithOptions(context.Background(), 27, AccountIntelligenceSchedule{
		Revision:         2,
		Enabled:          true,
		Kind:             "candy",
		Prompt:           CandyPrompt + "\n只输出最终整数，不要解释。",
		Model:            "gpt-6-astra",
		ReasoningEffort:  "low",
		CronExpression:   "*/10 * * * *",
		MaxResults:       100,
		AutoPauseEnabled: true,
		PauseThreshold:   4,
		ResumeThreshold:  4,
	}, false)
	require.NoError(t, err)
	require.Equal(t, int64(3), saved.Revision)
	require.Equal(t, 3, saved.ConsecutiveIncorrect)

	// 更换模型时重置连续计数
	saved2, err := svc.SaveIntelligenceScheduleWithOptions(context.Background(), 27, AccountIntelligenceSchedule{
		Revision:         3,
		Enabled:          true,
		Kind:             "candy",
		Model:            "gpt-6.1-sol",
		ReasoningEffort:  "low",
		CronExpression:   "*/10 * * * *",
		MaxResults:       100,
		AutoPauseEnabled: true,
		PauseThreshold:   4,
		ResumeThreshold:  4,
	}, false)
	require.NoError(t, err)
	require.Equal(t, 0, saved2.ConsecutiveIncorrect)

	batch, err := svc.GetIntelligenceSchedulesBatch(context.Background(), []int64{27, 27})
	require.NoError(t, err)
	require.Len(t, batch, 1)
	require.Equal(t, "gpt-6.1-sol", batch[0].Model)
}
