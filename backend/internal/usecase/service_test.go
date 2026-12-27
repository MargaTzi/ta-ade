package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/repository/memory"
	"service-alat-berat/internal/usecase"
)

var testNow = time.Date(2026, 5, 20, 9, 0, 0, 0, time.Local)

// unitRepo bisa dibuat gagal menyimpan untuk menguji rollback.
type unitRepo struct {
	*memory.UnitRepository
	fail error
}

func (r *unitRepo) Update(ctx context.Context, u domain.Unit) error {
	if r.fail != nil {
		return r.fail
	}
	return r.UnitRepository.Update(ctx, u)
}

type serviceFixture struct {
	units               *usecase.Units
	services            *usecase.Services
	users               *usecase.Users
	repo                *unitRepo
	admin, mech1, mech2 usecase.Actor
	unit                domain.Unit
}

func setupService(t *testing.T) serviceFixture {
	t.Helper()
	ur, rr, or := memory.NewUserRepository(), memory.NewRoleRepository(), memory.NewOrderRepository()
	repo := &unitRepo{UnitRepository: memory.NewUnitRepository()}
	tx := memory.NewTxManager(repo.UnitRepository, or)
	adminRole, _ := rr.Create(ctx, domain.Role{Name: "Admin", Permissions: domain.AllPermissions()})
	mechRole, _ := rr.Create(ctx, domain.Role{Name: "Mekanik", Permissions: []domain.Permission{domain.UnitView, domain.ServiceWork}})
	actor := func(name string, role domain.Role) usecase.Actor {
		u, err := ur.Create(ctx, domain.User{Name: name, Username: name, RoleID: role.ID, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		return usecase.Actor{User: u, Role: role}
	}
	clock := func() time.Time { return testNow }
	f := serviceFixture{
		units: usecase.NewUnits(repo, or, tx, clock), services: usecase.NewServices(or, repo, ur, rr, tx, clock),
		users: usecase.NewUsers(ur, rr, plainHasher{}, or, tx), repo: repo,
		admin: actor("admin", adminRole), mech1: actor("mek1", mechRole), mech2: actor("mek2", mechRole),
	}
	v, err := f.units.Create(ctx, f.admin, domain.Unit{Type: "Excavator", Brand: "A", Model: "B", SerialNumber: "x1", Year: 2020,
		HourMeter: 100, OwnerName: "P", OwnerPhone: "1", IntervalMonths: 3, LastServiceDate: date(t, "2026-01-31")})
	if err != nil {
		t.Fatal(err)
	}
	f.unit = v.Unit
	return f
}

func date(t *testing.T, s string) domain.Date {
	t.Helper()
	d, err := domain.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (f serviceFixture) order(t *testing.T) domain.ServiceOrder {
	t.Helper()
	v, err := f.services.Create(ctx, f.admin, f.input(t))
	if err != nil {
		t.Fatal(err)
	}
	return v.Order
}

func (f serviceFixture) input(t *testing.T) usecase.OrderInput {
	return usecase.OrderInput{UnitID: f.unit.ID, MechanicID: f.mech1.User.ID, Description: "Service", ScheduledDate: date(t, "2026-05-20")}
}

func wantInvalid(t *testing.T, err error) {
	t.Helper()
	var v domain.ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("error = %v, seharusnya ValidationError", err)
	}
}

func TestStatusJadwal(t *testing.T) {
	u := domain.Unit{IntervalMonths: 1, LastServiceDate: date(t, "2026-01-31")}
	if got := u.NextServiceDate().String(); got != "2026-02-28" {
		t.Fatalf("jadwal berikutnya = %s, seharusnya akhir Februari", got)
	}
	for today, want := range map[string]domain.ScheduleStatus{
		"2026-02-20": domain.ScheduleSafe, "2026-02-21": domain.ScheduleSoon,
		"2026-02-28": domain.ScheduleSoon, "2026-03-01": domain.ScheduleLate,
	} {
		if got := u.Schedule(date(t, today)); got != want {
			t.Errorf("%s = %s, seharusnya %s", today, got, want)
		}
	}
}

func TestAlurServiceMemperbaruiJadwal(t *testing.T) {
	f := setupService(t)
	o := f.order(t)
	_, err := f.services.Finish(ctx, f.mech1, o.ID, "beres", 150)
	wantConflict(t, err) // status tidak boleh lompat
	_, err = f.services.Start(ctx, f.mech1, o.ID)
	wantErr(t, err, nil)
	_, err = f.services.Finish(ctx, f.mech1, o.ID, "beres", 99)
	wantInvalid(t, err) // hour meter mundur
	_, err = f.services.Finish(ctx, f.mech1, o.ID, " ", 150)
	wantInvalid(t, err)
	_, err = f.services.Finish(ctx, f.mech1, o.ID, "beres", 150)
	wantErr(t, err, nil)
	u, _ := f.repo.FindByID(ctx, f.unit.ID)
	if u.HourMeter != 150 || u.LastServiceDate.String() != "2026-05-20" || u.NextServiceDate().String() != "2026-08-20" {
		t.Fatalf("unit tidak diperbarui: %+v", u)
	}
	wantConflict(t, f.services.Delete(ctx, f.admin, o.ID))
	wantConflict(t, f.units.Delete(ctx, f.admin, f.unit.ID))
	wantConflict(t, f.users.Delete(ctx, f.admin, f.mech1.User.ID))
	for _, tc := range []struct {
		from, to string
		want     int
	}{{"2026-05-20", "2026-05-20", 1}, {"2026-05-21", "2026-05-31", 0}, {"2026-05-01", "2026-05-19", 0}} {
		got, err := f.services.Report(ctx, f.admin, date(t, tc.from), date(t, tc.to))
		wantErr(t, err, nil)
		if len(got) != tc.want {
			t.Errorf("laporan %s..%s = %d baris, seharusnya %d", tc.from, tc.to, len(got), tc.want)
		}
	}
}

func TestSelesaiServiceBatalSemuaBilaUnitGagalDisimpan(t *testing.T) {
	f := setupService(t)
	o := f.order(t)
	_, err := f.services.Start(ctx, f.mech1, o.ID)
	wantErr(t, err, nil)
	f.repo.fail = errors.New("penyimpanan gagal")
	_, err = f.services.Finish(ctx, f.mech1, o.ID, "beres", 150)
	wantErr(t, err, f.repo.fail)
	list, err := f.services.List(ctx, f.admin)
	wantErr(t, err, nil)
	if list[0].Order.Status != domain.OrderInProgress || list[0].Order.Notes != "" {
		t.Fatalf("service seharusnya kembali seperti semula: %+v", list[0].Order)
	}
}

func TestMekanikHanyaMengaksesTugasSendiri(t *testing.T) {
	f := setupService(t)
	o := f.order(t)
	_, err := f.services.Start(ctx, f.mech2, o.ID)
	wantErr(t, err, domain.ErrForbidden)
	list, err := f.services.List(ctx, f.mech2)
	wantErr(t, err, nil)
	if len(list) != 0 {
		t.Fatal("tugas mekanik lain ikut terlihat")
	}
	_, err = f.services.Create(ctx, f.mech1, f.input(t))
	wantErr(t, err, domain.ErrForbidden)
	_, err = f.services.Report(ctx, f.mech1, date(t, "2026-05-01"), date(t, "2026-05-31"))
	wantErr(t, err, domain.ErrForbidden)
}

func TestSatuUnitSatuServiceAktif(t *testing.T) {
	f := setupService(t)
	f.order(t)
	_, err := f.services.Create(ctx, f.admin, f.input(t))
	wantConflict(t, err)
}
