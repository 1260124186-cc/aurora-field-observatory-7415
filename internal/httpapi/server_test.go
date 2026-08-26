package httpapi_test

import (
	"context"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndStationEndpoints(t *testing.T) {
	a := app.New(app.Clock{})
	if err := a.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.New(a).Handler())
	defer server.Close()
	for _, path := range []string{"/healthz", "/stations", "/digests/demo-window"} {
		res, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != 200 {
			t.Fatalf("%s returned %d", path, res.StatusCode)
		}
		res.Body.Close()
	}
}
