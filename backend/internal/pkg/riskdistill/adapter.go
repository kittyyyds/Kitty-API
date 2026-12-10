package riskdistill

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	ProtocolAnthropicMessages     = "anthropic_messages"
	ProtocolOpenAIChat            = "openai_chat_completions"
	ProtocolOpenAIResponses       = "openai_responses"
	ProtocolOpenAIImages          = "openai_images"
	ProtocolGeminiGenerateContent = "gemini_generate_content"
	ProtocolPlainText             = "plain_text"
)

type openAIChatPayload struct {
	Messages            []openAIChatMessage `json:"messages"`
	Tools               []json.RawMessage   `json:"tools"`
	Functions           []json.RawMessage   `json:"functions"`
	MaxTokens           int                 `json:"max_tokens"`
	MaxCompletionTokens int                 `json:"max_completion_tokens"`
	ReasoningEffort     string              `json:"reasoning_effort"`
	Reasoning           *openAIReasoning    `json:"reasoning"`
	Thinking            *ThinkingConfig     `json:"thinking"`
	OutputConfig        *OutputConfig       `json:"output_config"`
}

type openAIChatMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type openAIReasoning struct {
	Effort string `json:"effort"`
}

type openAIResponsesPayload struct {
	Instructions    json.RawMessage   `json:"instructions"`
	Input           json.RawMessage   `json:"input"`
	Tools           []json.RawMessage `json:"tools"`
	MaxOutputTokens int               `json:"max_output_tokens"`
	Reasoning       *openAIReasoning  `json:"reasoning"`
	Thinking        *ThinkingConfig   `json:"thinking"`
	OutputConfig    *OutputConfig     `json:"output_config"`
}

type openAIResponseInputItem struct {
	Type    string          `json:"type"`
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
	Text    string          `json:"text"`
}

const (
	geminiMaxWrapperDepth           = 3
	geminiMaxInlineDataDecodedBytes = 512 * 1024
	geminiMaxStructuredTextBytes    = 64 * 1024
	geminiMaxStructuredDepth        = 8
)

type geminiPayload struct {
	SystemInstruction    json.RawMessage `json:"systemInstruction"`
	SystemInstructionSnk json.RawMessage `json:"system_instruction"`
	Contents             json.RawMessage `json:"contents"`
	Tools                json.RawMessage `json:"tools"`
	ToolConfig           json.RawMessage `json:"toolConfig"`
	ToolConfigSnk        json.RawMessage `json:"tool_config"`
	GenerationConfig     json.RawMessage `json:"generationConfig"`
	GenerationConfigSnk  json.RawMessage `json:"generation_config"`
	Request              json.RawMessage `json:"request"`
	GenerateContentReq   json.RawMessage `json:"generateContentRequest"`
	GenerateContentReqSk json.RawMessage `json:"generate_content_request"`
}

type geminiContentRaw struct {
	Role  string          `json:"role"`
	Parts json.RawMessage `json:"parts"`
}

type geminiPartRaw struct {
	Text                   json.RawMessage `json:"text"`
	InlineData             json.RawMessage `json:"inlineData"`
	InlineDataSnk          json.RawMessage `json:"inline_data"`
	FunctionCall           json.RawMessage `json:"functionCall"`
	FunctionCallSnk        json.RawMessage `json:"function_call"`
	FunctionResponse       json.RawMessage `json:"functionResponse"`
	FunctionResponseSnk    json.RawMessage `json:"function_response"`
	ExecutableCode         json.RawMessage `json:"executableCode"`
	ExecutableCodeSnk      json.RawMessage `json:"executable_code"`
	CodeExecutionResult    json.RawMessage `json:"codeExecutionResult"`
	CodeExecutionResultSnk json.RawMessage `json:"code_execution_result"`
}

type geminiInlineBlob struct {
	MimeType    string `json:"mimeType"`
	MimeTypeSnk string `json:"mime_type"`
	Data        string `json:"data"`
}

type geminiFunctionCallRaw struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type geminiFunctionResponseRaw struct {
	Name     string          `json:"name"`
	Response json.RawMessage `json:"response"`
	Parts    json.RawMessage `json:"parts"`
}

type geminiExecutableCodeRaw struct {
	Code string `json:"code"`
}

type geminiCodeExecutionResultRaw struct {
	Output string `json:"output"`
}

