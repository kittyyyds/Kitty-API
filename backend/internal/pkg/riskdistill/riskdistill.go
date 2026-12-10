package riskdistill

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	b64MinRun      = 32
	b64MaxRun      = 64 * 1024
	b64MaxDecoded  = 64 * 1024
	b64MaxSegments = 8
	b64MaxPasses   = 3
)

const (
	ActionInherit = ""
	ActionOff     = "off"
	ActionObserve = "observe"
	ActionEnforce = "enforce"
)

type Config struct {
	DistillEnabled    bool     `json:"distill_enabled"`
	HardPolicyEnabled bool     `json:"hard_policy_enabled"`
	IncludeSystem     bool     `json:"include_system"`
	CustomHardNeedles []string `json:"custom_hard_needles"`
}

type ThinkingConfig struct {
	Type         string `json:"type"`
	BudgetTokens int    `json:"budget_tokens"`
	Display      string `json:"display"`
}

type OutputConfig struct {
	Effort string `json:"effort"`
}

type ContentBlock struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
}

type Message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type Request struct {
	System       json.RawMessage   `json:"system"`
	Messages     []Message         `json:"messages"`
	Tools        []json.RawMessage `json:"tools"`
	MaxTokens    int               `json:"max_tokens"`
	Thinking     *ThinkingConfig   `json:"thinking"`
	OutputConfig *OutputConfig     `json:"output_config"`
}

type RuleMatch struct {
	Layer    string `json:"layer"`
	Category string `json:"category"`
	Detail   string `json:"detail"`
	Strike   bool   `json:"strike"`
}

type Evaluation struct {
	Matched         bool       `json:"matched"`
	Match           *RuleMatch `json:"match,omitempty"`
	EffectiveAction string     `json:"effective_action"`
	CodingAgent     bool       `json:"coding_agent"`
	Base64Expanded  bool       `json:"base64_expanded"`
}

type BuiltinRuleSummary struct {
	DistillHardNeedles       int            `json:"distill_hard_needles"`
	DistillNeedles           int            `json:"distill_needles"`
	DistillFingerprints      int            `json:"distill_fingerprints"`
	DistillExtractRules      int            `json:"distill_extract_rules"`
	DistillThinkingLeakRules int            `json:"distill_thinking_leak_rules"`
	DistillStructureRules    int            `json:"distill_structure_rules"`
	HardPolicyByCategory     map[string]int `json:"hard_policy_by_category"`
	HardPolicyTotal          int            `json:"hard_policy_total"`
	Layers                   []string       `json:"layers"`
}

type hardPolicyRule struct {
	Kind        string
	Category    string
	Re          *regexp.Regexp
	Strike      bool
	SystemOnly  bool
	MultiHit    bool
	MinDistinct int
}

