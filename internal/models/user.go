package models

import "time"

// User represents a row in users.
type User struct {
	// The normalization check applies to Email. GORM supports one named check per field.
	ID           int64     `gorm:"primaryKey;generated:identity;check:users_email_normalized,email = lower(btrim(email))"`
	Name         string    `gorm:"not null;check:users_name_not_blank,name ~ '[^[:space:]]'"`
	Email        string    `gorm:"unique;not null;check:users_email_not_blank,email ~ '[^[:space:]]'"`
	PasswordHash string    `gorm:"not null;check:users_password_hash_not_blank,password_hash ~ '[^[:space:]]'" json:"-"`
	Role         string    `gorm:"not null;check:users_role_valid,role IN ('admin', 'student')"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()"`
}
