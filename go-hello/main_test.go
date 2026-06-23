package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %q", body["status"])
	}
}

func TestHandleHello(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantMsg string
	}{
		{"default", "", "Hello, world!"},
		{"with name", "?name=Alice", "Hello, Alice!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/hello"+tt.query, nil)
			w := httptest.NewRecorder()

			handleHello(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", w.Code)
			}

			var body map[string]any
			if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
				t.Fatalf("decoding response: %v", err)
			}

			if body["message"] != tt.wantMsg {
				t.Errorf("expected %q, got %q", tt.wantMsg, body["message"])
			}

			// Without REDIS_ADDR set, rdb is nil — no redis fields in response
			if _, ok := body["redis_key"]; ok {
				t.Error("redis_key should be absent when Redis is not configured")
			}
		})
	}
}
