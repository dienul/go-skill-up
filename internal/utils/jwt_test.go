package utils

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "private-test-secret"

func TestGenerateAndVerifyToken(t *testing.T) {
	token, err := GenerateToken(42, "student", testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := VerifyToken(token, testSecret)
	if err != nil || claims.Subject != "42" || claims.Role != "student" ||
		claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("valid token was rejected")
	}
}

func TestVerifyTokenRejectsInvalidTokens(t *testing.T) {
	valid, err := GenerateToken(42, "admin", testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, TokenClaims{
		Role: "admin", RegisteredClaims: jwt.RegisteredClaims{
			Subject: "42", IssuedAt: jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	})
	expiredText, err := expired.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	unsupported := jwt.NewWithClaims(jwt.SigningMethodHS384, TokenClaims{
		Role: "admin", RegisteredClaims: jwt.RegisteredClaims{
			Subject: "42", IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	unsupportedText, err := unsupported.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	badRole, err := GenerateToken(42, "visitor", testSecret, time.Hour)
	if err == nil || badRole != "" {
		t.Fatal("unsupported role accepted")
	}
	for _, tc := range []struct{ name, token, secret string }{
		{"expired", expiredText, testSecret},
		{"malformed", "not-a-jwt", testSecret},
		{"wrong secret", valid, "another-secret"},
		{"tampered", valid + "x", testSecret},
		{"unsupported algorithm", unsupportedText, testSecret},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := VerifyToken(tc.token, tc.secret); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
	for _, claims := range []TokenClaims{
		{Role: "student", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}},
		{Role: "visitor", RegisteredClaims: jwt.RegisteredClaims{Subject: "42", IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}},
		{Role: "student", RegisteredClaims: jwt.RegisteredClaims{Subject: "42", IssuedAt: jwt.NewNumericDate(time.Now())}},
	} {
		signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := VerifyToken(signed, testSecret); err == nil {
			t.Fatal("invalid claims accepted")
		}
	}
	if !strings.Contains(valid, ".") {
		t.Fatal("token format is invalid")
	}
}
