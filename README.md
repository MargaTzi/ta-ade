# Monitoring Service Alat Berat

Backend Go (`net/http`, Clean Architecture) dan frontend Vue 3 SPA.

## Menjalankan

Butuh Go dan Node.js LTS. Jalankan di dua terminal:

    cd backend && go run ./cmd/api
    cd frontend && npm install && npm run dev

Buka http://localhost:5173. Username `admin` dan `mekanik`; passwordnya ada di `backend/.env`.
Di laptop baru, salin `backend/.env.example` menjadi `backend/.env` lalu isi nilainya.

Data disimpan di memori dan kembali ke data contoh setiap backend dimulai ulang.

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
- `internal/repository/memory`: penyimpanan sementara
- `internal/security`: bcrypt, JWT, pembatas login
- `internal/delivery/http`: REST API
- `cmd/api`: perangkaian dependency