type geminiToolEntryRaw struct {
	FunctionDeclarations    json.RawMessage `json:"functionDeclarations"`
	FunctionDeclarationsSnk json.RawMessage `json:"function_declarations"`
}

type geminiToolConfigRaw struct {
	FunctionCallingConfig    json.RawMessage `json:"functionCallingConfig"`
	FunctionCallingConfigSnk json.RawMessage `json:"function_calling_config"`
}

type geminiFunctionCallingConfigRaw struct {
	Mode json.RawMessage `json:"mode"`
}

type geminiGenConfigRaw struct {
	MaxOutputTokens    json.RawMessage `json:"maxOutputTokens"`
	MaxOutputTokensSnk json.RawMessage `json:"max_output_tokens"`
	ThinkingConfig     json.RawMessage `json:"thinkingConfig"`
	ThinkingConfigSnk  json.RawMessage `json:"thinking_config"`
}

type geminiThinkingConfigRaw struct {
	IncludeThoughts    json.RawMessage `json:"includeThoughts"`
	IncludeThoughtsSnk json.RawMessage `json:"include_thoughts"`
	ThinkingBudget     json.RawMessage `json:"thinkingBudget"`
	ThinkingBudgetSnk  json.RawMessage `json:"thinking_budget"`
	ThinkingLevel      json.RawMessage `json:"thinkingLevel"`
	ThinkingLevelSnk   json.RawMessage `json:"thinking_level"`
}

type genericPromptPayload struct {
	Prompt string `json:"prompt"`
	Input  string `json:"input"`
	Text   string `json:"text"`
	Query  string `json:"query"`
}

// ParseRequestBody converts raw gateway request bytes from Anthropic, OpenAI
// Chat Completions, OpenAI Responses, or generic prompt endpoints into a
// protocol-agnostic Request without dropping structural fields.
func ParseRequestBody(protocol string, body []byte) (Request, bool) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return Request{}, false
	}
	proto := strings.ToLower(strings.TrimSpace(protocol))
	if proto == ProtocolPlainText || trimmed[0] != '{' {
		return plainTextRequest(string(trimmed)), true
	}

	switch proto {
	case ProtocolAnthropicMessages:
		if req, ok := parseAnthropic(trimmed); ok {
			return req, true
		}
	case ProtocolOpenAIChat:
		if req, ok := parseOpenAIChat(trimmed); ok {
			return req, true
		}
	case ProtocolOpenAIResponses:
		if req, ok := parseOpenAIResponses(trimmed); ok {
			return req, true
		}
	case ProtocolGeminiGenerateContent, "gemini", "gemini_v1beta":
		if req, ok := parseGemini(trimmed); ok {
			return req, true
		}
	}

	// Protocol-agnostic fallback / auto-detection for composite, custom, or dry-run payloads.
	if req, ok := parseAnthropicOrChatAuto(trimmed); ok {
		return req, true
	}
	if req, ok := parseOpenAIResponses(trimmed); ok {
		return req, true
	}
	if req, ok := parseGemini(trimmed); ok {
		return req, true
	}
	if req, ok := parseGenericPrompt(trimmed); ok {
		return req, true
	}
	return Request{}, false
}

func plainTextRequest(text string) Request {
	raw, _ := json.Marshal(text)
	return Request{
		Messages: []Message{{Role: "user", Content: raw}},
	}
}

func parseAnthropic(body []byte) (Request, bool) {
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		return Request{}, false
	}
	if len(req.Messages) == 0 && len(req.System) == 0 {
		return Request{}, false
	}
	return req, true
}

func parseAnthropicOrChatAuto(body []byte) (Request, bool) {
	// If the payload carries Anthropic top-level system or thinking/output_config,
	// parse as Anthropic first while still folding any system/developer messages.
	var probe struct {
		System   json.RawMessage `json:"system"`
		Messages json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return Request{}, false
	}
	if len(probe.System) > 0 {
		if req, ok := parseAnthropic(body); ok {
			return req, true
		}
	}
	if len(probe.Messages) > 0 {
		if req, ok := parseOpenAIChat(body); ok {
			return req, true
		}
		if req, ok := parseAnthropic(body); ok {
			return req, true
		}
	}
	return Request{}, false
}

