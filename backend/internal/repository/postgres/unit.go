package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"service-alat-berat/internal/domain"
)

type UnitRepository struct{ db *DB }

func NewUnitRepository(db *DB) *UnitRepository { return &UnitRepository{db} }

const selectUnit = `
	SELECT id, type, brand, model, serial_number, year, hour_meter,
	       owner_name, owner_phone, interval_months, last_service_date
	FROM units`

func scanUnit(row pgx.Row) (domain.Unit, error) {
	var u domain.Unit
	var last time.Time
	err := row.Scan(&u.ID, &u.Type, &u.Brand, &u.Model, &u.SerialNumber, &u.Year, &u.HourMeter,
		&u.OwnerName, &u.OwnerPhone, &u.IntervalMonths, &last)
	if err != nil {
		return domain.Unit{}, translate(err)
	}
	u.LastServiceDate = domain.DateOf(last)
	return u, nil
}

func (r *UnitRepository) List(ctx context.Context) ([]domain.Unit, error) {
	return list(ctx, r.db.q(ctx), scanUnit, selectUnit+` ORDER BY id`)
}

func (r *UnitRepository) FindByID(ctx context.Context, id int64) (domain.Unit, error) {
	return scanUnit(r.db.q(ctx).QueryRow(ctx, selectUnit+` WHERE id = $1`+lock(ctx), id))
}

func (r *UnitRepository) Create(ctx context.Context, u domain.Unit) (domain.Unit, error) {
	err := r.db.q(ctx).QueryRow(ctx, `
		INSERT INTO units (type, brand, model, serial_number, year, hour_meter,
		                   owner_name, owner_phone, interval_months, last_service_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		u.Type, u.Brand, u.Model, u.SerialNumber, u.Year, u.HourMeter,
		u.OwnerName, u.OwnerPhone, u.IntervalMonths, u.LastServiceDate.Time()).Scan(&u.ID)
	return u, translate(err)
}

func (r *UnitRepository) Update(ctx context.Context, u domain.Unit) error {
	return r.db.execOne(ctx, `
		UPDATE units
		SET type = $1, brand = $2, model = $3, serial_number = $4, year = $5, hour_meter = $6,
		    owner_name = $7, owner_phone = $8, interval_months = $9, last_service_date = $10
		WHERE id = $11`,
		u.Type, u.Brand, u.Model, u.SerialNumber, u.Year, u.HourMeter,
		u.OwnerName, u.OwnerPhone, u.IntervalMonths, u.LastServiceDate.Time(), u.ID)
}

func (r *UnitRepository) Delete(ctx context.Context, id int64) error {
	return r.db.execOne(ctx, `DELETE FROM units WHERE id = $1`, id)
}
