package http

import (
	"net/http"
	"time"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

type unitInput struct {
	Type            string `json:"type"`
	Brand           string `json:"brand"`
	Model           string `json:"model"`
	SerialNumber    string `json:"serialNumber"`
	Year            int    `json:"year"`
	HourMeter       int    `json:"hourMeter"`
	OwnerName       string `json:"ownerName"`
	OwnerPhone      string `json:"ownerPhone"`
	IntervalMonths  int    `json:"intervalMonths"`
	LastServiceDate string `json:"lastServiceDate"`
}

type unitDTO struct {
	ID int64 `json:"id"`
	unitInput
	Name            string `json:"name"`
	NextServiceDate string `json:"nextServiceDate"`
	Schedule        string `json:"schedule"`
}

type orderInput struct {
	UnitID        int64  `json:"unitId"`
	MechanicID    int64  `json:"mechanicId"`
	Description   string `json:"description"`
	ScheduledDate string `json:"scheduledDate"`
}

type orderDTO struct {
	ID int64 `json:"id"`
	orderInput
	UnitName      string `json:"unitName"`
	SerialNumber  string `json:"serialNumber"`
	OwnerName     string `json:"ownerName"`
	UnitHourMeter int    `json:"unitHourMeter"`
	MechanicName  string `json:"mechanicName"`
	Status        string `json:"status"`
	Notes         string `json:"notes"`
	HourMeter     int    `json:"hourMeter"`
	CompletedDate string `json:"completedDate"`
}

type dashboardDTO struct {
	ShowUnits    bool                          `json:"showUnits"`
	ShowServices bool                          `json:"showServices"`
	Counts       map[domain.ScheduleStatus]int `json:"counts"`
	Attention    []unitDTO                     `json:"attention"`
	Active       []orderDTO                    `json:"active"`
	UpdatedAt    time.Time                     `json:"updatedAt"`
}

func toUnit(v usecase.UnitView) unitDTO {
	u := v.Unit
	return unitDTO{u.ID, unitInput{u.Type, u.Brand, u.Model, u.SerialNumber, u.Year, u.HourMeter, u.OwnerName,
		u.OwnerPhone, u.IntervalMonths, u.LastServiceDate.String()}, u.Name(), u.NextServiceDate().String(), string(v.Schedule)}
}

func toOrder(v usecase.OrderView) orderDTO {
	o := v.Order
	d := orderDTO{ID: o.ID, orderInput: orderInput{o.UnitID, o.MechanicID, o.Description, o.ScheduledDate.String()},
		UnitName: v.Unit.Name(), SerialNumber: v.Unit.SerialNumber, OwnerName: v.Unit.OwnerName, UnitHourMeter: v.Unit.HourMeter,
		MechanicName: v.Mechanic.Name, Status: string(o.Status), Notes: o.Notes, HourMeter: o.HourMeter}
	if !o.CompletedAt.IsZero() {
		d.CompletedDate = domain.DateOf(o.CompletedAt).String()
	}
	return d
}

func mapAll[A, B any](in []A, fn func(A) B) []B {
	out := make([]B, 0, len(in))
	for _, x := range in {
		out = append(out, fn(x))
	}
	return out
}

func sendOne[A, B any](w http.ResponseWriter, status int, v A, err error, fn func(A) B) error {
	if err != nil {
		return err
	}
	writeJSON(w, status, fn(v))
	return nil
}

func sendList[A, B any](w http.ResponseWriter, v []A, err error, fn func(A) B) error {
	return sendOne(w, http.StatusOK, v, err, func(v []A) []B { return mapAll(v, fn) })
}

func sendDeleted(w http.ResponseWriter, err error) error {
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	}
	return err
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	d, err := h.Dashboard.Get(r.Context(), a)
	return sendOne(w, http.StatusOK, d, err, func(d usecase.DashboardData) dashboardDTO {
		return dashboardDTO{d.ShowUnits, d.ShowServices, d.Counts, mapAll(d.Attention, toUnit), mapAll(d.Active, toOrder), d.UpdatedAt}
	})
}

