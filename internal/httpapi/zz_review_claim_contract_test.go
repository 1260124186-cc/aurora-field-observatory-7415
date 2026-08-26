package httpapi_test

import (
	"bytes"
	"encoding/json"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReviewClaimContractRejectsInvalidOwnership(t *testing.T) {
	application := app.New(app.Clock{})
	if err := application.Seed(t.Context()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.New(application).Handler())
	defer server.Close()
	known := "review-capture-demo-signal-demo"

	assertClaimStatus(t, server.URL, known, "", http.StatusBadRequest)
	assertClaimStatus(t, server.URL, known, "mira", http.StatusOK)
	assertClaimStatus(t, server.URL, known, "noah", http.StatusBadRequest)
	assertClaimStatus(t, server.URL, "review-missing-signal", "mira", http.StatusBadRequest)
}

func assertClaimStatus(t *testing.T, baseURL, id, analyst string, want int) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"analyst": analyst})
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(baseURL+"/reviews/"+id+"/claim", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != want {
		t.Fatalf("claim %q by %q returned %d, want %d", id, analyst, response.StatusCode, want)
	}
}
