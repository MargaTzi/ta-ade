package usecase

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"service-alat-berat/internal/domain"
)

type Services struct {
	orders OrderRepository
	units  UnitRepository
	users  UserRepository
	roles  RoleRepository
	tx     TxManager
	now    Clock
}

func NewServices(o OrderRepository, un UnitRepository, us UserRepository, r RoleRepository, tx TxManager, now Clock) *Services {
	return &Services{o, un, us, r, tx, now}
}

type OrderView struct {
	Order    domain.ServiceOrder
	Unit     domain.Unit
	Mechanic domain.User
}

type OrderInput struct {
	UnitID        int64
	MechanicID    int64
	Description   string
	ScheduledDate domain.Date
}

var activeStatuses = []domain.OrderStatus{domain.OrderAssigned, domain.OrderInProgress}

// List menampilkan semua service, atau hanya tugas sendiri bagi mekanik.
func (s *Services) List(ctx context.Context, actor Actor) ([]OrderView, error) {
	return s.visible(ctx, actor, nil)
}

func (s *Services) visible(ctx context.Context, actor Actor, statuses []domain.OrderStatus) ([]OrderView, error) {
	f := OrderFilter{Statuses: statuses}
	if !actor.Role.Has(domain.ServiceView) {
		if err := actor.require(domain.ServiceWork); err != nil {
			return nil, err
		}
		f.MechanicID = actor.User.ID
	}
	return s.views(ctx, f)
}

// UnitHistory berisi service yang sudah selesai untuk satu unit.
func (s *Services) UnitHistory(ctx context.Context, actor Actor, unitID int64) ([]OrderView, error) {
	if err := actor.require(domain.UnitView); err != nil {
		return nil, err
	}
	if _, err := s.units.FindByID(ctx, unitID); err != nil {
		return nil, err
	}
	return s.views(ctx, OrderFilter{UnitID: unitID, Statuses: []domain.OrderStatus{domain.OrderDone}})
}

// Report berisi service yang selesai pada rentang tanggal, termasuk kedua ujungnya.
func (s *Services) Report(ctx context.Context, actor Actor, from, to domain.Date) ([]OrderView, error) {
	if err := actor.require(domain.ReportView); err != nil {
		return nil, err
	}
	if from.Compare(to) > 0 {
		return nil, domain.ValidationError{Message: "tanggal awal tidak boleh setelah tanggal akhir"}
	}
	views, err := s.views(ctx, OrderFilter{Statuses: []domain.OrderStatus{domain.OrderDone}})
	if err != nil {
		return nil, err
	}
	views = slices.DeleteFunc(views, func(v OrderView) bool {
		d := domain.DateOf(v.Order.CompletedAt)
		return d.Compare(from) < 0 || d.Compare(to) > 0
	})
	slices.SortStableFunc(views, func(a, b OrderView) int { return a.Order.CompletedAt.Compare(b.Order.CompletedAt) })
	return views, nil
}

type OrderOptions struct {
	Units     []domain.Unit
	Mechanics []domain.User
}

func (s *Services) Options(ctx context.Context, actor Actor) (OrderOptions, error) {
	if actor.require(domain.ServiceCreate) != nil && actor.require(domain.ServiceUpdate) != nil {
		return OrderOptions{}, domain.ErrForbidden
	}
	units, err := s.units.List(ctx)
	if err != nil {
		return OrderOptions{}, err
	}
	users, err := s.users.List(ctx)
	if err != nil {
		return OrderOptions{}, err
	}
	out := OrderOptions{Units: units}
	for _, u := range users {
		ok, err := s.isMechanic(ctx, u)
		if err != nil {
			return OrderOptions{}, err
		}
		if ok {
			out.Mechanics = append(out.Mechanics, u)
		}
	}
	return out, nil
}

func (s *Services) Create(ctx context.Context, actor Actor, in OrderInput) (OrderView, error) {
	if err := actor.require(domain.ServiceCreate); err != nil {
		return OrderView{}, err
	}
	o := domain.ServiceOrder{UnitID: in.UnitID, MechanicID: in.MechanicID, Description: in.Description,
		ScheduledDate: in.ScheduledDate, Status: domain.OrderAssigned}
	return s.change(ctx, func(ctx context.Context) (domain.ServiceOrder, error) {
		if err := s.check(ctx, &o); err != nil {
			return o, err
		}
		return s.orders.Create(ctx, o)
	})
}

func (s *Services) Update(ctx context.Context, actor Actor, id int64, in OrderInput) (OrderView, error) {
	if err := actor.require(domain.ServiceUpdate); err != nil {
		return OrderView{}, err
	}
	return s.change(ctx, func(ctx context.Context) (domain.ServiceOrder, error) {
		o, err := s.orders.FindByID(ctx, id)
		if err != nil {
			return o, err
		}
		if o.Status == domain.OrderDone {
			return o, domain.ConflictError{Message: "service yang sudah selesai tidak dapat diubah"}
		}
		if o.Status == domain.OrderInProgress && in.UnitID != o.UnitID {
			return o, domain.ConflictError{Message: "unit tidak dapat diganti setelah service dimulai"}
		}
		o.UnitID, o.MechanicID, o.Description, o.ScheduledDate = in.UnitID, in.MechanicID, in.Description, in.ScheduledDate
		if err := s.check(ctx, &o); err != nil {
			return o, err
		}
		return o, s.orders.Update(ctx, o)
	})
}

