package domain

import (
	"regexp"
	"strings"
)

type User struct {
	ID           int64
	Name         string
	Username     string
	PasswordHash string
	RoleID       int64
	Active       bool
	TokenVersion int // dinaikkan saat password berubah agar token lama tidak berlaku
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9._]{3,30}$`)

func NormalizeUsername(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (u *User) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	u.Username = NormalizeUsername(u.Username)
	if u.Name == "" || len(u.Name) > 100 {
		return ValidationError{"nama wajib diisi, maksimal 100 karakter"}
	}
	if !usernamePattern.MatchString(u.Username) {
		return ValidationError{"username harus 3-30 karakter: huruf, angka, titik, atau garis bawah"}
	}
	return nil
}

// ValidatePassword: batas 72 byte berasal dari algoritma bcrypt.
func ValidatePassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return ValidationError{"password harus 8-72 karakter"}
	}
	return nil
}