func parseOpenAIChat(body []byte) (Request, bool) {
	var p openAIChatPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Request{}, false
	}
	if len(p.Messages) == 0 {
		return Request{}, false
	}
	var sysParts []string
	msgs := make([]Message, 0, len(p.Messages))
	for _, m := range p.Messages {
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role == "system" || role == "developer" {
			if txt := extractRawContentText(m.Content, false); strings.TrimSpace(txt) != "" {
				sysParts = append(sysParts, txt)
			}
			continue
		}
		msgs = append(msgs, Message{Role: role, Content: m.Content})
	}
	var sysRaw json.RawMessage
	if len(sysParts) > 0 {
		sysRaw, _ = json.Marshal(strings.Join(sysParts, "\n"))
	}
	tools := p.Tools
	if len(tools) == 0 && len(p.Functions) > 0 {
		tools = p.Functions
	}
	maxTokens := p.MaxCompletionTokens
	if maxTokens <= 0 {
		maxTokens = p.MaxTokens
	}
	outputCfg := p.OutputConfig
	if outputCfg == nil {
		effort := strings.TrimSpace(p.ReasoningEffort)
		if effort == "" && p.Reasoning != nil {
			effort = strings.TrimSpace(p.Reasoning.Effort)
		}
		if effort != "" {
			outputCfg = &OutputConfig{Effort: effort}
		}
	}
	return Request{
		System:       sysRaw,
		Messages:     msgs,
		Tools:        tools,
		MaxTokens:    maxTokens,
		Thinking:     p.Thinking,
		OutputConfig: outputCfg,
	}, true
}

func parseOpenAIResponses(body []byte) (Request, bool) {
	var p openAIResponsesPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Request{}, false
	}
	if len(p.Input) == 0 && len(p.Instructions) == 0 {
		return Request{}, false
	}
	var sysParts []string
	if len(p.Instructions) > 0 {
		if txt := extractRawContentText(p.Instructions, false); strings.TrimSpace(txt) != "" {
			sysParts = append(sysParts, txt)
		}
	}
	msgs := make([]Message, 0)
	if len(p.Input) > 0 {
		var plain string
		if json.Unmarshal(p.Input, &plain) == nil {
			if strings.TrimSpace(plain) != "" {
				raw, _ := json.Marshal(plain)
				msgs = append(msgs, Message{Role: "user", Content: raw})
			}
		} else {
			var items []openAIResponseInputItem
			if json.Unmarshal(p.Input, &items) == nil {
				for _, item := range items {
					role := strings.ToLower(strings.TrimSpace(item.Role))
					content := item.Content
					if len(content) == 0 && strings.TrimSpace(item.Text) != "" {
						content, _ = json.Marshal(item.Text)
					}
					if len(content) == 0 {
						continue
					}
					if role == "system" || role == "developer" {
						if txt := extractRawContentText(content, false); strings.TrimSpace(txt) != "" {
							sysParts = append(sysParts, txt)
						}
						continue
					}
					if role == "" {
						if item.Type == "message" || item.Type == "input_text" || item.Type == "" {
							role = "user"
						} else {
							continue
						}
					}
					msgs = append(msgs, Message{Role: role, Content: content})
				}
			}
		}
	}
	if len(msgs) == 0 && len(sysParts) == 0 {
		return Request{}, false
	}
	var sysRaw json.RawMessage
	if len(sysParts) > 0 {
		sysRaw, _ = json.Marshal(strings.Join(sysParts, "\n"))
	}
	outputCfg := p.OutputConfig
	if outputCfg == nil && p.Reasoning != nil && strings.TrimSpace(p.Reasoning.Effort) != "" {
		outputCfg = &OutputConfig{Effort: strings.TrimSpace(p.Reasoning.Effort)}
	}
	return Request{
		System:       sysRaw,
		Messages:     msgs,
		Tools:        p.Tools,
		MaxTokens:    p.MaxOutputTokens,
		Thinking:     p.Thinking,
		OutputConfig: outputCfg,
	}, true
}

type geminiTurn struct {
	role             string
	primaryText      string
	functionRespText string
}

type geminiConfigAcc struct {
	maxTokens                   int
	thinkingLevel               string
	thinkingLevelRank           int
	hasDynamicThinking          bool
	maxPositiveBudget           int
	hasIncludeThoughtsUnbounded bool
}

type geminiParsedState struct {
	sysParts      []string
	seenSys       map[string]struct{}
	turns         []geminiTurn
	tools         []json.RawMessage
	seenToolNames map[string]struct{}
	toolsDisabled bool
	cfgAcc        geminiConfigAcc
}

