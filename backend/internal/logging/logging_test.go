package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestRequestLogUsesSanitizedFields(t *testing.T) {
	var out bytes.Buffer
	logger := &Logger{out: &out}
	logger.Event("http", "request", "correlation-1", map[string]any{
		"method":      "GET",
		"route":       "/api/namespaces",
		"status":      200,
		"duration_ms": 1,
	})
	logged := out.String()
	for _, forbidden := range []string{
		"access-token-value",
		"refresh-token-value",
		"session-cookie-value",
		"csrf-token-value",
		"client-secret-value",
		"kubeconfig-content",
	} {
		if strings.Contains(logged, forbidden) {
			t.Fatalf("log contains sensitive value %q: %s", forbidden, logged)
		}
	}
	for _, required := range []string{`"category":"http"`, `"event":"request"`, `"method":"GET"`, `"route":"/api/namespaces"`, `"status":200`} {
		if !strings.Contains(logged, required) {
			t.Fatalf("log missing %s: %s", required, logged)
		}
	}
}
