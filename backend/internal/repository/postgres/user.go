package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"service-alat-berat/internal/domain"
)

type UserRepository struct{ db *DB }

func NewUserRepository(db *DB) *UserRepository { return &UserRepository{db} }

const selectUser = `SELECT id, name, username, password_hash, role_id, active, token_version FROM users`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Username, &u.PasswordHash, &u.RoleID, &u.Active, &u.TokenVersion)
	return u, translate(err)
}

func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	return list(ctx, r.db.q(ctx), scanUser, selectUser+` ORDER BY id`)
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (domain.User, error) {
	return scanUser(r.db.q(ctx).QueryRow(ctx, selectUser+` WHERE id = $1`, id))
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (domain.User, error) {
	return scanUser(r.db.q(ctx).QueryRow(ctx, selectUser+` WHERE LOWER(username) = LOWER($1)`, username))
}

func (r *UserRepository) CountByRole(ctx context.Context, roleID int64) (int, error) {
	var n int
	err := r.db.q(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role_id = $1`, roleID).Scan(&n)
	return n, err
}

func (r *UserRepository) Create(ctx context.Context, u domain.User) (domain.User, error) {
	err := r.db.q(ctx).QueryRow(ctx, `
		INSERT INTO users (name, username, password_hash, role_id, active, token_version)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		u.Name, u.Username, u.PasswordHash, u.RoleID, u.Active, u.TokenVersion).Scan(&u.ID)
	return u, translate(err)
}

func (r *UserRepository) Update(ctx context.Context, u domain.User) error {
	return r.db.execOne(ctx, `
		UPDATE users
		SET name = $1, username = $2, password_hash = $3, role_id = $4, active = $5, token_version = $6
		WHERE id = $7`,
		u.Name, u.Username, u.PasswordHash, u.RoleID, u.Active, u.TokenVersion, u.ID)
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	return r.db.execOne(ctx, `DELETE FROM users WHERE id = $1`, id)
}