func parseGemini(body []byte) (Request, bool) {
	state := &geminiParsedState{
		seenSys:       make(map[string]struct{}),
		seenToolNames: make(map[string]struct{}),
	}
	parseGeminiInto(body, 0, state)

	var tools []json.RawMessage
	if !state.toolsDisabled && len(state.tools) > 0 {
		tools = state.tools
	}
	codingAgent := len(tools) >= 3

	sysParts := append([]string(nil), state.sysParts...)
	msgs := make([]Message, 0, len(state.turns))
	for _, turn := range state.turns {
		parts := make([]string, 0, 2)
		if turn.primaryText != "" {
			parts = append(parts, turn.primaryText)
		}
		if !codingAgent && turn.functionRespText != "" {
			parts = append(parts, turn.functionRespText)
		}
		txt := strings.TrimSpace(strings.Join(parts, "\n"))
		if txt == "" {
			continue
		}
		role := strings.ToLower(strings.TrimSpace(turn.role))
		switch role {
		case "system", "developer":
			sysParts = append(sysParts, txt)
		case "model", "assistant":
			raw, _ := json.Marshal(txt)
			msgs = append(msgs, Message{Role: "assistant", Content: raw})
		default:
			// Covers "", "user", official Gemini "function", "tool", and unknown roles
			// so non-model turns can never be silently dropped.
			raw, _ := json.Marshal(txt)
			msgs = append(msgs, Message{Role: "user", Content: raw})
		}
	}

	if len(msgs) == 0 && len(sysParts) == 0 {
		return Request{}, false
	}

	var sysRaw json.RawMessage
	if len(sysParts) > 0 {
		sysRaw, _ = json.Marshal(strings.Join(sysParts, "\n"))
	}

	var thinking *ThinkingConfig
	var outputCfg *OutputConfig
	if state.cfgAcc.thinkingLevel != "" {
		outputCfg = &OutputConfig{Effort: state.cfgAcc.thinkingLevel}
	}
	if state.cfgAcc.hasDynamicThinking || state.cfgAcc.maxPositiveBudget > 0 || state.cfgAcc.hasIncludeThoughtsUnbounded {
		thinking = &ThinkingConfig{
			Type:         "enabled",
			BudgetTokens: state.cfgAcc.maxPositiveBudget,
		}
		if state.cfgAcc.hasDynamicThinking || state.cfgAcc.hasIncludeThoughtsUnbounded {
			thinking.Display = "summarized"
		}
	}

	return Request{
		System:       sysRaw,
		Messages:     msgs,
		Tools:        tools,
		MaxTokens:    state.cfgAcc.maxTokens,
		Thinking:     thinking,
		OutputConfig: outputCfg,
	}, true
}

func parseGeminiInto(body []byte, depth int, state *geminiParsedState) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return
	}
	var p geminiPayload
	if err := json.Unmarshal(trimmed, &p); err != nil {
		return
	}

	for _, rawSys := range []json.RawMessage{p.SystemInstruction, p.SystemInstructionSnk} {
		if txt := extractGeminiSystemText(rawSys); txt != "" {
			if _, exists := state.seenSys[txt]; !exists {
				state.seenSys[txt] = struct{}{}
				state.sysParts = append(state.sysParts, txt)
			}
		}
	}

	if turns := parseGeminiContents(p.Contents); len(turns) > 0 {
		state.turns = append(state.turns, turns...)
	}

	parseGeminiToolsInto(p.Tools, state)
	if geminiToolConfigDisablesFunctions(p.ToolConfig) || geminiToolConfigDisablesFunctions(p.ToolConfigSnk) {
		state.toolsDisabled = true
	}

	mergeGeminiGenConfig(p.GenerationConfig, &state.cfgAcc)
	mergeGeminiGenConfig(p.GenerationConfigSnk, &state.cfgAcc)

	if depth < geminiMaxWrapperDepth {
		for _, wrapped := range []json.RawMessage{p.Request, p.GenerateContentReq, p.GenerateContentReqSk} {
			w := bytes.TrimSpace(wrapped)
			if len(w) > 0 && !bytes.Equal(w, []byte("null")) {
				parseGeminiInto(w, depth+1, state)
			}
		}
	}
}

