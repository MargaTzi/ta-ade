// Package memory menyimpan data di RAM; data hilang saat aplikasi berhenti.
package memory

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"service-alat-berat/internal/domain"
)

type UserRepository struct {
	mu     sync.RWMutex
	data   map[int64]domain.User
	nextID int64
}

func NewUserRepository() *UserRepository {
	return &UserRepository{data: map[int64]domain.User{}, nextID: 1}
}

func (r *UserRepository) List(context.Context) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.User, 0, len(r.data))
	for _, u := range r.data {
		out = append(out, u)
	}
	slices.SortFunc(out, func(a, b domain.User) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (r *UserRepository) FindByID(_ context.Context, id int64) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.data[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}

func (r *UserRepository) FindByUsername(_ context.Context, username string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.data {
		if u.Username == username {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

func (r *UserRepository) CountByRole(_ context.Context, roleID int64) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, u := range r.data {
		if u.RoleID == roleID {
			n++
		}
	}
	return n, nil
}

func (r *UserRepository) Create(_ context.Context, u domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.unique(u); err != nil {
		return domain.User{}, err
	}
	u.ID = r.nextID
	r.nextID++
	r.data[u.ID] = u
	return u, nil
}

func (r *UserRepository) Update(_ context.Context, u domain.User) error {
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

func (r *UserRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *UserRepository) unique(u domain.User) error {
	for _, x := range r.data {
		if x.ID != u.ID && x.Username == u.Username {
			return domain.ConflictError{Message: "username sudah digunakan"}
		}
	}
	return nil
}
