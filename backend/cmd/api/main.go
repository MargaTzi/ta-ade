package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"service-alat-berat/internal/config"
	delivery "service-alat-berat/internal/delivery/http"
	"service-alat-berat/internal/repository/memory"
	"service-alat-berat/internal/security"
	"service-alat-berat/internal/usecase"
)

const sessionTTL = 8 * time.Hour

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run merangkai semua dependency; hanya di sini implementasi konkret dipilih.
func run() error {
	cfg, err := config.Load(".env")
	if err != nil {
		return err
	}
	tokens, err := security.NewJWT(cfg.JWTSecret, sessionTTL)
	if err != nil {
		return err
	}
	hasher := security.Bcrypt{}
	users, roles := memory.NewUserRepository(), memory.NewRoleRepository()
	units, orders := memory.NewUnitRepository(), memory.NewOrderRepository()
	tx := memory.NewTxManager(units, orders)
	if err := seed(context.Background(), cfg, users, roles, units, orders, hasher); err != nil {
		return fmt.Errorf("data awal (cek SEED_* di .env): %w", err)
	}
	auth, err := usecase.NewAuth(users, roles, hasher, tokens, security.NewLimiter(5, 5*time.Minute))
	if err != nil {
		return err
	}
	unitUC := usecase.NewUnits(units, orders, tx, time.Now)
	serviceUC := usecase.NewServices(orders, units, users, roles, tx, time.Now)
	h := &delivery.Handler{
		Auth: auth, Users: usecase.NewUsers(users, roles, hasher, orders, tx), Roles: usecase.NewRoles(roles, users),
		Units: unitUC, Services: serviceUC, Dashboard: usecase.NewDashboard(unitUC, serviceUC),
		CookieSecure: cfg.CookieSecure, SessionTTL: sessionTTL, StaticDir: cfg.StaticDir,
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: h.Routes(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	log.Printf("server berjalan di http://%s", cfg.Addr)
	return srv.ListenAndServe()
}
