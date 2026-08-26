package httpapi_test

import (
	"context"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"testing"
)

func cancelledRequestHandler(t *testing.T) http.Handler {
	t.Helper()
	application := app.New(app.Clock{})
	if err := application.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	return httpapi.New(application).Handler()
}

func TestCancelledRequestDoesNotRunReadWorkflows(t *testing.T) {
	for _, path := range []string{"/stations", "/captures", "/reviews", "/digests/demo-window"} {
		t.Run(path, func(t *testing.T) {
			handler := cancelledRequestHandler(t)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			ctx, cancel := context.WithCancel(req.Context())
			cancel()
			req = req.WithContext(ctx)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			if recorder.Code == http.StatusOK {
				t.Fatalf("cancelled request to %s returned success", path)
			}
		})
	}
}
