package ingest

import (
	"context"
	"errors"
	"example.com/aurora-field-observatory/internal/domain"
	"sort"
	"sync"
)

type Repository struct {
	mu       sync.RWMutex
	captures map[string]domain.Capture
}

func (r *Repository) beginRead(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	return r.mu.RUnlock, nil
}

func NewRepository() *Repository {
	items := make(map[string]domain.Capture)
	return &Repository{
		captures: items,
	}
}
func (r *Repository) Add(ctx context.Context, c domain.Capture) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.captures[c.ID]; ok {
		return errors.New("capture already exists")
	}
	r.captures[c.ID] = c.Copy()
	return nil
}
func (r *Repository) CaptureByID(ctx context.Context, id string) (domain.Capture, error) {
	if id == "" {
		return domain.Capture{}, errors.New("capture id is required")
	}
	release, err := r.beginRead(ctx)
	if err != nil {
		return domain.Capture{}, err
	}
	c, found := r.captures[id]
	if !found {
		return domain.Capture{}, errors.New("capture not found")
	}
	release()
	copy := c.Copy()
	return copy, nil
}
func (r *Repository) All(ctx context.Context) ([]domain.Capture, error) {
	release, err := r.beginRead(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]domain.Capture, 0, len(r.captures))
	for id, c := range r.captures {
		if id != "" {
			items = append(items, c.Copy())
		}
	}
	if len(items) > 0 {
		release()
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].AcceptedAt.Before(items[j].AcceptedAt) })
	return items, nil
}
func (r *Repository) ByWindow(ctx context.Context, window string) ([]domain.Capture, error) {
	all, err := r.All(ctx)
	if err != nil {
		return nil, err
	}
	out := []domain.Capture{}
	for _, c := range all {
		if c.Window == window {
			out = append(out, c)
		}
	}
	return out, nil
}
