package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/riskdistill"
	"golang.org/x/sync/singleflight"
)

type RiskDistillStrikeStore interface {
	Increment(ctx context.Context, key string, ttl time.Duration) (int, error)
	Delete(ctx context.Context, key string) error
}

type RiskDistillLog struct {
	ID             int64     `json:"id"`
	RequestID      string    `json:"request_id"`
	UserID         *int64    `json:"user_id,omitempty"`
	UserEmail      string    `json:"user_email"`
	APIKeyID       *int64    `json:"api_key_id,omitempty"`
	APIKeyName     string    `json:"api_key_name"`
	GroupID        *int64    `json:"group_id,omitempty"`
	GroupName      string    `json:"group_name"`
	Endpoint       string    `json:"endpoint"`
	Provider       string    `json:"provider"`
	Protocol       string    `json:"protocol"`
	Model          string    `json:"model"`
	Mode           string    `json:"mode"`
	Action         string    `json:"action"`
	Layer          string    `json:"layer"`
	Category       string    `json:"category"`
	Detail         string    `json:"detail"`
	Strike         bool      `json:"strike"`
	StrikeCount    int       `json:"strike_count"`
	AutoDisposed   bool      `json:"auto_disposed"`
	CodingAgent    bool      `json:"coding_agent"`
	Base64Expanded bool      `json:"base64_expanded"`
	RequestStage    string                            `json:"request_stage"`
	InputExcerpt    string                            `json:"input_excerpt"`
	HasEvidence     bool                              `json:"has_evidence"`
	EvidencePreview string                            `json:"evidence_preview,omitempty"`
	Evidence        *riskdistill.ConversationEvidence `json:"evidence,omitempty"`
	CreatedAt       time.Time                         `json:"created_at"`
}

type RiskDistillLogFilter struct {
	Page     int
	PageSize int
	Action   string
	Layer    string
	Category string
	UserID   *int64
	Search   string
}

