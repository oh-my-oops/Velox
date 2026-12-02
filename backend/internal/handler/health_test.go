package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	Health("1.2.3")(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health() status = %d, want %d", w.Code, http.StatusOK)
	}

	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Health() content-type = %q, want %q", ct, "application/json")
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Health() body = %q, is not valid JSON", w.Body.String())
	}
	want := map[string]string{"status": "ok", "product": "velox", "version": "1.2.3"}
	for key, value := range want {
		if resp[key] != value {
			t.Errorf("Health() %s = %q, want %q", key, resp[key], value)
		}
	}
}
