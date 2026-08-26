package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/aurora-field-observatory/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCancelledStationRegistrationDoesNotPersist(t *testing.T) {
	server := New(app.New(app.FixedClock{})).Handler()
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(map[string]any{"code": "station-west", "name": "Aurora West", "region": "Kalaallit Nunaat", "capabilities": []string{"hf"}}); err != nil {
		t.Fatalf("encode request: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodPost, "/stations", &body).WithContext(ctx)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code == http.StatusCreated {
		t.Fatalf("cancelled registration returned %d, want a rejection", response.Code)
	}
	lookup := httptest.NewRecorder()
	server.ServeHTTP(lookup, httptest.NewRequest(http.MethodGet, "/stations/station-west", nil))
	if lookup.Code != http.StatusNotFound {
		t.Fatalf("cancelled registration persisted station: lookup status = %d", lookup.Code)
	}
}