func parseGeminiToolsInto(raw json.RawMessage, state *geminiParsedState) {
	entries := splitGeminiArrayOrSingle(raw)
	for _, entryRaw := range entries {
		eTrim := bytes.TrimSpace(entryRaw)
		if len(eTrim) == 0 || eTrim[0] != '{' {
			continue
		}
		var entry geminiToolEntryRaw
		if err := json.Unmarshal(eTrim, &entry); err != nil {
			continue
		}
		for _, declListRaw := range []json.RawMessage{entry.FunctionDeclarations, entry.FunctionDeclarationsSnk} {
			for _, declRaw := range splitGeminiArrayOrSingle(declListRaw) {
				dTrim := bytes.TrimSpace(declRaw)
				if len(dTrim) == 0 || dTrim[0] != '{' {
					continue
				}
				var decl struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(dTrim, &decl); err != nil {
					continue
				}
				name := strings.ToLower(strings.TrimSpace(decl.Name))
				if name == "" {
					continue
				}
				if _, dup := state.seenToolNames[name]; dup {
					continue
				}
				state.seenToolNames[name] = struct{}{}
				state.tools = append(state.tools, dTrim)
			}
		}
	}
}

func geminiToolConfigDisablesFunctions(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return false
	}
	var tc geminiToolConfigRaw
	if err := json.Unmarshal(trimmed, &tc); err != nil {
		return false
	}
	for _, fcRaw := range []json.RawMessage{tc.FunctionCallingConfig, tc.FunctionCallingConfigSnk} {
		fTrim := bytes.TrimSpace(fcRaw)
		if len(fTrim) == 0 || fTrim[0] != '{' {
			continue
		}
		var fc geminiFunctionCallingConfigRaw
		if err := json.Unmarshal(fTrim, &fc); err != nil {
			continue
		}
		modeRaw := bytes.TrimSpace(fc.Mode)
		if len(modeRaw) == 0 || bytes.Equal(modeRaw, []byte("null")) {
			continue
		}
		var modeStr string
		if json.Unmarshal(modeRaw, &modeStr) == nil {
			norm := strings.ToUpper(strings.TrimSpace(modeStr))
			if norm == "NONE" || norm == "FUNCTION_CALLING_MODE_NONE" {
				return true
			}
		}
		if modeInt, ok := parseGeminiFlexInt(modeRaw); ok && modeInt == 3 {
			return true
		}
	}
	return false
}

func mergeGeminiGenConfig(raw json.RawMessage, acc *geminiConfigAcc) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return
	}
	var gc geminiGenConfigRaw
	if err := json.Unmarshal(trimmed, &gc); err != nil {
		return
	}
	for _, tokRaw := range []json.RawMessage{gc.MaxOutputTokens, gc.MaxOutputTokensSnk} {
		if n, ok := parseGeminiFlexInt(tokRaw); ok && n > acc.maxTokens {
			acc.maxTokens = n
		}
	}
	mergeGeminiThinkingConfig(gc.ThinkingConfig, acc)
	mergeGeminiThinkingConfig(gc.ThinkingConfigSnk, acc)
}

func mergeGeminiThinkingConfig(raw json.RawMessage, acc *geminiConfigAcc) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return
	}
	var tc geminiThinkingConfigRaw
	if err := json.Unmarshal(trimmed, &tc); err != nil {
		return
	}

	budgetCamel, hasBudgetCamel := parseGeminiFlexInt(tc.ThinkingBudget)
	budgetSnk, hasBudgetSnk := parseGeminiFlexInt(tc.ThinkingBudgetSnk)
	hasDynamic := (hasBudgetCamel && budgetCamel < 0) || (hasBudgetSnk && budgetSnk < 0)
	posBudget := 0
	if hasBudgetCamel && budgetCamel > posBudget {
		posBudget = budgetCamel
	}
	if hasBudgetSnk && budgetSnk > posBudget {
		posBudget = budgetSnk
	}
	explicitDisabled := !hasDynamic && posBudget == 0 && ((hasBudgetCamel && budgetCamel == 0) || (hasBudgetSnk && budgetSnk == 0))

	incCamel, _ := parseGeminiFlexBool(tc.IncludeThoughts)
	incSnk, _ := parseGeminiFlexBool(tc.IncludeThoughtsSnk)
	includeThoughts := incCamel || incSnk

	for _, lvlRaw := range []json.RawMessage{tc.ThinkingLevel, tc.ThinkingLevelSnk} {
		if lvl, rank := parseGeminiThinkingLevel(lvlRaw); rank > acc.thinkingLevelRank {
			acc.thinkingLevel = lvl
			acc.thinkingLevelRank = rank
		}
	}

	if hasDynamic {
		acc.hasDynamicThinking = true
	}
	if posBudget > acc.maxPositiveBudget {
		acc.maxPositiveBudget = posBudget
	}
	if includeThoughts && !explicitDisabled && posBudget == 0 && !hasDynamic {
		acc.hasIncludeThoughtsUnbounded = true
	}
}

