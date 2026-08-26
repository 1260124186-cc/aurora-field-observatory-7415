package export

import (
	"context"
	"example.com/aurora-field-observatory/internal/catalog"
	"example.com/aurora-field-observatory/internal/domain"
	"example.com/aurora-field-observatory/internal/ingest"
	"example.com/aurora-field-observatory/internal/review"
	"strings"
)

type Service struct {
	stations *catalog.Service
	captures *ingest.Service
	reviews  *review.Service
}

func NewService(stations *catalog.Service, captures *ingest.Service, reviews *review.Service) *Service {
	return &Service{stations: stations, captures: captures, reviews: reviews}
}
func (s *Service) Digest(ctx context.Context, window string) (domain.Digest, error) {
	window = strings.TrimSpace(window)
	if window == "" {
		return domain.Digest{}, ErrWindowRequired
	}
	if err := ctx.Err(); err != nil {
		return domain.Digest{}, err
	}
	stations, err := s.stations.Stations(ctx)
	if err != nil {
		return domain.Digest{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Digest{}, err
	}
	captures, err := s.captures.Window(ctx, window)
	if err != nil {
		return domain.Digest{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Digest{}, err
	}
	reviews, err := s.reviews.List(ctx)
	if err != nil {
		return domain.Digest{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Digest{}, err
	}
	return domain.BuildDigest(window, stations, captures, reviews), nil
}
