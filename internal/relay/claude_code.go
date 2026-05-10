package relay

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/bestruirui/octopus/internal/transformer/model"
)

const (
	claudeCodeBillingHeader = "x-anthropic-billing-header:"
	claudeCodeFixedCCH      = "6G6G6"
)

var claudeCodeCCHPattern = regexp.MustCompile(`(?i)(\bcch=)[A-Za-z0-9]{5}(;)`)

func requestForOutboundAttempt(req *model.InternalLLMRequest, baseURL string) *model.InternalLLMRequest {
	if req == nil || isOfficialAnthropicBaseURL(baseURL) || len(req.Messages) == 0 || req.Messages[0].Role != "system" {
		return req
	}

	normalized, ok := normalizeClaudeCodeBillingMessage(req.Messages[0])
	if !ok {
		return req
	}

	cloned := *req
	cloned.Messages = append([]model.Message(nil), req.Messages...)
	cloned.Messages[0] = normalized
	return &cloned
}

func normalizeClaudeCodeBillingMessage(msg model.Message) (model.Message, bool) {
	if msg.Content.Content != nil {
		text, changed := normalizeFirstClaudeCodeBillingPrompt(*msg.Content.Content)
		if !changed {
			return msg, false
		}
		msg.Content.Content = &text
		return msg, true
	}

	if len(msg.Content.MultipleContent) == 0 || msg.Content.MultipleContent[0].Text == nil {
		return msg, false
	}
	text, changed := normalizeFirstClaudeCodeBillingPrompt(*msg.Content.MultipleContent[0].Text)
	if !changed {
		return msg, false
	}
	msg.Content.MultipleContent = append([]model.MessageContentPart(nil), msg.Content.MultipleContent...)
	msg.Content.MultipleContent[0].Text = &text
	return msg, true
}

func normalizeFirstClaudeCodeBillingPrompt(text string) (string, bool) {
	firstLine, rest := splitFirstLine(text)
	trimmedFirstLine := strings.TrimLeft(firstLine, " \t")
	if !strings.HasPrefix(strings.ToLower(trimmedFirstLine), claudeCodeBillingHeader) {
		return text, false
	}

	loc := claudeCodeCCHPattern.FindStringSubmatchIndex(firstLine)
	if loc == nil {
		return text, false
	}

	normalizedFirstLine := firstLine[:loc[0]] +
		firstLine[loc[2]:loc[3]] +
		claudeCodeFixedCCH +
		firstLine[loc[4]:loc[5]] +
		firstLine[loc[1]:]
	return normalizedFirstLine + rest, true
}

func splitFirstLine(text string) (string, string) {
	lineEnd := strings.IndexAny(text, "\r\n")
	if lineEnd < 0 {
		return text, ""
	}
	return text[:lineEnd], text[lineEnd:]
}

func isOfficialAnthropicBaseURL(rawURL string) bool {
	baseURL, err := url.Parse(strings.TrimSuffix(rawURL, "/"))
	if err != nil {
		return false
	}
	return strings.EqualFold(baseURL.Hostname(), "api.anthropic.com")
}