func parseGeminiFlexInt(raw json.RawMessage) (int, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	var n int
	if json.Unmarshal(trimmed, &n) == nil {
		return n, true
	}
	var f float64
	if json.Unmarshal(trimmed, &f) == nil {
		if !math.IsNaN(f) && !math.IsInf(f, 0) && math.Trunc(f) == f && f >= math.MinInt32 && f <= math.MaxInt32 {
			return int(f), true
		}
		return 0, false
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		s = strings.TrimSpace(s)
		if v, err := strconv.Atoi(s); err == nil {
			return v, true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && math.Trunc(f) == f && f >= math.MinInt32 && f <= math.MaxInt32 {
			return int(f), true
		}
	}
	return 0, false
}

func parseGeminiFlexBool(raw json.RawMessage) (bool, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false, false
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		return b, true
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		}
	}
	return false, false
}

func parseGeminiThinkingLevel(raw json.RawMessage) (string, int) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", 0
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		norm := strings.ToLower(strings.TrimSpace(s))
		norm = strings.TrimPrefix(norm, "thinking_level_")
		switch norm {
		case "minimal":
			return "minimal", 1
		case "low":
			return "low", 2
		case "medium":
			return "medium", 3
		case "high":
			return "high", 4
		case "xhigh":
			return "xhigh", 5
		case "max":
			return "max", 6
		case "", "unspecified":
			return "", 0
		}
	}
	if n, ok := parseGeminiFlexInt(trimmed); ok {
		switch {
		case n <= 0:
			return "", 0
		case n == 1:
			return "low", 2
		default:
			// Proto3 numeric enum shorthands (e.g., AI Studio HIGH=2, Vertex MEDIUM=3/HIGH=4).
			return "high", 4
		}
	}
	return "", 0
}

func splitGeminiArrayOrSingle(raw json.RawMessage) []json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '[' {
		var items []json.RawMessage
		if json.Unmarshal(trimmed, &items) == nil {
			return items
		}
		return nil
	}
	return []json.RawMessage{trimmed}
}

func extractGeminiSystemText(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var plain string
	if json.Unmarshal(trimmed, &plain) == nil {
		return strings.TrimSpace(plain)
	}
	if trimmed[0] == '[' {
		primary, funcResp := extractGeminiPartsText(trimmed, 0)
		return joinNonEmptyLines(primary, funcResp)
	}
	if trimmed[0] == '{' {
		var content geminiContentRaw
		if json.Unmarshal(trimmed, &content) == nil && len(bytes.TrimSpace(content.Parts)) > 0 && !bytes.Equal(bytes.TrimSpace(content.Parts), []byte("null")) {
			primary, funcResp := extractGeminiPartsText(content.Parts, 0)
			if joined := joinNonEmptyLines(primary, funcResp); joined != "" {
				return joined
			}
		}
		primary, funcResp := extractSingleGeminiPart(trimmed, 0)
		return joinNonEmptyLines(primary, funcResp)
	}
	return ""
}

func parseGeminiContents(raw json.RawMessage) []geminiTurn {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var plain string
	if json.Unmarshal(trimmed, &plain) == nil {
		if t := strings.TrimSpace(plain); t != "" {
			return []geminiTurn{{role: "user", primaryText: t}}
		}
		return nil
	}
	items := splitGeminiArrayOrSingle(trimmed)
	turns := make([]geminiTurn, 0, len(items))
	for _, item := range items {
		if turn, ok := parseGeminiSingleContent(item); ok {
			turns = append(turns, turn)
		}
	}
	return turns
}

func parseGeminiSingleContent(raw json.RawMessage) (geminiTurn, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return geminiTurn{}, false
	}
	var plain string
	if json.Unmarshal(trimmed, &plain) == nil {
		if t := strings.TrimSpace(plain); t != "" {
			return geminiTurn{role: "user", primaryText: t}, true
		}
		return geminiTurn{}, false
	}
	if trimmed[0] != '{' {
		return geminiTurn{}, false
	}
	var content geminiContentRaw
	if json.Unmarshal(trimmed, &content) != nil {
		return geminiTurn{}, false
	}
	var primary, funcResp string
	partsTrim := bytes.TrimSpace(content.Parts)
	if len(partsTrim) > 0 && !bytes.Equal(partsTrim, []byte("null")) {
		primary, funcResp = extractGeminiPartsText(partsTrim, 0)
	} else {
		primary, funcResp = extractSingleGeminiPart(trimmed, 0)
	}
	if primary == "" && funcResp == "" {
		return geminiTurn{}, false
	}
	return geminiTurn{
		role:             content.Role,
		primaryText:      primary,
		functionRespText: funcResp,
	}, true
}

