package domain

import "errors"

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrUnauthorized = errors.New("sesi tidak valid, silakan login")
	ErrBadLogin     = errors.New("username atau password salah")
	ErrForbidden    = errors.New("anda tidak memiliki izin untuk aksi ini")
	ErrTooMany      = errors.New("terlalu banyak percobaan login, coba lagi beberapa menit lagi")
)

// ValidationError: input tidak memenuhi aturan.
type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }

// ConflictError: input valid, tetapi bertentangan dengan keadaan data.
type ConflictError struct{ Message string }

func (e ConflictError) Error() string { return e.Message }
