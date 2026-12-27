// Package http menerjemahkan request HTTP ke usecase dan sebaliknya.
package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

const cookieName = "session"

type Handler struct {
	Auth         *usecase.Auth
	Users        *usecase.Users
	Roles        *usecase.Roles
	Units        *usecase.Units
	Services     *usecase.Services
	Dashboard    *usecase.Dashboard
	CookieSecure bool
	SessionTTL   time.Duration
	StaticDir    string
}

type authedFunc func(w http.ResponseWriter, r *http.Request, actor usecase.Actor) error

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.login)
	mux.HandleFunc("POST /api/logout", h.logout)
	mux.HandleFunc("GET /api/me", h.authed(h.me))

	mux.HandleFunc("GET /api/dashboard", h.authed(h.dashboard))

	mux.HandleFunc("GET /api/units", h.authed(h.listUnits))
	mux.HandleFunc("POST /api/units", h.authed(h.createUnit))
	mux.HandleFunc("PUT /api/units/{id}", h.authed(h.updateUnit))
	mux.HandleFunc("DELETE /api/units/{id}", h.authed(h.deleteUnit))
	mux.HandleFunc("GET /api/units/{id}/history", h.authed(h.unitHistory))

	mux.HandleFunc("GET /api/services", h.authed(h.listServices))
	mux.HandleFunc("GET /api/services/options", h.authed(h.serviceOptions))
	mux.HandleFunc("POST /api/services", h.authed(h.createService))
	mux.HandleFunc("PUT /api/services/{id}", h.authed(h.updateService))
	mux.HandleFunc("DELETE /api/services/{id}", h.authed(h.deleteService))
	mux.HandleFunc("POST /api/services/{id}/start", h.authed(h.startService))
	mux.HandleFunc("POST /api/services/{id}/finish", h.authed(h.finishService))
	mux.HandleFunc("GET /api/reports/services", h.authed(h.serviceReport))

	mux.HandleFunc("GET /api/users", h.authed(h.listUsers))
	mux.HandleFunc("GET /api/users/role-options", h.authed(h.roleOptions))
	mux.HandleFunc("POST /api/users", h.authed(h.createUser))
	mux.HandleFunc("PUT /api/users/{id}", h.authed(h.updateUser))
	mux.HandleFunc("DELETE /api/users/{id}", h.authed(h.deleteUser))

	mux.HandleFunc("GET /api/permissions", h.authed(h.permissions))
	mux.HandleFunc("GET /api/roles", h.authed(h.listRoles))
	mux.HandleFunc("POST /api/roles", h.authed(h.createRole))
	mux.HandleFunc("PUT /api/roles/{id}", h.authed(h.updateRole))
	mux.HandleFunc("DELETE /api/roles/{id}", h.authed(h.deleteRole))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeError(w, r, domain.ErrNotFound) })
	mux.HandleFunc("/", h.spa)
	// CrossOriginProtection menolak request pengubah data dari situs lain (CSRF).
	return secureHeaders(http.NewCrossOriginProtection().Handler(mux))
}

func (h *Handler) authed(next authedFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			writeError(w, r, domain.ErrUnauthorized)
			return
		}
		actor, err := h.Auth.Authenticate(r.Context(), c.Value)
		if err == nil {
			err = next(w, r, actor)
		}
		if err != nil {
			writeError(w, r, err)
		}
	}
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// spa melayani hasil build Vue; route yang bukan file diarahkan ke index.html.
func (h *Handler) spa(w http.ResponseWriter, r *http.Request) {
	file := filepath.Join(h.StaticDir, filepath.FromSlash(filepath.Clean("/"+r.URL.Path)))
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		file = filepath.Join(h.StaticDir, "index.html")
	}
	http.ServeFile(w, r, file)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	token, actor, err := h.Auth.Login(r.Context(), in.Username, in.Password, ip)
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.setCookie(w, token, int(h.SessionTTL.Seconds()))
	writeJSON(w, http.StatusOK, toMe(actor))
}

func (h *Handler) logout(w http.ResponseWriter, _ *http.Request) {
	h.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: h.CookieSecure, SameSite: http.SameSiteStrictMode})
}

func (h *Handler) me(w http.ResponseWriter, _ *http.Request, a usecase.Actor) error {
	writeJSON(w, http.StatusOK, toMe(a))
	return nil
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	list, err := h.Users.List(r.Context(), a)
	if err != nil {
		return err
	}
	out := make([]userDTO, 0, len(list))
	for _, u := range list {
		out = append(out, toUser(u))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (h *Handler) roleOptions(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	roles, err := h.Users.RoleOptions(r.Context(), a)
	if err != nil {
		return err
	}
	type option struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	out := make([]option, 0, len(roles))
	for _, x := range roles {
		out = append(out, option{x.ID, x.Name})
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	u, err := h.Users.Create(r.Context(), a, usecase.UserInput(in))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, toUser(u))
	return nil
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	u, err := h.Users.Update(r.Context(), a, id, usecase.UserInput(in))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toUser(u))
	return nil
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := h.Users.Delete(r.Context(), a, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) permissions(w http.ResponseWriter, _ *http.Request, a usecase.Actor) error {
	if !a.Role.Has(domain.RoleView) {
		return domain.ErrForbidden
	}
	writeJSON(w, http.StatusOK, domain.AllPermissions())
	return nil
}

func (h *Handler) listRoles(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	roles, err := h.Roles.List(r.Context(), a)
	if err != nil {
		return err
	}
	out := make([]roleDTO, 0, len(roles))
	for _, x := range roles {
		out = append(out, toRole(x))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (h *Handler) createRole(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	var in roleInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	x, err := h.Roles.Create(r.Context(), a, usecase.RoleInput(in))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, toRole(x))
	return nil
}

func (h *Handler) updateRole(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in roleInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	x, err := h.Roles.Update(r.Context(), a, id, usecase.RoleInput(in))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toRole(x))
	return nil
}

func (h *Handler) deleteRole(w http.ResponseWriter, r *http.Request, a usecase.Actor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := h.Roles.Delete(r.Context(), a, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, domain.ErrNotFound
	}
	return id, nil
}

func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return domain.ValidationError{Message: "format data tidak valid"}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var ve domain.ValidationError
	var ce domain.ConflictError
	status, msg := http.StatusInternalServerError, "terjadi kesalahan pada server"
	switch {
	case errors.As(err, &ve):
		status, msg = http.StatusBadRequest, err.Error()
	case errors.As(err, &ce):
		status, msg = http.StatusConflict, err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, msg = http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrBadLogin):
		status, msg = http.StatusUnauthorized, err.Error()
	case errors.Is(err, domain.ErrForbidden):
		status, msg = http.StatusForbidden, err.Error()
	case errors.Is(err, domain.ErrTooMany):
		status, msg = http.StatusTooManyRequests, err.Error()
	default:
		slog.Error("request gagal", "method", r.Method, "path", r.URL.Path, "err", err)
	}
	writeJSON(w, status, map[string]string{"error": msg})
}
