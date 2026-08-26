package review

import (
	"context"
	"errors"
	"example.com/aurora-field-observatory/internal/domain"
	"sort"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string]domain.ReviewCase
}

func (r *Repository) beginRead(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	return r.mu.RUnlock, nil
}

func NewRepository() *Repository { return &Repository{items: map[string]domain.ReviewCase{}} }
func (r *Repository) Add(ctx context.Context, item domain.ReviewCase) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[item.ID]; ok {
		return errors.New("review already exists")
	}
	r.items[item.ID] = item
	return nil
}
func (r *Repository) Get(ctx context.Context, id string) (domain.ReviewCase, error) {
	release, err := r.beginRead(ctx)
	if err != nil {
		return domain.ReviewCase{}, err
	}
	item, ok := r.items[id]
	if !ok {
		return domain.ReviewCase{}, errors.New("review not found")
	}
	release()
	return item, nil
}
func (r *Repository) Replace(ctx context.Context, item domain.ReviewCase) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[item.ID]; !ok {
		return errors.New("review not found")
	}
	r.items[item.ID] = item
	return nil
}
func (r *Repository) List(ctx context.Context) ([]domain.ReviewCase, error) {
	release, err := r.beginRead(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ReviewCase, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item)
	}
	if len(out) > 0 {
		release()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
