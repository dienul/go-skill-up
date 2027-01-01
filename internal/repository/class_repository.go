// Package repository provides database access implementations for domain models.
package repository

import (
	"context"
	"errors"
	"time"

	"go-skill-up/internal/models"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

type ParticipantRecord struct {
	UserID   int64     `gorm:"column:user_id"`
	Name     string    `gorm:"column:name"`
	JoinedAt time.Time `gorm:"column:joined_at"`
}

type ClassRepository interface {
	Create(ctx context.Context, class *models.Class) error
	FindPublicByID(ctx context.Context, classID int64) (*models.Class, error)
	ListPublic(ctx context.Context, offset, limit int) ([]models.Class, int64, error)
	FindByIDAndAdmin(ctx context.Context, classID, adminID int64) (*models.Class, error)
	ListByAdmin(ctx context.Context, adminID int64, offset, limit int) ([]models.Class, int64, error)
	UpdateOwned(ctx context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error)
	ListParticipantsByClass(ctx context.Context, classID int64, offset, limit int) ([]ParticipantRecord, int64, error)
}

type gormClassRepository struct {
	db *gorm.DB
}

func NewClassRepository(db *gorm.DB) ClassRepository {
	return &gormClassRepository{db: db}
}

func (r *gormClassRepository) Create(ctx context.Context, class *models.Class) error {
	return r.db.WithContext(ctx).Create(class).Error
}

func (r *gormClassRepository) FindPublicByID(ctx context.Context, classID int64) (*models.Class, error) {
	var class models.Class
	err := r.db.WithContext(ctx).
		Select("id, name, description, category, price, status").
		Where("id = ? AND status = ?", classID, "active").
		First(&class).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &class, nil
}

func (r *gormClassRepository) ListPublic(ctx context.Context, offset, limit int) ([]models.Class, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.Class{}).Where("status = ?", "active")

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	classes := make([]models.Class, 0)
	if total == 0 || int64(offset) >= total {
		return classes, total, nil
	}

	err := base.Session(&gorm.Session{}).
		Select("id, name, description, category, price, status").
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&classes).Error
	if err != nil {
		return nil, 0, err
	}
	return classes, total, nil
}

func (r *gormClassRepository) FindByIDAndAdmin(ctx context.Context, classID, adminID int64) (*models.Class, error) {
	var class models.Class
	err := r.db.WithContext(ctx).
		Where("id = ? AND admin_id = ?", classID, adminID).
		First(&class).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &class, nil
}

func (r *gormClassRepository) ListByAdmin(ctx context.Context, adminID int64, offset, limit int) ([]models.Class, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.Class{}).Where("admin_id = ?", adminID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	classes := make([]models.Class, 0)
	if total == 0 || int64(offset) >= total {
		return classes, total, nil
	}

	err := base.Session(&gorm.Session{}).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&classes).Error
	if err != nil {
		return nil, 0, err
	}
	return classes, total, nil
}

func (r *gormClassRepository) UpdateOwned(ctx context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error) {
	tx := r.db.WithContext(ctx).
		Model(&models.Class{}).
		Where("id = ? AND admin_id = ?", classID, adminID).
		Updates(updates)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return r.FindByIDAndAdmin(ctx, classID, adminID)
}

func (r *gormClassRepository) ListParticipantsByClass(ctx context.Context, classID int64, offset, limit int) ([]ParticipantRecord, int64, error) {
	base := r.db.WithContext(ctx).
		Table("class_members cm").
		Joins("JOIN users u ON u.id = cm.user_id").
		Where("cm.class_id = ?", classID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	records := make([]ParticipantRecord, 0)
	if total == 0 || int64(offset) >= total {
		return records, total, nil
	}

	// Hanya proyeksi non-sensitif (tanpa password_hash / email).
	err := base.Session(&gorm.Session{}).
		Select("cm.user_id, u.name, cm.joined_at").
		Order("cm.id ASC").
		Offset(offset).
		Limit(limit).
		Scan(&records).Error
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}
