package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"
)

type fakeUsers struct {
	saved *models.User
	err   error
}

func (fake *fakeUsers) Create(_ context.Context, user *models.User) error {
	fake.saved = user
	user.ID = 7
	return fake.err
}

func TestRegister(t *testing.T) {
	fake := &fakeUsers{}
	service := NewAuthService(fake)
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
		_, err := NewAuthService(fake).Register(context.Background(), request)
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
		_, err := NewAuthService(fake).Register(context.Background(), dto.RegisterRequest{Name: "Student", Email: "student@example.com", Password: "pass"})
		if err == nil || (test.want != nil && !errors.Is(err, test.want)) || strings.Contains(err.Error(), "database secret") {
			t.Fatal("unexpected repository error handling")
		}
	}
}
