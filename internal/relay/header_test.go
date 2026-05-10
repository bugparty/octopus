package relay

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dbmodel "github.com/bestruirui/octopus/internal/model"
	"github.com/gin-gonic/gin"
)

func TestCopyHeadersPreservesAdapterManagedHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("Accept", "application/json")
	c.Request.Header.Set("Authorization", "Bearer client-key")
	c.Request.Header.Set("X-Api-Key", "client-key")
	c.Request.Header.Set("Anthropic-Beta", "prompt-caching-2024-07-31")
	c.Request.Header.Set("X-Trace-Id", "trace-1")

	outboundReq := httptest.NewRequest(http.MethodPost, "https://upstream.example/v1/messages", nil)
	outboundReq.Header.Set("Accept", "text/event-stream")
	outboundReq.Header.Set("Authorization", "Bearer upstream-key")
	outboundReq.Header.Set("X-API-Key", "upstream-key")

	ra := &relayAttempt{
		relayRequest: &relayRequest{c: c},
		channel:      &dbmodel.Channel{},
	}
	ra.copyHeaders(outboundReq)

	if got := outboundReq.Header.Get("Accept"); got != "text/event-stream" {
		t.Fatalf("Accept = %q, want adapter-managed text/event-stream", got)
	}
	if got := outboundReq.Header.Get("Authorization"); got != "Bearer upstream-key" {
		t.Fatalf("Authorization = %q, want upstream bearer", got)
	}
	if got := outboundReq.Header.Get("X-API-Key"); got != "upstream-key" {
		t.Fatalf("X-API-Key = %q, want upstream key", got)
	}
	if got := outboundReq.Header.Get("Anthropic-Beta"); got != "prompt-caching-2024-07-31" {
		t.Fatalf("Anthropic-Beta = %q, want passthrough beta header", got)
	}
	if got := outboundReq.Header.Get("X-Trace-Id"); got != "trace-1" {
		t.Fatalf("X-Trace-Id = %q, want passthrough trace header", got)
	}
}

func TestCopyHeadersAllowsCustomHeaderToOverrideAccept(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("Accept", "application/json")

	outboundReq := httptest.NewRequest(http.MethodPost, "https://upstream.example/v1/messages", nil)
	outboundReq.Header.Set("Accept", "text/event-stream")

	ra := &relayAttempt{
		relayRequest: &relayRequest{c: c},
		channel: &dbmodel.Channel{
			CustomHeader: []dbmodel.CustomHeader{{
				HeaderKey:   "Accept",
				HeaderValue: "application/json",
			}},
		},
	}
	ra.copyHeaders(outboundReq)

	if got := outboundReq.Header.Get("Accept"); got != "application/json" {
		t.Fatalf("Accept = %q, want custom header override", got)
	}
}

func TestFormatHeadersForLogMasksKnownKeyHeaders(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer client-secret")
	headers.Set("X-API-Key", "anthropic-secret")
	headers.Set("Accept", "text/event-stream")

	got := formatHeadersForLog(headers)

	for _, secret := range []string{"client-secret", "anthropic-secret"} {
		if strings.Contains(got, secret) {
			t.Fatalf("formatted headers leaked secret %q: %s", secret, got)
		}
	}
	for _, want := range []string{`"Authorization":["***"]`, `"X-Api-Key":["***"]`, `"Accept":["text/event-stream"]`} {
		if !strings.Contains(got, want) {
			t.Fatalf("formatted headers missing %s: %s", want, got)
		}
	}
}
