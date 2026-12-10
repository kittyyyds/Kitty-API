package service

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

const scheduledTestPersistenceTimeout = 15 * time.Second

var scheduledTestCronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

type accountTestMaxOutputTokensContextKey struct{}

func withAccountTestMaxOutputTokens(ctx context.Context, tokens int) context.Context {
	return context.WithValue(ctx, accountTestMaxOutputTokensContextKey{}, tokens)
}

func accountTestOutputTokenLimit(ctx context.Context) int {
	if ctx == nil {
		return 0
	}
	tokens, _ := ctx.Value(accountTestMaxOutputTokensContextKey{}).(int)
	return tokens
}

func accountTestReasoningEffort(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	effort, _ := ctx.Value(accountTestReasoningEffortContextKey{}).(string)
	return strings.ToLower(strings.TrimSpace(effort))
}

func applyAccountTestOutputTokenLimit(ctx context.Context, payload map[string]any, field string) {
	if payload == nil || field == "" {
		return
	}
	if tokens := accountTestOutputTokenLimit(ctx); tokens > 0 {
		payload[field] = tokens
	}
}

func applyAccountTestReasoningEffort(payload map[string]any, effort string) {
	effort = strings.ToLower(strings.TrimSpace(effort))
	if payload == nil || effort == "" || effort == "none" {
		return
	}
	if _, isChatCompletions := payload["messages"]; isChatCompletions {
		payload["reasoning_effort"] = effort
		return
	}
	if effort == "ultra" {
		effort = "max"
	}
	payload["reasoning"] = map[string]any{"effort": effort}
}

func (s *AccountTestService) RunTestBackgroundWithPromptAndReasoning(ctx context.Context, accountID int64, modelID, prompt, reasoningEffort string) (*ScheduledTestResult, error) {
	startedAt := time.Now()
	w := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(w)
	ginCtx.Request = (&http.Request{}).WithContext(withAccountTestReasoningEffort(ctx, reasoningEffort))
	ginCtx.Set(accountTestBackgroundKey, true)

	testErr := s.TestAccountConnection(ginCtx, accountID, modelID, prompt, AccountTestModeDefault)
	finishedAt := time.Now()
	responseText, errMsg := parseTestSSEOutput(w.Body.String())

	status := "success"
	if testErr != nil || errMsg != "" {
		status = "failed"
		if errMsg == "" && testErr != nil {
			errMsg = testErr.Error()
		}
	}
	return &ScheduledTestResult{
		Status:       status,
		ModelID:      modelID,
		ResponseText: responseText,
		ErrorMessage: errMsg,
		LatencyMs:    finishedAt.Sub(startedAt).Milliseconds(),
		StartedAt:    startedAt,
		FinishedAt:   finishedAt,
	}, nil
}

// KittyIntelligenceScheduler runs due per-account intelligence test schedules on a 10-second tick.
type KittyIntelligenceScheduler struct {
	accountTestSvc *AccountTestService
	ctx            context.Context
	cancel         context.CancelFunc
	startOnce      sync.Once
	stopOnce       sync.Once
	runMu          sync.Mutex
	runWG          sync.WaitGroup
	stopped        bool
}

func NewKittyIntelligenceScheduler(accountTestSvc *AccountTestService) *KittyIntelligenceScheduler {
	ctx, cancel := context.WithCancel(context.Background())
	scheduler := &KittyIntelligenceScheduler{accountTestSvc: accountTestSvc, ctx: ctx, cancel: cancel}
	if accountTestSvc != nil {
		accountTestSvc.intelligenceScheduler = scheduler
	}
	return scheduler
}

func (s *KittyIntelligenceScheduler) Start() {
	if s == nil || s.accountTestSvc == nil {
		return
	}
	s.startOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(10 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-s.ctx.Done():
					return
				case now := <-ticker.C:
					s.runAccountIntelligenceSchedules(s.ctx, now)
				}
			}
		}()
	})
}

func (s *KittyIntelligenceScheduler) Stop() {
	if s != nil {
		s.stopOnce.Do(func() { s.runMu.Lock(); s.stopped = true; s.cancel(); s.runMu.Unlock() })
		s.runWG.Wait()
	}
}

func (s *KittyIntelligenceScheduler) beginRunContext(parent context.Context) (context.Context, func(), error) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if s.stopped || s.ctx.Err() != nil {
		return nil, nil, context.Canceled
	}
	s.runWG.Add(1)
	ctx, cancel := context.WithCancel(s.ctx)
	stop := context.AfterFunc(parent, cancel)
	var once sync.Once
	return ctx, func() { once.Do(func() { stop(); cancel(); s.runWG.Done() }) }, nil
}

func opsNumber(v any) (float64, bool) {
	var n float64
	switch x := v.(type) {
	case float64:
		n = x
	case float32:
		n = float64(x)
	case int:
		n = float64(x)
	case int64:
		n = float64(x)
	case json.Number:
		var err error
		n, err = x.Float64()
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}

func opsFresh(observed, until *time.Time, now time.Time) bool {
	return observed != nil && until != nil && !observed.IsZero() && !observed.After(now) && until.After(*observed) && until.After(now)
}

func sanitizeUpstreamBalanceText(value string, maxRunes int) string {
	kept := make([]rune, 0, maxRunes)
	for _, r := range strings.TrimSpace(value) {
		if r == unicode.ReplacementChar || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if len(kept) == maxRunes {
			break
		}
		kept = append(kept, r)
	}
	return strings.TrimSpace(string(kept))
}

type ImageOutputEvidence struct {
	Version        int                      `json:"version"`
	RequestedModel string                   `json:"requested_model,omitempty"`
	UpstreamModel  string                   `json:"upstream_model,omitempty"`
	ReportedModel  string                   `json:"reported_model,omitempty"`
	ModelStatus    string                   `json:"model_status"`
	RequestedSize  string                   `json:"requested_size,omitempty"`
	SizeStatus     string                   `json:"size_status"`
	SizeEvidence   string                   `json:"size_evidence"`
	Outputs        []ImageOutputObservation `json:"outputs,omitempty"`
	Postprocessed  *bool                    `json:"postprocessed,omitempty"`
}

type ImageOutputObservation struct {
	DeclaredSize string `json:"declared_size,omitempty"`
	MeasuredSize string `json:"measured_size,omitempty"`
}
