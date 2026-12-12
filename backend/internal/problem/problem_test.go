package problem

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProblemDetailsDoNotContainSuppliedSecretValues(t *testing.T) {
	rec := httptest.NewRecorder()
	Write(rec, http.StatusUnauthorized, "session-invalid", "Authentication required", "A valid application session is required.", "correlation-1")
	body := rec.Body.String()
	for _, forbidden := range []string{
		"access-token-value",
		"refresh-token-value",
		"session-cookie-value",
		"csrf-token-value",
		"client-secret-value",
		"kubeconfig-content",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("Problem Details contains sensitive value %q: %s", forbidden, body)
		}
	}
	if rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("wrong content type: %q", rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff: %q", rec.Header().Get("X-Content-Type-Options"))
	}
}