func (s *Services) Start(ctx context.Context, actor Actor, id int64) (OrderView, error) {
	return s.change(ctx, func(ctx context.Context) (domain.ServiceOrder, error) {
		o, err := s.workable(ctx, actor, id)
		if err != nil {
			return o, err
		}
		if err := o.Start(s.now()); err != nil {
			return o, err
		}
		return o, s.orders.Update(ctx, o)
	})
}

// Finish mengubah service dan jadwal unit dalam satu transaksi.
func (s *Services) Finish(ctx context.Context, actor Actor, id int64, notes string, hourMeter int) (OrderView, error) {
	return s.change(ctx, func(ctx context.Context) (domain.ServiceOrder, error) {
		o, err := s.workable(ctx, actor, id)
		if err != nil {
			return o, err
		}
		unit, err := s.units.FindByID(ctx, o.UnitID)
		if err != nil {
			return o, err
		}
		if err := o.Finish(&unit, notes, hourMeter, s.now()); err != nil {
			return o, err
		}
		if err := s.orders.Update(ctx, o); err != nil {
			return o, err
		}
		return o, s.units.Update(ctx, unit)
	})
}

// Delete hanya untuk membatalkan tugas yang belum dimulai; riwayat tidak boleh hilang.
func (s *Services) Delete(ctx context.Context, actor Actor, id int64) error {
	if err := actor.require(domain.ServiceDelete); err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		o, err := s.orders.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if o.Status != domain.OrderAssigned {
			return domain.ConflictError{Message: "hanya service yang belum dimulai yang dapat dihapus"}
		}
		return s.orders.Delete(ctx, id)
	})
}

func (s *Services) change(ctx context.Context, fn func(context.Context) (domain.ServiceOrder, error)) (OrderView, error) {
	var out OrderView
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		o, err := fn(ctx)
		if err != nil {
			return err
		}
		out, err = s.view(ctx, o)
		return err
	})
	return out, err
}

func (s *Services) check(ctx context.Context, o *domain.ServiceOrder) error {
	if err := o.Validate(); err != nil {
		return err
	}
	if _, err := s.units.FindByID(ctx, o.UnitID); err != nil {
		return missing(err, "unit tidak ditemukan")
	}
	mechanic, err := s.users.FindByID(ctx, o.MechanicID)
	if err != nil {
		return missing(err, "mekanik tidak ditemukan")
	}
	ok, err := s.isMechanic(ctx, mechanic)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ValidationError{Message: "user yang dipilih bukan mekanik aktif"}
	}
	active, err := s.orders.List(ctx, OrderFilter{UnitID: o.UnitID, Statuses: activeStatuses})
	if err != nil {
		return err
	}
	if slices.ContainsFunc(active, func(x domain.ServiceOrder) bool { return x.ID != o.ID }) {
		return domain.ConflictError{Message: "unit ini masih memiliki service yang belum selesai"}
	}
	return nil
}

func missing(err error, msg string) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ValidationError{Message: msg}
	}
	return err
}

// isMechanic: user aktif yang rolenya boleh mengerjakan service.
func (s *Services) isMechanic(ctx context.Context, u domain.User) (bool, error) {
	role, err := s.roles.FindByID(ctx, u.RoleID)
	return err == nil && u.Active && role.Has(domain.ServiceWork), err
}

func (s *Services) workable(ctx context.Context, actor Actor, id int64) (domain.ServiceOrder, error) {
	if !actor.Role.Has(domain.ServiceUpdate) && !actor.Role.Has(domain.ServiceWork) {
		return domain.ServiceOrder{}, domain.ErrForbidden
	}
	o, err := s.orders.FindByID(ctx, id)
	if err == nil && !actor.Role.Has(domain.ServiceUpdate) && o.MechanicID != actor.User.ID {
		err = domain.ErrForbidden
	}
	return o, err
}

func (s *Services) view(ctx context.Context, o domain.ServiceOrder) (OrderView, error) {
	unit, err := s.units.FindByID(ctx, o.UnitID)
	if err != nil {
		return OrderView{}, err
	}
	mechanic, err := s.users.FindByID(ctx, o.MechanicID)
	return OrderView{o, unit, mechanic}, err
}

// views mengurutkan service terbaru lebih dulu.
func (s *Services) views(ctx context.Context, f OrderFilter) ([]OrderView, error) {
	orders, err := s.orders.List(ctx, f)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(orders, func(a, b domain.ServiceOrder) int { return cmp.Compare(b.ID, a.ID) })
	out := make([]OrderView, 0, len(orders))
	for _, o := range orders {
		v, err := s.view(ctx, o)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
