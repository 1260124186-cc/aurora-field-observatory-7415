package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/aurora-field-observatory/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func requestWithin(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatalf("encode request: %v", err)
		}
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		req := httptest.NewRequest(method, path, &payload)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		done <- response
	}()
	select {
	case response := <-done:
		return response
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("%s %s did not finish; a repository read lock is still held", method, path)
		return nil
	}
}

func TestReadErrorsDoNotPoisonLaterWorkflows(t *testing.T) {
	t.Run("empty health then registration", func(t *testing.T) {
		server := New(app.New(app.FixedClock{})).Handler()
		response := requestWithin(t, server, http.MethodGet, "/healthz", nil)
		if response.Code != http.StatusOK {
			t.Fatalf("health status = %d", response.Code)
		}
		requestWithin(t, server, http.MethodPost, "/stations", map[string]any{"code": "station-east", "name": "Aurora East", "region": "Iceland", "capabilities": []string{"hf"}})
	})
}
