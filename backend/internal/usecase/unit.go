package usecase

import (
	"context"

	"service-alat-berat/internal/domain"
)

type Units struct {
	units  UnitRepository
	orders OrderRepository
	tx     TxManager
	now    Clock
}

func NewUnits(u UnitRepository, o OrderRepository, tx TxManager, now Clock) *Units {
	return &Units{u, o, tx, now}
}

// UnitView adalah unit beserta status jadwalnya per hari ini.
type UnitView struct {
	Unit     domain.Unit
	Schedule domain.ScheduleStatus
}

func (s *Units) view(u domain.Unit) UnitView {
	return UnitView{u, u.Schedule(domain.DateOf(s.now()))}
}

func (s *Units) List(ctx context.Context, actor Actor) ([]UnitView, error) {
	if err := actor.require(domain.UnitView); err != nil {
		return nil, err
	}
	units, err := s.units.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UnitView, 0, len(units))
	for _, u := range units {
		out = append(out, s.view(u))
	}
	return out, nil
}

func (s *Units) Create(ctx context.Context, actor Actor, u domain.Unit) (UnitView, error) {
	if err := actor.require(domain.UnitCreate); err != nil {
		return UnitView{}, err
	}
	if err := u.Validate(domain.DateOf(s.now())); err != nil {
		return UnitView{}, err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) (err error) {
		u, err = s.units.Create(ctx, u)
		return err
	})
	return s.view(u), err
}

func (s *Units) Update(ctx context.Context, actor Actor, u domain.Unit) (UnitView, error) {
	if err := actor.require(domain.UnitUpdate); err != nil {
		return UnitView{}, err
	}
	if err := u.Validate(domain.DateOf(s.now())); err != nil {
		return UnitView{}, err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error { return s.units.Update(ctx, u) })
	return s.view(u), err
}

func (s *Units) Delete(ctx context.Context, actor Actor, id int64) error {
	if err := actor.require(domain.UnitDelete); err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		orders, err := s.orders.List(ctx, OrderFilter{UnitID: id})
		if err != nil {
			return err
		}
		if len(orders) > 0 {
			return domain.ConflictError{Message: "unit memiliki data service sehingga tidak dapat dihapus"}
		}
		return s.units.Delete(ctx, id)
	})
}
