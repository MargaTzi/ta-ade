package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"service-alat-berat/internal/domain"
)

type RoleRepository struct{ db *DB }

func NewRoleRepository(db *DB) *RoleRepository { return &RoleRepository{db} }

const selectRole = `
	SELECT r.id, r.name, r.description, r.is_system,
	       ARRAY(SELECT p.permission FROM role_permissions p WHERE p.role_id = r.id ORDER BY p.permission)
	FROM roles r`

func scanRole(row pgx.Row) (domain.Role, error) {
	var r domain.Role
	var perms []string
	err := row.Scan(&r.ID, &r.Name, &r.Description, &r.IsSystem, &perms)
	for _, p := range perms {
		r.Permissions = append(r.Permissions, domain.Permission(p))
	}
	return r, translate(err)
}

func (r *RoleRepository) List(ctx context.Context) ([]domain.Role, error) {
	return list(ctx, r.db.q(ctx), scanRole, selectRole+` ORDER BY r.id`)
}

func (r *RoleRepository) FindByID(ctx context.Context, id int64) (domain.Role, error) {
	return scanRole(r.db.q(ctx).QueryRow(ctx, selectRole+` WHERE r.id = $1`, id))
}

// Create menyimpan role dan izinnya dalam satu transaksi.
func (r *RoleRepository) Create(ctx context.Context, x domain.Role) (domain.Role, error) {
	err := r.db.WithinTx(ctx, func(ctx context.Context) error {
		err := r.db.q(ctx).QueryRow(ctx,
			`INSERT INTO roles (name, description, is_system) VALUES ($1, $2, $3) RETURNING id`,
			x.Name, x.Description, x.IsSystem).Scan(&x.ID)
		if err != nil {
			return translate(err)
		}
		return r.savePermissions(ctx, x)
	})
	return x, err
}

func (r *RoleRepository) Update(ctx context.Context, x domain.Role) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := r.db.execOne(ctx, `UPDATE roles SET name = $1, description = $2 WHERE id = $3`,
			x.Name, x.Description, x.ID); err != nil {
			return err
		}
		if _, err := r.db.q(ctx).Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, x.ID); err != nil {
			return err
		}
		return r.savePermissions(ctx, x)
	})
}

func (r *RoleRepository) savePermissions(ctx context.Context, x domain.Role) error {
	for _, p := range x.Permissions {
		if _, err := r.db.q(ctx).Exec(ctx,
			`INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, x.ID, string(p)); err != nil {
			return translate(err)
		}
	}
	return nil
}

func (r *RoleRepository) Delete(ctx context.Context, id int64) error {
	return r.db.execOne(ctx, `DELETE FROM roles WHERE id = $1`, id)
}
