package auth

import (
	"fmt"
	"mia/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenType string

const (
	TokenTypeUser TokenType = "user"
	TokenTypeDev  TokenType = "dev"
)

type Claims struct {
	Type        TokenType `json:"type"`
	Permissions []string  `json:"permissions"`
	Env         string    `json:"env"`
	TokenVersion int      `json:"tv,omitempty"` // only for user tokens
	jwt.RegisteredClaims
}

func IssueUserToken(cfg *config.Config, userID int, permissions []string, tokenVersion int) (string, error) {
	now := time.Now()
	expiresAt := now.Add(time.Duration(cfg.JWTExpiry) * time.Minute)

	claims := Claims{
		Type:        TokenTypeUser,
		Permissions: permissions,
		Env:         string(cfg.Env),
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "mia",
			Subject:   fmt.Sprintf("%d", userID),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

func IssueDevToken(cfg *config.Config, devName string) (string, error) {
	if !cfg.IsDev() {
		return "", fmt.Errorf("dev tokens can only be issued in dev environment")
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(cfg.DevJWTExpiry) * time.Minute)

	claims := Claims{
		Type:        TokenTypeDev,
		Permissions: []string{"*"}, // wildcard permission for dev
		Env:         "dev",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "mia",
			Subject:   fmt.Sprintf("dev:%s", devName),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

func VerifyToken(cfg *config.Config, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

func (c *Claims) HasPermission(requiredPermission string) bool {
	// In dev environment, allow all
	if c.Env == "dev" {
		return true
	}

	// Check for wildcard permission
	for _, perm := range c.Permissions {
		if perm == "*" {
			return true
		}
		if perm == requiredPermission {
			return true
		}
	}

	return false
}

