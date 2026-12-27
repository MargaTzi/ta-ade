package memory

import (
	"context"
	"maps"
	"sync"

	"service-alat-berat/internal/domain"
)

// TxManager meniru transaksi: satu per satu, dan data unit serta service
// dikembalikan seperti semula bila fn gagal.
type TxManager struct {
	mu     sync.Mutex
	units  *UnitRepository
	orders *OrderRepository
}

func NewTxManager(u *UnitRepository, o *OrderRepository) *TxManager {
	return &TxManager{units: u, orders: o}
}

func (t *TxManager) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	units := snapshot(&t.units.mu, &t.units.data)
	orders := snapshot(&t.orders.mu, &t.orders.data)
	err := fn(ctx)
	if err != nil {
		t.units.mu.Lock()
		t.units.data = units
		t.units.mu.Unlock()
		t.orders.mu.Lock()
		t.orders.data = orders
		t.orders.mu.Unlock()
	}
	return err
}

func snapshot[T domain.Unit | domain.ServiceOrder](mu *sync.RWMutex, data *map[int64]T) map[int64]T {
	mu.RLock()
	defer mu.RUnlock()
	return maps.Clone(*data)
}
