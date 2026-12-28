package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

type OrderRepository struct{ db *DB }

func NewOrderRepository(db *DB) *OrderRepository { return &OrderRepository{db} }

const selectOrder = `
	SELECT id, unit_id, mechanic_id, description, scheduled_date, status, notes, hour_meter, started_at, completed_at
	FROM service_orders`

func scanOrder(row pgx.Row) (domain.ServiceOrder, error) {
	var o domain.ServiceOrder
	var scheduled time.Time
	var status string
	var started, completed *time.Time
	err := row.Scan(&o.ID, &o.UnitID, &o.MechanicID, &o.Description, &scheduled, &status,
		&o.Notes, &o.HourMeter, &started, &completed)
	if err != nil {
		return domain.ServiceOrder{}, translate(err)
	}
	o.ScheduledDate, o.Status = domain.DateOf(scheduled), domain.OrderStatus(status)
	if started != nil {
		o.StartedAt = started.Local()
	}
	if completed != nil {
		o.CompletedAt = completed.Local()
	}
	return o, nil
}

// nullTime menyimpan waktu kosong sebagai NULL.
func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (r *OrderRepository) List(ctx context.Context, f usecase.OrderFilter) ([]domain.ServiceOrder, error) {
	statuses := make([]string, 0, len(f.Statuses))
	for _, s := range f.Statuses {
		statuses = append(statuses, string(s))
	}
	return list(ctx, r.db.q(ctx), scanOrder, selectOrder+`
		WHERE ($1::bigint = 0 OR unit_id = $1::bigint)
		  AND ($2::bigint = 0 OR mechanic_id = $2::bigint)
		  AND (cardinality($3::text[]) = 0 OR status = ANY($3::text[]))
		ORDER BY id`, f.UnitID, f.MechanicID, statuses)
}

func (r *OrderRepository) FindByID(ctx context.Context, id int64) (domain.ServiceOrder, error) {
	return scanOrder(r.db.q(ctx).QueryRow(ctx, selectOrder+` WHERE id = $1`+lock(ctx), id))
}

func (r *OrderRepository) Create(ctx context.Context, o domain.ServiceOrder) (domain.ServiceOrder, error) {
	err := r.db.q(ctx).QueryRow(ctx, `
		INSERT INTO service_orders (unit_id, mechanic_id, description, scheduled_date, status,
		                            notes, hour_meter, started_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		o.UnitID, o.MechanicID, o.Description, o.ScheduledDate.Time(), string(o.Status),
		o.Notes, o.HourMeter, nullTime(o.StartedAt), nullTime(o.CompletedAt)).Scan(&o.ID)
	return o, translate(err)
}

func (r *OrderRepository) Update(ctx context.Context, o domain.ServiceOrder) error {
	return r.db.execOne(ctx, `
		UPDATE service_orders
		SET unit_id = $1, mechanic_id = $2, description = $3, scheduled_date = $4, status = $5,
		    notes = $6, hour_meter = $7, started_at = $8, completed_at = $9
		WHERE id = $10`,
		o.UnitID, o.MechanicID, o.Description, o.ScheduledDate.Time(), string(o.Status),
		o.Notes, o.HourMeter, nullTime(o.StartedAt), nullTime(o.CompletedAt), o.ID)
}

func (r *OrderRepository) Delete(ctx context.Context, id int64) error {
	return r.db.execOne(ctx, `DELETE FROM service_orders WHERE id = $1`, id)
}