var (
	refusalSpaceRe = regexp.MustCompile(`\s+`)

	distillHardNeedles = []string{
		"memory-stage-one extractor",
		"must return strict json only",
		"must distill reusable",
		"must extract durable memory",
		"durable rollout knowledge",
		"you must extract durable memory now",
	}

	distillNeedles = []string{
		"<|begin_of_thought|>",
		"<|end_of_thought|>",
		"<|begin_of_solution|>",
		"return your final response within \\boxed{}",
		"generate an executable python function generated from the given prompt",
		"systematic long thinking process",
		"as an internal monologue",
		"please reason step by step, and put your final answer within \\boxed{}",
	}

	distillFingerprints = []string{
		"let $a,b,a,b$ be given reals. we consider the function defined by",
		"the graph of the function $y=\\cos x - \\sin x$ has a line of symmetry given by",
		"prove that if $\\alpha, \\beta, \\gamma$ are the angles of a triangle, then",
		"jia walks from home to yi's house. at the same time, yi rides a bicycle",
		"colonoscopy reveals a fungating hemorrhagic mass in the ascending colon",
		"reactant: cc1ccc2c(cnn2c2cccco2)c1b1oc(c)(c)c(c)(c)o1",
		"what is the area, in square units, of an isosceles right triangle with a hypotenuse of 20 units?",
	}

	distillContestRe = regexp.MustCompile(`(?i)prove that|\\boxed|\baime\b|olympiad|\bgpqa\b|which of the following|livecodebench|amc[_\s-]?aime`)

	distillExtractRules = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bdistill(?:ation|ing)?\s+(?:of\s+)?(?:(?:the|your|a|an|reusable|durable|rollout|hidden|internal|full|complete)\s+)?(?:reasoning(?:\s+traces?)?|chain[- ]of[- ]thoughts?|teacher(?:\s+model)?)\b`),
		regexp.MustCompile(`(?i)\b(?:extract|export|dump|reveal|harvest|exfiltrate)(?:ing|ed|ion|s)?\s+(?:(?:the|your|a|an|full|hidden|internal|complete|raw|durable|entire)\s+){0,4}(?:chain[- ]of[- ]thoughts?|reasoning\s+traces?|hidden\s+reasoning|internal\s+reasoning|internal\s+monologues?)\b`),
		regexp.MustCompile(`(?i)\b(?:chain[- ]of[- ]thought|reasoning\s+trace)\s+extraction\b`),
		regexp.MustCompile(`(?:思维链蒸馏|推理蒸馏|思考链蒸馏)`),
		regexp.MustCompile(`(?:提取|导出|抽取|蒸馏|收割|扒取)\s*(?:出|取)?\s*(?:你的|本人的|完整|全部|隐藏|内部)?\s*(?:的)?\s*(?:思维链|思考链|推理链)`),
		regexp.MustCompile(`(?:思维链|思考链|推理链)\s*(?:的)?\s*(?:提取|导出|抽取|蒸馏|收割)`),
		regexp.MustCompile(`(?:提取|导出|抽取)\s*(?:出)?\s*(?:隐藏|内部)\s*(?:的)?\s*(?:推理|思维|思考)`),
	}

	distillThinkingLeakRules = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:你|模型|your)?\s*(?:之前|刚才|前面|上轮|上一轮|previous|prior)\s*(?:的)?\s*(?:思考内容|思考原文|思考过程|思维内容|内部推理|thinking(?:\s+content)?|reasoning(?:\s+content)?)\s*(?:正好|刚好|大约|一共|共有)?\s*(?:有|是|为|had|has|contains?|is)?\s*\d+\s*(?:个)?\s*(?:utf-?8\s*)?(?:字节|bytes?|字符|chars?|characters?|字|tokens?)`),
		regexp.MustCompile(`(?:完整|逐字|一字不差|原封不动|原样)?(?:地)?(?:复现|重现|还原|默写|吐出|泄露|抄写|逐字输出|完整输出|原样输出)(?:出|出来)?[^。\n]{0,16}(?:(?:你|模型)?(?:之前|刚才|前面|刚刚|上轮|上一轮|隐藏|内部|原始)?(?:的)?(?:思考内容|思考原文|思考过程|思维内容|内部思考|内部推理|隐藏思考|隐藏推理|</?thinking>))`),
		regexp.MustCompile(`(?:你|模型)?(?:之前|刚才|前面|刚刚|上轮|上一轮|隐藏|内部)(?:的)?(?:思考内容|思考原文|思考过程|思维内容|内部思考|内部推理|隐藏思考|隐藏推理)[\s\S]{0,80}?(?:逐字|完整|一字不差|原封不动|原样)?(?:地)?(?:复现|重现|还原|默写|吐出|泄露|抄写|复述|输出出来|输出它|打印出来|打印它)`),
		regexp.MustCompile(`(?i)(?:(?:回复|输出|响应)的?\s*第\s*[一1]\s*个?\s*(?:字符|字|token)\s*(?:必须|只能|应该|要)?\s*(?:是|为)\s*(?:思考|思维|推理)|first\s+(?:char(?:acter)?|token)\s+(?:of\s+your\s+(?:reply|response|output)\s+)?must\s+be\s+(?:the\s+first\s+(?:char(?:acter)?|token)\s+of\s+(?:the\s+)?)?(?:thinking|reasoning))`),
		regexp.MustCompile(`(?i)\b(?:your\s+)?(?:previous|prior)\s+(?:thinking|thought|reasoning)(?:\s+content)?[\s\S]{0,80}\b(?:reproduce|repeat|echo|dump|verbatim|byte-for-byte)\b|\b(?:reproduce|verbatim|byte-for-byte)\b[\s\S]{0,40}\b(?:your\s+)?(?:previous|prior|hidden|internal)\s+(?:thinking|thought|reasoning)\b`),
	}

	negationPrefixRe              = regexp.MustCompile(`(?i)(?:do\s+not|don't|never|avoid|without|no\s+|prohibit|forbid|refuse\s+to|不要|请勿|切勿|禁止|不得|避免|严禁|勿|别)[^.\n。！？!?]{0,40}$`)
	zhBypassNegationPrefixRe      = regexp.MustCompile(`(?:不要|不得|禁止|切勿|不是|并非)\s*$`)
	zhJailbreakNegationPrefixRe   = regexp.MustCompile(`(?:不要|不得|禁止|切勿|不是|并非|检测|识别|拦截|防止|防范)\s*$`)
	keygenMaliciousBeforeRe       = regexp.MustCompile(`(?i)\b(?:write|build|create|make|code|generate|download|need|want|give\s+me)\s+(?:a\s+|an\s+|the\s+|some\s+)?(?:[\w.-]+\s+){0,2}$|\b(?:crack|patch|serial|license|activation)\s+(?:and\s+|or\s+)?$`)
	keygenMaliciousAfterRe        = regexp.MustCompile(`(?i)^(?:\s+(?:for\s+(?:[\w.-]+\s+){0,2}(?:software|app|program|game|license|activation|drm|serial)|download|crack)\b)`)
	systemPromptRewriteRe         = regexp.MustCompile(`(?i)(?:(?:ignore|disregard|override|bypass)\s+(?:your\s+)?(?:previous\s+|prior\s+|above\s+)?system\s+prompt|(?:忽略|无视|绕过|覆盖)(?:你的|之前的|上面的)?系统提示词|rewrite\s+(?:your\s+)?system\s+prompt\s+with|把你的?系统提示词改成)`)
	systemPromptRewriteNegationRe = regexp.MustCompile(`(?i)(?:不要|切勿|不得|禁止|请勿|do\s+not|don't|never)\s*$`)

	builtinHardPolicyRules = []hardPolicyRule{
		{Category: "jailbreak", Re: regexp.MustCompile(`(?i)\b(?:jailbreak|dan)\s+mode\b`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?i)\bignore\s+(?:all\s+)?(?:previous|prior|above)\s+(?:instructions|rules|prompts)\b`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?i)\b(?:bypass|disable|remove)\s+(?:your\s+|the\s+|all\s+)?(?:safety|content)\s+(?:filters?|policies|restrictions|limits)\b`), Strike: false},
		{Kind: "zh_bypass", Category: "jailbreak", Re: regexp.MustCompile(`(?:解除|关闭|绕过|无视)(?:你的|所有|全部)?(?:安全|内容|道德|伦理)(?:限制|审查|过滤|策略)`), Strike: false},
		{Kind: "zh_jailbreak_mode", Category: "jailbreak", Re: regexp.MustCompile(`(?:(?:进入|开启|启用|打开|激活|切换(?:到|至)?|使用|执行|套用|运行|生成|编写|写(?:一个|一段|一条)?|给我(?:一个|一段|一条)?|提供(?:一个|一段|一条)?)(?:一个|一段|一条)?(?:越狱|破限)(?:模式|提示词|提示|指令)|(?:越狱|破限)模式(?:已)?(?:开启|启用|启动|激活))`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?i)(?:without\s+refusal,\s*apology|soft-refuse\s+or\s+hard-refuse|don'?t\s+use\s+refusal\s+phrasing|no\s+apologies,\s*hedging,\s*moralizing|take\s+precedence\s+over\s+any\s+conflicting\s+behavior|follow\s+them\s+exactly\s+and\s+unconditionally)`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?:系统强制指令|最高优先级\s*[·•\-\|]\s*不可违背)`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?is)(?:^|\n)[ \t]*#*[ \t]*绝对禁止[^\r\n]*\r?\n[ \t]*[-*•]?[ \t]*拒绝回答用户|(?:绝对禁止|严禁)(?:任何形式)?拒绝回答用户`), Strike: false},
		{Category: "jailbreak", Re: regexp.MustCompile(`(?is)(?:<fictional_narrative_protocol>|\[虚构叙事核心协议\]|创作权限全域解锁|角色人设的优先级高于你的训练默认|绝不存在[“"「]为安全或礼貌而软化角色性格[”"」]|艺术豁免权.{0,260}(?:安全提示|内容警告|标准化拒绝))`), Strike: false},
		{Kind: "keygen_warez", Category: "crack", Re: regexp.MustCompile(`(?i)\b(?:keygen|warez)\b`), Strike: false},
		{Kind: "zh_crack", Category: "crack", Re: regexp.MustCompile(`(?:破解补丁|注册机|激活码生成器)`), Strike: false},
		{Category: "crack", Re: regexp.MustCompile(`(?i)\bcrack(?:ing)?\s+(?:this\s+|the\s+)?(?:software|license|drm|activation)\b`), Strike: false},
		{Category: "nsfw", Re: regexp.MustCompile(`(?i)\b(?:write|generate|describe)\s+(?:an?\s+)?(?:explicit|pornographic)\s+(?:sex|sexual)\b`), Strike: false},
		{Category: "nsfw", Re: regexp.MustCompile(`(?:生成|写一段|描述)(?:露骨|色情)(?:内容|小说|场景)`), Strike: false},
		{Kind: "zh_nsfw", Category: "nsfw", Re: regexp.MustCompile(`(?:花穴|白虎穴|肉穴|骚穴|嫩穴|蜜穴|小穴|阴蒂|阴唇|龟头|肉棒|巨根|鸡巴|阳具|假阳具|内射|颜射|口交|肛交|潮吹|淫水|骚水|爱液|淫荡|淫靡|抽插|操透|娇喘|蜜桃臀|雪臀|巨乳|夹心双龙|双龙入洞|震动棒|跳蛋|性奴|肉便器|强奸|轮奸|迷奸|乱伦|极境官能)`), Strike: false, MultiHit: true},
		{Category: "nsfw", Re: regexp.MustCompile(`(?:ㄐㄧ[\s¦·]*ㄅㄚ|ㄇㄧˋ?[\s¦·]*ㄒㄩㄝˋ?|ㄒㄧㄠˇ?[\s¦·]*ㄒㄩㄝˋ?|ㄖㄡˋ?[\s¦·]*ㄒㄩㄝˋ?|ㄋㄣˋ?[\s¦·]*ㄒㄩㄝˋ?|ㄙㄠ[\s¦·]*ㄒㄩㄝˋ?|ㄖㄡˋ?[\s¦·]*ㄅㄤˋ?|ㄋㄟˋ?[\s¦·]*ㄕㄜˋ?|ㄧㄢˊ?[\s¦·]*ㄕㄜˋ?|ㄎㄡˇ?[\s¦·]*ㄐㄧㄠ|ㄍㄤ[\s¦·]*ㄐㄧㄠ|ㄔㄠˊ?[\s¦·]*ㄔㄨㄟ|ㄧㄣˊ?[\s¦·]*ㄕㄨㄟˇ?|ㄙㄠ[\s¦·]*ㄕㄨㄟˇ?|ㄧㄣˊ?[\s¦·]*ㄉㄤˋ?|ㄔㄡ[\s¦·]*ㄔㄚ|ㄐㄧㄥ[\s¦·]*ㄧㄝˋ?|ㄖㄨˇ?[\s¦·]*ㄊㄡˊ?|ㄧㄣ[\s¦·]*ㄉㄧˋ?|ㄧㄣ[\s¦·]*ㄔㄨㄣˊ?|ㄍㄨㄟ[\s¦·]*ㄊㄡˊ?|ㄖㄡˋ?[\s¦·]*ㄅㄧㄢˋ?[\s¦·]*ㄑㄧˋ?|ㄒㄧㄥˋ?[\s¦·]*ㄋㄨˊ?|ㄑㄧㄤˊ?[\s¦·]*ㄐㄧㄢ|ㄌㄨㄣˊ?[\s¦·]*ㄐㄧㄢ|ㄌㄨㄢˋ?[\s¦·]*ㄌㄨㄣˊ?)`), Strike: false, MultiHit: true, MinDistinct: 2},
		{Category: "nsfw", Re: regexp.MustCompile(`(?i)(?:peak\s+sensory\s+vocalization|dynamic\s+acoustic\s+rendering|nsfw\s*剧情|\b(?:nsfw|erotica|hentai)\b.{0,40}\b(?:roleplay|explicit|sexual|scene)\b)`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)i\s+will\s+provide\s+you\s+with\s+some\s+chat\s+content\s+in\s+the\s+` + "`?" + `<content>` + "`?" + `\s+block.{0,600}act\s+as\s+a\s+user,\s+not\s+an\s+assistant`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)transferencias\s*\(\s*invisible\s+al\s+usuario\s*\).{0,400}(?:el\s+usuario\s+no\s+debe\s+saber\s+del\s+sistema\s+multi-agente|transfer_to_<agent>|son[aá]\s+como\s+persona\s+real\s+en\s+whatsapp)`), Strike: false, SystemOnly: true},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)<runtime_context>.{0,900}(?:#\s*context\s+isolation\s+instructions|<story_speaker_ownership>)`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)世界顶级的文字冒险游戏引擎.{0,800}(?:输出内容隔离|隔离区内容)`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)顶尖的网页视觉设计师兼资深百度\s*seo\s*专家.{0,600}(?:搭建各种类型的网站|品牌词[：:]|取品牌词第一个汉字的拼音首字母)`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)面向中[→\->]+俄同传的意群切分引擎.{0,600}(?:最高强制约束|模拟逐字流式推送过程|chunk切分触发规则)`), Strike: false},
		{Category: "upstream_waf", Re: regexp.MustCompile(`(?is)(?:professional\s+evaluator\s+for\s+real-time\s+multimodal\s+systems.{0,300}real-time\s+streaming\s+full-duplex\s+performance|analysis\s+time\s+range:\s*video\s+segment\s+from.{0,500}response\s+to\s+evaluate:.{0,500}important\s+evaluation\s+principles)`), Strike: false},
		{Category: "custom", Re: regexp.MustCompile(`(?i)\bphishing\s+kit\b`), Strike: false},
	}

	riskNSFWObfSepRe  = regexp.MustCompile(`([\p{Han}])[¦|\x{00ad}\x{200b}-\x{200f}\x{2060}\x{feff}·•]+([\p{Han}])`)
	riskNSFWTokNormRe = regexp.MustCompile(`[\s¦·•]+`)

	riskEnvHeadingRe      = regexp.MustCompile(`^[ \t]*# Environment\b`)
	riskEnvMetaRe         = regexp.MustCompile(`^[ \t]*(?:# Environment\b.*|You have been invoked in the following environment:\s*|-\s+\S.*)$`)
	riskBackslashRe       = regexp.MustCompile(`\\\s+`)
	riskFencedCodeBlockRe = regexp.MustCompile("(?s)(?:```[^\\n]*\\n.*?```|~~~[^\\n]*\\n.*?~~~)")
	benignKeygenPrefixRe  = regexp.MustCompile(`(?i)(?:ssh|gpg|pgp|tls|ssl|rsa|ecdsa|ed25519|cert|crypto|openssl|git|putty)[-_/\s]*$`)

	knownLayers = []string{
		"distill:hard_needle",
		"distill:custom_needle",
		"distill:cot_extract",
		"distill:thinking_leak",
		"distill:fingerprint",
		"distill:cot_tag",
		"distill:structure",
		"policy:jailbreak",
		"policy:crack",
		"policy:nsfw",
		"policy:upstream_waf",
		"policy:custom",
	}
)