func readUnit(w http.ResponseWriter, r *http.Request) (domain.Unit, error) {
	var in unitInput
	if err := decode(w, r, &in); err != nil {
		return domain.Unit{}, err
	}
	last, err := domain.ParseDate(in.LastServiceDate)
	return domain.Unit{Type: in.Type, Brand: in.Brand, Model: in.Model, SerialNumber: in.SerialNumber, Year: in.Year,
		HourMeter: in.HourMeter, OwnerName: in.OwnerName, OwnerPhone: in.OwnerPhone, IntervalMonths: in.IntervalMonths,
		LastServiceDate: last}, err
}

func (h *Handler) listUnits(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	v, err := h.Units.List(r.Context(), a)
	return sendList(w, v, err, toUnit)
}

func (h *Handler) createUnit(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	u, err := readUnit(w, r)
	if err != nil {
		return err
	}
	v, err := h.Units.Create(r.Context(), a, u)
	return sendOne(w, http.StatusCreated, v, err, toUnit)
}

func (h *Handler) updateUnit(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	u, err := readUnit(w, r)
	if err != nil {
		return err
	}
	u.ID = id
	v, err := h.Units.Update(r.Context(), a, u)
	return sendOne(w, http.StatusOK, v, err, toUnit)
}

func (h *Handler) deleteUnit(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return sendDeleted(w, h.Units.Delete(r.Context(), a, id))
}

func (h *Handler) unitHistory(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := h.Services.UnitHistory(r.Context(), a, id)
	return sendList(w, v, err, toOrder)
}

func readOrder(w http.ResponseWriter, r *http.Request) (usecase.OrderInput, error) {
	var in orderInput
	if err := decode(w, r, &in); err != nil {
		return usecase.OrderInput{}, err
	}
	date, err := domain.ParseDate(in.ScheduledDate)
	return usecase.OrderInput{UnitID: in.UnitID, MechanicID: in.MechanicID, Description: in.Description, ScheduledDate: date}, err
}

func (h *Handler) listServices(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	v, err := h.Services.List(r.Context(), a)
	return sendList(w, v, err, toOrder)
}

func (h *Handler) serviceOptions(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	type option struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	o, err := h.Services.Options(r.Context(), a)
	return sendOne(w, http.StatusOK, o, err, func(o usecase.OrderOptions) map[string][]option {
		return map[string][]option{
			"units":     mapAll(o.Units, func(u domain.Unit) option { return option{u.ID, u.Name() + " (" + u.SerialNumber + ")"} }),
			"mechanics": mapAll(o.Mechanics, func(u domain.User) option { return option{u.ID, u.Name} }),
		}
	})
}

func (h *Handler) createService(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	in, err := readOrder(w, r)
	if err != nil {
		return err
	}
	v, err := h.Services.Create(r.Context(), a, in)
	return sendOne(w, http.StatusCreated, v, err, toOrder)
}

func (h *Handler) updateService(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	in, err := readOrder(w, r)
	if err != nil {
		return err
	}
	v, err := h.Services.Update(r.Context(), a, id, in)
	return sendOne(w, http.StatusOK, v, err, toOrder)
}

func (h *Handler) deleteService(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return sendDeleted(w, h.Services.Delete(r.Context(), a, id))
}

func (h *Handler) startService(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := h.Services.Start(r.Context(), a, id)
	return sendOne(w, http.StatusOK, v, err, toOrder)
}

func (h *Handler) finishService(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Notes     string `json:"notes"`
		HourMeter int    `json:"hourMeter"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	v, err := h.Services.Finish(r.Context(), a, id, in.Notes, in.HourMeter)
	return sendOne(w, http.StatusOK, v, err, toOrder)
}

func (h *Handler) serviceReport(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	from, err := domain.ParseDate(r.URL.Query().Get("from"))
	if err != nil {
		return err
	}
	to, err := domain.ParseDate(r.URL.Query().Get("to"))
	if err != nil {
		return err
	}
	v, err := h.Services.Report(r.Context(), a, from, to)
	return sendList(w, v, err, toOrder)
}
