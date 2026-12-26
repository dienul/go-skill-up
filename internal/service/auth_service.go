package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidRegistration = errors.New("invalid registration input")

type userCreator interface {
	Create(context.Context, *models.User) error
}

type AuthService struct {
	users userCreator
}

func NewAuthService(users userCreator) *AuthService {
	return &AuthService{users: users}
}

func (service *AuthService) Register(ctx context.Context, request dto.RegisterRequest) (dto.RegisterResponse, error) {
	name := strings.TrimSpace(request.Name)
	email := strings.ToLower(strings.TrimSpace(request.Email))
	address, err := mail.ParseAddress(email)
	if name == "" || email == "" || request.Password == "" || len(request.Role) != 0 ||
		err != nil || address.Address != email || strings.ContainsAny(email, " \t\n") {
		return dto.RegisterResponse{}, ErrInvalidRegistration
	}

	hash, err := utils.HashPassword(request.Password)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return dto.RegisterResponse{}, ErrInvalidRegistration
		}
		return dto.RegisterResponse{}, errors.New("could not prepare registration")
	}

	user := models.User{Name: name, Email: email, PasswordHash: hash, Role: "student"}
	if err := service.users.Create(ctx, &user); err != nil {
		if errors.Is(err, repository.ErrEmailExists) {
			return dto.RegisterResponse{}, repository.ErrEmailExists
		}
		return dto.RegisterResponse{}, errors.New("could not save registration")
	}

	return dto.RegisterResponse{ID: user.ID, Name: user.Name, Email: user.Email, Role: user.Role}, nil
}
