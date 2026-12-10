package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

// Kept outside account.Extra so a stale edit, account import or token refresh
// cannot overwrite a running schedule. Existing settings storage needs no DDL.
const AccountIntelligenceSchedulePrefix = "account_intelligence_schedule:"

const (
	defaultIntelligencePauseThreshold  = 4
	defaultIntelligenceResumeThreshold = 4
	minIntelligenceThreshold           = 1
	maxIntelligenceThreshold           = 20
)

type AccountIntelligenceSchedule struct {
	AccountID                int64      `json:"account_id"`
	Revision                 int64      `json:"revision"`
	Enabled                  bool       `json:"enabled"`
	Kind                     string     `json:"kind"`
	Model                    string     `json:"model"`
	ReasoningEffort          string     `json:"reasoning_effort"`
	Prompt                   string     `json:"prompt"`
	CronExpression           string     `json:"cron_expression"`
	Timezone                 string     `json:"timezone"`
	MaxResults               int        `json:"max_results"`
	NextRunAt                *time.Time `json:"next_run_at"`
	LastAttemptAt            *time.Time `json:"last_attempt_at"`
	LastError                string     `json:"last_error"`
	AutoPauseEnabled         bool       `json:"auto_pause_enabled,omitempty"`
	PauseThreshold           int        `json:"pause_threshold,omitempty"`
	ResumeThreshold          int        `json:"resume_threshold,omitempty"`
	ConsecutiveIncorrect     int        `json:"consecutive_incorrect,omitempty"`
	ConsecutiveCorrect       int        `json:"consecutive_correct,omitempty"`
	AutoPausedByIntelligence bool       `json:"auto_paused_by_intelligence,omitempty"`
	AutoPausedAt             *time.Time `json:"auto_paused_at,omitempty"`
	AutoResumedAt            *time.Time `json:"auto_resumed_at,omitempty"`
	LeaseID                  string     `json:"lease_id,omitempty"`
	LeaseUntil               *time.Time `json:"lease_until,omitempty"`
}

type AccountIntelligenceScheduleRepository interface {
	IntelligenceScheduleGet(context.Context, int64) (*AccountIntelligenceSchedule, error)
	IntelligenceScheduleSave(context.Context, *AccountIntelligenceSchedule, int64) (bool, error)
	IntelligenceSchedules(context.Context) ([]AccountIntelligenceSchedule, error)
	IntelligenceSchedulesByAccountIDs(context.Context, []int64) ([]AccountIntelligenceSchedule, error)
	IntelligenceSchedulePatchState(context.Context, int64, int64, map[string]any) (bool, error)
	IntelligenceScheduleClaim(context.Context, *AccountIntelligenceSchedule, time.Time, time.Time) (bool, error)
	IntelligenceScheduleClaimNow(context.Context, *AccountIntelligenceSchedule, time.Time) (bool, error)
	IntelligenceScheduleRelease(context.Context, *AccountIntelligenceSchedule, string, bool) error
	IntelligenceScheduleError(context.Context, *AccountIntelligenceSchedule, time.Time, string) error
	IntelligencePruneScheduled(context.Context, int64, int) error
}

// Scheduled completion must be atomic with the circuit and routing change.
type AccountIntelligenceAtomicRepository interface {
	IntelligenceFinishScheduled(context.Context, *AccountIntelligenceTest) error
	IntelligenceClearAutoPause(context.Context, int64) error
}

