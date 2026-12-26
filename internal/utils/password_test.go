package utils

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashAndComparePassword(t *testing.T) {
	password := "correct horse battery staple"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal("could not hash password")
	}
	if hash == password {
		t.Fatal("password was stored as plaintext")
	}
	if err := ComparePassword(hash, password); err != nil {
		t.Fatal("matching password was rejected")
	}
	if err := ComparePassword(hash, "wrong password"); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Fatal("incorrect password was accepted")
	}
}

func TestComparePasswordInvalidHash(t *testing.T) {
	if err := ComparePassword("invalid hash", "password"); err == nil {
		t.Fatal("invalid hash was accepted")
	}
}

func TestPasswordTooLong(t *testing.T) {
	// One non-ASCII character occupies three UTF-8 bytes.
	password := strings.Repeat("a", 70) + "€"
	if len([]byte(password)) <= 72 {
		t.Fatal("test password must exceed 72 bytes")
	}
	if _, err := HashPassword(password); !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Fatal("expected bcrypt's password length error")
	}
	if err := ComparePassword("invalid hash", password); !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Fatal("expected password length error before hash comparison")
	}
}
