package riskdistill

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	EvidenceSchemaVersion   = 1
	maxEvidenceMessages     = 8
	maxEvidenceMsgRunes     = 1600
	maxEvidenceSystemRunes  = 1200
	maxEvidenceSystemUnmRun = 600
	maxEvidencePreviewRunes = 180
	maxEvidenceDecodedRunes = 1000
	maxEvidenceTotalRunes   = 10000
	maxEvidenceJSONBytes    = 32 * 1024
)

// EvidenceMessage stores a bounded, redacted conversation turn captured when a rule matches.
type EvidenceMessage struct {
	Index     int    `json:"index"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Matched   bool   `json:"matched,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// ConversationEvidence stores a structured, screenshot-ready snapshot of the offending conversation.
type ConversationEvidence struct {
	Version         int               `json:"version"`
	TotalMessages   int               `json:"total_messages"`
	OmittedMessages int               `json:"omitted_messages,omitempty"`
	Preview         string            `json:"preview,omitempty"`
	DecodedExcerpt  string            `json:"decoded_excerpt,omitempty"`
	SystemTruncated bool              `json:"system_truncated,omitempty"`
	Messages        []EvidenceMessage `json:"messages"`
}

var (
	evidenceSecretOpenAIRe = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}\b`)
	evidenceSecretGoogleRe = regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b`)
	evidenceSecretGitHubRe = regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`)
	evidenceSecretAWSRe    = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
	evidenceSecretBearerRe = regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9._~+/=-]{20,}`)
)