func intelligenceScheduleError(message string) error {
	return infraerrors.BadRequest("INVALID_INTELLIGENCE_SCHEDULE", message)
}
func normalizeIntelligenceScheduleThresholds(p *AccountIntelligenceSchedule) {
	if p == nil {
		return
	}
	if p.PauseThreshold <= 0 {
		p.PauseThreshold = defaultIntelligencePauseThreshold
	}
	if p.ResumeThreshold <= 0 {
		p.ResumeThreshold = defaultIntelligenceResumeThreshold
	}
}
func defaultIntelligenceSchedule(id int64) *AccountIntelligenceSchedule {
	p := &AccountIntelligenceSchedule{
		AccountID:       id,
		Kind:            "candy",
		CronExpression:  "*/30 * * * *",
		MaxResults:      100,
		PauseThreshold:  defaultIntelligencePauseThreshold,
		ResumeThreshold: defaultIntelligenceResumeThreshold,
	}
	return p
}
func (s *AccountTestService) intelligenceScheduleRepo() (AccountIntelligenceScheduleRepository, error) {
	if s != nil {
		if r, ok := s.accountRepo.(AccountIntelligenceScheduleRepository); ok {
			return r, nil
		}
	}
	return nil, infraerrors.New(503, "INTELLIGENCE_UNAVAILABLE", "自动检测配置服务暂时不可用。")
}
func (s *AccountTestService) intelligenceLocation() *time.Location {
	if s != nil && s.cfg != nil {
		if loc, e := time.LoadLocation(s.cfg.Timezone); e == nil {
			return loc
		}
	}
	return time.Local
}
func validateIntelligenceSchedule(plan *AccountIntelligenceSchedule, now time.Time, loc *time.Location) error {
	plan.CronExpression = strings.TrimSpace(plan.CronExpression)
	if len(plan.CronExpression) > 100 || len(strings.Fields(plan.CronExpression)) != 5 {
		return intelligenceScheduleError("Cron 须为 5 个字段，例如 */30 * * * *；不要填写中文说明。")
	}
	schedule, err := scheduledTestCronParser.Parse(plan.CronExpression)
	if err != nil {
		return intelligenceScheduleError("Cron 格式无效，请选择预设周期，或填写例如 */30 * * * *。")
	}
	// The five-field parser only schedules at minute boundaries, so it already
	// guarantees the one-minute minimum. Do not expand a year's worth of runs
	// when validating an every-minute schedule.
	at := now.In(loc)
	next := schedule.Next(at)
	if next.IsZero() {
		return intelligenceScheduleError("该 Cron 没有可执行的日期。")
	}
	if plan.MaxResults < 1 || plan.MaxResults > 1000 {
		return intelligenceScheduleError("自动检测记录保留数量须为 1–1000。")
	}
	normalizeIntelligenceScheduleThresholds(plan)
	if plan.PauseThreshold < minIntelligenceThreshold || plan.PauseThreshold > maxIntelligenceThreshold {
		return intelligenceScheduleError(fmt.Sprintf("连续答错暂停阈值须为 %d–%d。", minIntelligenceThreshold, maxIntelligenceThreshold))
	}
	if plan.ResumeThreshold < minIntelligenceThreshold || plan.ResumeThreshold > maxIntelligenceThreshold {
		return intelligenceScheduleError(fmt.Sprintf("连续答对恢复阈值须为 %d–%d。", minIntelligenceThreshold, maxIntelligenceThreshold))
	}
	input := AccountIntelligenceInput{RequestID: uuid.NewString(), Kind: plan.Kind, Model: plan.Model, ReasoningEffort: plan.ReasoningEffort, Prompt: plan.Prompt}
	if err := validateAccountIntelligence(&input); err != nil {
		return err
	}
	plan.Kind = input.Kind
	plan.Model = input.Model
	plan.ReasoningEffort = input.ReasoningEffort
	plan.Prompt = input.Prompt
	if plan.Kind != "candy" {
		plan.AutoPauseEnabled = false
	}
	plan.Timezone = loc.String()
	plan.NextRunAt = nil
	if plan.Enabled {
		n := schedule.Next(at)
		plan.NextRunAt = &n
	}
	return nil
}
func (s *AccountTestService) GetIntelligenceSchedule(ctx context.Context, id int64) (*AccountIntelligenceSchedule, error) {
	if _, err := s.accountRepo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	r, err := s.intelligenceScheduleRepo()
	if err != nil {
		return nil, err
	}
	p, err := r.IntelligenceScheduleGet(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		p = defaultIntelligenceSchedule(id)
	}
	normalizeIntelligenceScheduleThresholds(p)
	p.Timezone = s.intelligenceLocation().String()
	return p, nil
}
func (s *AccountTestService) GetIntelligenceSchedulesBatch(ctx context.Context, ids []int64) ([]AccountIntelligenceSchedule, error) {
	if len(ids) == 0 || len(ids) > 100 {
		return nil, fmt.Errorf("invalid account count")
	}
	seen := make(map[int64]struct{}, len(ids))
	uniq := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			uniq = append(uniq, id)
		}
	}
	if len(uniq) == 0 {
		return []AccountIntelligenceSchedule{}, nil
	}
	r, err := s.intelligenceScheduleRepo()
	if err != nil {
		return nil, err
	}
	plans, err := r.IntelligenceSchedulesByAccountIDs(ctx, uniq)
	if err != nil {
		return nil, err
	}
	tz := s.intelligenceLocation().String()
	for i := range plans {
		normalizeIntelligenceScheduleThresholds(&plans[i])
		plans[i].Timezone = tz
	}
	return plans, nil
}
func (s *AccountTestService) SaveIntelligenceSchedule(ctx context.Context, id int64, plan AccountIntelligenceSchedule) (*AccountIntelligenceSchedule, error) {
	return s.SaveIntelligenceScheduleWithOptions(ctx, id, plan, false)
}
func (s *AccountTestService) SaveIntelligenceScheduleWithOptions(ctx context.Context, id int64, plan AccountIntelligenceSchedule, runNow bool) (*AccountIntelligenceSchedule, error) {
	a, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Platform != PlatformOpenAI && a.Platform != PlatformAnthropic {
		return nil, intelligenceScheduleError("目前仅支持 OpenAI 和 Claude 文本账号。")
	}
	if plan.Revision < 0 {
		return nil, intelligenceScheduleError("配置版本无效，请重新打开窗口。")
	}
	now := time.Now()
	if err = validateIntelligenceSchedule(&plan, now, s.intelligenceLocation()); err != nil {
		return nil, err
	}
	if err = validateIntelligenceModel(a, plan.Model); err != nil {
		return nil, err
	}
	input := AccountIntelligenceInput{Model: plan.Model, ReasoningEffort: plan.ReasoningEffort}
	normalizeAccountIntelligenceReasoning(a, &input)
	plan.ReasoningEffort = input.ReasoningEffort
	r, err := s.intelligenceScheduleRepo()
	if err != nil {
		return nil, err
	}
	existing, err := r.IntelligenceScheduleGet(ctx, id)
	if err != nil {
		return nil, err
	}
	revision := plan.Revision
	plan.AccountID, plan.Revision = id, revision+1
	plan.LastError = ""
	PreserveIntelligenceRuntime(&plan, existing, a)
	saved, err := r.IntelligenceScheduleSave(ctx, &plan, revision)
	if err != nil {
		return nil, err
	}
	if !saved {
		return nil, infraerrors.New(409, "INTELLIGENCE_SCHEDULE_CONFLICT", "配置已被其他窗口修改，请重新加载后保存。")
	}
	if plan.Enabled && runNow {
		if s.triggerImmediateScheduledIntelligence(plan) {
			attemptAt := time.Now()
			plan.LastAttemptAt = &attemptAt
		}
	}
	return &plan, nil
}

