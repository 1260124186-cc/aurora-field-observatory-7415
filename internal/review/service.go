package review

import (
	"context"
	"example.com/aurora-field-observatory/internal/domain"
	"time"
)

type Clock interface{ Now() time.Time }
type Service struct {
	repo  *Repository
	clock Clock
}

func NewService(repo *Repository, clock Clock) *Service { return &Service{repo: repo, clock: clock} }
func (s *Service) OpenForCapture(ctx context.Context, capture domain.Capture) error {
	if capture.State != domain.CaptureAccepted {
		return nil
	}
	for _, signal := range capture.ReviewableSignals() {
		if err := s.repo.Add(ctx, domain.NewReviewCase(capture.ID, signal, s.clock.Now())); err != nil {
			return err
		}
	}
	return nil
}
func (s *Service) Claim(ctx context.Context, id, analyst string) (domain.ReviewCase, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.ReviewCase{}, err
	}
	next, err := item.Claim(analyst, s.clock.Now())
	if err != nil {
		return domain.ReviewCase{}, err
	}
	if err = s.repo.Replace(ctx, next); err != nil {
		return domain.ReviewCase{}, err
	}
	return next, nil
}
func (s *Service) Resolve(ctx context.Context, id string, decision domain.ReviewDecision, reason string) (domain.ReviewCase, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.ReviewCase{}, err
	}
	next, err := item.Resolve(decision, reason, s.clock.Now())
	if err != nil {
		return domain.ReviewCase{}, err
	}
	if err = s.repo.Replace(ctx, next); err != nil {
		return domain.ReviewCase{}, err
	}
	return next, nil
}
func (s *Service) List(ctx context.Context) ([]domain.ReviewCase, error) { return s.repo.List(ctx) }
