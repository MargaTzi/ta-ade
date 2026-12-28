# Monitoring Service Alat Berat

Backend Go (`net/http`, Clean Architecture) dan frontend Vue 3 SPA.

## Menjalankan

Butuh Go 1.27.5+, Node.js 24 LTS, dan PostgreSQL.

1. Buat database kosong, misalnya `ta-ade`.
2. Salin `backend/.env.example` menjadi `backend/.env`, lalu isi nilainya.
3. Jalankan di dua terminal. Tabel dan data awal dibuat otomatis.

    cd backend && go run ./cmd/api
    cd frontend && npm install && npm run dev

Buka http://localhost:5173. Username `admin` dan `mekanik`; passwordnya ada di `backend/.env`.

Untuk mencoba tanpa database, isi `DB_DRIVER=memory`; datanya hilang setiap backend berhenti.

## Fitur

- Dashboard, diperbarui otomatis setiap 10 detik
- Alat Berat: data unit, jadwal service berkala, dan riwayat
- Service: penugasan mekanik, `Ditugaskan -> Dikerjakan -> Selesai`
- Laporan service per periode, dicetak atau disimpan PDF lewat browser
- User serta Role & Permission

## Tes

    cd backend && go test ./...

## Struktur backend

- `internal/domain`: entity dan aturan bisnis
- `internal/usecase`: alur aplikasi dan interface (port)
- `internal/repository/postgres`: query, transaksi, dan migration PostgreSQL
- `internal/repository/memory`: penyimpanan sementara untuk tes
- `internal/security`: bcrypt, JWT, pembatas login
- `internal/delivery/http`: REST API
- `cmd/api`: perangkaian dependency
