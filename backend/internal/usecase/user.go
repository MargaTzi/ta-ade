package usecase

import (
	"context"
	"errors"

	"service-alat-berat/internal/domain"
)

type Users struct {
	users  UserRepository
	roles  RoleRepository
	hasher PasswordHasher
	orders OrderRepository
	tx     TxManager
}

func NewUsers(u UserRepository, r RoleRepository, h PasswordHasher, o OrderRepository, tx TxManager) *Users {
	return &Users{u, r, h, o, tx}
}

type UserInput struct {
	Name     string
	Username string
	Password string // saat update: kosong berarti tidak diganti
	RoleID   int64
	Active   bool
}

type UserWithRole struct {
	User domain.User
	Role domain.Role
}

func (s *Users) List(ctx context.Context, actor Actor) ([]UserWithRole, error) {
	if err := actor.require(domain.UserView); err != nil {
		return nil, err
	}
	users, err := s.users.List(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := s.roles.List(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]domain.Role, len(roles))
	for _, r := range roles {
		byID[r.ID] = r
	}
	out := make([]UserWithRole, 0, len(users))
	for _, u := range users {
		out = append(out, UserWithRole{u, byID[u.RoleID]})
	}
	return out, nil
}

// RoleOptions menyediakan role yang boleh diberikan actor lewat form user.
func (s *Users) RoleOptions(ctx context.Context, actor Actor) ([]domain.Role, error) {
	if actor.require(domain.UserCreate) != nil && actor.require(domain.UserUpdate) != nil {
		return nil, domain.ErrForbidden
	}
	roles, err := s.roles.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []domain.Role{}
	for _, r := range roles {
		if actor.Role.Covers(r.Permissions) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Users) Create(ctx context.Context, actor Actor, in UserInput) (UserWithRole, error) {
	if err := actor.require(domain.UserCreate); err != nil {
		return UserWithRole{}, err
	}
	u := domain.User{Name: in.Name, Username: in.Username, RoleID: in.RoleID, Active: in.Active}
	if err := u.Validate(); err != nil {
		return UserWithRole{}, err
	}
	if err := domain.ValidatePassword(in.Password); err != nil {
		return UserWithRole{}, err
	}
	role, err := s.assignableRole(ctx, actor, in.RoleID)
	if err != nil {
		return UserWithRole{}, err
	}
	if u.PasswordHash, err = s.hasher.Hash(in.Password); err != nil {
		return UserWithRole{}, err
	}
	u, err = s.users.Create(ctx, u)
	return UserWithRole{u, role}, err
}

func (s *Users) Update(ctx context.Context, actor Actor, id int64, in UserInput) (UserWithRole, error) {
	if err := actor.require(domain.UserUpdate); err != nil {
		return UserWithRole{}, err
	}
	u, err := s.manageable(ctx, actor, id)
	if err != nil {
		return UserWithRole{}, err
	}
	if id == actor.User.ID && (!in.Active || in.RoleID != u.RoleID) {
		return UserWithRole{}, domain.ConflictError{Message: "anda tidak dapat menonaktifkan atau mengubah role akun sendiri"}
	}
	role, err := s.assignableRole(ctx, actor, in.RoleID)
	if err != nil {
		return UserWithRole{}, err
	}
	u.Name, u.Username, u.RoleID, u.Active = in.Name, in.Username, in.RoleID, in.Active
	if err := u.Validate(); err != nil {
		return UserWithRole{}, err
	}
	if in.Password != "" {
		if err := domain.ValidatePassword(in.Password); err != nil {
			return UserWithRole{}, err
		}
		if u.PasswordHash, err = s.hasher.Hash(in.Password); err != nil {
			return UserWithRole{}, err
		}
		u.TokenVersion++
	}
	return UserWithRole{u, role}, s.users.Update(ctx, u)
}

func (s *Users) Delete(ctx context.Context, actor Actor, id int64) error {
	if err := actor.require(domain.UserDelete); err != nil {
		return err
	}
	if id == actor.User.ID {
		return domain.ConflictError{Message: "anda tidak dapat menghapus akun sendiri"}
	}
	if _, err := s.manageable(ctx, actor, id); err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		orders, err := s.orders.List(ctx, OrderFilter{MechanicID: id})
		if err != nil {
			return err
		}
		if len(orders) > 0 {
			return domain.ConflictError{Message: "user memiliki data service, nonaktifkan akunnya saja"}
		}
		return s.users.Delete(ctx, id)
	})
}

// manageable mencegah actor mengambil alih akun yang izinnya lebih tinggi.
func (s *Users) manageable(ctx context.Context, actor Actor, id int64) (domain.User, error) {
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		return u, err
	}
	role, err := s.roles.FindByID(ctx, u.RoleID)
	if err != nil {
		return u, err
	}
	if !actor.Role.Covers(role.Permissions) {
		return u, domain.ErrForbidden
	}
	return u, nil
}

// assignableRole mencegah actor memberikan izin yang tidak ia miliki.
func (s *Users) assignableRole(ctx context.Context, actor Actor, roleID int64) (domain.Role, error) {
	role, err := s.roles.FindByID(ctx, roleID)
	if errors.Is(err, domain.ErrNotFound) {
		return role, domain.ValidationError{Message: "role tidak ditemukan"}
	}
	if err != nil {
		return role, err
	}
	if !actor.Role.Covers(role.Permissions) {
		return role, domain.ErrForbidden
	}
	return role, nil
}
