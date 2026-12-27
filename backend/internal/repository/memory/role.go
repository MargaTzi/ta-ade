package memory

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	"service-alat-berat/internal/domain"
)

type RoleRepository struct {
	mu     sync.RWMutex
	data   map[int64]domain.Role
	nextID int64
}

func NewRoleRepository() *RoleRepository {
	return &RoleRepository{data: map[int64]domain.Role{}, nextID: 1}
}

// clone mencegah slice izin di penyimpanan ikut berubah dari luar.
func clone(r domain.Role) domain.Role {
	r.Permissions = slices.Clone(r.Permissions)
	return r
}

func (r *RoleRepository) List(context.Context) ([]domain.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Role, 0, len(r.data))
	for _, x := range r.data {
		out = append(out, clone(x))
	}
	slices.SortFunc(out, func(a, b domain.Role) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (r *RoleRepository) FindByID(_ context.Context, id int64) (domain.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	x, ok := r.data[id]
	if !ok {
		return x, domain.ErrNotFound
	}
	return clone(x), nil
}

func (r *RoleRepository) Create(_ context.Context, x domain.Role) (domain.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.unique(x); err != nil {
		return domain.Role{}, err
	}
	x.ID = r.nextID
	r.nextID++
	r.data[x.ID] = clone(x)
	return x, nil
}

func (r *RoleRepository) Update(_ context.Context, x domain.Role) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[x.ID]; !ok {
		return domain.ErrNotFound
	}
	if err := r.unique(x); err != nil {
		return err
	}
	r.data[x.ID] = clone(x)
	return nil
}

func (r *RoleRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *RoleRepository) unique(x domain.Role) error {
	for _, y := range r.data {
		if y.ID != x.ID && strings.EqualFold(y.Name, x.Name) {
			return domain.ConflictError{Message: "nama role sudah digunakan"}
		}
	}
	return nil
}
