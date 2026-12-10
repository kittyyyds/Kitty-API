package service

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/riskdistill"
)

func buildContentModerationConversationEvidence(
	protocol string,
	body []byte,
	fallbackText string,
	matchedKeyword string,
	flagged bool,
	imageCount int,
) *riskdistill.ConversationEvidence {
	var matchTokens []string
	if kw := strings.TrimSpace(matchedKeyword); kw != "" {
		matchTokens = []string{kw}
	}
	ev := riskdistill.BuildModerationConversationEvidence(
		protocol,
		body,
		fallbackText,
		matchTokens,
		flagged,
		imageCount,
	)
	if ev == nil {
		return nil
	}
	// Apply content moderation secret redaction on top of riskdistill redaction so
	// URLs/JWTs/UUIDs/tokens follow identical moderation safety rules.
	ev.Preview = redactContentModerationSecretsPreservingMatch(ev.Preview, matchedKeyword)
	for i := range ev.Messages {
		ev.Messages[i].Content = redactContentModerationSecretsPreservingMatch(ev.Messages[i].Content, matchedKeyword)
	}
	if ev.DecodedExcerpt != "" {
		ev.DecodedExcerpt = redactContentModerationSecretsPreservingMatch(ev.DecodedExcerpt, matchedKeyword)
	}
	return ev
}

func redactContentModerationSecretsPreservingMatch(text, matchedKeyword string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	kw := strings.TrimSpace(matchedKeyword)
	if kw == "" {
		return redactContentModerationSecrets(trimmed)
	}
	// If redaction would erase the matched keyword itself (e.g. a URL or hex keyword),
	// preserve the original text which has already passed riskdistill secret token redaction.
	redacted := redactContentModerationSecrets(trimmed)
	if strings.Contains(strings.ToLower(trimmed), strings.ToLower(kw)) &&
		!strings.Contains(strings.ToLower(redacted), strings.ToLower(kw)) {
		return trimmed
	}
	return redacted
}

func cloneModerationEvidenceForFlagged(src *riskdistill.ConversationEvidence, flagged bool) *riskdistill.ConversationEvidence {
	if src == nil {
		return nil
	}
	cp := *src
	if len(src.Messages) > 0 {
		cp.Messages = make([]riskdistill.EvidenceMessage, len(src.Messages))
		copy(cp.Messages, src.Messages)
		if !flagged {
			for i := range cp.Messages {
				cp.Messages[i].Matched = false
			}
		}
	}
	return &cp
}

func buildContentModerationEvidenceExcerpt(
	protocol string,
	body []byte,
	fallbackText string,
	matchedKeyword string,
	flagged bool,
	imageCount int,
	precomputed *riskdistill.ConversationEvidence,
) string {
	ev := cloneModerationEvidenceForFlagged(precomputed, flagged)
	if ev == nil {
		ev = buildContentModerationConversationEvidence(protocol, body, fallbackText, matchedKeyword, flagged, imageCount)
	}
	if ev != nil {
		if raw := riskdistill.MarshalEvidenceJSON(ev); raw != "" {
			return raw
		}
	}
	return trimRunes(redactContentModerationSecrets(fallbackText), maxModerationExcerptRunes)
}

func hydrateContentModerationLogSummary(item *ContentModerationLog) {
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

func hydrateContentModerationLogDetail(item *ContentModerationLog) {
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
