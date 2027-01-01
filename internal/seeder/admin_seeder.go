package seeder

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type userStore interface {
	Create(context.Context, *models.User) error
	FindByEmail(context.Context, string) (*models.User, error)
}

type AdminSeeder struct {
	users userStore
}

func NewAdminSeeder(users userStore) *AdminSeeder {
	return &AdminSeeder{users: users}
}

// Seed creates an Admin once. Existing accounts are never changed.
func (seeder *AdminSeeder) Seed(ctx context.Context, name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if name == "" || email == "" || password == "" || err != nil ||
		address.Address != email || strings.ContainsAny(email, " \t\n") || len([]byte(password)) > 72 {
		return errors.New("invalid Admin seeder configuration")
	}

	existing, err := seeder.users.FindByEmail(ctx, email)
	if err == nil {
		if existing.Role != "admin" {
			return errors.New("Admin seeder email belongs to a Student")
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("could not check Admin account")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return errors.New("invalid Admin seeder configuration")
		}
		return errors.New("could not prepare Admin account")
	}
	user := models.User{Name: name, Email: email, PasswordHash: hash, Role: "admin"}
	if err := seeder.users.Create(ctx, &user); err != nil {
		if errors.Is(err, repository.ErrEmailExists) {
			existing, findErr := seeder.users.FindByEmail(ctx, email)
			if findErr == nil && existing.Role == "admin" {
				return nil
			}
			if findErr == nil && existing.Role == "student" {
				return errors.New("Admin seeder email belongs to a Student")
			}
			return errors.New("Admin seeder email already exists")
		}
		return errors.New("could not create Admin account")
	}
	return nil
}
