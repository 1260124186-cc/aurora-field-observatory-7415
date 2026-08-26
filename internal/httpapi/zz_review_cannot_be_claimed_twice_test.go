package httpapi_test

import (
    "bytes"
    "context"
    "encoding/json"
    "example.com/aurora-field-observatory/internal/app"
    "example.com/aurora-field-observatory/internal/domain"
    "example.com/aurora-field-observatory/internal/httpapi"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestReviewCannotBeClaimedTwice(t *testing.T) {
    a := app.New(app.Clock{}); if err := a.Seed(context.Background()); err != nil { t.Fatal(err) }
    server := httptest.NewServer(httpapi.New(a).Handler()); defer server.Close()
    claim := func(t *testing.T, analyst string) int { t.Helper(); res, err := http.Post(server.URL+"/reviews/review-capture-demo-signal-demo/claim", "application/json", bytes.NewBufferString(`{"analyst":"`+analyst+`"}`)); if err != nil { t.Fatal(err) }; res.Body.Close(); return res.StatusCode }
    if got := claim(t,"analyst-a"); got != http.StatusOK { t.Fatalf("first=%d",got) }
    reviews, err := a.Reviews.List(context.Background()); if err != nil { t.Fatal(err) }
    if len(reviews) != 1 || reviews[0].State != domain.ReviewClaimed || reviews[0].Assignee != "analyst-a" { raw,_:=json.Marshal(reviews); t.Fatalf("claim was not persisted: %s",raw) }
    if got := claim(t,"analyst-b"); got != http.StatusBadRequest { t.Fatalf("second=%d",got) }
}
