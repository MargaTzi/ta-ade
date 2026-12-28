package main

import (
	"context"

	"service-alat-berat/internal/config"
	"service-alat-berat/internal/repository/memory"
	"service-alat-berat/internal/repository/postgres"
	"service-alat-berat/internal/usecase"
)

type store struct {
	users  usecase.UserRepository
	roles  usecase.RoleRepository
	units  usecase.UnitRepository
	orders usecase.OrderRepository
	tx     usecase.TxManager
	close  func()
}

// openStore memilih penyimpanan sesuai DB_DRIVER.
func openStore(ctx context.Context, c config.Config) (store, error) {
	if c.DBDriver == "postgres" {
		db, err := postgres.Open(ctx, c.DatabaseURL)
		if err != nil {
			return store{}, err
		}
		return store{postgres.NewUserRepository(db), postgres.NewRoleRepository(db),
			postgres.NewUnitRepository(db), postgres.NewOrderRepository(db), db, db.Close}, nil
	}
	units, orders := memory.NewUnitRepository(), memory.NewOrderRepository()
	return store{memory.NewUserRepository(), memory.NewRoleRepository(), units, orders,
		memory.NewTxManager(units, orders), func() {}}, nil
}
