package models

import "time"

// Quiz represents a row in quizs.
type Quiz struct {
	ID          int64      `gorm:"primaryKey;generated:identity"`
	ClassID     int64      `gorm:"not null;index:quizzes_class_published_idx,priority:1"`
	Title       string     `gorm:"not null;check:quizzes_title_not_blank,title ~ '[^[:space:]]'"`
	OpensAt     *time.Time `gorm:"type:timestamptz"`
	ClosesAt    *time.Time `gorm:"type:timestamptz;check:quizzes_schedule_order,opens_at IS NULL OR closes_at IS NULL OR closes_at > opens_at"`
	PublishedAt *time.Time `gorm:"type:timestamptz;index:quizzes_class_published_idx,priority:2;check:quizzes_published_has_schedule,published_at IS NULL OR (opens_at IS NOT NULL AND closes_at IS NOT NULL)"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt   time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	Class       *Class     `gorm:"foreignKey:ClassID;references:ID;constraint:quizzes_class_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
