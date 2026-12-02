package handler

import (
	"encoding/json"
	"net/http"
)

// Health returns the health check endpoint, which has no dependencies. Its body
// is a fixed contract, not the response envelope: clients read "status", and the
// apps' local network scan reads "product" to tell Velox from other servers.
func Health(version string) http.HandlerFunc {
	body, _ := json.Marshal(struct {
		Status  string `json:"status"`
		Product string `json:"product"`
		Version string `json:"version"`
	}{"ok", "velox", version})

	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
}