// BuildConversationEvidence extracts a bounded, redacted conversation snippet centered around
// the matched rule so administrators can review and screenshot violation evidence.
func BuildConversationEvidence(
	req Request,
	match *RuleMatch,
	includeSystem bool,
	base64Expanded bool,
) *ConversationEvidence {
	if match == nil {
		return nil
	}

	tokens := splitEvidenceMatchTokens(match)
	isStructure := match.Layer == "distill:structure"
	isFingerprint := match.Layer == "distill:fingerprint"
	isNSFW := match.Layer == "policy:nsfw" || match.Category == "nsfw"

	type rawTurn struct {
		index          int
		role           string
		raw            string
		matched        bool
		directMatch    bool
		decodedContext string
	}

	var sysTurn *rawTurn
	if includeSystem && len(req.System) > 0 {
		if sysText := strings.TrimSpace(extractRawContentText(req.System, false)); sysText != "" {
			matched, direct, decoded := detectTurnMatch(sysText, tokens, false, isFingerprint, isNSFW, base64Expanded)
			sysTurn = &rawTurn{
				index:          0,
				role:           "system",
				raw:            sysText,
				matched:        matched,
				directMatch:    direct,
				decodedContext: decoded,
			}
		}
	}

	turns := make([]rawTurn, 0, len(req.Messages))
	for _, m := range req.Messages {
		text := strings.TrimSpace(extractRawContentText(m.Content, false))
		if text == "" {
			continue
		}
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role == "" {
			role = "user"
		}
		matched, direct, decoded := detectTurnMatch(text, tokens, isStructure && role == "user", isFingerprint, isNSFW, base64Expanded)
		turns = append(turns, rawTurn{
			index:          len(turns) + 1,
			role:           role,
			raw:            text,
			matched:        matched,
			directMatch:    direct,
			decodedContext: decoded,
		})
	}

	if sysTurn == nil && len(turns) == 0 {
		return nil
	}

	// Fallback: if no turn matched explicitly (e.g. match crossed message boundary),
	// mark the latest user turn (or last turn) so admins always have context.
	anyMatched := sysTurn != nil && sysTurn.matched
	for i := range turns {
		if turns[i].matched {
			anyMatched = true
			break
		}
	}
	if !anyMatched && len(turns) > 0 {
		marked := false
		for i := len(turns) - 1; i >= 0; i-- {
			if turns[i].role == "user" {
				turns[i].matched = true
				marked = true
				break
			}
		}
		if !marked {
			turns[len(turns)-1].matched = true
		}
	}

	// Select up to maxEvidenceMessages conversation turns, prioritizing matched turns and their neighbors.
	selectedIdx := make(map[int]struct{}, maxEvidenceMessages)
	if len(turns) <= maxEvidenceMessages {
		for i := range turns {
			selectedIdx[i] = struct{}{}
		}
	} else {
		// 1. Add all matched turns first (latest matched first if many).
		matchedPositions := make([]int, 0, 4)
		for i := len(turns) - 1; i >= 0; i-- {
			if turns[i].matched {
				matchedPositions = append(matchedPositions, i)
				if len(selectedIdx) < maxEvidenceMessages {
					selectedIdx[i] = struct{}{}
				}
			}
		}
		// 2. Add surrounding context around matched turns (-1, +1, -2).
		for _, pos := range matchedPositions {
			for _, delta := range []int{-1, 1, -2} {
				if len(selectedIdx) >= maxEvidenceMessages {
					break
				}
				cand := pos + delta
				if cand >= 0 && cand < len(turns) {
					selectedIdx[cand] = struct{}{}
				}
			}
		}
		// 3. Fill remaining slots with the latest turns in the conversation.
		for i := len(turns) - 1; i >= 0 && len(selectedIdx) < maxEvidenceMessages; i-- {
			selectedIdx[i] = struct{}{}
		}
	}

	orderedIdx := make([]int, 0, len(selectedIdx))
	for i := range selectedIdx {
		orderedIdx = append(orderedIdx, i)
	}
	sort.Ints(orderedIdx)

	ev := &ConversationEvidence{
		Version:         EvidenceSchemaVersion,
		TotalMessages:   len(turns),
		OmittedMessages: max(0, len(turns)-len(orderedIdx)),
		Messages:        make([]EvidenceMessage, 0, len(orderedIdx)+1),
	}

	var decodedCandidate string
	if sysTurn != nil {
		sysLimit := maxEvidenceSystemUnmRun
		if sysTurn.matched {
			sysLimit = maxEvidenceSystemRunes
		}
		redacted := redactSensitiveTokens(sysTurn.raw, tokens)
		var content string
		var truncated bool
		if sysTurn.matched && sysTurn.directMatch {
			content, truncated = windowAroundMatch(redacted, tokens, sysLimit)
		} else {
			content, truncated = truncateEvidenceHead(redacted, sysLimit)
		}
		ev.SystemTruncated = truncated
		ev.Messages = append(ev.Messages, EvidenceMessage{
			Index:     0,
			Role:      "system",
			Content:   content,
			Matched:   sysTurn.matched,
			Truncated: truncated,
		})
		if sysTurn.matched {
			if sysTurn.directMatch && ev.Preview == "" {
				ev.Preview = extractEvidencePreview(redacted, tokens, maxEvidencePreviewRunes)
			}
			if !sysTurn.directMatch && sysTurn.decodedContext != "" && decodedCandidate == "" {
				decodedCandidate = sysTurn.decodedContext
			}
		}
	}

	for _, i := range orderedIdx {
		t := turns[i]
		redacted := redactSensitiveTokens(t.raw, tokens)
		var content string
		var truncated bool
		if t.matched && t.directMatch {
			content, truncated = windowAroundMatch(redacted, tokens, maxEvidenceMsgRunes)
		} else {
			content, truncated = truncateEvidenceHead(redacted, maxEvidenceMsgRunes)
		}
		ev.Messages = append(ev.Messages, EvidenceMessage{
			Index:     t.index,
			Role:      t.role,
			Content:   content,
			Matched:   t.matched,
			Truncated: truncated,
		})
		if t.matched {
			if t.directMatch {
				ev.Preview = extractEvidencePreview(redacted, tokens, maxEvidencePreviewRunes)
			}
			if !t.directMatch && t.decodedContext != "" {
				decodedCandidate = t.decodedContext
			}
		}
	}

	if decodedCandidate != "" {
		redactedDecoded := redactSensitiveTokens(decodedCandidate, tokens)
		excerpt, _ := windowAroundMatch(redactedDecoded, tokens, maxEvidenceDecodedRunes)
		ev.DecodedExcerpt = excerpt
		if ev.Preview == "" {
			ev.Preview = extractEvidencePreview(redactedDecoded, tokens, maxEvidencePreviewRunes)
		}
	}

	// Ensure Preview is always populated from the matched message if still empty.
	if ev.Preview == "" {
		for i := len(ev.Messages) - 1; i >= 0; i-- {
			if ev.Messages[i].Matched {
				ev.Preview = extractEvidencePreview(ev.Messages[i].Content, tokens, maxEvidencePreviewRunes)
				break
			}
		}
	}

	enforceEvidenceTotalRuneBudget(ev, maxEvidenceTotalRunes)
	return ev
}

