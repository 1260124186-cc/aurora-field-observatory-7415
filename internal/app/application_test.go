package app_test

import (
	"context"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/domain"
	"testing"
	"time"
)

func TestIntakeCreatesReviewAndDigest(t *testing.T) {
	a := app.New(app.FixedClock{Value: time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC)})
	ctx := context.Background()
	if err := a.Stations.EnsureSeed(ctx); err != nil {
		t.Fatal(err)
	}
	_, err := a.Captures.Accept(ctx, domain.CaptureInput{ID: "capture-1", StationCode: "station-north", Window: "window-a", Signals: []domain.SignalInput{{ID: "signal-1", Band: "hf", Strength: 90}}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := a.Digests.Digest(ctx, "window-a")
	if err != nil {
		t.Fatal(err)
	}
	if d.OpenReviews != 1 || d.SignalCount != 1 {
		t.Fatalf("unexpected digest: %+v", d)
	}
}
