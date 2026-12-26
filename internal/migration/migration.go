package migration

import (
	"go-skill-up/internal/models"

	"gorm.io/gorm"
)

// Migrate creates or updates the tables from the GORM models.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Class{},
		&models.Transaction{},
		&models.ClassMember{},
		&models.Quiz{},
		&models.Question{},
		&models.QuizAttempt{},
		&models.QuizAnswer{},
	)
}
