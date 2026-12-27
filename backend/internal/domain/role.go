package domain

import (
	"slices"
	"strings"
)

type Permission string

const (
	UserView   Permission = "user.view"
	UserCreate Permission = "user.create"
	UserUpdate Permission = "user.update"
	UserDelete Permission = "user.delete"
	RoleView   Permission = "role.view"
	RoleCreate Permission = "role.create"
	RoleUpdate Permission = "role.update"
	RoleDelete Permission = "role.delete"

	UnitView   Permission = "unit.view"
	UnitCreate Permission = "unit.create"
	UnitUpdate Permission = "unit.update"
	UnitDelete Permission = "unit.delete"

	ServiceView   Permission = "service.view"
	ServiceCreate Permission = "service.create"
	ServiceUpdate Permission = "service.update"
	ServiceDelete Permission = "service.delete"
	ServiceWork   Permission = "service.work" // hanya tugas milik sendiri

	ReportView Permission = "report.view"
)

// AllPermissions adalah daftar tetap: izin baru ditambahkan bersama fiturnya.
func AllPermissions() []Permission {
	return []Permission{
		UnitView, UnitCreate, UnitUpdate, UnitDelete,
		ServiceView, ServiceCreate, ServiceUpdate, ServiceDelete, ServiceWork,
		ReportView,
		UserView, UserCreate, UserUpdate, UserDelete,
		RoleView, RoleCreate, RoleUpdate, RoleDelete,
	}
}

type Role struct {
	ID          int64
	Name        string
	Description string
	Permissions []Permission
	IsSystem    bool // role bawaan, tidak boleh diubah atau dihapus
}

func (r Role) Has(p Permission) bool { return slices.Contains(r.Permissions, p) }

// Covers bernilai true bila role ini memiliki semua izin pada ps.
func (r Role) Covers(ps []Permission) bool {
	for _, p := range ps {
		if !r.Has(p) {
			return false
		}
	}
	return true
}

func (r *Role) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	if r.Name == "" || len(r.Name) > 50 {
		return ValidationError{"nama role wajib diisi, maksimal 50 karakter"}
	}
	if len(r.Description) > 200 {
		return ValidationError{"deskripsi maksimal 200 karakter"}
	}
	for _, p := range r.Permissions {
		if !slices.Contains(AllPermissions(), p) {
			return ValidationError{"izin tidak dikenal: " + string(p)}
		}
	}
	r.Permissions = slices.Clone(r.Permissions)
	slices.Sort(r.Permissions)
	r.Permissions = slices.Compact(r.Permissions)
	return nil
}
