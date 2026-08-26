package catalog

import (
	"context"
	"example.com/aurora-field-observatory/internal/domain"
	"strings"
	"time"
)

type Clock interface{ Now() time.Time }
type Service struct {
	repo  *Repository
	clock Clock
}

func NewService(repo *Repository, clock Clock) *Service { return &Service{repo: repo, clock: clock} }
func (s *Service) Register(ctx context.Context, input domain.StationInput) (domain.Station, error) {
	station, err := domain.NewStation(input, s.clock.Now())
	if err != nil {
		return domain.Station{}, err
	}
	if err := s.repo.Add(ctx, station); err != nil {
		return domain.Station{}, err
	}
	return station, nil
}
func (s *Service) Station(ctx context.Context, code string) (domain.Station, error) {
	return s.repo.Get(ctx, strings.ToLower(strings.TrimSpace(code)))
}
func (s *Service) Stations(ctx context.Context) ([]domain.Station, error) { return s.repo.List(ctx) }
func (s *Service) SetEnabled(ctx context.Context, code string, enabled bool) (domain.Station, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if err := s.repo.SetEnabled(ctx, code, enabled); err != nil {
		return domain.Station{}, err
	}
	return s.repo.Get(ctx, code)
}
func (s *Service) EnsureSeed(ctx context.Context) error {
	_, err := s.Station(ctx, "station-north")
	if err == nil {
		return nil
	}
	_, err = s.Register(ctx, domain.StationInput{Code: "station-north", Name: "Aurora North", Region: "Svalbard", Capabilities: []string{"hf", "vlf"}})
	return err
}
