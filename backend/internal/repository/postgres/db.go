// Package postgres menyimpan data di PostgreSQL.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"service-alat-berat/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

// DB membungkus koneksi dan sekaligus menjadi TxManager.
type DB struct{ pool *pgxpool.Pool }

// Open menyambung ke database lalu membuat tabel yang belum ada.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL tidak valid: %w", err)
	}
	cfg.MaxConns = 5
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	db := &DB{pool}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("gagal terhubung ke PostgreSQL (cek DATABASE_URL dan pastikan PostgreSQL menyala): %w", err)
	}
	if err := db.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migration gagal: %w", err)
	}
	return db, nil
}

func (db *DB) Close() { db.pool.Close() }

// migrate menjalankan file SQL yang belum tercatat, berurutan menurut nama file.
func (db *DB) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return db.WithinTx(ctx, func(ctx context.Context) error {
		q := db.q(ctx)
		// Kunci ini mencegah dua proses menjalankan migration bersamaan.
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(727001)`); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`); err != nil {
			return err
		}
		for _, file := range files {
			var done bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, file).Scan(&done); err != nil {
				return err
			}
			if done {
				continue
			}
			sql, err := migrations.ReadFile(file)
			if err != nil {
				return err
			}
			if _, err := q.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			if _, err := q.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, file); err != nil {
				return err
			}
		}
		return nil
	})
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// WithinTx menyimpan transaksi di context sehingga semua repository ikut memakainya.
func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if inTx(ctx) {
		return fn(ctx)
	}
	// BeginFunc melakukan COMMIT bila fn berhasil dan ROLLBACK bila gagal.
	return pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func inTx(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{}).(pgx.Tx)
	return ok
}

func (db *DB) q(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db.pool
}

// lock mengunci baris yang dibaca di dalam transaksi agar tidak diubah pihak lain.
func lock(ctx context.Context) string {
	if inTx(ctx) {
		return " FOR UPDATE"
	}
	return ""
}

// execOne menjalankan UPDATE/DELETE yang harus mengenai satu baris.
func (db *DB) execOne(ctx context.Context, sql string, args ...any) error {
	tag, err := db.q(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

var constraintMessages = map[string]string{
	"roles_name_unique":          "nama role sudah digunakan",
	"users_username_unique":      "username sudah digunakan",
	"units_serial_number_unique": "nomor seri sudah terdaftar",
	"service_orders_one_active":  "unit ini masih memiliki service yang belum selesai",
}

// translate mengubah error database menjadi error yang dikenal domain.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		if msg, ok := constraintMessages[pg.ConstraintName]; ok {
			return domain.ConflictError{Message: msg}
		}
		if pg.Code == "23503" { // foreign_key_violation
			return domain.ConflictError{Message: "data masih dipakai atau data terkait sudah tidak ada"}
		}
	}
	return err
}

// list membaca semua baris memakai fungsi scan milik tiap repository.
func list[T any](ctx context.Context, q querier, scan func(pgx.Row) (T, error), sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