// MarshalEvidenceJSON encodes ConversationEvidence into compact JSON bounded for DB storage.
func MarshalEvidenceJSON(ev *ConversationEvidence) string {
	if ev == nil || (len(ev.Messages) == 0 && ev.Preview == "" && ev.DecodedExcerpt == "") {
		return ""
	}
	cp := *ev
	cp.Version = EvidenceSchemaVersion
	cp.Messages = append([]EvidenceMessage(nil), ev.Messages...)
	raw, err := json.Marshal(&cp)
	if err != nil {
		return ""
	}
	if len(raw) <= maxEvidenceJSONBytes {
		return string(raw)
	}
	// Tighten budget if multi-byte UTF-8 JSON exceeds byte limit.
	enforceEvidenceTotalRuneBudget(&cp, maxEvidenceTotalRunes/2)
	raw, err = json.Marshal(&cp)
	if err != nil {
		return ""
	}
	if len(raw) <= maxEvidenceJSONBytes {
		return string(raw)
	}
	// Final fallback: keep matched messages only.
	matchedOnly := make([]EvidenceMessage, 0, len(cp.Messages))
	for _, m := range cp.Messages {
		if m.Matched {
			m.Content, m.Truncated = truncateEvidenceHead(m.Content, 800)
			matchedOnly = append(matchedOnly, m)
		}
	}
	cp.Messages = matchedOnly
	raw, err = json.Marshal(&cp)
	if err != nil || len(raw) > maxEvidenceJSONBytes {
		return ""
	}
	return string(raw)
}

// ParseEvidenceJSON parses structured conversation evidence from input_excerpt.
// Returns (nil, false) for empty strings or legacy plain-text excerpts.
func ParseEvidenceJSON(raw string) (*ConversationEvidence, bool) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) < 2 || trimmed[0] != '{' {
		return nil, false
	}
	var ev ConversationEvidence
	if err := json.Unmarshal([]byte(trimmed), &ev); err != nil {
		return nil, false
	}
	if ev.Version < 1 {
		return nil, false
	}
	if len(ev.Messages) == 0 && strings.TrimSpace(ev.Preview) == "" && strings.TrimSpace(ev.DecodedExcerpt) == "" {
		return nil, false
	}
	return &ev, true
}

func splitEvidenceMatchTokens(match *RuleMatch) []string {
	if match == nil {
		return nil
	}
	detail := strings.TrimSpace(match.Detail)
	if detail == "" || detail == "single_turn_high_thinking_contest" {
		return nil
	}
	out := []string{detail}
	if strings.Contains(detail, ",") {
		for _, part := range strings.Split(detail, ",") {
			p := strings.TrimSpace(part)
			if p != "" && p != detail {
				out = append(out, p)
			}
		}
	}
	return out
}

