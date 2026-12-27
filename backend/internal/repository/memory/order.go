package memory

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

type OrderRepository struct {
	mu     sync.RWMutex
	data   map[int64]domain.ServiceOrder
	nextID int64
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{data: map[int64]domain.ServiceOrder{}, nextID: 1}
}

func (r *OrderRepository) List(_ context.Context, f usecase.OrderFilter) ([]domain.ServiceOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.ServiceOrder{}
	for _, o := range r.data {
		if (f.UnitID == 0 || o.UnitID == f.UnitID) &&
			(f.MechanicID == 0 || o.MechanicID == f.MechanicID) &&
			(len(f.Statuses) == 0 || slices.Contains(f.Statuses, o.Status)) {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b domain.ServiceOrder) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (r *OrderRepository) FindByID(_ context.Context, id int64) (domain.ServiceOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.data[id]
	if !ok {
		return o, domain.ErrNotFound
	}
	return o, nil
}

func (r *OrderRepository) Create(_ context.Context, o domain.ServiceOrder) (domain.ServiceOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o.ID = r.nextID
	r.nextID++
	r.data[o.ID] = o
	return o, nil
}

func (r *OrderRepository) Update(_ context.Context, o domain.ServiceOrder) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[o.ID]; !ok {
		return domain.ErrNotFound
	}
	r.data[o.ID] = o
	return nil
}

func (r *OrderRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.data, id)
	return nil
}