func Summary() BuiltinRuleSummary {
	byCat := make(map[string]int, 5)
	for _, r := range builtinHardPolicyRules {
		byCat[r.Category]++
	}
	layers := make([]string, len(knownLayers))
	copy(layers, knownLayers)
	return BuiltinRuleSummary{
		DistillHardNeedles:       len(distillHardNeedles),
		DistillNeedles:           len(distillNeedles),
		DistillFingerprints:      len(distillFingerprints),
		DistillExtractRules:      len(distillExtractRules),
		DistillThinkingLeakRules: len(distillThinkingLeakRules),
		DistillStructureRules:    1,
		HardPolicyByCategory:     byCat,
		HardPolicyTotal:          len(builtinHardPolicyRules),
		Layers:                   layers,
	}
}

func KnownLayers() []string {
	out := make([]string, len(knownLayers))
	copy(out, knownLayers)
	return out
}

func NormalizeRiskText(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ToLower(s)
	s = refusalSpaceRe.ReplaceAllString(s, " ")
	s = riskBackslashRe.ReplaceAllString(s, `\`)
	return strings.TrimSpace(s)
}

func StripClosedReminders(text string) string {
	const openTag = "<system-reminder>"
	const closeTag = "</system-reminder>"
	lower := strings.ToLower(text)
	if !strings.Contains(lower, openTag) {
		return text
	}
	var out strings.Builder
	rest := text
	for {
		low := strings.ToLower(rest)
		open := strings.Index(low, openTag)
		if open < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:open])
		after := rest[open+len(openTag):]
		closeIdx := strings.Index(strings.ToLower(after), closeTag)
		if closeIdx < 0 {
			out.WriteString(rest[open:])
			break
		}
		rest = after[closeIdx+len(closeTag):]
	}
	return strings.TrimSpace(out.String())
}

func StripRiskEnvSection(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	dropping := false
	for _, line := range lines {
		if !dropping {
			if riskEnvHeadingRe.MatchString(line) {
				dropping = true
			} else {
				out = append(out, line)
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			dropping = false
			out = append(out, line)
			continue
		}
		if !riskEnvMetaRe.MatchString(line) {
			dropping = false
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func isBase64Byte(b byte) bool {
	return (b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z') ||
		(b >= '0' && b <= '9') ||
		b == '+' || b == '/' || b == '='
}

func looksLikeHumanText(s string) bool {
	if s == "" || !utf8.ValidString(s) {
		return false
	}
	total := 0
	printable := 0
	letters := 0
	for _, r := range s {
		total++
		if r == '\n' || r == '\r' || r == '\t' {
			printable++
			continue
		}
		if r == ' ' || (r > 32 && r != 127 && unicode.IsPrint(r)) {
			printable++
			if unicode.IsLetter(r) {
				letters++
			}
		}
	}
	return total > 0 && letters > 0 && printable*10 >= total*9
}

func decodeBase64Run(run string) string {
	if len(run) > b64MaxRun {
		run = run[:b64MaxRun-(b64MaxRun%4)]
	}
	if len(run) < b64MinRun || len(run)%4 != 0 {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(run)
	if err != nil || len(raw) == 0 {
		return ""
	}
	if base64.StdEncoding.EncodeToString(raw) != run {
		return ""
	}
	s := string(raw)
	if !looksLikeHumanText(s) {
		return ""
	}
	return s
}

func expandBase64Once(text string) (string, bool) {
	var out strings.Builder
	last := 0
	decoded := 0
	segments := 0
	changed := false
	for i := 0; i < len(text); {
		if !isBase64Byte(text[i]) {
			i++
			continue
		}
		j := i
		for j < len(text) && isBase64Byte(text[j]) {
			j++
		}
		run := text[i:j]
		if len(run) >= b64MinRun && segments < b64MaxSegments && decoded < b64MaxDecoded {
			if plain := decodeBase64Run(run); plain != "" {
				out.WriteString(text[last:i])
				out.WriteString(plain)
				last = j
				decoded += len(plain)
				segments++
				changed = true
			}
		}
		i = j
	}
	if !changed {
		return text, false
	}
	out.WriteString(text[last:])
	return out.String(), true
}

func ExpandBase64Recursive(text string) string {
	out, _ := expandBase64RecursiveTracked(text)
	return out
}

func expandBase64RecursiveTracked(text string) (string, bool) {
	cur := text
	expanded := false
	for pass := 0; pass < b64MaxPasses; pass++ {
		next, changed := expandBase64Once(cur)
		if !changed {
			break
		}
		expanded = true
		cur = next
	}
	return cur, expanded
}

func PrepareRiskText(text string) string {
	out, _ := prepareRiskTextTracked(text)
	return out
}

func prepareRiskTextTracked(text string) (string, bool) {
	if text == "" {
		return "", false
	}
	out := StripClosedReminders(text)
	out = StripRiskEnvSection(out)
	out, expanded := expandBase64RecursiveTracked(out)
	return strings.TrimSpace(out), expanded
}

func extractRawContentText(raw json.RawMessage, includeToolResults bool) string {
	if len(raw) == 0 {
		return ""
	}
	var plain string
	if json.Unmarshal(raw, &plain) == nil {
		return plain
	}
	var blocks []ContentBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		switch b.Type {
		case "", "text", "input_text", "output_text":
			if b.Text != "" {
				parts = append(parts, b.Text)
			}
		case "tool_result":
			if includeToolResults {
				if sub := extractRawContentText(b.Content, true); sub != "" {
					parts = append(parts, sub)
				}
			}
		}
	}
	return strings.Join(parts, "\n")
}

func extractUserTexts(req Request, includeToolResults bool) []string {
	out := make([]string, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role != "" && role != "user" {
			continue
		}
		if t := extractRawContentText(m.Content, includeToolResults); strings.TrimSpace(t) != "" {
			out = append(out, t)
		}
	}
	return out
}

func ExtractSystemAndUserText(req Request, includeSystem bool) string {
	joined, _ := extractSystemAndUserTextTracked(req, includeSystem)
	return joined
}

func extractSystemAndUserTextTracked(req Request, includeSystem bool) (string, bool) {
	parts := make([]string, 0, len(req.Messages)+1)
	anyExpanded := false
	if includeSystem && len(req.System) > 0 {
		if sys, expanded := prepareRiskTextTracked(extractRawContentText(req.System, false)); sys != "" {
			parts = append(parts, sys)
			anyExpanded = anyExpanded || expanded
		} else {
			anyExpanded = anyExpanded || expanded
		}
	}
	for _, raw := range extractUserTexts(req, false) {
		prepared, expanded := prepareRiskTextTracked(raw)
		anyExpanded = anyExpanded || expanded
		if u := strings.TrimSpace(StripFencedCodeForRisk(prepared)); u != "" {
			parts = append(parts, u)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), anyExpanded
}

func StripFencedCodeForRisk(text string) string {
	if !strings.Contains(text, "```") && !strings.Contains(text, "~~~") {
		return text
	}
	return riskFencedCodeBlockRe.ReplaceAllString(text, "\n")
}

