package repository

import (
	"context"
	"errors"

	"go-skill-up/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var ErrEmailExists = errors.New("email already exists")

// UserRepository stores and finds users in PostgreSQL.
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create saves a user. The database's unique email constraint handles concurrent requests.
func (repository *UserRepository) Create(ctx context.Context, user *models.User) error {
	err := repository.db.WithContext(ctx).Create(user).Error
	if err == nil {
		return nil
	}

	return mapCreateError(err)
}

func mapCreateError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" &&
		(postgresError.ConstraintName == "users_email_unique" ||
			postgresError.ConstraintName == "uni_users_email") {
		return ErrEmailExists
	}
	return err
}

// FindByEmail returns gorm.ErrRecordNotFound when the email does not exist.
func (repository *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := repository.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