func (s *AccountTestService) triggerImmediateScheduledIntelligence(plan AccountIntelligenceSchedule) bool {
	if s == nil {
		return false
	}
	repo, err := s.intelligenceScheduleRepo()
	if err != nil {
		return false
	}
	select {
	case accountIntelligenceSlots <- struct{}{}:
	default:
		return false
	}
	parent, finish := context.Background(), func() {}
	if s.intelligenceScheduler != nil {
		var e error
		parent, finish, e = s.intelligenceScheduler.beginRunContext(context.Background())
		if e != nil {
			<-accountIntelligenceSlots
			return false
		}
	}
	claimCtx, claimCancel := context.WithTimeout(parent, scheduledTestPersistenceTimeout)
	claimed, err := repo.IntelligenceScheduleClaimNow(claimCtx, &plan, time.Now())
	claimCancel()
	if err != nil || !claimed {
		finish()
		<-accountIntelligenceSlots
		return false
	}
	go func(p AccountIntelligenceSchedule) {
		defer finish()
		defer func() { <-accountIntelligenceSlots }()
		testCtx, cancel := context.WithTimeout(parent, accountIntelligenceTimeout)
		defer cancel()
		testCtx = context.WithValue(testCtx, accountIntelligenceObservationKey{}, true)
		testCtx = withAccountTestMaxOutputTokens(testCtx, 8192)
		item, runErr := s.runScheduledAccountIntelligence(testCtx, p.AccountID, AccountIntelligenceInput{RequestID: p.LeaseID, Kind: p.Kind, Model: p.Model, ReasoningEffort: p.ReasoningEffort, Prompt: p.Prompt, ScheduleRevision: p.Revision, ScheduleLeaseID: p.LeaseID})
		persist, done := context.WithTimeout(context.Background(), scheduledTestPersistenceTimeout)
		defer done()
		if item == nil {
			message := ""
			if runErr != nil {
				message = truncateIntelligenceText(runErr.Error(), 1000)
			}
			if err := repo.IntelligenceScheduleRelease(persist, &p, message, errors.Is(runErr, ErrAccountIntelligenceBusy)); err != nil {
				log.Printf("[Intelligence] release failed account=%d: %v", p.AccountID, err)
			}
		}
		if runErr != nil {
			log.Printf("[Intelligence] scheduled run failed account=%d: %v", p.AccountID, runErr)
		}
		_ = repo.IntelligencePruneScheduled(persist, p.AccountID, p.MaxResults)
	}(plan)
	return true
}

