package relay

import (
	"strings"
	"testing"

	"github.com/bestruirui/octopus/internal/transformer/model"
)

func TestRequestForOutboundAttempt_NormalizesClaudeCodeCCHForOpenAICompatUpstream(t *testing.T) {
	systemText := "x-anthropic-billing-header: cc_version=2.1.137.df5; cc_entrypoint=cli; cch=14d18;\nordinary cch=zzzzz;"
	req := internalRequestWithFirstSystem(systemText)

	got := requestForOutboundAttempt(req, "https://pass.wafer.ai/v1")

	if got == req {
		t.Fatal("requestForOutboundAttempt should return a cloned request when cch is normalized")
	}
	gotText := *got.Messages[0].Content.Content
	if !strings.Contains(gotText, "cch=6G6G6;\nordinary cch=zzzzz;") {
		t.Fatalf("normalized system text = %q", gotText)
	}
	if !strings.Contains(*req.Messages[0].Content.Content, "cch=14d18;") {
		t.Fatalf("original request should keep inbound cch for logs, got %q", *req.Messages[0].Content.Content)
	}
}

func TestRequestForOutboundAttempt_PreservesOfficialAnthropicCCH(t *testing.T) {
	systemText := "x-anthropic-billing-header: cc_version=2.1.137.df5; cc_entrypoint=cli; cch=14d18;"
	req := internalRequestWithFirstSystem(systemText)

	got := requestForOutboundAttempt(req, "https://api.anthropic.com")

	if got != req {
		t.Fatal("official Anthropic request should not be cloned or normalized")
	}
	if !strings.Contains(*got.Messages[0].Content.Content, "cch=14d18;") {
		t.Fatalf("official Anthropic cch should be preserved, got %q", *got.Messages[0].Content.Content)
	}
}

func TestRequestForOutboundAttempt_RequiresFirstSystemMessage(t *testing.T) {
	systemText := "x-anthropic-billing-header: cc_version=2.1.137.df5; cc_entrypoint=cli; cch=14d18;"
	userText := "hello"
	req := &model.InternalLLMRequest{
		Model: "haiku",
		Messages: []model.Message{
			{Role: "user", Content: model.MessageContent{Content: &userText}},
			{Role: "system", Content: model.MessageContent{Content: &systemText}},
		},
	}

	got := requestForOutboundAttempt(req, "https://pass.wafer.ai/v1")

	if got != req {
		t.Fatal("non-first system message should not be normalized")
	}
}

func TestRequestForOutboundAttempt_RequiresBillingHeaderAtStart(t *testing.T) {
	systemText := "ordinary text x-anthropic-billing-header: cc_version=2.1.137.df5; cch=14d18;"
	req := internalRequestWithFirstSystem(systemText)

	got := requestForOutboundAttempt(req, "https://pass.wafer.ai/v1")

	if got != req {
		t.Fatal("billing header not at first-line start should not be normalized")
	}
}

func TestRequestForOutboundAttempt_RequiresFiveCharacterCCH(t *testing.T) {
	systemText := "x-anthropic-billing-header: cc_version=2.1.137.df5; cch=too-long;"
	req := internalRequestWithFirstSystem(systemText)

	got := requestForOutboundAttempt(req, "https://pass.wafer.ai/v1")

	if got != req {
		t.Fatal("non-five-character cch should not be normalized")
	}
}

func internalRequestWithFirstSystem(systemText string) *model.InternalLLMRequest {
	userText := "hello"
	return &model.InternalLLMRequest{
		Model: "haiku",
		Messages: []model.Message{
			{Role: "system", Content: model.MessageContent{Content: &systemText}},
			{Role: "user", Content: model.MessageContent{Content: &userText}},
		},
	}
}
