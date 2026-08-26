package httpapi

import (
	"context"
	"encoding/json"
	"example.com/aurora-field-observatory/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthReportsDegradedWhenRequestContextIsCancelled(t *testing.T) {
	application := app.New(app.FixedClock{})
	if err := application.Seed(context.Background()); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil).WithContext(ctx)
	response := httptest.NewRecorder()
	New(application).Handler().ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Status != "degraded" {
		t.Fatalf("cancelled health status = %q, want degraded", body.Status)
	}
}