func (s *AccountTestService) ClearIntelligenceAutoPause(ctx context.Context, accountID int64) {
	if repo, ok := s.accountRepo.(AccountIntelligenceAtomicRepository); ok {
		if err := repo.IntelligenceClearAutoPause(ctx, accountID); err != nil {
			log.Printf("[Intelligence] clear ownership failed account=%d: %v", accountID, err)
		}
	}
}

// Called only by the managed background owner's minute sweep. Its lifecycle
// context is retained until all admitted executions finish or are canceled.
func (s *KittyIntelligenceScheduler) runAccountIntelligenceSchedules(ctx context.Context, now time.Time) {
	if s.accountTestSvc == nil {
		return
	}
	repo, err := s.accountTestSvc.intelligenceScheduleRepo()
	if err != nil {
		return
	}
	queryCtx, cancel := context.WithTimeout(ctx, scheduledTestPersistenceTimeout)
	plans, err := repo.IntelligenceSchedules(queryCtx)
	cancel()
	if err != nil {
		return
	}
	for _, plan := range plans {
		if ctx.Err() != nil {
			return
		}
		if !plan.Enabled || plan.NextRunAt == nil || plan.NextRunAt.After(now) {
			continue
		}
		select {
		case accountIntelligenceSlots <- struct{}{}:
		default:
			return
		}
		runCtx, finish, err := s.beginRunContext(context.Background())
		if err != nil {
			<-accountIntelligenceSlots
			return
		}
		loc, err := time.LoadLocation(plan.Timezone)
		if err != nil {
			loc = s.accountTestSvc.intelligenceLocation()
		}
		cron, err := scheduledTestCronParser.Parse(plan.CronExpression)
		if err != nil {
			finish()
			<-accountIntelligenceSlots
			continue
		}
		next := cron.Next(now.In(loc))
		if next.IsZero() {
			finish()
			<-accountIntelligenceSlots
			continue
		}
		claimCtx, claimCancel := context.WithTimeout(ctx, scheduledTestPersistenceTimeout)
		claimed, err := repo.IntelligenceScheduleClaim(claimCtx, &plan, now, next)
		claimCancel()
		if err != nil || !claimed {
			finish()
			<-accountIntelligenceSlots
			continue
		}
		go func(p AccountIntelligenceSchedule) {
			defer finish()
			defer func() { <-accountIntelligenceSlots }()
			testCtx, cancel := context.WithTimeout(runCtx, accountIntelligenceTimeout)
			defer cancel()
			testCtx = context.WithValue(testCtx, accountIntelligenceObservationKey{}, true)
			testCtx = withAccountTestMaxOutputTokens(testCtx, 8192)
			// Deterministic for this claimed occurrence, even across process restarts.
			request := p.LeaseID
			in := AccountIntelligenceInput{RequestID: request, Kind: p.Kind, Model: p.Model, ReasoningEffort: p.ReasoningEffort, Prompt: p.Prompt, ScheduleRevision: p.Revision, ScheduleLeaseID: p.LeaseID}
			item, err := s.accountTestSvc.runScheduledAccountIntelligence(testCtx, p.AccountID, in)
			message := ""
			if err != nil {
				message = truncateIntelligenceText(err.Error(), 1000)
			}
			persist, cancel := context.WithTimeout(context.Background(), scheduledTestPersistenceTimeout)
			defer cancel()
			if item == nil {
				if e := repo.IntelligenceScheduleRelease(persist, &p, message, errors.Is(err, ErrAccountIntelligenceBusy)); e != nil {
					log.Printf("[Intelligence] release failed account=%d: %v", p.AccountID, e)
				}
			}
			if err != nil {
				log.Printf("[Intelligence] scheduled run failed account=%d: %v", p.AccountID, err)
			}
			if current, e := repo.IntelligenceScheduleGet(persist, p.AccountID); e == nil && current != nil && current.Revision == p.Revision {
				_ = repo.IntelligencePruneScheduled(persist, p.AccountID, current.MaxResults)
			}
		}(plan)
	}
}