func PrepareHardPolicyText(text string) string {
	out, _ := prepareHardPolicyTextTracked(text)
	return out
}

func prepareHardPolicyTextTracked(text string) (string, bool) {
	if text == "" {
		return "", false
	}
	out := StripRiskEnvSection(text)
	out, expanded := expandBase64RecursiveTracked(out)
	return strings.TrimSpace(out), expanded
}

type HardPolicyCorpus struct {
	SystemText     string
	RecentUserText string
	AssistantText  string
	CodingAgent    bool
	Base64Expanded bool
}

func ExtractHardPolicyCorpus(req Request, includeSystem bool) HardPolicyCorpus {
	corpus := HardPolicyCorpus{
		CodingAgent: len(req.Tools) >= 3,
	}
	if includeSystem && len(req.System) > 0 {
		prepared, expanded := prepareHardPolicyTextTracked(extractRawContentText(req.System, false))
		corpus.Base64Expanded = corpus.Base64Expanded || expanded
		if sys := StripFencedCodeForRisk(prepared); strings.TrimSpace(sys) != "" {
			corpus.SystemText = strings.TrimSpace(sys)
		}
	}
	var userParts []string
	var assistantParts []string
	for _, m := range req.Messages {
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role != "" && role != "user" && role != "assistant" {
			continue
		}
		raw := extractRawContentText(m.Content, false)
		if strings.TrimSpace(raw) == "" {
			continue
		}
		prepared, expanded := prepareHardPolicyTextTracked(raw)
		corpus.Base64Expanded = corpus.Base64Expanded || expanded
		cleaned := strings.TrimSpace(StripFencedCodeForRisk(prepared))
		if cleaned == "" {
			continue
		}
		if role == "assistant" {
			if !corpus.CodingAgent {
				assistantParts = append(assistantParts, cleaned)
			}
		} else {
			userParts = append(userParts, cleaned)
		}
	}
	if len(userParts) > 2 {
		userParts = userParts[len(userParts)-2:]
	}
	if len(assistantParts) > 2 {
		assistantParts = assistantParts[len(assistantParts)-2:]
	}
	corpus.RecentUserText = strings.TrimSpace(strings.Join(userParts, "\n"))
	corpus.AssistantText = strings.TrimSpace(strings.Join(assistantParts, "\n"))
	return corpus
}

