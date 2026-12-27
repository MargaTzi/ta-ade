package memory

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"service-alat-berat/internal/domain"
)

type UnitRepository struct {
	mu     sync.RWMutex
	data   map[int64]domain.Unit
	nextID int64
}

func NewUnitRepository() *UnitRepository {
	return &UnitRepository{data: map[int64]domain.Unit{}, nextID: 1}
}

func (r *UnitRepository) List(context.Context) ([]domain.Unit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Unit, 0, len(r.data))
	for _, u := range r.data {
		out = append(out, u)
	}
	slices.SortFunc(out, func(a, b domain.Unit) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (r *UnitRepository) FindByID(_ context.Context, id int64) (domain.Unit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.data[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}

func (r *UnitRepository) Create(_ context.Context, u domain.Unit) (domain.Unit, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.unique(u); err != nil {
		return domain.Unit{}, err
	}
	u.ID = r.nextID
	r.nextID++
	r.data[u.ID] = u
	return u, nil
}

func (r *UnitRepository) Update(_ context.Context, u domain.Unit) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[u.ID]; !ok {
		return domain.ErrNotFound
	}
	if err := r.unique(u); err != nil {
		return err
	}
	r.data[u.ID] = u
	return nil
}

func (r *UnitRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *UnitRepository) unique(u domain.Unit) error {
	for _, x := range r.data {
		if x.ID != u.ID && x.SerialNumber == u.SerialNumber {
			return domain.ConflictError{Message: "nomor seri sudah terdaftar"}
		}
	}
	return nil
}
