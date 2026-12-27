package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type fakeUsers struct {
	saved     *models.User
	err       error
	loginUser *models.User
	loginErr  error
}

func (fake *fakeUsers) Create(_ context.Context, user *models.User) error {
	fake.saved = user
	user.ID = 7
	return fake.err
}

func TestRegister(t *testing.T) {
	fake := &fakeUsers{}
	service := NewAuthService(fake, "test-secret", time.Hour)
	response, err := service.Register(context.Background(), dto.RegisterRequest{
		Name: " Student ", Email: " STUDENT@Example.COM ", Password: "secret123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.ID != 7 || response.Name != "Student" || response.Email != "student@example.com" || response.Role != "student" {
		t.Fatal("unexpected registration response")
	}
	if fake.saved.PasswordHash == "secret123" || utils.ComparePassword(fake.saved.PasswordHash, "secret123") != nil {
		t.Fatal("password was not hashed correctly")
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {

	for _, request := range []dto.RegisterRequest{
		{Email: "student@example.com", Password: "pass"},
		{Name: "Student", Password: "pass"},
		{Name: "Student", Email: "invalid", Password: "pass"},
		{Name: "Student", Email: "student@example.com"},
		{Name: "Student", Email: "student@example.com", Password: "pass", Role: json.RawMessage(`"admin"`)},
		{Name: "Student", Email: "student@example.com", Password: strings.Repeat("x", 73)},
	} {
		fake := &fakeUsers{}
		_, err := NewAuthService(fake, "test-secret", time.Hour).Register(context.Background(), request)
		if !errors.Is(err, ErrInvalidRegistration) || fake.saved != nil {
			t.Fatal("invalid input was accepted")
		}
	}
}

func TestRegisterRepositoryErrors(t *testing.T) {
	for _, test := range []struct {
		failure error
		want    error
	}{
		{repository.ErrEmailExists, repository.ErrEmailExists},
		{errors.New("database secret"), nil},
	} {
		fake := &fakeUsers{err: test.failure}
		_, err := NewAuthService(fake, "test-secret", time.Hour).Register(context.Background(), dto.RegisterRequest{Name: "Student", Email: "student@example.com", Password: "pass"})
		if err == nil || (test.want != nil && !errors.Is(err, test.want)) || strings.Contains(err.Error(), "database secret") {
			t.Fatal("unexpected repository error handling")
		}
	}
}

func (fake *fakeUsers) FindByEmail(_ context.Context, _ string) (*models.User, error) {
	if fake.loginErr != nil {
		return nil, fake.loginErr
	}
	if fake.loginUser != nil {
		return fake.loginUser, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func TestLogin(t *testing.T) {
	hash, err := utils.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"admin", "student"} {
		t.Run(role, func(t *testing.T) {
			users := &fakeUsers{loginUser: &models.User{ID: 5, Role: role, PasswordHash: hash}}
			result, err := NewAuthService(users, "test-secret", time.Hour).Login(context.Background(),
				dto.LoginRequest{Email: " USER@EXAMPLE.COM ", Password: "secret"})
			if err != nil || result.Role != role || result.TokenType != "Bearer" || result.ExpiresIn != 3600 {
				t.Fatal("valid login failed")
			}
			claims, err := utils.VerifyToken(result.AccessToken, "test-secret")
			if err != nil || claims.Subject != "5" || claims.Role != role {
				t.Fatal("wrong token claims")
			}
		})
	}
}

func TestLoginErrors(t *testing.T) {
	hash, err := utils.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		users   *fakeUsers
		request dto.LoginRequest
		want    error
	}{
		{"unknown email", &fakeUsers{}, dto.LoginRequest{Email: "user@example.com", Password: "secret"}, ErrInvalidCredentials},
		{"wrong password", &fakeUsers{loginUser: &models.User{ID: 5, Role: "student", PasswordHash: hash}}, dto.LoginRequest{Email: "user@example.com", Password: "wrong"}, ErrInvalidCredentials},
		{"bad email", &fakeUsers{}, dto.LoginRequest{Email: "bad", Password: "secret"}, ErrInvalidLogin},
		{"empty password", &fakeUsers{}, dto.LoginRequest{Email: "user@example.com", Password: ""}, ErrInvalidLogin},
		{"repository failure", &fakeUsers{loginErr: errors.New("database secret")}, dto.LoginRequest{Email: "user@example.com", Password: "secret"}, nil},
		{"token failure", &fakeUsers{loginUser: &models.User{ID: 0, Role: "student", PasswordHash: hash}}, dto.LoginRequest{Email: "user@example.com", Password: "secret"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewAuthService(tc.users, "test-secret", time.Hour).Login(context.Background(), tc.request)
			if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) || strings.Contains(err.Error(), "database secret") {
				t.Fatal("unexpected login error")
			}
		})
	}
}

func TestDummyLoginHashUsesBcrypt(t *testing.T) {
	if err := utils.ComparePassword(dummyPasswordHash, "unknown-password"); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Fatal("dummy hash must perform a valid bcrypt comparison")
	}
}
