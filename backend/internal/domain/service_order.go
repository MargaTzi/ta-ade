package domain

import (
	"strings"
	"time"
)

type OrderStatus string

const (
	OrderAssigned   OrderStatus = "ditugaskan"
	OrderInProgress OrderStatus = "dikerjakan"
	OrderDone       OrderStatus = "selesai"
)

// ServiceOrder adalah satu pekerjaan service; yang selesai menjadi riwayat unit.
type ServiceOrder struct {
	ID            int64
	UnitID        int64
	MechanicID    int64
	Description   string
	ScheduledDate Date
	Status        OrderStatus
	Notes         string
	HourMeter     int
	StartedAt     time.Time
	CompletedAt   time.Time
}

func (o *ServiceOrder) Validate() error {
	o.Description = strings.TrimSpace(o.Description)
	if o.Description == "" || len(o.Description) > 500 {
		return ValidationError{"pekerjaan wajib diisi, maksimal 500 karakter"}
	}
	if o.ScheduledDate.IsZero() {
		return ValidationError{"tanggal pengerjaan wajib diisi"}
	}
	return nil
}

func (o *ServiceOrder) Start(now time.Time) error {
	if o.Status != OrderAssigned {
		return ConflictError{"hanya service berstatus ditugaskan yang dapat dimulai"}
	}
	o.Status, o.StartedAt = OrderInProgress, now
	return nil
}

// Finish menutup service dan memperbarui jadwal unit yang bersangkutan.
func (o *ServiceOrder) Finish(u *Unit, notes string, hourMeter int, now time.Time) error {
	if o.Status != OrderInProgress {
		return ConflictError{"hanya service berstatus dikerjakan yang dapat diselesaikan"}
	}
	notes = strings.TrimSpace(notes)
	if notes == "" || len(notes) > 1000 {
		return ValidationError{"hasil pekerjaan wajib diisi, maksimal 1000 karakter"}
	}
	if hourMeter < u.HourMeter {
		return ValidationError{"hour meter tidak boleh lebih kecil dari catatan terakhir unit"}
	}
	o.Status, o.Notes, o.HourMeter, o.CompletedAt = OrderDone, notes, hourMeter, now
	u.HourMeter, u.LastServiceDate = hourMeter, DateOf(now)
	return nil
}
