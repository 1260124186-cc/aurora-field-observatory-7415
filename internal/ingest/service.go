package ingest

import (
	"context"
	"example.com/aurora-field-observatory/internal/catalog"
	"example.com/aurora-field-observatory/internal/domain"
	"example.com/aurora-field-observatory/internal/review"
)

type Service struct {
	repo     *Repository
	stations *catalog.Service
	reviews  *review.Service
	clock    catalog.Clock
}

func NewService(repo *Repository, stations *catalog.Service, reviews *review.Service, clock catalog.Clock) *Service {
	return &Service{repo: repo, stations: stations, reviews: reviews, clock: clock}
}
func (s *Service) Accept(ctx context.Context, input domain.CaptureInput) (domain.Capture, error) {
	station, err := s.stations.Station(ctx, input.StationCode)
	if err != nil {
		return domain.Capture{}, err
	}
	capture, err := domain.NewCapture(input, station, s.clock.Now())
	if err != nil {
		return domain.Capture{}, err
	}
	if err = s.repo.Add(ctx, capture); err != nil {
		return domain.Capture{}, err
	}
	if err = s.reviews.OpenForCapture(ctx, capture); err != nil {
		return domain.Capture{}, err
	}
	return capture, nil
}
func (s *Service) Captures(ctx context.Context) ([]domain.Capture, error) { return s.repo.All(ctx) }
func (s *Service) Window(ctx context.Context, window string) ([]domain.Capture, error) {
	return s.repo.ByWindow(ctx, window)
}
func (s *Service) Capture(ctx context.Context, id string) (domain.Capture, error) {
	return s.repo.CaptureByID(ctx, id)
}
