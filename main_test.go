package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	var logs bytes.Buffer
	original := slog.Default()
	defer slog.SetDefault(original)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	api := newAPI("demo")
	seen := map[string]bool{}

	for _, tc := range []struct {
		name, path, key string
		status          int
		body            string
	}{
		{"public health", "/health", "", 200, `"status":"ok"`},
		{"missing key", "/orders", "", 401, "missing or invalid"},
		{"wrong key", "/orders", "wrong", 401, "missing or invalid"},
		{"valid key", "/orders", "demo", 200, "ORD-101"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs.Reset()
			r := httptest.NewRequest("GET", tc.path, nil)
			if tc.key != "" {
				r.Header.Set("X-API-Key", tc.key)
			}
			w := httptest.NewRecorder()
			api.ServeHTTP(w, r)
			if w.Code != tc.status || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), tc.body) {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
			id := w.Header().Get("X-Request-ID")
			if id == "" || seen[id] {
				t.Fatalf("invalid request ID %q", id)
			}
			seen[id] = true
			var entry struct {
				ID     string
				Status int
				Path   string
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.ID != id || entry.Status != w.Code || entry.Path != tc.path {
				t.Fatalf("log mismatch: %s", logs.String())
			}
		})
	}
}

func TestRejectedRequestStopsBeforeHandler(t *testing.T) {
	orders := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("orders handler ran without a valid key")
	})
	w := httptest.NewRecorder()
	requireAPIKey("demo", orders).ServeHTTP(w, httptest.NewRequest("GET", "/orders", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", w.Code)
	}
}