func extractGeminiPartsText(raw json.RawMessage, depth int) (string, string) {
	if depth > geminiMaxWrapperDepth {
		return "", ""
	}
	items := splitGeminiArrayOrSingle(raw)
	primaryParts := make([]string, 0, len(items))
	funcRespParts := make([]string, 0)
	for _, item := range items {
		p, fr := extractSingleGeminiPart(item, depth)
		if p != "" {
			primaryParts = append(primaryParts, p)
		}
		if fr != "" {
			funcRespParts = append(funcRespParts, fr)
		}
	}
	return strings.TrimSpace(strings.Join(primaryParts, "\n")), strings.TrimSpace(strings.Join(funcRespParts, "\n"))
}

func extractSingleGeminiPart(raw json.RawMessage, depth int) (string, string) {
	if depth > geminiMaxWrapperDepth {
		return "", ""
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", ""
	}
	var plain string
	if json.Unmarshal(trimmed, &plain) == nil {
		return strings.TrimSpace(plain), ""
	}
	if trimmed[0] != '{' {
		return "", ""
	}
	var part geminiPartRaw
	if json.Unmarshal(trimmed, &part) != nil {
		return "", ""
	}

	var primary []string
	var funcResp []string

	if len(bytes.TrimSpace(part.Text)) > 0 {
		var txt string
		if json.Unmarshal(part.Text, &txt) == nil && strings.TrimSpace(txt) != "" {
			primary = append(primary, txt)
		}
	}
	for _, blobRaw := range []json.RawMessage{part.InlineData, part.InlineDataSnk} {
		if decoded := extractGeminiInlineDataText(blobRaw); decoded != "" {
			primary = append(primary, decoded)
		}
	}
	for _, ecRaw := range []json.RawMessage{part.ExecutableCode, part.ExecutableCodeSnk} {
		if len(bytes.TrimSpace(ecRaw)) > 0 {
			var ec geminiExecutableCodeRaw
			if json.Unmarshal(ecRaw, &ec) == nil && strings.TrimSpace(ec.Code) != "" {
				primary = append(primary, ec.Code)
			}
		}
	}
	for _, cerRaw := range []json.RawMessage{part.CodeExecutionResult, part.CodeExecutionResultSnk} {
		if len(bytes.TrimSpace(cerRaw)) > 0 {
			var cer geminiCodeExecutionResultRaw
			if json.Unmarshal(cerRaw, &cer) == nil && strings.TrimSpace(cer.Output) != "" {
				primary = append(primary, cer.Output)
			}
		}
	}
	for _, fcRaw := range []json.RawMessage{part.FunctionCall, part.FunctionCallSnk} {
		if len(bytes.TrimSpace(fcRaw)) > 0 {
			var fc geminiFunctionCallRaw
			if json.Unmarshal(fcRaw, &fc) == nil && len(bytes.TrimSpace(fc.Args)) > 0 {
				if argText := extractJSONStrings(fc.Args, geminiMaxStructuredDepth, geminiMaxStructuredTextBytes); argText != "" {
					primary = append(primary, argText)
				}
			}
		}
	}
	for _, frRaw := range []json.RawMessage{part.FunctionResponse, part.FunctionResponseSnk} {
		if len(bytes.TrimSpace(frRaw)) > 0 {
			var fr geminiFunctionResponseRaw
			if json.Unmarshal(frRaw, &fr) == nil {
				if len(bytes.TrimSpace(fr.Parts)) > 0 && !bytes.Equal(bytes.TrimSpace(fr.Parts), []byte("null")) {
					subP, subFR := extractGeminiPartsText(fr.Parts, depth+1)
					if subP != "" {
						primary = append(primary, subP)
					}
					if subFR != "" {
						funcResp = append(funcResp, subFR)
					}
				}
				if len(bytes.TrimSpace(fr.Response)) > 0 {
					if respText := extractJSONStrings(fr.Response, geminiMaxStructuredDepth, geminiMaxStructuredTextBytes); respText != "" {
						funcResp = append(funcResp, respText)
					}
				}
			}
		}
	}

	return strings.TrimSpace(strings.Join(primary, "\n")), strings.TrimSpace(strings.Join(funcResp, "\n"))
}

