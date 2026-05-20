package db

import (
	"context"
	"errors"
	"sync"

	"linkpay/domain"
)

type MemoryPaymentRepository struct {
	mu       sync.RWMutex
	payments map[string]*domain.Payment
}

func NewMemoryPaymentRepository() *MemoryPaymentRepository {
	return &MemoryPaymentRepository{
		payments: make(map[string]*domain.Payment),
	}
}

func (r *MemoryPaymentRepository) Save(ctx context.Context, p *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.payments[p.ID] = p
	return nil
}

func (r *MemoryPaymentRepository) GetByID(ctx context.Context, id string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.payments[id]
	if !ok {
		return nil, errors.New("payment not found")
	}

	// Return a copy to avoid concurrent mutations outside the repository
	pCopy := *p
	return &pCopy, nil
}

func (r *MemoryPaymentRepository) Update(ctx context.Context, p *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.payments[p.ID]; !ok {
		return errors.New("cannot update nonexistent payment")
	}

	r.payments[p.ID] = p
	return nil
}