type RiskDistillLogListResult struct {
	Items    []RiskDistillLog `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Pages    int              `json:"pages"`
}

type RiskDistillRepository interface {
	CreateLog(ctx context.Context, entry *RiskDistillLog) error
	ListLogs(ctx context.Context, filter RiskDistillLogFilter) ([]RiskDistillLog, int64, error)
	GetLogByID(ctx context.Context, id int64) (*RiskDistillLog, error)
	ListUserAPIKeyIDs(ctx context.Context, userID int64) ([]int64, error)
	TempBanUser(ctx context.Context, userID int64, until time.Time) (bool, error)
	UnbanDueUsers(ctx context.Context, limit int) ([]int64, error)
	DisableAPIKeyIfActive(ctx context.Context, apiKeyID int64) (string, bool, error)
	DisableUserIfActive(ctx context.Context, userID int64) (bool, error)
}

const (
	RiskDistillModeOff     = "off"
	RiskDistillModeObserve = "observe"
	RiskDistillModeEnforce = "enforce"

	RiskDistillActionDistillBlock    = "distill_block"
	RiskDistillActionHardPolicyBlock = "hard_policy_block"
	RiskDistillActionObserve         = "risk_distill_observe"

	ContentModerationLogResultRiskDistill = "risk_distill"

	RiskDistillStrikeModeCountOnly        = "count_only"
	RiskDistillStrikeModeTempBanUser      = "temp_ban_user"
	RiskDistillStrikeModeDisableAPIKey    = "disable_api_key"
	RiskDistillStrikeModePermanentBanUser = "permanent_ban_user"

	RiskDistillGroupScopeAllExceptExempt = "all_except_exempt"
	RiskDistillGroupScopeIncludeOnly     = "include_only"

	defaultRiskDistillBlockStatus       = http.StatusForbidden
	defaultRiskDistillBlockMessage      = "请求触发防蒸馏/安全策略规则，已拦截"
	defaultRiskDistillStrikeWindowSec   = 3600
	defaultRiskDistillStrikeThreshold   = 3
	defaultRiskDistillTempBanMinutes    = 30
	maxRiskDistillCustomNeedles         = 500
	maxRiskDistillCustomRegexes         = 200
	maxRiskDistillPatternRunes          = 512
	maxRiskDistillExemptIDs             = 2000
	riskDistillSnapshotTTL              = time.Second
	riskDistillSnapshotRefreshTimeout   = 5 * time.Second
	riskDistillStrikeRedisKeyPrefix     = "risk_distill:strikes:"
	riskDistillLocalStrikeMaxEntries    = 50000
	maxRiskDistillLogDetailRunes        = 240
	maxRiskDistillLogExcerptRunes       = 512
)

type RiskDistillStrikePolicy struct {
	Mode           string `json:"mode"`
	WindowSeconds  int    `json:"window_seconds"`
	Threshold      int    `json:"threshold"`
	TempBanMinutes int    `json:"temp_ban_minutes"`
}

type RiskDistillConfig struct {
	Enabled           bool                    `json:"enabled"`
	Mode              string                  `json:"mode"`
	DistillEnabled    bool                    `json:"distill_enabled"`
	HardPolicyEnabled bool                    `json:"hard_policy_enabled"`
	IncludeSystem     bool                    `json:"include_system"`
	CustomHardNeedles []string                `json:"custom_hard_needles"`
	CustomRegexes     []string                `json:"custom_regexes"`
	LayerActions      map[string]string       `json:"layer_actions"`
	ExemptUserIDs     []int64                 `json:"exempt_user_ids"`
	GroupScopeMode    string                  `json:"group_scope_mode"`
	ExemptGroupIDs    []int64                 `json:"exempt_group_ids"`
	TargetGroupIDs    []int64                 `json:"target_group_ids"`
	BlockStatus        int                     `json:"block_status"`
	BlockMessage       string                  `json:"block_message"`
	ExposeBlockKeyword bool                    `json:"expose_block_keyword"`
	RecordLogs         bool                    `json:"record_logs"`
	CaptureEvidence   bool                    `json:"capture_evidence"`
	StrikePolicy      RiskDistillStrikePolicy `json:"strike_policy"`
}

type RiskDistillStrikePolicyUpdate struct {
	Mode           *string `json:"mode"`
	WindowSeconds  *int    `json:"window_seconds"`
	Threshold      *int    `json:"threshold"`
	TempBanMinutes *int    `json:"temp_ban_minutes"`
}

type RiskDistillUpdateInput struct {
	Enabled           *bool                          `json:"enabled"`
	Mode              *string                        `json:"mode"`
	DistillEnabled    *bool                          `json:"distill_enabled"`
	HardPolicyEnabled *bool                          `json:"hard_policy_enabled"`
	IncludeSystem     *bool                          `json:"include_system"`
	CustomHardNeedles *[]string                      `json:"custom_hard_needles"`
	CustomRegexes     *[]string                      `json:"custom_regexes"`
	LayerActions      *map[string]string             `json:"layer_actions"`
	ExemptUserIDs     *[]int64                       `json:"exempt_user_ids"`
	GroupScopeMode    *string                        `json:"group_scope_mode"`
	ExemptGroupIDs    *[]int64                       `json:"exempt_group_ids"`
	TargetGroupIDs    *[]int64                       `json:"target_group_ids"`
	BlockStatus        *int                           `json:"block_status"`
	BlockMessage       *string                        `json:"block_message"`
	ExposeBlockKeyword *bool                          `json:"expose_block_keyword"`
	RecordLogs         *bool                          `json:"record_logs"`
	CaptureEvidence   *bool                          `json:"capture_evidence"`
	StrikePolicy      *RiskDistillStrikePolicyUpdate `json:"strike_policy"`
}

type RiskDistillStatus struct {
	Enabled           bool                           `json:"enabled"`
	Mode              string                         `json:"mode"`
	DistillEnabled    bool                           `json:"distill_enabled"`
	HardPolicyEnabled bool                           `json:"hard_policy_enabled"`
	CustomNeedleCount int                            `json:"custom_needle_count"`
	CustomRegexCount  int                            `json:"custom_regex_count"`
	EvaluatedTotal    int64                          `json:"evaluated_total"`
	MatchedTotal      int64                          `json:"matched_total"`
	BlockedTotal      int64                          `json:"blocked_total"`
	ObservedTotal     int64                          `json:"observed_total"`
	StrikeTotal       int64                          `json:"strike_total"`
	AutoDisposedTotal int64                          `json:"auto_disposed_total"`
	LastHitAt         *time.Time                     `json:"last_hit_at,omitempty"`
	LastLayer         string                         `json:"last_layer,omitempty"`
	LastCategory      string                         `json:"last_category,omitempty"`
	BuiltinSummary    riskdistill.BuiltinRuleSummary `json:"builtin_summary"`
}

type RiskDistillEvaluateInput struct {
	RequestID  string
	UserID     int64
	UserEmail  string
	APIKeyID   int64
	APIKeyName string
	GroupID    *int64
	GroupName  string
	Endpoint   string
	Provider   string
	Protocol   string
	Model      string
	Stage      string
	Body       []byte
}

type RiskDistillDecision struct {
	Allowed         bool                   `json:"allowed"`
	Blocked         bool                   `json:"blocked"`
	Observed        bool                   `json:"observed"`
	Action          string                 `json:"action"`
	StatusCode         int                    `json:"status_code"`
	Message            string                 `json:"message"`
	ExposeBlockKeyword bool                   `json:"expose_block_keyword"`
	Match              *riskdistill.RuleMatch `json:"match,omitempty"`
	CodingAgent     bool                              `json:"coding_agent"`
	Base64Expanded  bool                              `json:"base64_expanded"`
	EffectiveAction string                            `json:"effective_action"`
	Evidence        *riskdistill.ConversationEvidence `json:"-"`
}

type RiskDistillTestInput struct {
	Protocol string             `json:"protocol"`
	Payload  string             `json:"payload"`
	Config   *RiskDistillConfig `json:"config,omitempty"`
}

type RiskDistillTestResult struct {
	Parsed          bool                   `json:"parsed"`
	Matched         bool                   `json:"matched"`
	WouldBlock      bool                   `json:"would_block"`
	EffectiveAction string                 `json:"effective_action"`
	CodingAgent     bool                   `json:"coding_agent"`
	Base64Expanded  bool                   `json:"base64_expanded"`
	ElapsedUs       int64                  `json:"elapsed_us"`
	Match           *riskdistill.RuleMatch `json:"match,omitempty"`
	BlockMessage    string                 `json:"block_message,omitempty"`
}

type riskDistillRuntimeSnapshot struct {
	loadedAt        time.Time
	cfg             *RiskDistillConfig
	compiledRegexes []*regexp.Regexp
	exemptUsers     map[int64]struct{}
	exemptGroups    map[int64]struct{}
	targetGroups    map[int64]struct{}
}

type localStrikeBucket struct {
	count     int
	expiresAt time.Time
}

// RiskDistillService runs the standalone anti-distillation & hard-policy engine
// ported from risk_distill.go.
type RiskDistillService struct {
	settingRepo          SettingRepository
	strikeStore          RiskDistillStrikeStore
	repo                 RiskDistillRepository
	authCacheInvalidator APIKeyAuthCacheInvalidator

	snapshot   atomic.Pointer[riskDistillRuntimeSnapshot]
	snapshotSF singleflight.Group

	evaluatedTotal    atomic.Int64
	matchedTotal      atomic.Int64
	blockedTotal      atomic.Int64
	observedTotal     atomic.Int64
	strikeTotal       atomic.Int64
	autoDisposedTotal atomic.Int64

	lastHitMu    sync.RWMutex
	lastHitAt    *time.Time
	lastLayer    string
	lastCategory string

	localStrikeMu sync.Mutex
	localStrikes  map[string]localStrikeBucket

	startOnce sync.Once
	stopOnce  sync.Once
	bgCtx     context.Context
	bgCancel  context.CancelFunc
	bgWG      sync.WaitGroup
}

func NewRiskDistillService(
	settingRepo SettingRepository,
	strikeStore RiskDistillStrikeStore,
	repo RiskDistillRepository,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *RiskDistillService {
	return &RiskDistillService{
		settingRepo:          settingRepo,
		strikeStore:          strikeStore,
		repo:                 repo,
		authCacheInvalidator: authCacheInvalidator,
		localStrikes:         make(map[string]localStrikeBucket),
	}
}

func (s *RiskDistillService) Start() {
	if s == nil || s.repo == nil {
		return
	}
	s.startOnce.Do(func() {
		s.bgCtx, s.bgCancel = context.WithCancel(context.Background())
		s.bgWG.Add(1)
		go s.unbanLoop()
	})
}

func (s *RiskDistillService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		if s.bgCancel != nil {
			s.bgCancel()
		}
		s.bgWG.Wait()
	})
}

func (s *RiskDistillService) unbanLoop() {
	defer s.bgWG.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.bgCtx.Done():
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(s.bgCtx, 5*time.Second)
			ids, err := s.repo.UnbanDueUsers(ctx, 100)
			cancel()
			if err != nil {
				slog.Warn("risk_distill.unban_due_failed", "error", err)
				continue
			}
			if s.authCacheInvalidator != nil {
				for _, uid := range ids {
					s.authCacheInvalidator.InvalidateAuthCacheByUserID(context.Background(), uid)
				}
			}
		}
	}
}

func (s *RiskDistillService) ListLogs(ctx context.Context, filter RiskDistillLogFilter) (*RiskDistillLogListResult, error) {
	if s == nil || s.repo == nil {
		return &RiskDistillLogListResult{Items: []RiskDistillLog{}, Page: 1, PageSize: 20}, nil
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	items, total, err := s.repo.ListLogs(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []RiskDistillLog{}
	}
	for i := range items {
		hydrateRiskDistillLogSummary(&items[i])
	}
	pages := int((total + int64(filter.PageSize) - 1) / int64(filter.PageSize))
	return &RiskDistillLogListResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Pages:    pages,
	}, nil
}

func (s *RiskDistillService) GetLog(ctx context.Context, id int64) (*RiskDistillLog, error) {
	if id <= 0 {
		return nil, infraerrors.BadRequest("INVALID_LOG_ID", "无效的命中记录 ID")
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.NotFound("RISK_DISTILL_LOG_NOT_FOUND", "未找到对应的风控命中记录")
	}
	item, err := s.repo.GetLogByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, infraerrors.NotFound("RISK_DISTILL_LOG_NOT_FOUND", "未找到对应的风控命中记录")
	}
	hydrateRiskDistillLogDetail(item)
	return item, nil
}

func hydrateRiskDistillLogSummary(item *RiskDistillLog) {
	if item == nil {
		return
	}
	if ev, ok := riskdistill.ParseEvidenceJSON(item.InputExcerpt); ok {
		item.HasEvidence = true
		item.EvidencePreview = ev.Preview
		item.Evidence = nil
		item.InputExcerpt = ""
		return
	}
	item.HasEvidence = false
	item.EvidencePreview = ""
	item.Evidence = nil
}

func hydrateRiskDistillLogDetail(item *RiskDistillLog) {
	if item == nil {
		return
	}
	if ev, ok := riskdistill.ParseEvidenceJSON(item.InputExcerpt); ok {
		item.HasEvidence = true
		item.EvidencePreview = ev.Preview
		item.Evidence = ev
		item.InputExcerpt = ""
		return
	}
	item.HasEvidence = false
	item.EvidencePreview = ""
	item.Evidence = nil
}

func DefaultRiskDistillConfig() *RiskDistillConfig {
	return &RiskDistillConfig{
		Enabled:           false,
		Mode:              RiskDistillModeEnforce,
		DistillEnabled:    true,
		HardPolicyEnabled: true,
		IncludeSystem:     true,
		CustomHardNeedles: []string{},
		CustomRegexes:     []string{},
		LayerActions:      map[string]string{},
		ExemptUserIDs:     []int64{},
		GroupScopeMode:    RiskDistillGroupScopeAllExceptExempt,
		ExemptGroupIDs:    []int64{},
		TargetGroupIDs:    []int64{},
		BlockStatus:        defaultRiskDistillBlockStatus,
		BlockMessage:       defaultRiskDistillBlockMessage,
		ExposeBlockKeyword: false,
		RecordLogs:         true,
		CaptureEvidence:   true,
		StrikePolicy: RiskDistillStrikePolicy{
			Mode:           RiskDistillStrikeModeCountOnly,
			WindowSeconds:  defaultRiskDistillStrikeWindowSec,
			Threshold:      defaultRiskDistillStrikeThreshold,
			TempBanMinutes: defaultRiskDistillTempBanMinutes,
		},
	}
}

func cloneRiskDistillConfig(src *RiskDistillConfig) *RiskDistillConfig {
	if src == nil {
		return DefaultRiskDistillConfig()
	}
	out := *src
	out.CustomHardNeedles = append([]string{}, src.CustomHardNeedles...)
	out.CustomRegexes = append([]string{}, src.CustomRegexes...)
	out.ExemptUserIDs = append([]int64{}, src.ExemptUserIDs...)
	out.ExemptGroupIDs = append([]int64{}, src.ExemptGroupIDs...)
	out.TargetGroupIDs = append([]int64{}, src.TargetGroupIDs...)
	out.LayerActions = make(map[string]string, len(src.LayerActions))
	for k, v := range src.LayerActions {
		out.LayerActions[k] = v
	}
	return &out
}

func normalizeAndValidateRiskDistillConfig(cfg *RiskDistillConfig) ([]*regexp.Regexp, error) {
	if cfg == nil {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "防蒸馏风控配置不能为空")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Mode)) {
	case RiskDistillModeOff:
		cfg.Mode = RiskDistillModeOff
	case RiskDistillModeObserve:
		cfg.Mode = RiskDistillModeObserve
	case "", RiskDistillModeEnforce:
		cfg.Mode = RiskDistillModeEnforce
	default:
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "无效的运行模式，仅支持 off / observe / enforce")
	}

	if cfg.BlockStatus == 0 {
		cfg.BlockStatus = defaultRiskDistillBlockStatus
	}
	if cfg.BlockStatus < 400 || cfg.BlockStatus > 451 {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "拦截状态码需在 400 到 451 之间")
	}
	cfg.BlockMessage = strings.TrimSpace(cfg.BlockMessage)
	if cfg.BlockMessage == "" {
		cfg.BlockMessage = defaultRiskDistillBlockMessage
	}
	if utf8.RuneCountInString(cfg.BlockMessage) > 512 {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "拦截提示语长度不能超过 512 个字符")
	}

	cfg.CustomHardNeedles = dedupeTrimmedStrings(cfg.CustomHardNeedles)
	if len(cfg.CustomHardNeedles) > maxRiskDistillCustomNeedles {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("自定义蒸馏针词不能超过 %d 条", maxRiskDistillCustomNeedles))
	}
	for _, needle := range cfg.CustomHardNeedles {
		if utf8.RuneCountInString(needle) > maxRiskDistillPatternRunes {
			return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("单条自定义针词长度不能超过 %d 个字符", maxRiskDistillPatternRunes))
		}
	}

	cfg.CustomRegexes = dedupeTrimmedStrings(cfg.CustomRegexes)
	if len(cfg.CustomRegexes) > maxRiskDistillCustomRegexes {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("自定义正则不能超过 %d 条", maxRiskDistillCustomRegexes))
	}
	compiled := make([]*regexp.Regexp, 0, len(cfg.CustomRegexes))
	for _, expr := range cfg.CustomRegexes {
		if utf8.RuneCountInString(expr) > maxRiskDistillPatternRunes {
			return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("单条自定义正则长度不能超过 %d 个字符", maxRiskDistillPatternRunes))
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("自定义正则语法无效 (%s): %v", expr, err))
		}
		compiled = append(compiled, re)
	}

	validLayers := make(map[string]struct{}, 20)
	for _, l := range riskdistill.KnownLayers() {
		validLayers[l] = struct{}{}
	}
	for _, cat := range []string{"distill", "jailbreak", "crack", "nsfw", "upstream_waf", "custom"} {
		validLayers[cat] = struct{}{}
	}
	cleanedActions := make(map[string]string, len(cfg.LayerActions))
	for rawKey, rawAct := range cfg.LayerActions {
		k := strings.ToLower(strings.TrimSpace(rawKey))
		if _, ok := validLayers[k]; !ok {
			return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("未知的规则层或分类: %s", rawKey))
		}
		act := strings.ToLower(strings.TrimSpace(rawAct))
		switch act {
		case "", "inherit":
			continue
		case riskdistill.ActionOff, riskdistill.ActionObserve, riskdistill.ActionEnforce:
			cleanedActions[k] = act
		case "block":
			cleanedActions[k] = riskdistill.ActionEnforce
		default:
			return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("规则层 %s 的动作无效: %s", k, rawAct))
		}
	}
	cfg.LayerActions = cleanedActions

	switch strings.ToLower(strings.TrimSpace(cfg.GroupScopeMode)) {
	case "", RiskDistillGroupScopeAllExceptExempt:
		cfg.GroupScopeMode = RiskDistillGroupScopeAllExceptExempt
	case RiskDistillGroupScopeIncludeOnly:
		cfg.GroupScopeMode = RiskDistillGroupScopeIncludeOnly
	default:
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "无效的分组生效范围，仅支持 all_except_exempt / include_only")
	}

	cfg.ExemptUserIDs = dedupePositiveIDs(cfg.ExemptUserIDs)
	cfg.ExemptGroupIDs = dedupePositiveIDs(cfg.ExemptGroupIDs)
	cfg.TargetGroupIDs = dedupePositiveIDs(cfg.TargetGroupIDs)
	if len(cfg.ExemptUserIDs) > maxRiskDistillExemptIDs || len(cfg.ExemptGroupIDs) > maxRiskDistillExemptIDs || len(cfg.TargetGroupIDs) > maxRiskDistillExemptIDs {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", fmt.Sprintf("分组或豁免名单数量不能超过 %d", maxRiskDistillExemptIDs))
	}

	switch strings.ToLower(strings.TrimSpace(cfg.StrikePolicy.Mode)) {
	case "", RiskDistillStrikeModeCountOnly:
		cfg.StrikePolicy.Mode = RiskDistillStrikeModeCountOnly
	case RiskDistillStrikeModeTempBanUser:
		cfg.StrikePolicy.Mode = RiskDistillStrikeModeTempBanUser
	case RiskDistillStrikeModeDisableAPIKey:
		cfg.StrikePolicy.Mode = RiskDistillStrikeModeDisableAPIKey
	case RiskDistillStrikeModePermanentBanUser:
		cfg.StrikePolicy.Mode = RiskDistillStrikeModePermanentBanUser
	default:
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "无效的 Strike 处置策略")
	}
	if cfg.StrikePolicy.WindowSeconds == 0 {
		cfg.StrikePolicy.WindowSeconds = defaultRiskDistillStrikeWindowSec
	}
	if cfg.StrikePolicy.WindowSeconds < 60 || cfg.StrikePolicy.WindowSeconds > 30*86400 {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "Strike 统计窗口需在 60 秒至 30 天之间")
	}
	if cfg.StrikePolicy.Threshold == 0 {
		cfg.StrikePolicy.Threshold = defaultRiskDistillStrikeThreshold
	}
	if cfg.StrikePolicy.Threshold < 1 || cfg.StrikePolicy.Threshold > 100 {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "Strike 触发阈值需在 1 到 100 之间")
	}
	if cfg.StrikePolicy.TempBanMinutes == 0 {
		cfg.StrikePolicy.TempBanMinutes = defaultRiskDistillTempBanMinutes
	}
	if cfg.StrikePolicy.TempBanMinutes < 1 || cfg.StrikePolicy.TempBanMinutes > 43200 {
		return nil, infraerrors.BadRequest("INVALID_RISK_DISTILL_CONFIG", "临时封禁时长需在 1 到 43200 分钟（30 天）之间")
	}
	return compiled, nil
}

func dedupeTrimmedStrings(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func dedupePositiveIDs(in []int64) []int64 {
	if len(in) == 0 {
		return []int64{}
	}
	seen := make(map[int64]struct{}, len(in))
	out := make([]int64, 0, len(in))
	for _, id := range in {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func parseRiskDistillConfigJSON(raw string) (*RiskDistillConfig, []*regexp.Regexp, error) {
	cfg := DefaultRiskDistillConfig()
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), cfg); err != nil {
			return nil, nil, err
		}
	}
	compiled, err := normalizeAndValidateRiskDistillConfig(cfg)
	if err != nil {
		return nil, nil, err
	}
	return cfg, compiled, nil
}

func buildRiskDistillSnapshot(cfg *RiskDistillConfig, compiled []*regexp.Regexp) *riskDistillRuntimeSnapshot {
	users := make(map[int64]struct{}, len(cfg.ExemptUserIDs))
	for _, id := range cfg.ExemptUserIDs {
		users[id] = struct{}{}
	}
	groups := make(map[int64]struct{}, len(cfg.ExemptGroupIDs))
	for _, id := range cfg.ExemptGroupIDs {
		groups[id] = struct{}{}
	}
	targets := make(map[int64]struct{}, len(cfg.TargetGroupIDs))
	for _, id := range cfg.TargetGroupIDs {
		targets[id] = struct{}{}
	}
	return &riskDistillRuntimeSnapshot{
		loadedAt:        time.Now(),
		cfg:             cloneRiskDistillConfig(cfg),
		compiledRegexes: compiled,
		exemptUsers:     users,
		exemptGroups:    groups,
		targetGroups:    targets,
	}
}

func (s *RiskDistillService) loadRuntimeSnapshot(ctx context.Context) *riskDistillRuntimeSnapshot {
	if s == nil {
		return buildRiskDistillSnapshot(DefaultRiskDistillConfig(), nil)
	}
	now := time.Now()
	if snap := s.snapshot.Load(); snap != nil && now.Sub(snap.loadedAt) < riskDistillSnapshotTTL {
		return snap
	}
	val, _, _ := s.snapshotSF.Do("runtime", func() (any, error) {
		if snap := s.snapshot.Load(); snap != nil && time.Since(snap.loadedAt) < riskDistillSnapshotTTL {
			return snap, nil
		}
		loadCtx := ctx
		if loadCtx == nil {
			loadCtx = context.Background()
		}
		loadCtx, cancel := context.WithTimeout(loadCtx, riskDistillSnapshotRefreshTimeout)
		defer cancel()

		var raw string
		if s.settingRepo != nil {
			v, err := s.settingRepo.GetValue(loadCtx, SettingKeyRiskDistillConfig)
			if err != nil && !errors.Is(err, ErrSettingNotFound) {
				if prev := s.snapshot.Load(); prev != nil {
					slog.Warn("risk_distill.snapshot_refresh_failed", "error", err)
					return prev, nil
				}
				slog.Warn("risk_distill.snapshot_load_failed", "error", err)
			} else if err == nil {
				raw = v
			}
		}
		cfg, compiled, err := parseRiskDistillConfigJSON(raw)
		if err != nil {
			slog.Warn("risk_distill.config_parse_failed", "error", err)
			cfg = DefaultRiskDistillConfig()
			compiled = nil
		}
		snap := buildRiskDistillSnapshot(cfg, compiled)
		s.snapshot.Store(snap)
		return snap, nil
	})
	if snap, ok := val.(*riskDistillRuntimeSnapshot); ok && snap != nil {
		return snap
	}
	return buildRiskDistillSnapshot(DefaultRiskDistillConfig(), nil)
}

func (s *RiskDistillService) GetConfig(ctx context.Context) (*RiskDistillConfig, error) {
	if s == nil {
		return DefaultRiskDistillConfig(), nil
	}
	if s.settingRepo == nil {
		return DefaultRiskDistillConfig(), nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyRiskDistillConfig)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, fmt.Errorf("load risk distill config: %w", err)
	}
	if errors.Is(err, ErrSettingNotFound) {
		raw = ""
	}
	cfg, compiled, err := parseRiskDistillConfigJSON(raw)
	if err != nil {
		return DefaultRiskDistillConfig(), nil
	}
	s.snapshot.Store(buildRiskDistillSnapshot(cfg, compiled))
	return cloneRiskDistillConfig(cfg), nil
}

func (s *RiskDistillService) UpdateConfig(ctx context.Context, input RiskDistillUpdateInput) (*RiskDistillConfig, error) {
	if s == nil || s.settingRepo == nil {
		return nil, infraerrors.InternalServer("RISK_DISTILL_UNAVAILABLE", "防蒸馏风控服务未初始化")
	}
	current, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	next := cloneRiskDistillConfig(current)
	if input.Enabled != nil {
		next.Enabled = *input.Enabled
	}
	if input.Mode != nil {
		next.Mode = *input.Mode
	}
	if input.DistillEnabled != nil {
		next.DistillEnabled = *input.DistillEnabled
	}
	if input.HardPolicyEnabled != nil {
		next.HardPolicyEnabled = *input.HardPolicyEnabled
	}
	if input.IncludeSystem != nil {
		next.IncludeSystem = *input.IncludeSystem
	}
	if input.CustomHardNeedles != nil {
		next.CustomHardNeedles = append([]string{}, (*input.CustomHardNeedles)...)
	}
	if input.CustomRegexes != nil {
		next.CustomRegexes = append([]string{}, (*input.CustomRegexes)...)
	}
	if input.LayerActions != nil {
		next.LayerActions = make(map[string]string, len(*input.LayerActions))
		for k, v := range *input.LayerActions {
			next.LayerActions[k] = v
		}
	}
	if input.ExemptUserIDs != nil {
		next.ExemptUserIDs = append([]int64{}, (*input.ExemptUserIDs)...)
	}
	if input.GroupScopeMode != nil {
		next.GroupScopeMode = *input.GroupScopeMode
	}
	if input.ExemptGroupIDs != nil {
		next.ExemptGroupIDs = append([]int64{}, (*input.ExemptGroupIDs)...)
	}
	if input.TargetGroupIDs != nil {
		next.TargetGroupIDs = append([]int64{}, (*input.TargetGroupIDs)...)
	}
	if input.BlockStatus != nil {
		next.BlockStatus = *input.BlockStatus
	}
	if input.BlockMessage != nil {
		next.BlockMessage = *input.BlockMessage
	}
	if input.ExposeBlockKeyword != nil {
		next.ExposeBlockKeyword = *input.ExposeBlockKeyword
	}
	if input.RecordLogs != nil {
		next.RecordLogs = *input.RecordLogs
	}
	if input.CaptureEvidence != nil {
		next.CaptureEvidence = *input.CaptureEvidence
	}
	if input.StrikePolicy != nil {
		if input.StrikePolicy.Mode != nil {
			next.StrikePolicy.Mode = *input.StrikePolicy.Mode
		}
		if input.StrikePolicy.WindowSeconds != nil {
			next.StrikePolicy.WindowSeconds = *input.StrikePolicy.WindowSeconds
		}
		if input.StrikePolicy.Threshold != nil {
			next.StrikePolicy.Threshold = *input.StrikePolicy.Threshold
		}
		if input.StrikePolicy.TempBanMinutes != nil {
			next.StrikePolicy.TempBanMinutes = *input.StrikePolicy.TempBanMinutes
		}
	}

	compiled, err := normalizeAndValidateRiskDistillConfig(next)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return nil, fmt.Errorf("marshal risk distill config: %w", err)
	}
	if err := s.settingRepo.Set(ctx, SettingKeyRiskDistillConfig, string(raw)); err != nil {
		return nil, fmt.Errorf("save risk distill config: %w", err)
	}
	s.snapshot.Store(buildRiskDistillSnapshot(next, compiled))
	return cloneRiskDistillConfig(next), nil
}

func (s *RiskDistillService) GetStatus(ctx context.Context) (*RiskDistillStatus, error) {
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	s.lastHitMu.RLock()
	var lastHitCopy *time.Time
	if s.lastHitAt != nil {
		t := *s.lastHitAt
		lastHitCopy = &t
	}
	lastLayer := s.lastLayer
	lastCategory := s.lastCategory
	s.lastHitMu.RUnlock()

	return &RiskDistillStatus{
		Enabled:           cfg.Enabled,
		Mode:              cfg.Mode,
		DistillEnabled:    cfg.DistillEnabled,
		HardPolicyEnabled: cfg.HardPolicyEnabled,
		CustomNeedleCount: len(cfg.CustomHardNeedles),
		CustomRegexCount:  len(cfg.CustomRegexes),
		EvaluatedTotal:    s.evaluatedTotal.Load(),
		MatchedTotal:      s.matchedTotal.Load(),
		BlockedTotal:      s.blockedTotal.Load(),
		ObservedTotal:     s.observedTotal.Load(),
		StrikeTotal:       s.strikeTotal.Load(),
		AutoDisposedTotal: s.autoDisposedTotal.Load(),
		LastHitAt:         lastHitCopy,
		LastLayer:         lastLayer,
		LastCategory:      lastCategory,
		BuiltinSummary:    riskdistill.Summary(),
	}, nil
}

func (s *RiskDistillService) Evaluate(ctx context.Context, input RiskDistillEvaluateInput) *RiskDistillDecision {
	if s == nil || len(input.Body) == 0 {
		return nil
	}
	snap := s.loadRuntimeSnapshot(ctx)
	if snap == nil || snap.cfg == nil || !snap.cfg.Enabled || snap.cfg.Mode == RiskDistillModeOff {
		return nil
	}
	if input.UserID > 0 {
		if _, exempt := snap.exemptUsers[input.UserID]; exempt {
			return nil
		}
	}
	if snap.cfg.GroupScopeMode == RiskDistillGroupScopeIncludeOnly {
		if input.GroupID == nil || *input.GroupID <= 0 {
			return nil
		}
		if _, targeted := snap.targetGroups[*input.GroupID]; !targeted {
			return nil
		}
	} else if input.GroupID != nil && *input.GroupID > 0 {
		if _, exempt := snap.exemptGroups[*input.GroupID]; exempt {
			return nil
		}
	}

	req, ok := riskdistill.ParseRequestBody(input.Protocol, input.Body)
	if !ok {
		return nil
	}
	s.evaluatedTotal.Add(1)

	engineCfg := riskdistill.Config{
		DistillEnabled:    snap.cfg.DistillEnabled,
		HardPolicyEnabled: snap.cfg.HardPolicyEnabled,
		IncludeSystem:     snap.cfg.IncludeSystem,
		CustomHardNeedles: snap.cfg.CustomHardNeedles,
	}
	eval := riskdistill.Evaluate(req, engineCfg, snap.compiledRegexes, snap.cfg.Mode, snap.cfg.LayerActions)
	if !eval.Matched || eval.Match == nil {
		return nil
	}

	s.matchedTotal.Add(1)
	now := time.Now()
	s.lastHitMu.Lock()
	s.lastHitAt = &now
	s.lastLayer = eval.Match.Layer
	s.lastCategory = eval.Match.Category
	s.lastHitMu.Unlock()

	var evidence *riskdistill.ConversationEvidence
	if snap.cfg.RecordLogs && snap.cfg.CaptureEvidence {
		evidence = riskdistill.BuildConversationEvidence(req, eval.Match, snap.cfg.IncludeSystem, eval.Base64Expanded)
	}

	if eval.EffectiveAction == riskdistill.ActionObserve {
		s.observedTotal.Add(1)
		return &RiskDistillDecision{
			Allowed:         true,
			Blocked:         false,
			Observed:        true,
			Action:          RiskDistillActionObserve,
			Match:           eval.Match,
			CodingAgent:     eval.CodingAgent,
			Base64Expanded:  eval.Base64Expanded,
			EffectiveAction: eval.EffectiveAction,
			Evidence:        evidence,
		}
	}

	s.blockedTotal.Add(1)
	action := RiskDistillActionHardPolicyBlock
	if strings.HasPrefix(eval.Match.Layer, "distill:") {
		action = RiskDistillActionDistillBlock
	}
	return &RiskDistillDecision{
		Allowed:            false,
		Blocked:            true,
		Observed:           false,
		Action:             action,
		StatusCode:         snap.cfg.BlockStatus,
		Message:            snap.cfg.BlockMessage,
		ExposeBlockKeyword: snap.cfg.ExposeBlockKeyword,
		Match:              eval.Match,
		CodingAgent:        eval.CodingAgent,
		Base64Expanded:     eval.Base64Expanded,
		EffectiveAction:    eval.EffectiveAction,
		Evidence:           evidence,
	}
}

func (s *RiskDistillService) RecordHit(ctx context.Context, input RiskDistillEvaluateInput, decision *RiskDistillDecision) {
	if s == nil || decision == nil || decision.Match == nil {
		return
	}
	snap := s.loadRuntimeSnapshot(ctx)
	if snap == nil || snap.cfg == nil {
		return
	}
	cfg := snap.cfg

	strikes := 0
	autoBanned := false
	if decision.Blocked && decision.Match.Strike {
		s.strikeTotal.Add(1)
		strikes = s.incrementStrikes(ctx, input.UserID, input.APIKeyID, cfg.StrikePolicy)
		if strikes >= cfg.StrikePolicy.Threshold && cfg.StrikePolicy.Mode != RiskDistillStrikeModeCountOnly {
			autoBanned = s.applyStrikeDisposition(ctx, input.UserID, input.APIKeyID, cfg.StrikePolicy)
			if autoBanned {
				s.autoDisposedTotal.Add(1)
			}
		}
	}

	if !cfg.RecordLogs || s.repo == nil {
		return
	}
	var userIDPtr *int64
	if input.UserID > 0 {
		uid := input.UserID
		userIDPtr = &uid
	}
	var apiKeyIDPtr *int64
	if input.APIKeyID > 0 {
		kid := input.APIKeyID
		apiKeyIDPtr = &kid
	}
	stage := strings.TrimSpace(input.Stage)
	if stage == "" {
		stage = "http"
	}
	inputExcerpt := ""
	if cfg.CaptureEvidence && decision.Evidence != nil {
		inputExcerpt = riskdistill.MarshalEvidenceJSON(decision.Evidence)
	}
	if inputExcerpt == "" {
		inputExcerpt = truncateRunes(fmt.Sprintf("[%s] strike=%t coding_agent=%t b64=%t detail=%s", decision.Match.Layer, decision.Match.Strike, decision.CodingAgent, decision.Base64Expanded, decision.Match.Detail), maxRiskDistillLogExcerptRunes)
	}
	logEntry := &RiskDistillLog{
		RequestID:      strings.TrimSpace(input.RequestID),
		UserID:         userIDPtr,
		UserEmail:      strings.TrimSpace(input.UserEmail),
		APIKeyID:       apiKeyIDPtr,
		APIKeyName:     strings.TrimSpace(input.APIKeyName),
		GroupID:        input.GroupID,
		GroupName:      strings.TrimSpace(input.GroupName),
		Endpoint:       strings.TrimSpace(input.Endpoint),
		Provider:       strings.TrimSpace(input.Provider),
		Protocol:       strings.TrimSpace(input.Protocol),
		Model:          strings.TrimSpace(input.Model),
		Mode:           cfg.Mode,
		Action:         decision.Action,
		Layer:          decision.Match.Layer,
		Category:       decision.Match.Category,
		Detail:         truncateRunes(decision.Match.Detail, maxRiskDistillLogDetailRunes),
		Strike:         decision.Match.Strike,
		StrikeCount:    strikes,
		AutoDisposed:   autoBanned,
		CodingAgent:    decision.CodingAgent,
		Base64Expanded: decision.Base64Expanded,
		RequestStage:   stage,
		InputExcerpt:   inputExcerpt,
	}
	if err := s.repo.CreateLog(ctx, logEntry); err != nil {
		slog.Warn("risk_distill.create_log_failed", "layer", decision.Match.Layer, "error", err)
	}
}

func riskDistillStrikeKey(userID, apiKeyID int64, policy RiskDistillStrikePolicy) string {
	if policy.Mode == RiskDistillStrikeModeDisableAPIKey && apiKeyID > 0 {
		return fmt.Sprintf("key:%d", apiKeyID)
	}
	if userID > 0 {
		return fmt.Sprintf("user:%d", userID)
	}
	if apiKeyID > 0 {
		return fmt.Sprintf("key:%d", apiKeyID)
	}
	return ""
}

func (s *RiskDistillService) incrementStrikes(ctx context.Context, userID, apiKeyID int64, policy RiskDistillStrikePolicy) int {
	key := riskDistillStrikeKey(userID, apiKeyID, policy)
	if key == "" {
		return 0
	}
	ttl := time.Duration(policy.WindowSeconds) * time.Second
	if ttl <= 0 {
		ttl = time.Duration(defaultRiskDistillStrikeWindowSec) * time.Second
	}
	if s.strikeStore != nil {
		redisKey := riskDistillStrikeRedisKeyPrefix + key
		count, err := s.strikeStore.Increment(ctx, redisKey, ttl)
		if err == nil {
			return count
		}
		slog.Warn("risk_distill.strike_store_incr_failed", "key", redisKey, "error", err)
	}
	return s.incrementLocalStrike(key, ttl)
}

func (s *RiskDistillService) incrementLocalStrike(key string, ttl time.Duration) int {
	now := time.Now()
	s.localStrikeMu.Lock()
	defer s.localStrikeMu.Unlock()
	if s.localStrikes == nil {
		s.localStrikes = make(map[string]localStrikeBucket)
	}
	if len(s.localStrikes) >= riskDistillLocalStrikeMaxEntries {
		for k, b := range s.localStrikes {
			if now.After(b.expiresAt) {
				delete(s.localStrikes, k)
			}
		}
	}
	bucket, exists := s.localStrikes[key]
	if !exists || now.After(bucket.expiresAt) {
		bucket = localStrikeBucket{count: 1, expiresAt: now.Add(ttl)}
	} else {
		bucket.count++
	}
	s.localStrikes[key] = bucket
	return bucket.count
}

func (s *RiskDistillService) applyStrikeDisposition(ctx context.Context, userID, apiKeyID int64, policy RiskDistillStrikePolicy) bool {
	if s.repo == nil {
		return false
	}
	switch policy.Mode {
	case RiskDistillStrikeModeTempBanUser:
		if userID <= 0 {
			return false
		}
		until := time.Now().Add(time.Duration(policy.TempBanMinutes) * time.Minute)
		transitioned, err := s.repo.TempBanUser(ctx, userID, until)
		if err != nil {
			slog.Error("risk_distill.temp_ban_user_failed", "user_id", userID, "error", err)
			return false
		}
		if transitioned && s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		return transitioned
	case RiskDistillStrikeModeDisableAPIKey:
		if apiKeyID <= 0 {
			return false
		}
		credential, transitioned, err := s.repo.DisableAPIKeyIfActive(ctx, apiKeyID)
		if err != nil {
			slog.Error("risk_distill.disable_api_key_failed", "api_key_id", apiKeyID, "error", err)
			return false
		}
		if transitioned && credential != "" && s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, credential)
		}
		return transitioned
	case RiskDistillStrikeModePermanentBanUser:
		if userID <= 0 {
			return false
		}
		transitioned, err := s.repo.DisableUserIfActive(ctx, userID)
		if err != nil {
			slog.Error("risk_distill.permanent_ban_user_failed", "user_id", userID, "error", err)
			return false
		}
		if transitioned && s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		return transitioned
	default:
		return false
	}
}

func (s *RiskDistillService) ResetUserStrikes(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return infraerrors.BadRequest("INVALID_USER_ID", "无效的用户 ID")
	}
	keys := []string{fmt.Sprintf("user:%d", userID)}
	if s.repo != nil {
		apiKeyIDs, err := s.repo.ListUserAPIKeyIDs(ctx, userID)
		if err != nil {
			return fmt.Errorf("list user api keys for strike reset: %w", err)
		}
		for _, apiKeyID := range apiKeyIDs {
			if apiKeyID > 0 {
				keys = append(keys, fmt.Sprintf("key:%d", apiKeyID))
			}
		}
	}

	var deleteErr error
	if s.strikeStore != nil {
		for _, key := range keys {
			if err := s.strikeStore.Delete(ctx, riskDistillStrikeRedisKeyPrefix+key); err != nil {
				slog.Warn("risk_distill.strike_store_reset_failed", "user_id", userID, "strike_key", key, "error", err)
				if deleteErr == nil {
					deleteErr = err
				}
			}
		}
	}
	s.localStrikeMu.Lock()
	for _, key := range keys {
		delete(s.localStrikes, key)
	}
	s.localStrikeMu.Unlock()
	if deleteErr != nil {
		return infraerrors.InternalServer("RISK_DISTILL_STRIKE_RESET_FAILED", "清零 Strike 计数失败，请稍后重试")
	}
	return nil
}

func (s *RiskDistillService) TestPayload(ctx context.Context, input RiskDistillTestInput) (*RiskDistillTestResult, error) {
	if strings.TrimSpace(input.Payload) == "" {
		return nil, infraerrors.BadRequest("EMPTY_PAYLOAD", "测试样本不能为空")
	}
	var cfg *RiskDistillConfig
	var compiled []*regexp.Regexp
	var err error
	if input.Config != nil {
		cfg = cloneRiskDistillConfig(input.Config)
		compiled, err = normalizeAndValidateRiskDistillConfig(cfg)
		if err != nil {
			return nil, err
		}
	} else {
		snap := s.loadRuntimeSnapshot(ctx)
		cfg = cloneRiskDistillConfig(snap.cfg)
		compiled = snap.compiledRegexes
	}

	req, ok := riskdistill.ParseRequestBody(input.Protocol, []byte(input.Payload))
	if !ok {
		return &RiskDistillTestResult{Parsed: false}, nil
	}

	start := time.Now()
	defaultMode := cfg.Mode
	if defaultMode == RiskDistillModeOff {
		defaultMode = RiskDistillModeEnforce
	}
	eval := riskdistill.Evaluate(req, riskdistill.Config{
		DistillEnabled:    cfg.DistillEnabled,
		HardPolicyEnabled: cfg.HardPolicyEnabled,
		IncludeSystem:     cfg.IncludeSystem,
		CustomHardNeedles: cfg.CustomHardNeedles,
	}, compiled, defaultMode, cfg.LayerActions)
	elapsed := time.Since(start).Microseconds()

	wouldBlock := eval.Matched && eval.EffectiveAction == riskdistill.ActionEnforce
	renderedBlockMsg := ""
	if eval.Matched && eval.Match != nil {
		action := RiskDistillActionHardPolicyBlock
		if strings.HasPrefix(eval.Match.Layer, "distill:") {
			action = RiskDistillActionDistillBlock
		}
		exposeKeyword := cfg.ExposeBlockKeyword
		renderedBlockMsg = FormatContentModerationBlockMessage(&ContentModerationDecision{
			Allowed:            false,
			Blocked:            true,
			Flagged:            true,
			Message:            cfg.BlockMessage,
			StatusCode:         cfg.BlockStatus,
			Action:             action,
			HighestCategory:    eval.Match.Category,
			MatchedKeyword:     eval.Match.Detail,
			BlockReason:        FormatRiskDistillRuleReason(eval.Match),
			ExposeBlockKeyword: &exposeKeyword,
		})
	}

	return &RiskDistillTestResult{
		Parsed:          true,
		Matched:         eval.Matched,
		WouldBlock:      wouldBlock,
		EffectiveAction: eval.EffectiveAction,
		CodingAgent:     eval.CodingAgent,
		Base64Expanded:  eval.Base64Expanded,
		ElapsedUs:       elapsed,
		Match:           eval.Match,
		BlockMessage:    renderedBlockMsg,
	}, nil
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || s == "" {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes])
}
