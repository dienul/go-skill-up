package utils

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type TokenClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken signs a short-lived token for one Admin or Student.
func GenerateToken(userID int64, role, secret string, lifetime time.Duration) (string, error) {
	if userID <= 0 || (role != "admin" && role != "student") || secret == "" || lifetime <= 0 {
		return "", ErrInvalidToken
	}
	now := time.Now()
	claims := TokenClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", errors.New("could not sign token")
	}
	return signed, nil
}

// VerifyToken checks the signature, algorithm, expiry, subject, and role.
func VerifyToken(tokenString, secret string) (TokenClaims, error) {
	if tokenString == "" || secret == "" {
		return TokenClaims{}, ErrInvalidToken
	}
	claims := &TokenClaims{}
	token, err := jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt()).ParseWithClaims(tokenString, claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, ErrInvalidToken
			}
			return []byte(secret), nil
		})
	if err != nil || !token.Valid {
		return TokenClaims{}, ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 || claims.IssuedAt == nil || claims.ExpiresAt == nil ||
		(claims.Role != "admin" && claims.Role != "student") ||
		claims.IssuedAt.Time.After(time.Now()) {
		return TokenClaims{}, ErrInvalidToken
	}
	return *claims, nil
}
