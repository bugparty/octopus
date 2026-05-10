package relay

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/bestruirui/octopus/internal/conf"
	"github.com/bestruirui/octopus/internal/utils/log"
)

var maskedHeaderKeys = map[string]bool{
	"authorization": true,
	"x-api-key":     true,
}

func (ra *relayAttempt) logDebugHeaders(outboundRequest *http.Request) {
	if !conf.IsDebug() {
		return
	}
	log.Infof(
		"relay headers: channel=%s model=%s inbound=%s outbound=%s",
		ra.channel.Name,
		ra.internalRequest.Model,
		formatHeadersForLog(ra.c.Request.Header),
		formatHeadersForLog(outboundRequest.Header),
	)
}

func formatHeadersForLog(headers http.Header) string {
	if len(headers) == 0 {
		return "{}"
	}

	safeHeaders := make(map[string][]string, len(headers))
	for key, values := range headers {
		canonicalKey := http.CanonicalHeaderKey(key)
		if maskedHeaderKeys[strings.ToLower(key)] {
			safeHeaders[canonicalKey] = []string{"***"}
			continue
		}
		safeHeaders[canonicalKey] = append([]string(nil), values...)
	}

	body, err := json.Marshal(safeHeaders)
	if err != nil {
		return "{}"
	}
	return string(body)
}