func detectTurnMatch(
	text string,
	tokens []string,
	forceStructure bool,
	isFingerprint bool,
	isNSFW bool,
	base64Expanded bool,
) (matched bool, direct bool, decodedContext string) {
	if forceStructure {
		if distillContestRe.MatchString(text) {
			return true, true, ""
		}
	}
	if len(tokens) == 0 {
		return false, false, ""
	}
	if containsAnyTokenFold(text, tokens) {
		return true, true, ""
	}
	if isFingerprint {
		norm := NormalizeRiskText(text)
		if containsAnyTokenFold(norm, tokens) {
			return true, false, norm
		}
	}
	if base64Expanded {
		expanded, changed := expandBase64RecursiveTracked(text)
		if changed {
			if containsAnyTokenFold(expanded, tokens) {
				return true, false, expanded
			}
			if isNSFW {
				deobf := DeobfuscateHardPolicyNSFW(expanded)
				if containsAnyTokenFold(deobf, tokens) {
					return true, false, deobf
				}
			}
		}
	}
	if isNSFW {
		deobf := DeobfuscateHardPolicyNSFW(text)
		if deobf != text && containsAnyTokenFold(deobf, tokens) {
			return true, false, deobf
		}
	}
	return false, false, ""
}

func containsAnyTokenFold(text string, tokens []string) bool {
	if text == "" || len(tokens) == 0 {
		return false
	}
	low := strings.ToLower(text)
	for _, tok := range tokens {
		lt := strings.ToLower(strings.TrimSpace(tok))
		if lt != "" && strings.Contains(low, lt) {
			return true
		}
	}
	return false
}

func toLowerRunes(s string) []rune {
	runes := []rune(s)
	out := make([]rune, len(runes))
	for i, r := range runes {
		out[i] = unicode.ToLower(r)
	}
	return out
}

func findFirstTokenRuneIndex(text string, tokens []string) (int, int) {
	if text == "" || len(tokens) == 0 {
		return -1, 0
	}
	lowRunes := toLowerRunes(text)
	bestPos := -1
	bestLen := 0
	for _, tok := range tokens {
		lt := toLowerRunes(strings.TrimSpace(tok))
		if len(lt) == 0 || len(lt) > len(lowRunes) {
			continue
		}
		if pos := findRuneSubslice(lowRunes, lt); pos >= 0 {
			if bestPos < 0 || pos < bestPos {
				bestPos = pos
				bestLen = len(lt)
			}
		}
	}
	return bestPos, bestLen
}