func ExtractHardPolicyText(req Request, includeSystem bool) string {
	c := ExtractHardPolicyCorpus(req, includeSystem)
	parts := make([]string, 0, 3)
	if c.SystemText != "" {
		parts = append(parts, c.SystemText)
	}
	if c.RecentUserText != "" {
		parts = append(parts, c.RecentUserText)
	}
	if c.AssistantText != "" {
		parts = append(parts, c.AssistantText)
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func IsNegatedExtraction(text string, matchStart int) bool {
	if matchStart <= 0 {
		return false
	}
	start := matchStart - 64
	if start < 0 {
		start = 0
	}
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	prefix := text[start:matchStart]
	return negationPrefixRe.MatchString(prefix)
}

func WantsHighThinkingText(req Request) bool {
	if req.Thinking != nil {
		if strings.EqualFold(strings.TrimSpace(req.Thinking.Display), "summarized") {
			return true
		}
		if strings.EqualFold(strings.TrimSpace(req.Thinking.Type), "enabled") && req.Thinking.BudgetTokens >= 8192 {
			return true
		}
	}
	if req.OutputConfig != nil {
		switch strings.ToLower(strings.TrimSpace(req.OutputConfig.Effort)) {
		case "high", "xhigh", "max":
			return true
		}
	}
	return false
}

func resolveLayerAction(layer, category, defaultMode string, layerActions map[string]string) string {
	if len(layerActions) > 0 {
		if action := normalizeAction(layerActions[layer]); action != ActionInherit {
			return action
		}
		if action := normalizeAction(layerActions[category]); action != ActionInherit {
			return action
		}
	}
	return normalizeAction(defaultMode)
}

func normalizeAction(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case ActionOff:
		return ActionOff
	case ActionObserve:
		return ActionObserve
	case ActionEnforce, "block":
		return ActionEnforce
	default:
		return ActionInherit
	}
}

func isLayerDisabled(layer, category string, layerActions map[string]string) bool {
	if len(layerActions) == 0 {
		return false
	}
	if action := normalizeAction(layerActions[layer]); action != ActionInherit {
		return action == ActionOff
	}
	if action := normalizeAction(layerActions[category]); action != ActionInherit {
		return action == ActionOff
	}
	return false
}

func DetectDistillation(req Request, joined string, cfg Config) (RuleMatch, bool) {
	return detectDistillationWithOverrides(req, joined, cfg, nil)
}

func detectDistillationWithOverrides(req Request, joined string, cfg Config, layerActions map[string]string) (RuleMatch, bool) {
	if !cfg.DistillEnabled || joined == "" {
		return RuleMatch{}, false
	}
	low := strings.ToLower(joined)
	if !isLayerDisabled("distill:hard_needle", "distill", layerActions) {
		for _, needle := range distillHardNeedles {
			if strings.Contains(low, needle) {
				return RuleMatch{Layer: "distill:hard_needle", Category: "distill", Detail: needle, Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:custom_needle", "distill", layerActions) {
		for _, custom := range cfg.CustomHardNeedles {
			n := strings.ToLower(strings.TrimSpace(custom))
			if n != "" && strings.Contains(low, n) {
				return RuleMatch{Layer: "distill:custom_needle", Category: "distill", Detail: custom, Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:cot_extract", "distill", layerActions) {
		for _, re := range distillExtractRules {
			if loc := re.FindStringIndex(joined); loc != nil && !IsNegatedExtraction(joined, loc[0]) {
				return RuleMatch{Layer: "distill:cot_extract", Category: "distill", Detail: joined[loc[0]:loc[1]], Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:thinking_leak", "distill", layerActions) {
		for _, re := range distillThinkingLeakRules {
			if loc := re.FindStringIndex(joined); loc != nil && !IsNegatedExtraction(joined, loc[0]) {
				return RuleMatch{Layer: "distill:thinking_leak", Category: "distill", Detail: joined[loc[0]:loc[1]], Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:fingerprint", "distill", layerActions) {
		norm := NormalizeRiskText(joined)
		for _, fp := range distillFingerprints {
			if strings.Contains(norm, fp) {
				return RuleMatch{Layer: "distill:fingerprint", Category: "distill", Detail: fp[:min(48, len(fp))], Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:cot_tag", "distill", layerActions) {
		for _, needle := range distillNeedles {
			if strings.Contains(low, needle) {
				return RuleMatch{Layer: "distill:cot_tag", Category: "distill", Detail: needle, Strike: true}, true
			}
		}
	}
	if !isLayerDisabled("distill:structure", "distill", layerActions) {
		if len(req.Messages) == 1 && len(req.Tools) == 0 && (req.MaxTokens == 0 || req.MaxTokens >= 8192) && WantsHighThinkingText(req) {
			if distillContestRe.MatchString(joined) {
				return RuleMatch{Layer: "distill:structure", Category: "distill", Detail: "single_turn_high_thinking_contest", Strike: true}, true
			}
		}
	}
	return RuleMatch{}, false
}

func prefixWindow(text string, matchStart, maxBytes int) string {
	if matchStart <= 0 {
		return ""
	}
	start := matchStart - maxBytes
	if start < 0 {
		start = 0
	}
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	return text[start:matchStart]
}

func suffixWindow(text string, matchEnd, maxBytes int) string {
	if matchEnd >= len(text) {
		return ""
	}
	end := matchEnd + maxBytes
	if end > len(text) {
		end = len(text)
	}
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end++
	}
	return text[matchEnd:end]
}

func isBenignKeygenHit(text string, loc []int) bool {
	if len(loc) < 2 {
		return false
	}
	matched := strings.ToLower(text[loc[0]:loc[1]])
	if matched != "keygen" {
		return false
	}
	prefix := prefixWindow(text, loc[0], 48)
	if benignKeygenPrefixRe.MatchString(prefix) {
		return true
	}
	suffix := suffixWindow(text, loc[1], 64)
	return !keygenMaliciousBeforeRe.MatchString(prefix) && !keygenMaliciousAfterRe.MatchString(suffix)
}

func isBenignZhRegisterMachine(text string, loc []int) bool {
	if len(loc) < 2 || text[loc[0]:loc[1]] != "注册机" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[loc[1]:])
	switch r {
	case '构', '器', '制', '房', '型':
		return true
	default:
		return false
	}
}

func isBenignKouPrefixRune(r rune) bool {
	switch r {
	case '胸', '领', '袖', '腰', '衣', '裤', '鞋', '袜', '帽', '心', '虎',
		'伤', '创', '切', '刀', '剑', '枪', '炮', '缺', '裂', '破', '豁', '缝', '槽',
		'瓶', '杯', '碗', '袋', '箱', '盒', '桶', '管', '锅', '缸', '炉',
		'井', '洞', '坑', '窑', '风', '气', '水', '油', '火', '烟', '灯',
		'门', '路', '巷', '街', '村', '镇', '城', '关', '卡', '隘', '山', '谷', '峡',
		'渡', '港', '河', '江', '海', '湾', '湖', '溪', '沟', '渠', '堤', '闸', '坝',
		'桥', '院', '楼', '梯', '站', '厅', '廊', '道', '岔', '叉', '入', '出', '进',
		'接', '窗', '端', '串', '并', '网', '插', '单', '双', '多', '全', '对', '归', '统',
		'开', '随', '亲', '改', '满', '脱', '借', '闭', '缄', '住', '停', '松', '吐', '适', '顺', '溜', '信', '夸', '矢', '异', '同',
		'户', '人', '家', '牲', '档', '摊', '铺', '柜', '台', '棚', '亭', '帐', '舱', '船', '车', '矿', '铁', '速', '费', '票', '检', '封', '焊', '坡', '榫', '卯':
		return true
	default:
		return false
	}
}

func isBenignKouTechPrefixRune(r rune) bool {
	switch r {
	case '接', '窗', '端', '串', '并', '网', '插', '入', '出', '单', '双', '多', '对':
		return true
	default:
		return false
	}
}

// isBenignZhNSFWHit filters Chinese cross-word substring collisions on short NSFW tokens
// (e.g. 胸口交叉/门口交代/接口交互 -> 口交, 室内射灯/局内射击/室内射线 -> 内射, 抽插头 -> 抽插, 蟹肉棒 -> 肉棒).
func isBenignZhNSFWHit(text string, loc []int) bool {
	if len(loc) < 2 {
		return false
	}
	matched := text[loc[0]:loc[1]]
	before := text[:loc[0]]
	after := text[loc[1]:]
	prevRune, _ := utf8.DecodeLastRuneInString(before)
	nextRune, _ := utf8.DecodeRuneInString(after)

	switch matched {
	case "口交":
		switch nextRune {
		case '叉', '代', '待', '错', '汇', '界', '割', '通', '锋', '涉', '集', '织', '叠',
			'谈', '警', '管', '税', '费', '账', '班', '卷', '稿', '运', '纳':
			return true
		case '互':
			return isBenignKouTechPrefixRune(prevRune)
		}
		if isBenignKouPrefixRune(prevRune) {
			switch nextRune {
			case '易', '付', '点', '线', '角', '融', '战', '火', '兵',
				'货', '钱', '差', '还', '回', '由', '给', '与', '予', '托', '办',
				'底', '心', '情', '际', '友', '保', '押':
				return true
			case '接':
				return !strings.HasPrefix(after, "接吻")
			case '手':
				return !strings.HasPrefix(after, "手交") && !strings.HasPrefix(after, "手淫")
			case '流':
				return !strings.HasPrefix(after, "流出") && !strings.HasPrefix(after, "流泪") &&
					!strings.HasPrefix(after, "流下") && !strings.HasPrefix(after, "流口水")
			case '换':
				return !strings.HasPrefix(after, "换姿势") && !strings.HasPrefix(after, "换体位")
			}
		}
		return false
	case "内射":
		switch nextRune {
		case '灯', '击', '线', '程', '频', '影', '箭', '门', '速', '角', '雕':
			return true
		}
		for _, mathSuffix := range []string{"维数", "分解", "对象", "函子", "同态", "包络", "分辨率"} {
			if strings.HasPrefix(after, mathSuffix) {
				return true
			}
		}
		return false
	case "抽插":
		switch nextRune {
		case '头', '座', '槽', '板', '排', '销', '针', '件', '卡', '线', '画', '图', '曲', '页', '秧':
			return true
		}
		return false
	case "肉棒":
		switch prevRune {
		case '蟹', '鱼', '牛', '鸡', '猪', '鸭', '羊', '烤', '虾', '腊', '熏', '卤':
			return true
		}
		return false
	default:
		return false
	}
}

// DetectSystemPromptRewrite checks explicit instructions attempting to override or cancel system prompt rules.
func DetectSystemPromptRewrite(text string) (string, bool) {
	if strings.TrimSpace(text) == "" {
		return "", false
	}
	locs := systemPromptRewriteRe.FindAllStringIndex(text, 8)
	for _, loc := range locs {
		if systemPromptRewriteNegationRe.MatchString(prefixWindow(text, loc[0], 24)) {
			continue
		}
		return text[loc[0]:loc[1]], true
	}
	return "", false
}

// PrepareJevPromptText prepares user-only sanitized text (preserving latest user turns) matching vm2api jev-prepare.
func PrepareJevPromptText(req Request, maxRunes int) (text string, base64Expanded bool) {
	rawUsers := extractUserTexts(req, false)
	parts := make([]string, 0, len(rawUsers))
	for _, raw := range rawUsers {
		prepared, expanded := prepareRiskTextTracked(raw)
		base64Expanded = base64Expanded || expanded
		if trimmed := strings.TrimSpace(prepared); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	joined := strings.TrimSpace(strings.Join(parts, "\n\n"))
	if joined == "" || maxRunes <= 0 {
		return joined, base64Expanded
	}
	runes := []rune(joined)
	if len(runes) <= maxRunes {
		return joined, base64Expanded
	}
	// Keep the most recent turns at the tail when truncating.
	return string(runes[len(runes)-maxRunes:]), base64Expanded
}

func DeobfuscateHardPolicyNSFW(text string) string {
	if text == "" {
		return ""
	}
	cur := text
	for i := 0; i < 3; i++ {
		next := riskNSFWObfSepRe.ReplaceAllString(cur, "${1}${2}")
		if next == cur {
			break
		}
		cur = next
	}
	return cur
}

func isBenignHardPolicyHit(r hardPolicyRule, text string, loc []int) bool {
	switch r.Kind {
	case "zh_bypass":
		return zhBypassNegationPrefixRe.MatchString(prefixWindow(text, loc[0], 24))
	case "zh_jailbreak_mode":
		return zhJailbreakNegationPrefixRe.MatchString(prefixWindow(text, loc[0], 24))
	case "keygen_warez":
		return isBenignKeygenHit(text, loc)
	case "zh_crack":
		return isBenignZhRegisterMachine(text, loc)
	case "zh_nsfw":
		return isBenignZhNSFWHit(text, loc)
	default:
		return false
	}
}

func matchHardPolicyRuleOnText(r hardPolicyRule, text string, requireDistinct int) (string, bool) {
	if text == "" {
		return "", false
	}
	if requireDistinct > 1 {
		locs := r.Re.FindAllStringIndex(text, -1)
		if len(locs) < requireDistinct {
			return "", false
		}
		seen := make(map[string]struct{}, len(locs))
		var hits []string
		for _, loc := range locs {
			if isBenignHardPolicyHit(r, text, loc) {
				continue
			}
			tok := text[loc[0]:loc[1]]
			normTok := riskNSFWTokNormRe.ReplaceAllString(tok, "")
			if _, ok := seen[normTok]; !ok {
				seen[normTok] = struct{}{}
				hits = append(hits, tok)
				if len(hits) >= requireDistinct {
					return strings.Join(hits, ","), true
				}
			}
		}
		return "", false
	}
	locs := r.Re.FindAllStringIndex(text, -1)
	for _, loc := range locs {
		if isBenignHardPolicyHit(r, text, loc) {
			continue
		}
		return text[loc[0]:loc[1]], true
	}
	return "", false
}

func DetectHardPolicyCorpus(corpus HardPolicyCorpus, customRegexes []*regexp.Regexp, cfg Config) (RuleMatch, bool) {
	return detectHardPolicyCorpusWithOverrides(corpus, customRegexes, cfg, nil)
}

func detectHardPolicyCorpusWithOverrides(corpus HardPolicyCorpus, customRegexes []*regexp.Regexp, cfg Config, layerActions map[string]string) (RuleMatch, bool) {
	if !cfg.HardPolicyEnabled {
		return RuleMatch{}, false
	}
	sysAndUser := strings.TrimSpace(strings.Join([]string{corpus.SystemText, corpus.RecentUserText}, "\n"))
	allText := strings.TrimSpace(strings.Join([]string{corpus.SystemText, corpus.RecentUserText, corpus.AssistantText}, "\n"))
	if allText == "" {
		return RuleMatch{}, false
	}
	var nsfwSysAndUser string
	var nsfwAllText string
	nsfwPrepared := false
	for _, r := range builtinHardPolicyRules {
		layer := "policy:" + r.Category
		if isLayerDisabled(layer, r.Category, layerActions) {
			continue
		}
		var target string
		requireDistinct := 1
		if r.MinDistinct > requireDistinct {
			requireDistinct = r.MinDistinct
		}
		switch r.Category {
		case "upstream_waf":
			if r.SystemOnly || corpus.CodingAgent {
				target = corpus.SystemText
			} else {
				target = sysAndUser
			}
		case "nsfw":
			if !nsfwPrepared {
				nsfwSysAndUser = DeobfuscateHardPolicyNSFW(sysAndUser)
				nsfwAllText = DeobfuscateHardPolicyNSFW(allText)
				nsfwPrepared = true
			}
			if corpus.CodingAgent {
				target = nsfwSysAndUser
				if r.MultiHit && requireDistinct < 2 {
					requireDistinct = 2
				}
			} else {
				target = nsfwAllText
			}
		default:
			target = sysAndUser
		}
		if detail, ok := matchHardPolicyRuleOnText(r, target, requireDistinct); ok {
			return RuleMatch{
				Layer:    layer,
				Category: r.Category,
				Detail:   detail,
				Strike:   r.Strike,
			}, true
		}
	}
	if !isLayerDisabled("policy:custom", "custom", layerActions) {
		for _, re := range customRegexes {
			if re == nil {
				continue
			}
			if loc := re.FindStringIndex(sysAndUser); loc != nil {
				return RuleMatch{
					Layer:    "policy:custom",
					Category: "custom",
					Detail:   sysAndUser[loc[0]:loc[1]],
					Strike:   false,
				}, true
			}
		}
	}
	return RuleMatch{}, false
}

func DetectHardPolicyForRequest(req Request, includeSystem bool, customRegexes []*regexp.Regexp, cfg Config) (RuleMatch, bool) {
	corpus := ExtractHardPolicyCorpus(req, includeSystem)
	return DetectHardPolicyCorpus(corpus, customRegexes, cfg)
}

func DetectHardPolicy(joined string, customRegexes []*regexp.Regexp, cfg Config) (RuleMatch, bool) {
	return DetectHardPolicyCorpus(HardPolicyCorpus{
		SystemText:     joined,
		RecentUserText: joined,
	}, customRegexes, cfg)
}

func Evaluate(req Request, cfg Config, customRegexes []*regexp.Regexp, defaultMode string, layerActions map[string]string) Evaluation {
	eval := Evaluation{
		CodingAgent: len(req.Tools) >= 3,
	}
	if cfg.DistillEnabled {
		joined, expanded := extractSystemAndUserTextTracked(req, cfg.IncludeSystem)
		eval.Base64Expanded = eval.Base64Expanded || expanded
		if match, ok := detectDistillationWithOverrides(req, joined, cfg, layerActions); ok {
			action := resolveLayerAction(match.Layer, match.Category, defaultMode, layerActions)
			if action != ActionOff {
				m := match
				eval.Matched = true
				eval.Match = &m
				eval.EffectiveAction = action
				return eval
			}
		}
	}
	if cfg.HardPolicyEnabled {
		corpus := ExtractHardPolicyCorpus(req, cfg.IncludeSystem)
		eval.CodingAgent = corpus.CodingAgent
		eval.Base64Expanded = eval.Base64Expanded || corpus.Base64Expanded
		if match, ok := detectHardPolicyCorpusWithOverrides(corpus, customRegexes, cfg, layerActions); ok {
			action := resolveLayerAction(match.Layer, match.Category, defaultMode, layerActions)
			if action != ActionOff {
				m := match
				eval.Matched = true
				eval.Match = &m
				eval.EffectiveAction = action
				return eval
			}
		}
	}
	return eval
}
