package tokens

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CustomClaims envuelve RegisteredClaims y agrega campos útiles.
type CustomClaims struct {
	Type string `json:"typ"` // "access" | "refresh"
	jwt.RegisteredClaims
}

// NewRegistered crea un RegisteredClaims básico.
func NewRegistered(sub string, ttl time.Duration) jwt.RegisteredClaims {
	now := time.Now()
	return jwt.RegisteredClaims{
		Subject:   sub,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		NotBefore: jwt.NewNumericDate(now),
	}
}
