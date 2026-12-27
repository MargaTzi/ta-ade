package domain

import "strings"

type ScheduleStatus string

const (
	ScheduleSafe ScheduleStatus = "aman"
	ScheduleSoon ScheduleStatus = "segera"
	ScheduleLate ScheduleStatus = "terlambat"

	soonDays = 7
)

// Unit adalah alat berat milik pelanggan yang dirawat bengkel.
type Unit struct {
	ID              int64
	Type            string
	Brand           string
	Model           string
	SerialNumber    string
	Year            int
	HourMeter       int
	OwnerName       string
	OwnerPhone      string
	IntervalMonths  int
	LastServiceDate Date
}

func (u Unit) Name() string { return u.Type + " " + u.Brand + " " + u.Model }

func (u Unit) NextServiceDate() Date { return u.LastServiceDate.AddMonths(u.IntervalMonths) }

func (u Unit) Schedule(today Date) ScheduleStatus {
	next := u.NextServiceDate()
	switch {
	case next.Compare(today) < 0:
		return ScheduleLate
	case next.Compare(today.AddDays(soonDays)) <= 0:
		return ScheduleSoon
	default:
		return ScheduleSafe
	}
}

func (u *Unit) Validate(today Date) error {
	for _, f := range []struct {
		value *string
		label string
		max   int
	}{
		{&u.Type, "jenis alat", 50}, {&u.Brand, "merek", 50}, {&u.Model, "model", 50},
		{&u.SerialNumber, "nomor seri", 50}, {&u.OwnerName, "nama pemilik", 100}, {&u.OwnerPhone, "nomor HP pemilik", 20},
	} {
		*f.value = strings.TrimSpace(*f.value)
		if *f.value == "" || len(*f.value) > f.max {
			return ValidationError{f.label + " wajib diisi dan tidak boleh terlalu panjang"}
		}
	}
	u.SerialNumber = strings.ToUpper(u.SerialNumber)
	if u.Year < 1950 || u.Year > today.t.Year()+1 {
		return ValidationError{"tahun pembuatan tidak valid"}
	}
	if u.HourMeter < 0 {
		return ValidationError{"hour meter tidak boleh negatif"}
	}
	if u.IntervalMonths < 1 || u.IntervalMonths > 60 {
		return ValidationError{"interval service harus 1-60 bulan"}
	}
	if u.LastServiceDate.IsZero() || u.LastServiceDate.Compare(today) > 0 {
		return ValidationError{"tanggal service terakhir wajib diisi dan tidak boleh di masa depan"}
	}
	return nil
}
