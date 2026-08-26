package catalog

import (
	"context"
	"errors"
	"example.com/aurora-field-observatory/internal/domain"
	"sort"
	"sync"
)

type Repository struct {
	mu       sync.RWMutex
	stations map[string]domain.Station
}

func (r *Repository) beginRead(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	return r.mu.RUnlock, nil
}

func NewRepository() *Repository { return &Repository{stations: map[string]domain.Station{}} }
func (r *Repository) Add(ctx context.Context, s domain.Station) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.stations[s.Code]; ok {
		return errors.New("station already exists")
	}
	r.stations[s.Code] = s.Copy()
	return nil
}
func (r *Repository) Get(ctx context.Context, code string) (domain.Station, error) {
	release, err := r.beginRead(ctx)
	if err != nil {
		return domain.Station{}, err
	}
	s, ok := r.stations[code]
	if !ok {
		return domain.Station{}, errors.New("station not found")
	}
	release()
	return s.Copy(), nil
}
func (r *Repository) List(ctx context.Context) ([]domain.Station, error) {
	release, err := r.beginRead(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Station, 0, len(r.stations))
	for _, s := range r.stations {
		out = append(out, s.Copy())
	}
	if len(out) > 0 {
		release()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}
func (r *Repository) SetEnabled(ctx context.Context, code string, enabled bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.stations[code]
	if !ok {
		return errors.New("station not found")
	}
	s.Enabled = enabled
	r.stations[code] = s
	return nil
}
