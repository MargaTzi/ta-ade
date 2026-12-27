package usecase

import (
	"context"

	"service-alat-berat/internal/domain"
)

type Roles struct {
	roles RoleRepository
	users UserRepository
}

func NewRoles(r RoleRepository, u UserRepository) *Roles { return &Roles{r, u} }

type RoleInput struct {
	Name        string
	Description string
	Permissions []domain.Permission
}

func (s *Roles) List(ctx context.Context, actor Actor) ([]domain.Role, error) {
	if err := actor.require(domain.RoleView); err != nil {
		return nil, err
	}
	return s.roles.List(ctx)
}

func (s *Roles) Create(ctx context.Context, actor Actor, in RoleInput) (domain.Role, error) {
	if err := actor.require(domain.RoleCreate); err != nil {
		return domain.Role{}, err
	}
	r := domain.Role{Name: in.Name, Description: in.Description, Permissions: in.Permissions}
	if err := r.Validate(); err != nil {
		return r, err
	}
	if !actor.Role.Covers(r.Permissions) {
		return r, domain.ErrForbidden
	}
	return s.roles.Create(ctx, r)
}

func (s *Roles) Update(ctx context.Context, actor Actor, id int64, in RoleInput) (domain.Role, error) {
	if err := actor.require(domain.RoleUpdate); err != nil {
		return domain.Role{}, err
	}
	r, err := s.editable(ctx, actor, id)
	if err != nil {
		return r, err
	}
	r.Name, r.Description, r.Permissions = in.Name, in.Description, in.Permissions
	if err := r.Validate(); err != nil {
		return r, err
	}
	if !actor.Role.Covers(r.Permissions) {
		return r, domain.ErrForbidden
	}
	return r, s.roles.Update(ctx, r)
}

func (s *Roles) Delete(ctx context.Context, actor Actor, id int64) error {
	if err := actor.require(domain.RoleDelete); err != nil {
		return err
	}
	if _, err := s.editable(ctx, actor, id); err != nil {
		return err
	}
	n, err := s.users.CountByRole(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.ConflictError{Message: "role masih dipakai user, pindahkan usernya terlebih dahulu"}
	}
	return s.roles.Delete(ctx, id)
}

func (s *Roles) editable(ctx context.Context, actor Actor, id int64) (domain.Role, error) {
	r, err := s.roles.FindByID(ctx, id)
	if err != nil {
		return r, err
	}
	if r.IsSystem {
		return r, domain.ConflictError{Message: "role bawaan sistem tidak dapat diubah atau dihapus"}
	}
	if !actor.Role.Covers(r.Permissions) {
		return r, domain.ErrForbidden
	}
	return r, nil
}