func (s *AccountTestService) runScheduledAccountIntelligence(ctx context.Context, id int64, in AccountIntelligenceInput) (*AccountIntelligenceTest, error) {
	if in.ScheduleLeaseID != "" {
		repo, e := s.intelligenceScheduleRepo()
		if e != nil {
			return nil, e
		}
		plan, e := repo.IntelligenceScheduleGet(ctx, id)
		if e != nil {
			return nil, e
		}
		if plan == nil || !plan.Enabled || plan.Revision != in.ScheduleRevision || plan.LeaseID != in.ScheduleLeaseID {
			return nil, context.Canceled
		}
	}
	if err := validateAccountIntelligence(&in); err != nil {
		return nil, err
	}
	a, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err = validateIntelligenceModel(a, in.Model); err != nil {
		return nil, err
	}
	normalizeAccountIntelligenceReasoning(a, &in)
	repo, err := s.intelligenceRepo()
	if err != nil {
		return nil, err
	}
	if _, err = repo.IntelligenceFind(ctx, id, in.RequestID); err != nil {
		return nil, err
	}
	item := newAccountIntelligenceTest(id, in)
	item.Source = "scheduled"
	saved, inserted, err := repo.IntelligenceClaim(ctx, item)
	if err != nil || !inserted {
		return saved, err
	}
	func() {
		defer func() {
			if recover() != nil {
				item.Status = "error"
				item.Error = "检测执行中断，请重试。"
			}
		}()
		result, e := s.RunTestBackgroundWithPromptAndReasoning(ctx, id, in.Model, in.Prompt, in.ReasoningEffort)
		finishAccountIntelligenceResult(item, result, e)
	}()
	if err := s.finishAccountIntelligence(repo, item); err != nil {
		return item, err
	}
	if item.Status == "error" {
		return item, errors.New(item.Error)
	}
	return item, nil
}
