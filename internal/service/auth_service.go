package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidRegistration = errors.New("invalid registration input")
var ErrInvalidLogin = errors.New("invalid login input")
var ErrInvalidCredentials = errors.New("invalid credentials")

// A valid bcrypt hash makes unknown-email checks do the same comparison work.
const dummyPasswordHash = "$2a$10$gQAW/DWw.ywnIB9RjgL8MO8/2W..pO3WPTAv/DsayQefyFyY/AUye"

type userStore interface {
	FindByEmail(context.Context, string) (*models.User, error)
	Create(context.Context, *models.User) error
}

type AuthService struct {
	users         userStore
	jwtSecret     string
	jwtExpiration time.Duration
}

func NewAuthService(users userStore, jwtSecret string, jwtExpiration time.Duration) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret, jwtExpiration: jwtExpiration}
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

func (service *AuthService) Login(ctx context.Context, request dto.LoginRequest) (dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(request.Email))
	address, err := mail.ParseAddress(email)
	if email == "" || request.Password == "" || len([]byte(request.Password)) > 72 ||
		err != nil || address.Address != email || strings.ContainsAny(email, " \t\n") {
		return dto.LoginResponse{}, ErrInvalidLogin
	}

	user, err := service.users.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = utils.ComparePassword(dummyPasswordHash, request.Password)
		return dto.LoginResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return dto.LoginResponse{}, errors.New("could not check credentials")
	}
	if user == nil {
		return dto.LoginResponse{}, errors.New("could not check credentials")
	}
	if err := utils.ComparePassword(user.PasswordHash, request.Password); err != nil {
		return dto.LoginResponse{}, ErrInvalidCredentials
	}

	token, err := utils.GenerateToken(user.ID, user.Role, service.jwtSecret, service.jwtExpiration)
	if err != nil {
		return dto.LoginResponse{}, errors.New("could not create access token")
	}
	return dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(service.jwtExpiration / time.Second),
		Role:        user.Role,
	}, nil
}
