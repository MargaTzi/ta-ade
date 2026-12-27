// Package security mengimplementasikan hashing, JWT, dan pembatas login.
package security

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"service-alat-berat/internal/usecase"
)

type Bcrypt struct{}

func (Bcrypt) Hash(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

func (Bcrypt) Matches(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

type JWT struct {
	secret []byte
	ttl    time.Duration
}

func NewJWT(secret string, ttl time.Duration) (*JWT, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET minimal 32 karakter")
	}
	return &JWT{[]byte(secret), ttl}, nil
}

type claims struct {
	Version int `json:"ver"`
	jwt.RegisteredClaims
}

func (j *JWT) Issue(c usecase.TokenClaims) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{c.Version, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(c.UserID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
	}}).SignedString(j.secret)
}

func (j *JWT) Parse(token string) (usecase.TokenClaims, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return usecase.TokenClaims{}, err
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	return usecase.TokenClaims{UserID: id, Version: c.Version}, err
}

type attempt struct {
	count int
	until time.Time
}

type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	data   map[string]attempt
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, data: map[string]attempt{}}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for k, a := range l.data {
		if now.After(a.until) {
			delete(l.data, k)
		}
	}
	a, ok := l.data[key]
	if !ok {
		a.until = now.Add(l.window)
	}
	if a.count >= l.max {
		return false
	}
	a.count++
	l.data[key] = a
	return true
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.data, key)
}
