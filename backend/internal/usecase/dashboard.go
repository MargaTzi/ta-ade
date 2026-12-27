package usecase

import (
	"context"
	"slices"
	"time"

	"service-alat-berat/internal/domain"
)

type Dashboard struct {
	units    *Units
	services *Services
}

func NewDashboard(u *Units, s *Services) *Dashboard { return &Dashboard{u, s} }

type DashboardData struct {
	ShowUnits    bool
	ShowServices bool
	Counts       map[domain.ScheduleStatus]int
	Attention    []UnitView // unit segera atau terlambat, paling mendesak lebih dulu
	Active       []OrderView
	UpdatedAt    time.Time
}

// Get hanya mengisi bagian yang boleh dilihat actor.
func (d *Dashboard) Get(ctx context.Context, actor Actor) (DashboardData, error) {
	out := DashboardData{
		ShowUnits:    actor.Role.Has(domain.UnitView),
		ShowServices: actor.Role.Has(domain.ServiceView) || actor.Role.Has(domain.ServiceWork),
		Counts:       map[domain.ScheduleStatus]int{domain.ScheduleSafe: 0, domain.ScheduleSoon: 0, domain.ScheduleLate: 0},
		UpdatedAt:    d.units.now(),
	}
	if out.ShowUnits {
		units, err := d.units.List(ctx, actor)
		if err != nil {
			return out, err
		}
		for _, u := range units {
			out.Counts[u.Schedule]++
			if u.Schedule != domain.ScheduleSafe {
				out.Attention = append(out.Attention, u)
			}
		}
		slices.SortFunc(out.Attention, func(a, b UnitView) int {
			return a.Unit.NextServiceDate().Compare(b.Unit.NextServiceDate())
		})
	}
	if out.ShowServices {
		var err error
		if out.Active, err = d.services.visible(ctx, actor, activeStatuses); err != nil {
			return out, err
		}
	}
	return out, nil
}
