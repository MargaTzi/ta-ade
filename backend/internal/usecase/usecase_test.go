package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/repository/memory"
	"service-alat-berat/internal/security"
	"service-alat-berat/internal/usecase"
)

type plainHasher struct{}

func (plainHasher) Hash(p string) (string, error) { return "h:" + p, nil }
func (plainHasher) Matches(h, p string) bool      { return h == "h:"+p }

type fixture struct {
	auth           *usecase.Auth
	users          *usecase.Users
	roles          *usecase.Roles
	admin, limited usecase.Actor // limited: hanya boleh mengelola user
}

var ctx = context.Background()

func setup(t *testing.T) fixture {
	t.Helper()
	ur, rr := memory.NewUserRepository(), memory.NewRoleRepository()
	actor := func(username string, role domain.Role) usecase.Actor {
		role, err := rr.Create(ctx, role)
		if err != nil {
			t.Fatal(err)
		}
		u, err := ur.Create(ctx, domain.User{Name: username, Username: username, PasswordHash: "h:rahasia123", RoleID: role.ID, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		return usecase.Actor{User: u, Role: role}
	}
	f := fixture{
		admin: actor("admin", domain.Role{Name: "Admin", Permissions: domain.AllPermissions(), IsSystem: true}),
		limited: actor("staf", domain.Role{Name: "Staf", Permissions: []domain.Permission{
			domain.UserView, domain.UserCreate, domain.UserUpdate, domain.UserDelete, domain.RoleCreate}}),
	}
	jwt, err := security.NewJWT("0123456789abcdef0123456789abcdef", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	f.auth, err = usecase.NewAuth(ur, rr, plainHasher{}, jwt, security.NewLimiter(5, time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	orders := memory.NewOrderRepository()
	f.users, f.roles = usecase.NewUsers(ur, rr, plainHasher{}, orders, memory.NewTxManager(memory.NewUnitRepository(), orders)), usecase.NewRoles(rr, ur)
	return f
}

func input(a usecase.Actor) usecase.UserInput {
	return usecase.UserInput{Name: a.User.Name, Username: a.User.Username, RoleID: a.User.RoleID, Active: true}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, seharusnya %v", got, want)
	}
}

func wantConflict(t *testing.T, err error) {
	t.Helper()
	var c domain.ConflictError
	if !errors.As(err, &c) {
		t.Fatalf("error = %v, seharusnya ConflictError", err)
	}
}

func TestLoginDibatasiSetelahLimaKaliGagal(t *testing.T) {
	f := setup(t)
	for range 5 {
		_, _, err := f.auth.Login(ctx, "admin", "salah", "ip")
		wantErr(t, err, domain.ErrBadLogin)
	}
	_, _, err := f.auth.Login(ctx, "admin", "rahasia123", "ip")
	wantErr(t, err, domain.ErrTooMany)
}

func TestTokenDitolakSetelahAkunNonaktifAtauPasswordDiganti(t *testing.T) {
	for name, change := range map[string]func(*usecase.UserInput){
		"nonaktif":       func(in *usecase.UserInput) { in.Active = false },
		"ganti password": func(in *usecase.UserInput) { in.Password = "passwordbaru" },
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			token, _, err := f.auth.Login(ctx, "staf", "rahasia123", "ip")
			wantErr(t, err, nil)
			_, err = f.auth.Authenticate(ctx, token)
			wantErr(t, err, nil)
			in := input(f.limited)
			change(&in)
			_, err = f.users.Update(ctx, f.admin, f.limited.User.ID, in)
			wantErr(t, err, nil)
			_, err = f.auth.Authenticate(ctx, token)
			wantErr(t, err, domain.ErrUnauthorized)
		})
	}
}

func TestTidakBisaMenaikkanHakAkses(t *testing.T) {
	f := setup(t)
	in := usecase.UserInput{Name: "X", Username: "xxx", Password: "rahasia123", RoleID: f.admin.Role.ID, Active: true}
	_, err := f.users.Create(ctx, f.limited, in)
	wantErr(t, err, domain.ErrForbidden)

	takeover := input(f.admin)
	takeover.Password = "diambilalih"
	_, err = f.users.Update(ctx, f.limited, f.admin.User.ID, takeover)
	wantErr(t, err, domain.ErrForbidden)
	wantErr(t, f.users.Delete(ctx, f.limited, f.admin.User.ID), domain.ErrForbidden)

	_, err = f.roles.Create(ctx, f.limited, usecase.RoleInput{Name: "Super", Permissions: domain.AllPermissions()})
	wantErr(t, err, domain.ErrForbidden)
}

func TestAkunSendiriTerlindungi(t *testing.T) {
	f := setup(t)
	wantConflict(t, f.users.Delete(ctx, f.admin, f.admin.User.ID))
	in := input(f.admin)
	in.Active = false
	_, err := f.users.Update(ctx, f.admin, f.admin.User.ID, in)
	wantConflict(t, err)
}

func TestAturanRole(t *testing.T) {
	f := setup(t)
	wantConflict(t, f.roles.Delete(ctx, f.admin, f.admin.Role.ID))   // role sistem
	wantConflict(t, f.roles.Delete(ctx, f.admin, f.limited.Role.ID)) // masih dipakai
	_, err := f.roles.Create(ctx, f.admin, usecase.RoleInput{Name: "staf"})
	wantConflict(t, err) // nama kembar
	r, err := f.roles.Create(ctx, f.admin, usecase.RoleInput{Name: "Baru"})
	wantErr(t, err, nil)
	wantErr(t, f.roles.Delete(ctx, f.admin, r.ID), nil)
}
