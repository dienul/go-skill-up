package repository

import (
	"context"
	"errors"

	"go-skill-up/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var ErrMembershipExists = errors.New("class membership already exists")

// ClassMemberRepository stores and finds class memberships in PostgreSQL.
type ClassMemberRepository struct {
	db *gorm.DB
}

// NewClassMemberRepository accepts the main connection or an open database transaction.
func NewClassMemberRepository(db *gorm.DB) *ClassMemberRepository {
	return &ClassMemberRepository{db: db}
}

// Create saves a membership. Its transaction must belong to the same Student and class.
// PostgreSQL cancels the surrounding database transaction when Create fails, so roll back
// on any error. Call Exists first when an existing membership is an expected case.
func (repository *ClassMemberRepository) Create(ctx context.Context, member *models.ClassMember) error {
	err := repository.db.WithContext(ctx).Create(member).Error
	if err == nil {
		return nil
	}

	return mapClassMemberCreateError(err)
}

func mapClassMemberCreateError(err error) error {
	// A repeated Student and class, or a reused transaction, both mean the membership exists.
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return ErrMembershipExists
	}
	return err
}

// Exists reports whether the Student already owns the class, whatever the class status is.
func (repository *ClassMemberRepository) Exists(ctx context.Context, userID, classID int64) (bool, error) {
	var count int64
	err := repository.db.WithContext(ctx).
		Model(&models.ClassMember{}).
		Where("user_id = ? AND class_id = ?", userID, classID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListActiveByUser returns one page of a Student's memberships in active classes and the total count.
// Each membership includes its Class.
func (repository *ClassMemberRepository) ListActiveByUser(ctx context.Context, userID int64, offset, limit int) ([]models.ClassMember, int64, error) {
	const activeClasses = "user_id = ? AND class_id IN (SELECT id FROM classes WHERE status = ?)"

	var total int64
	err := repository.db.WithContext(ctx).
		Model(&models.ClassMember{}).
		Where(activeClasses, userID, "active").
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var members []models.ClassMember
	err = repository.db.WithContext(ctx).
		Preload("Class").
		Where(activeClasses, userID, "active").
		Order("class_id ASC").
		Offset(offset).
		Limit(limit).
		Find(&members).Error
	if err != nil {
		return nil, 0, err
	}
	return members, total, nil
}
