// Package usecase berisi alur aplikasi. Interface di file ini adalah batas
// ke dunia luar; implementasinya ada di repository dan security.
package usecase

import (
	"context"
	"time"

	"service-alat-berat/internal/domain"
)

type UserRepository interface {
	List(ctx context.Context) ([]domain.User, error)
	FindByID(ctx context.Context, id int64) (domain.User, error)
	FindByUsername(ctx context.Context, username string) (domain.User, error)
	CountByRole(ctx context.Context, roleID int64) (int, error)
	Create(ctx context.Context, u domain.User) (domain.User, error)
	Update(ctx context.Context, u domain.User) error
	Delete(ctx context.Context, id int64) error
}

type RoleRepository interface {
	List(ctx context.Context) ([]domain.Role, error)
	FindByID(ctx context.Context, id int64) (domain.Role, error)
	Create(ctx context.Context, r domain.Role) (domain.Role, error)
	Update(ctx context.Context, r domain.Role) error
	Delete(ctx context.Context, id int64) error
}

type UnitRepository interface {
	List(ctx context.Context) ([]domain.Unit, error)
	FindByID(ctx context.Context, id int64) (domain.Unit, error)
	Create(ctx context.Context, u domain.Unit) (domain.Unit, error)
	Update(ctx context.Context, u domain.Unit) error
	Delete(ctx context.Context, id int64) error
}

// OrderFilter: nilai kosong berarti tidak disaring.
type OrderFilter struct {
	UnitID, MechanicID int64
	Statuses           []domain.OrderStatus
}

type OrderRepository interface {
	List(ctx context.Context, f OrderFilter) ([]domain.ServiceOrder, error)
	FindByID(ctx context.Context, id int64) (domain.ServiceOrder, error)
	Create(ctx context.Context, o domain.ServiceOrder) (domain.ServiceOrder, error)
	Update(ctx context.Context, o domain.ServiceOrder) error
	Delete(ctx context.Context, id int64) error
}

// TxManager menjalankan fn sebagai satu paket: berhasil semua atau batal semua.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Clock dapat diganti saat tes agar perhitungan jadwal pasti.
type Clock func() time.Time

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Matches(hash, plain string) bool
}

type TokenClaims struct {
	UserID  int64
	Version int
}

type TokenService interface {
	Issue(c TokenClaims) (string, error)
	Parse(token string) (TokenClaims, error)
}

type LoginLimiter interface {
	// Allow mencatat satu percobaan dan menolak bila melewati batas.
	Allow(key string) bool
	Reset(key string)
}

// Actor adalah user yang sedang melakukan aksi, beserta role terkininya.
type Actor struct {
	User domain.User
	Role domain.Role
}

func (a Actor) require(p domain.Permission) error {
	if !a.Role.Has(p) {
		return domain.ErrForbidden
	}
	return nil
}