func extractGeminiInlineDataText(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return ""
	}
	var blob geminiInlineBlob
	if json.Unmarshal(trimmed, &blob) != nil {
		return ""
	}
	mime := strings.TrimSpace(blob.MimeType)
	if mime == "" {
		mime = strings.TrimSpace(blob.MimeTypeSnk)
	}
	if !isGeminiTextDecodableMIME(mime) {
		return ""
	}
	return decodeGeminiInlineBase64Text(blob.Data)
}

func isGeminiTextDecodableMIME(mime string) bool {
	base := strings.ToLower(strings.TrimSpace(mime))
	if idx := strings.IndexByte(base, ';'); idx >= 0 {
		base = strings.TrimSpace(base[:idx])
	}
	if base == "" {
		return false
	}
	if strings.HasPrefix(base, "text/") || strings.HasSuffix(base, "+json") || strings.HasSuffix(base, "+xml") {
		return true
	}
	switch base {
	case "application/json",
		"application/xml",
		"application/javascript",
		"application/x-javascript",
		"application/ecmascript",
		"application/typescript",
		"application/yaml",
		"application/x-yaml",
		"application/toml",
		"application/csv",
		"application/x-sh",
		"application/x-shellscript",
		"application/sql",
		"application/graphql",
		"application/x-www-form-urlencoded",
		"application/rtf",
		"application/xhtml+xml",
		"image/svg+xml":
		return true
	default:
		return false
	}
}

func decodeGeminiInlineBase64Text(encoded string) string {
	if strings.TrimSpace(encoded) == "" {
		return ""
	}
	cleaned := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, encoded)
	if cleaned == "" {
		return ""
	}
	maxEncoded := (geminiMaxInlineDataDecodedBytes / 3) * 4
	if len(cleaned) > maxEncoded {
		cleaned = cleaned[:maxEncoded]
	}

	var decoded []byte
	var err error
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding} {
		if decoded, err = enc.DecodeString(cleaned); err == nil {
			break
		}
	}
	if err != nil {
		unpadded := strings.TrimRight(cleaned, "=")
		for _, enc := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
			if decoded, err = enc.DecodeString(unpadded); err == nil {
				break
			}
		}
	}
	if err != nil || len(decoded) == 0 || !utf8.Valid(decoded) {
		return ""
	}
	if bytes.IndexByte(decoded, 0) >= 0 {
		return ""
	}
	text := string(decoded)
	totalRunes := 0
	badCtrl := 0
	for _, r := range text {
		totalRunes++
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			badCtrl++
		}
	}
	if totalRunes == 0 || badCtrl*4 > totalRunes {
		return ""
	}
	return strings.TrimSpace(text)
}

func extractJSONStrings(raw json.RawMessage, maxDepth, maxBytes int) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var parsed any
	if json.Unmarshal(trimmed, &parsed) != nil {
		return ""
	}
	var out []string
	usedBytes := 0
	var walk func(v any, depth int)
	walk = func(v any, depth int) {
		if depth > maxDepth || usedBytes >= maxBytes || v == nil {
			return
		}
		switch val := v.(type) {
		case string:
			s := strings.TrimSpace(val)
			if s == "" {
				return
			}
			remain := maxBytes - usedBytes
			if len(s) > remain {
				s = truncateUTF8Bytes(s, remain)
			}
			if s != "" {
				out = append(out, s)
				usedBytes += len(s)
			}
		case []any:
			for _, elem := range val {
				if usedBytes >= maxBytes {
					break
				}
				walk(elem, depth+1)
			}
		case map[string]any:
			keys := make([]string, 0, len(val))
			for k := range val {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if usedBytes >= maxBytes {
					break
				}
				walk(val[k], depth+1)
			}
		}
	}
	walk(parsed, 0)
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 || s == "" {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

func joinNonEmptyLines(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func parseGenericPrompt(body []byte) (Request, bool) {
	var p genericPromptPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Request{}, false
	}
	for _, candidate := range []string{p.Prompt, p.Input, p.Text, p.Query} {
		if strings.TrimSpace(candidate) != "" {
			return plainTextRequest(candidate), true
		}
	}
	return Request{}, false
}
