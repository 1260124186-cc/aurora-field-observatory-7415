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
	if err := ctx.Err(); err != nil {
		return domain.ReviewCase{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return domain.ReviewCase{}, errors.New("review not found")
	}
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
	item.State = domain.ReviewQueued
	item.Assignee = ""
	r.items[item.ID] = item
	return nil
}
func (r *Repository) List(ctx context.Context) ([]domain.ReviewCase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.ReviewCase, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
