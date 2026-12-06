package problem

import (
	"encoding/json"
	"net/http"
)

type Details struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
	Code     string `json:"code"`
}

func Write(w http.ResponseWriter, status int, code, title, detail, instance string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Details{Type: "urn:cloudmesh:problem:" + code, Title: title, Status: status, Detail: detail, Instance: instance, Code: code})
}

func Authentication(w http.ResponseWriter, instance string) {
	Write(w, http.StatusUnauthorized, "session-invalid", "Authentication required", "A valid application session is required.", instance)
}

func SessionUnavailable(w http.ResponseWriter, instance string) {
	Write(w, http.StatusServiceUnavailable, "session-store-unavailable", "Session unavailable", "Authentication could not be verified.", instance)
}
