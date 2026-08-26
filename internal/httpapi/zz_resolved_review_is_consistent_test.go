package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolvedReviewIsConsistentAcrossResponseAndDigest(t *testing.T) {
	application := app.New(app.Clock{})
	if err := application.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.New(application).Handler())
	defer server.Close()
	claimReq, _ := http.NewRequest(http.MethodPost, server.URL+"/reviews/review-capture-demo-signal-demo/claim", bytes.NewBufferString(`{"analyst":"analyst-one"}`))
	claimResp, err := http.DefaultClient.Do(claimReq)
	if err != nil {
		t.Fatal(err)
	}
	claimResp.Body.Close()
	resolveReq, _ := http.NewRequest(http.MethodPost, server.URL+"/reviews/review-capture-demo-signal-demo/resolve", bytes.NewBufferString(`{"decision":"keep","reason":"retain for report"}`))
	resolveResp, err := http.DefaultClient.Do(resolveReq)
	if err != nil {
		t.Fatal(err)
	}
	defer resolveResp.Body.Close()
	if resolveResp.StatusCode != http.StatusOK {
		t.Fatalf("resolve returned %d", resolveResp.StatusCode)
	}
	var resolved map[string]any
	if err := json.NewDecoder(resolveResp.Body).Decode(&resolved); err != nil {
		t.Fatal(err)
	}
	if resolved["state"] != "resolved" {
		t.Fatalf("response state = %v", resolved["state"])
	}
	reviewsResp, err := http.Get(server.URL + "/reviews")
	if err != nil {
		t.Fatal(err)
	}
	defer reviewsResp.Body.Close()
	var reviews []map[string]any
	if err := json.NewDecoder(reviewsResp.Body).Decode(&reviews); err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 1 || reviews[0]["state"] != "resolved" || reviews[0]["decision"] != "keep" || reviews[0]["reason"] != "retain for report" {
		t.Fatalf("persisted review = %#v", reviews)
	}
	digestResp, err := http.Get(server.URL + "/digests/demo-window")
	if err != nil {
		t.Fatal(err)
	}
	defer digestResp.Body.Close()
	var payload struct {
		Digest struct {
			OpenReviews  int `json:"open_reviews"`
			KeptSignals int `json:"kept_signals"`
		} `json:"digest"`
	}
	if err := json.NewDecoder(digestResp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Digest.OpenReviews != 0 || payload.Digest.KeptSignals != 1 {
		t.Fatalf("digest = %+v", payload.Digest)
	}
}
