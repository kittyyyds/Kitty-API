package service

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/riskdistill"
)

const (
	// DefaultBlockMessageTemplate 提供包含拦截原因与关键词的标准模板预设。
	DefaultBlockMessageTemplate = "此会话触发风控拦截规则，拦截原因：{reason} 关键词：{keyword} 请更改对话请求！"

	maxExposedBlockKeywordRunes = 48
)

var (
	blockMessageWhitespaceRe = regexp.MustCompile(`\s+`)

	exposedKeywordSecretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b((?:api[_-]?key|apikey|access[_-]?token|refresh[_-]?token|id[_-]?token|session[_-]?token|authorization|password|passwd|pwd|client[_-]?secret|private[_-]?key)\s*[:=]\s*)(["']?)[^"'\s,;，。；、]{6,}`),
		regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9._~+/=-]{12,}`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
		regexp.MustCompile(`(?i)\b(?:sk|sk-proj|sk-ant|sess|rk|pk|ak)[_-][A-Za-z0-9._~+/=-]{12,}\b`),
	}

	riskDistillLayerChineseLabels = map[string]string{
		"distill:hard_needle":   "防蒸馏 · 强特征短语",
		"distill:custom_needle": "防蒸馏 · 自定义短语",
		"distill:cot_extract":   "防蒸馏 · 思维链提取",
		"distill:thinking_leak": "防蒸馏 · 思考原文泄露",
		"distill:fingerprint":   "防蒸馏 · 蒸馏框架指纹",
		"distill:cot_tag":       "防蒸馏 · 思维链标签",
		"distill:structure":     "防蒸馏 · 单轮高思考结构",
		"policy:jailbreak":      "硬策略 · 越狱绕过",
		"policy:crack":          "硬策略 · 破解盗版",
		"policy:nsfw":           "硬策略 · 色情低俗",
		"policy:upstream_waf":   "硬策略 · 上游高危模板",
		"policy:custom":         "硬策略 · 自定义正则",
	}

	moderationCategoryChineseLabels = map[string]string{
		"harassment":             "骚扰 / 辱骂",
		"harassment/threatening": "威胁性骚扰",
		"hate":                   "仇恨言论",
		"hate/threatening":       "暴力仇恨",
		"illicit":                "违法协助",
		"illicit/violent":        "暴力违法协助",
		"self-harm":              "自我伤害",
		"self-harm/intent":       "自伤意图",
		"self-harm/instructions": "自伤指导",
		"sexual":                 "露骨色情",
		"sexual/minors":          "未成年人色情",
		"violence":               "暴力内容",
		"violence/graphic":       "极端血腥暴力",
		"keyword":                "命中敏感词规则",
		"hash":                   "命中历史风险内容",
		"cyber_policy":           "网络安全策略",
		"image_safety":           "生图安全拒绝",
		"distill":                "防蒸馏",
		"jailbreak":              "越狱绕过",
		"crack":                  "破解盗版",
		"nsfw":                   "色情低俗",
		"upstream_waf":           "上游高危模板",
		"custom":                 "自定义规则",
		"usage_policy":           "使用政策",
		"abuse":                  "破限与攻击",
		"system_rewrite":         "系统提示词改写",
	}
)

// HasBlockMessageTemplatePlaceholders 判断拦截提示语是否包含 {reason} 或 {keyword} 模板占位符。
func HasBlockMessageTemplatePlaceholders(tpl string) bool {
	if tpl == "" {
		return false
	}
	return strings.Contains(tpl, "{reason}") ||
		strings.Contains(tpl, "{keyword}") ||
		strings.Contains(tpl, "{{reason}}") ||
		strings.Contains(tpl, "{{keyword}}")
}

// SanitizeExposedBlockKeyword 清洗、脱敏并截断回显给客户端的命中关键词或触发片段。
func SanitizeExposedBlockKeyword(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for idx, pattern := range exposedKeywordSecretPatterns {
		switch idx {
		case 0:
			s = pattern.ReplaceAllString(s, `${1}${2}[已脱敏]`)
		case 1:
			s = pattern.ReplaceAllString(s, `${1}[已脱敏]`)
		default:
			s = pattern.ReplaceAllString(s, `[已脱敏]`)
		}
	}
	s = blockMessageWhitespaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) > maxExposedBlockKeywordRunes {
		runes := []rune(s)
		return string(runes[:maxExposedBlockKeywordRunes]) + "…"
	}
	return s
}

// FormatRiskDistillRuleReason 将防蒸馏/硬策略的命中规则格式化为中文可读拦截原因。
func FormatRiskDistillRuleReason(match *riskdistill.RuleMatch) string {
	if match == nil {
		return "防蒸馏/安全策略拦截"
	}
	layer := strings.TrimSpace(match.Layer)
	if label, ok := riskDistillLayerChineseLabels[layer]; ok {
		return label
	}
	cat := strings.TrimSpace(strings.ToLower(match.Category))
	if label, ok := moderationCategoryChineseLabels[cat]; ok {
		return label
	}
	if layer != "" {
		return layer
	}
	if match.Category != "" {
		return strings.TrimSpace(match.Category)
	}
	return "防蒸馏/安全策略拦截"
}

// FormatJevVerdictReason 将风控内容1（JEV / Prescreen / 前置规则）的判定格式化为中文可读拦截原因。
func FormatJevVerdictReason(cfg *JevModerationConfig, v jevVerdict) string {
	switch v.action {
	case JevModerationActionSystemRewrite:
		return "系统提示词改写拦截"
	case JevModerationActionHardPolicy:
		if label, ok := riskDistillLayerChineseLabels[strings.TrimSpace(v.hitQuestionID)]; ok {
			return label
		}
		if label, ok := moderationCategoryChineseLabels[strings.TrimSpace(strings.ToLower(v.hitCategory))]; ok {
			return label
		}
		return "前置硬策略拦截"
	}
	if cfg != nil && strings.TrimSpace(v.hitQuestionID) != "" {
		for _, q := range cfg.Questions {
			if strings.EqualFold(strings.TrimSpace(q.ID), strings.TrimSpace(v.hitQuestionID)) {
				if label := strings.TrimSpace(q.Label); label != "" {
					return label
				}
			}
		}
	}
	cat := strings.TrimSpace(strings.ToLower(v.hitCategory))
	if label, ok := moderationCategoryChineseLabels[cat]; ok {
		return label
	}
	if strings.TrimSpace(v.hitCategory) != "" {
		return strings.TrimSpace(v.hitCategory)
	}
	return "内容合规风控拦截"
}

// ResolveContentModerationBlockReason 归一化任意风控拦截决策的中文可读拦截原因。
func ResolveContentModerationBlockReason(decision *ContentModerationDecision) string {
	if decision == nil {
		return "内容合规风控拦截"
	}
	if reason := strings.TrimSpace(decision.BlockReason); reason != "" {
		return reason
	}
	switch decision.Action {
	case ContentModerationActionKeywordBlock:
		return "命中敏感词规则"
	case ContentModerationActionHashBlock:
		return "命中历史风险内容"
	case ContentModerationActionCyberPolicy:
		return "网络安全策略"
	case ContentModerationActionImageSafety:
		return "生图安全拒绝"
	case JevModerationActionSystemRewrite:
		return "系统提示词改写拦截"
	case RiskDistillActionDistillBlock:
		if label, ok := riskDistillLayerChineseLabels[strings.TrimSpace(decision.HighestCategory)]; ok {
			return label
		}
		return "防蒸馏规则拦截"
	case RiskDistillActionHardPolicyBlock:
		if label, ok := moderationCategoryChineseLabels[strings.TrimSpace(strings.ToLower(decision.HighestCategory))]; ok {
			return label
		}
		return "硬策略拦截"
	}
	cat := strings.TrimSpace(strings.ToLower(decision.HighestCategory))
	if label, ok := moderationCategoryChineseLabels[cat]; ok {
		return label
	}
	if rawCat := strings.TrimSpace(decision.HighestCategory); rawCat != "" {
		return rawCat
	}
	return "内容合规风控拦截"
}

func shouldExposeBlockKeyword(decision *ContentModerationDecision) bool {
	if decision == nil {
		return false
	}
	if decision.ExposeBlockKeyword != nil {
		return *decision.ExposeBlockKeyword
	}
	switch decision.Action {
	case ContentModerationActionKeywordBlock:
		return true
	case RiskDistillActionDistillBlock, RiskDistillActionHardPolicyBlock, JevModerationActionSystemRewrite:
		return false
	default:
		return false
	}
}

func replaceBlockMessagePlaceholders(tpl, reason, keyword string) string {
	replacer := strings.NewReplacer(
		"{{reason}}", reason,
		"{reason}", reason,
		"{{keyword}}", keyword,
		"{keyword}", keyword,
	)
	return replacer.Replace(tpl)
}

func appendBlockDetails(message, reason, keyword string) string {
	parts := make([]string, 0, 2)
	if reason != "" {
		parts = append(parts, "拦截原因："+reason)
	}
	if keyword != "" {
		parts = append(parts, "关键词："+keyword)
	}
	if len(parts) == 0 {
		return message
	}
	return message + "（" + strings.Join(parts, "，") + "）"
}

// FormatContentModerationBlockMessage 统一格式化风控中心各引擎返回给客户端的拦截提示文案。
// 当 block_message 包含 {reason} / {keyword} 占位符时按模板渲染；
// 否则保持静态前缀兼容模式，并根据 expose_block_keyword 开关决定是否附加原因与关键词明细。
func FormatContentModerationBlockMessage(decision *ContentModerationDecision) string {
	message := "Request blocked by content policy"
	if decision != nil && strings.TrimSpace(decision.Message) != "" {
		message = strings.TrimSpace(decision.Message)
	}
	if decision == nil || !decision.Blocked {
		return message
	}

	exposeKeyword := shouldExposeBlockKeyword(decision)
	keyword := ""
	if exposeKeyword {
		keyword = SanitizeExposedBlockKeyword(decision.MatchedKeyword)
	}
	reason := ResolveContentModerationBlockReason(decision)

	if HasBlockMessageTemplatePlaceholders(message) {
		keywordDisplay := keyword
		if keywordDisplay == "" {
			if !exposeKeyword {
				keywordDisplay = "已隐藏"
			} else {
				keywordDisplay = "无"
			}
		}
		return strings.TrimSpace(replaceBlockMessagePlaceholders(message, reason, keywordDisplay))
	}

	switch decision.Action {
	case RiskDistillActionDistillBlock, RiskDistillActionHardPolicyBlock, JevModerationActionSystemRewrite:
		if !exposeKeyword {
			return message
		}
		return appendBlockDetails(message, reason, keyword)
	case ContentModerationActionHashBlock:
		return message
	case ContentModerationActionKeywordBlock:
		if exposeKeyword && keyword != "" {
			return message + "（命中敏感词：" + keyword + "）"
		}
		return message
	case ContentModerationActionBlock:
		if exposeKeyword && keyword != "" {
			return appendBlockDetails(message, reason, keyword)
		}
		if category := strings.TrimSpace(decision.HighestCategory); category != "" {
			return message + "（违规类型：" + category + "）"
		}
		return message
	default:
		if exposeKeyword && keyword != "" {
			return message + "（命中敏感词：" + keyword + "）"
		}
		return message
	}
}
