package main

import (
	"context"
	"time"

	"service-alat-berat/internal/config"
	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

// seed mengisi akun awal dan data contoh, hanya bila penyimpanan masih kosong.
func seed(ctx context.Context, c config.Config, st store, h usecase.PasswordHasher) error {
	return st.tx.WithinTx(ctx, func(ctx context.Context) error {
		existing, err := st.roles.List(ctx)
		if err != nil || len(existing) > 0 {
			return err
		}
		return seedAll(ctx, c, st, h)
	})
}

func seedAll(ctx context.Context, c config.Config, st store, h usecase.PasswordHasher) error {
	var mechanicID int64
	for _, s := range []struct {
		role           domain.Role
		name, username string
		password       string
	}{
		{domain.Role{Name: "Admin", Description: "Akses penuh ke sistem", Permissions: domain.AllPermissions(), IsSystem: true},
			"Administrator", "admin", c.SeedAdminPassword},
		{domain.Role{Name: "Mekanik", Description: "Mengerjakan service yang ditugaskan",
			Permissions: []domain.Permission{domain.UnitView, domain.ServiceWork}},
			"Mekanik Contoh", "mekanik", c.SeedMechanicPassword},
	} {
		if err := domain.ValidatePassword(s.password); err != nil {
			return err
		}
		role, err := st.roles.Create(ctx, s.role)
		if err != nil {
			return err
		}
		hash, err := h.Hash(s.password)
		if err != nil {
			return err
		}
		u, err := st.users.Create(ctx, domain.User{Name: s.name, Username: s.username, PasswordHash: hash, RoleID: role.ID, Active: true})
		if err != nil {
			return err
		}
		mechanicID = u.ID
	}
	return seedSamples(ctx, st.units, st.orders, mechanicID)
}

func seedSamples(ctx context.Context, units usecase.UnitRepository, orders usecase.OrderRepository, mechanicID int64) error {
	now := time.Now()
	today := domain.DateOf(now)
	samples := []domain.Unit{
		{Type: "Excavator", Brand: "Komatsu", Model: "PC200-8", SerialNumber: "CONTOH-001", Year: 2018, HourMeter: 5230,
			OwnerName: "Pelanggan Contoh A", OwnerPhone: "0800000001", IntervalMonths: 3, LastServiceDate: today.AddMonths(-3).AddDays(-12)},
		{Type: "Bulldozer", Brand: "Caterpillar", Model: "D6R", SerialNumber: "CONTOH-002", Year: 2016, HourMeter: 8410,
			OwnerName: "Pelanggan Contoh A", OwnerPhone: "0800000001", IntervalMonths: 3, LastServiceDate: today.AddMonths(-3).AddDays(4)},
		{Type: "Wheel Loader", Brand: "Komatsu", Model: "WA380", SerialNumber: "CONTOH-003", Year: 2020, HourMeter: 3105,
			OwnerName: "Pelanggan Contoh B", OwnerPhone: "0800000002", IntervalMonths: 6, LastServiceDate: today},
	}
	for i, u := range samples {
		created, err := units.Create(ctx, u)
		if err != nil {
			return err
		}
		samples[i] = created
	}
	for _, o := range []domain.ServiceOrder{
		{UnitID: samples[2].ID, MechanicID: mechanicID, Description: "Service berkala 6 bulan", ScheduledDate: today,
			Status: domain.OrderDone, Notes: "Ganti oli mesin dan filter oli", HourMeter: 3105, StartedAt: now, CompletedAt: now},
		{UnitID: samples[0].ID, MechanicID: mechanicID, Description: "Service berkala 3 bulan, cek kebocoran hidrolik",
			ScheduledDate: today, Status: domain.OrderAssigned},
	} {
		if _, err := orders.Create(ctx, o); err != nil {
			return err
		}
	}
	return nil
}
