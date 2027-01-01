package seeder

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"

	"gorm.io/gorm"
)

type fakeUserStore struct {
	existing  *models.User
	findErr   error
	createErr error
	created   *models.User
	findCalls int
}

func (store *fakeUserStore) FindByEmail(_ context.Context, _ string) (*models.User, error) {
	store.findCalls++
	if store.findErr != nil {
		return nil, store.findErr
	}
	if store.existing != nil {
		return store.existing, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (store *fakeUserStore) Create(_ context.Context, user *models.User) error {
	store.created = user
	return store.createErr
}

func TestAdminSeederCreatesHashedAdmin(t *testing.T) {
	store := &fakeUserStore{}
	err := NewAdminSeeder(store).Seed(context.Background(), " Admin ", " ADMIN@Example.COM ", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if store.created == nil || store.created.Role != "admin" || store.created.Name != "Admin" || store.created.Email != "admin@example.com" {
		t.Fatal("wrong Admin account")
	}
	if store.created.PasswordHash == "secret" || utils.ComparePassword(store.created.PasswordHash, "secret") != nil {
		t.Fatal("password was not hashed")
	}
}

func TestAdminSeederExistingAccounts(t *testing.T) {
	for _, tc := range []struct {
		role      string
		wantError bool
	}{{"admin", false}, {"student", true}} {
		store := &fakeUserStore{existing: &models.User{Role: tc.role, PasswordHash: "original"}}
		err := NewAdminSeeder(store).Seed(context.Background(), "Admin", "admin@example.com", "secret")
		if (err != nil) != tc.wantError || store.created != nil || store.existing.PasswordHash != "original" {
			t.Fatal("existing account was changed")
		}
	}
}

func TestAdminSeederInvalidConfiguration(t *testing.T) {
	for _, tc := range []struct{ name, email, password string }{
		{"", "admin@example.com", "secret"},
		{"Admin", "bad", "secret"},
		{"Admin", "admin@example.com", ""},
		{"Admin", "admin@example.com", strings.Repeat("a", 73)},
	} {
		store := &fakeUserStore{}
		if err := NewAdminSeeder(store).Seed(context.Background(), tc.name, tc.email, tc.password); err == nil || store.findCalls != 0 {
			t.Fatal("invalid configuration accepted")
		}
	}
}

func TestAdminSeederDuplicateAndRepositoryFailure(t *testing.T) {
	duplicateAdmin := &fakeUserStore{createErr: repository.ErrEmailExists}
	duplicateAdmin.findErr = gorm.ErrRecordNotFound
	// Simulate another request creating the Admin after the initial lookup.
	duplicateAdminCallback := &concurrentStore{account: &models.User{Role: "admin"}}
	if err := NewAdminSeeder(duplicateAdminCallback).Seed(context.Background(), "Admin", "admin@example.com", "secret"); err != nil {
		t.Fatal(err)
	}

	for _, store := range []*fakeUserStore{
		{findErr: errors.New("database secret")},
		{createErr: errors.New("database secret")},
		duplicateAdmin,
	} {
		err := NewAdminSeeder(store).Seed(context.Background(), "Admin", "admin@example.com", "secret")
		if err == nil || strings.Contains(err.Error(), "database secret") {
			t.Fatal("repository error was leaked")
		}
	}
}

type concurrentStore struct {
	account *models.User
	reads   int
}

func (store *concurrentStore) FindByEmail(_ context.Context, _ string) (*models.User, error) {
	store.reads++
	if store.reads == 1 {
		return nil, gorm.ErrRecordNotFound
	}
	return store.account, nil
}
func (store *concurrentStore) Create(_ context.Context, _ *models.User) error {
	return repository.ErrEmailExists
}