func findRuneSubslice(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	limit := len(haystack) - len(needle)
	for i := 0; i <= limit; i++ {
		if haystack[i] != needle[0] {
			continue
		}
		ok := true
		for j := 1; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func windowAroundMatch(text string, tokens []string, maxRunes int) (string, bool) {
	runes := []rune(text)
	if maxRunes <= 0 || len(runes) <= maxRunes {
		return text, false
	}
	pos, tokLen := findFirstTokenRuneIndex(text, tokens)
	if pos < 0 {
		return truncateEvidenceHead(text, maxRunes)
	}
	// Reserve room before and after the match so context reads naturally.
	before := maxRunes / 3
	start := pos - before
	if start < 0 {
		start = 0
	}
	end := start + maxRunes
	if end > len(runes) {
		end = len(runes)
		start = max(0, end-maxRunes)
	}
	if pos+tokLen > end && tokLen < maxRunes {
		end = min(len(runes), pos+tokLen)
		start = max(0, end-maxRunes)
	}
	var b strings.Builder
	if start > 0 {
		b.WriteString("…")
	}
	b.WriteString(string(runes[start:end]))
	if end < len(runes) {
		b.WriteString("…")
	}
	return b.String(), true
}

func truncateEvidenceHead(text string, maxRunes int) (string, bool) {
	if maxRunes <= 0 || utf8.RuneCountInString(text) <= maxRunes {
		return text, false
	}
	runes := []rune(text)
	return string(runes[:maxRunes]) + "…", true
}

func extractEvidencePreview(text string, tokens []string, maxRunes int) string {
	collapsed := strings.Join(strings.Fields(text), " ")
	if collapsed == "" {
		return ""
	}
	snippet, _ := windowAroundMatch(collapsed, tokens, maxRunes)
	return snippet
}

func redactSensitiveTokens(text string, matchTokens []string) string {
	if text == "" {
		return ""
	}
	overlapsMatch := func(segment string) bool {
		if len(matchTokens) == 0 {
			return false
		}
		lowSeg := strings.ToLower(segment)
		for _, tok := range matchTokens {
			lt := strings.ToLower(strings.TrimSpace(tok))
			if lt != "" && (strings.Contains(lowSeg, lt) || strings.Contains(lt, lowSeg)) {
				return true
			}
		}
		return false
	}

	replacePreservingMatch := func(in string, re *regexp.Regexp, mask string) string {
		return re.ReplaceAllStringFunc(in, func(seg string) string {
			if overlapsMatch(seg) {
				return seg
			}
			return mask
		})
	}

	out := text
	out = replacePreservingMatch(out, evidenceSecretOpenAIRe, "sk-***[REDACTED]")
	out = replacePreservingMatch(out, evidenceSecretGoogleRe, "AIza***[REDACTED]")
	out = replacePreservingMatch(out, evidenceSecretGitHubRe, "gh*_***[REDACTED]")
	out = replacePreservingMatch(out, evidenceSecretAWSRe, "AKIA***[REDACTED]")
	out = evidenceSecretBearerRe.ReplaceAllStringFunc(out, func(seg string) string {
		if overlapsMatch(seg) {
			return seg
		}
		idx := strings.IndexAny(seg, " \t")
		if idx <= 0 {
			return "Bearer ***[REDACTED]"
		}
		return seg[:idx+1] + "***[REDACTED]"
	})
	return out
}

func enforceEvidenceTotalRuneBudget(ev *ConversationEvidence, budget int) {
	if ev == nil || budget <= 0 {
		return
	}
	totalRunes := func() int {
		n := utf8.RuneCountInString(ev.Preview) + utf8.RuneCountInString(ev.DecodedExcerpt)
		for _, m := range ev.Messages {
			n += utf8.RuneCountInString(m.Content)
		}
		return n
	}
	if totalRunes() <= budget {
		return
	}
	// First trim non-matched messages progressively so matched turns keep full context.
	for _, capRunes := range []int{400, 200} {
		for i := range ev.Messages {
			if !ev.Messages[i].Matched {
				trimmed, cut := truncateEvidenceHead(ev.Messages[i].Content, capRunes)
				if cut {
					ev.Messages[i].Content = trimmed
					ev.Messages[i].Truncated = true
				}
			}
		}
		if totalRunes() <= budget {
			return
		}
	}
	// Next trim matched messages gently if still over budget.
	if totalRunes() > budget {
		for i := range ev.Messages {
			if ev.Messages[i].Matched {
				trimmed, cut := truncateEvidenceHead(ev.Messages[i].Content, 1000)
				if cut {
					ev.Messages[i].Content = trimmed
					ev.Messages[i].Truncated = true
				}
			}
		}
	}
}

// BuildModerationConversationEvidence extracts a bounded, redacted conversation snapshot
// for Risk Control Center (content moderation) logs using the exact same schema (v1) as risk_distill.
// When matchTokens are supplied (e.g. blocked keywords), offending turns are highlighted and windowed
// around the match. When flagged is true without explicit tokens (semantic/hash/cyber/image safety),
// the latest user turn (or last turn) is marked as matched. When flagged is false (non-hit audit log),
// turns remain unmarked while preserving readable multi-turn context and preview.
func BuildModerationConversationEvidence(
	protocol string,
	body []byte,
	fallbackText string,
	matchTokens []string,
	flagged bool,
	imageCount int,
) *ConversationEvidence {
	var (
		req Request
		ok  bool
	)
	if len(body) > 0 {
		req, ok = ParseRequestBody(protocol, body)
	}

	cleanedTokens := make([]string, 0, len(matchTokens))
	seenTok := make(map[string]struct{}, len(matchTokens))
	for _, raw := range matchTokens {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		key := strings.ToLower(t)
		if _, dup := seenTok[key]; dup {
			continue
		}
		seenTok[key] = struct{}{}
		cleanedTokens = append(cleanedTokens, t)
	}

	type rawTurn struct {
		index       int
		role        string
		raw         string
		matched     bool
		directMatch bool
	}

	var sysTurn *rawTurn
	turns := make([]rawTurn, 0, 8)
	if ok {
		if len(req.System) > 0 {
			if sysText := strings.TrimSpace(extractRawContentText(req.System, false)); sysText != "" {
				matched := len(cleanedTokens) > 0 && containsAnyTokenFold(sysText, cleanedTokens)
				sysTurn = &rawTurn{
					index:       0,
					role:        "system",
					raw:         sysText,
					matched:     matched,
					directMatch: matched,
				}
			}
		}
		for _, m := range req.Messages {
			text := strings.TrimSpace(extractRawContentText(m.Content, false))
			if text == "" {
				continue
			}
			role := strings.ToLower(strings.TrimSpace(m.Role))
			if role == "" {
				role = "user"
			}
			matched := len(cleanedTokens) > 0 && containsAnyTokenFold(text, cleanedTokens)
			turns = append(turns, rawTurn{
				index:       len(turns) + 1,
				role:        role,
				raw:         text,
				matched:     matched,
				directMatch: matched,
			})
		}
	}

	if sysTurn == nil && len(turns) == 0 {
		fb := strings.TrimSpace(fallbackText)
		if fb == "" && imageCount > 0 {
			fb = fmt.Sprintf("[图片内容 ×%d]", imageCount)
		}
		if fb == "" {
			return nil
		}
		matched := flagged && (len(cleanedTokens) == 0 || containsAnyTokenFold(fb, cleanedTokens))
		turns = append(turns, rawTurn{
			index:       1,
			role:        "user",
			raw:         fb,
			matched:     matched,
			directMatch: len(cleanedTokens) > 0 && containsAnyTokenFold(fb, cleanedTokens),
		})
	} else if imageCount > 0 {
		// Append a compact image attachment note to the latest user turn (or create one if image-only).
		marker := fmt.Sprintf("[附带图片 ×%d]", imageCount)
		attached := false
		for i := len(turns) - 1; i >= 0; i-- {
			if turns[i].role == "user" {
				if !strings.Contains(turns[i].raw, marker) {
					turns[i].raw = strings.TrimSpace(turns[i].raw + "\n" + marker)
				}
				attached = true
				break
			}
		}
		if !attached {
			turns = append(turns, rawTurn{
				index:   len(turns) + 1,
				role:    "user",
				raw:     fmt.Sprintf("[图片内容 ×%d]", imageCount),
				matched: flagged,
			})
		}
	}

	if flagged {
		anyMatched := sysTurn != nil && sysTurn.matched
		for i := range turns {
			if turns[i].matched {
				anyMatched = true
				break
			}
		}
		if !anyMatched && len(turns) > 0 {
			marked := false
			for i := len(turns) - 1; i >= 0; i-- {
				if turns[i].role == "user" {
					turns[i].matched = true
					marked = true
					break
				}
			}
			if !marked {
				turns[len(turns)-1].matched = true
			}
		}
	}

	selectedIdx := make(map[int]struct{}, maxEvidenceMessages)
	if len(turns) <= maxEvidenceMessages {
		for i := range turns {
			selectedIdx[i] = struct{}{}
		}
	} else {
		matchedPositions := make([]int, 0, 4)
		for i := len(turns) - 1; i >= 0; i-- {
			if turns[i].matched {
				matchedPositions = append(matchedPositions, i)
				if len(selectedIdx) < maxEvidenceMessages {
					selectedIdx[i] = struct{}{}
				}
			}
		}
		for _, pos := range matchedPositions {
			for _, delta := range []int{-1, 1, -2} {
				if len(selectedIdx) >= maxEvidenceMessages {
					break
				}
				cand := pos + delta
				if cand >= 0 && cand < len(turns) {
					selectedIdx[cand] = struct{}{}
				}
			}
		}
		for i := len(turns) - 1; i >= 0 && len(selectedIdx) < maxEvidenceMessages; i-- {
			selectedIdx[i] = struct{}{}
		}
	}

	orderedIdx := make([]int, 0, len(selectedIdx))
	for i := range selectedIdx {
		orderedIdx = append(orderedIdx, i)
	}
	sort.Ints(orderedIdx)

	ev := &ConversationEvidence{
		Version:         EvidenceSchemaVersion,
		TotalMessages:   len(turns),
		OmittedMessages: max(0, len(turns)-len(orderedIdx)),
		Messages:        make([]EvidenceMessage, 0, len(orderedIdx)+1),
	}

	if sysTurn != nil {
		sysLimit := maxEvidenceSystemUnmRun
		if sysTurn.matched {
			sysLimit = maxEvidenceSystemRunes
		}
		redacted := redactSensitiveTokens(sysTurn.raw, cleanedTokens)
		var content string
		var truncated bool
		if sysTurn.matched && sysTurn.directMatch {
			content, truncated = windowAroundMatch(redacted, cleanedTokens, sysLimit)
		} else {
			content, truncated = truncateEvidenceHead(redacted, sysLimit)
		}
		ev.SystemTruncated = truncated
		ev.Messages = append(ev.Messages, EvidenceMessage{
			Index:     0,
			Role:      "system",
			Content:   content,
			Matched:   sysTurn.matched,
			Truncated: truncated,
		})
		if sysTurn.matched && sysTurn.directMatch && ev.Preview == "" {
			ev.Preview = extractEvidencePreview(redacted, cleanedTokens, maxEvidencePreviewRunes)
		}
	}

	for _, idx := range orderedIdx {
		t := turns[idx]
		redacted := redactSensitiveTokens(t.raw, cleanedTokens)
		var content string
		var truncated bool
		if t.matched && t.directMatch {
			content, truncated = windowAroundMatch(redacted, cleanedTokens, maxEvidenceMsgRunes)
		} else {
			content, truncated = truncateEvidenceHead(redacted, maxEvidenceMsgRunes)
		}
		ev.Messages = append(ev.Messages, EvidenceMessage{
			Index:     t.index,
			Role:      t.role,
			Content:   content,
			Matched:   t.matched,
			Truncated: truncated,
		})
		if t.matched && t.directMatch && ev.Preview == "" {
			ev.Preview = extractEvidencePreview(redacted, cleanedTokens, maxEvidencePreviewRunes)
		}
	}

	if ev.Preview == "" {
		// Prefer matched user turn, then latest user turn, then last message.
		for i := len(ev.Messages) - 1; i >= 0; i-- {
			if ev.Messages[i].Matched {
				ev.Preview = extractEvidencePreview(ev.Messages[i].Content, cleanedTokens, maxEvidencePreviewRunes)
				break
			}
		}
		if ev.Preview == "" {
			for i := len(ev.Messages) - 1; i >= 0; i-- {
				if ev.Messages[i].Role == "user" {
					ev.Preview = extractEvidencePreview(ev.Messages[i].Content, cleanedTokens, maxEvidencePreviewRunes)
					break
				}
			}
		}
		if ev.Preview == "" && len(ev.Messages) > 0 {
			ev.Preview = extractEvidencePreview(ev.Messages[len(ev.Messages)-1].Content, cleanedTokens, maxEvidencePreviewRunes)
		}
	}

	enforceEvidenceTotalRuneBudget(ev, maxEvidenceTotalRunes)
	return ev
}
