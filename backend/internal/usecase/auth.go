package usecase

import (
	"context"
	"errors"

	"service-alat-berat/internal/domain"
)

type Auth struct {
	users     UserRepository
	roles     RoleRepository
	hasher    PasswordHasher
	tokens    TokenService
	limiter   LoginLimiter
	dummyHash string
}

func NewAuth(u UserRepository, r RoleRepository, h PasswordHasher, t TokenService, l LoginLimiter) (*Auth, error) {
	dummy, err := h.Hash("password-untuk-user-tidak-ada")
	if err != nil {
		return nil, err
	}
	return &Auth{u, r, h, t, l, dummy}, nil
}

func (a *Auth) Login(ctx context.Context, username, password, clientIP string) (string, Actor, error) {
	username = domain.NormalizeUsername(username)
	key := clientIP + "|" + username
	if !a.limiter.Allow(key) {
		return "", Actor{}, domain.ErrTooMany
	}
	user, err := a.users.FindByUsername(ctx, username)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return "", Actor{}, err
	}
	hash := user.PasswordHash
	if err != nil {
		// Tetap hitung hash agar waktu respons tidak membocorkan username yang ada.
		hash = a.dummyHash
	}
	if !a.hasher.Matches(hash, password) || err != nil || !user.Active {
		return "", Actor{}, domain.ErrBadLogin
	}
	role, err := a.roles.FindByID(ctx, user.RoleID)
	if err != nil {
		return "", Actor{}, err
	}
	token, err := a.tokens.Issue(TokenClaims{UserID: user.ID, Version: user.TokenVersion})
	if err != nil {
		return "", Actor{}, err
	}
	a.limiter.Reset(key)
	return token, Actor{user, role}, nil
}

// Authenticate selalu membaca ulang user dan role, sehingga penonaktifan akun
// dan perubahan izin langsung berlaku tanpa menunggu token kedaluwarsa.
func (a *Auth) Authenticate(ctx context.Context, token string) (Actor, error) {
	claims, err := a.tokens.Parse(token)
	if err != nil {
		return Actor{}, domain.ErrUnauthorized
	}
	user, err := a.users.FindByID(ctx, claims.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return Actor{}, domain.ErrUnauthorized
	}
	if err != nil {
		return Actor{}, err
	}
	if !user.Active || user.TokenVersion != claims.Version {
		return Actor{}, domain.ErrUnauthorized
	}
	role, err := a.roles.FindByID(ctx, user.RoleID)
	if err != nil {
		return Actor{}, err
	}
	return Actor{user, role}, nil
}
