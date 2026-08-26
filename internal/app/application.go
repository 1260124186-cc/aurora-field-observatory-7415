package app

import (
	"context"
	"example.com/aurora-field-observatory/internal/catalog"
	"example.com/aurora-field-observatory/internal/domain"
	"example.com/aurora-field-observatory/internal/export"
	"example.com/aurora-field-observatory/internal/ingest"
	"example.com/aurora-field-observatory/internal/review"
)

type Application struct {
	Stations *catalog.Service
	Captures *ingest.Service
	Reviews  *review.Service
	Digests  *export.Service
}

func New(clock catalog.Clock) *Application {
	stations := catalog.NewService(catalog.NewRepository(), clock)
	reviews := review.NewService(review.NewRepository(), clock)
	captures := ingest.NewService(ingest.NewRepository(), stations, reviews, clock)
	return &Application{Stations: stations, Captures: captures, Reviews: reviews, Digests: export.NewService(stations, captures, reviews)}
}
func (a *Application) Seed(ctx context.Context) error {
	if err := a.Stations.EnsureSeed(ctx); err != nil {
		return err
	}
	_, err := a.Captures.Accept(ctx, domain.CaptureInput{ID: "capture-demo", StationCode: "station-north", Window: "demo-window", Signals: []domain.SignalInput{{ID: "signal-demo", Band: "hf", Strength: 92}}})
	return err
}
func (a *Application) Ready(ctx context.Context) bool {
	stations, err := a.Stations.Stations(ctx)
	return err == nil && len(stations) > 0
}
