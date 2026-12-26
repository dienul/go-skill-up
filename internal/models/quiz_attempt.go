package models

import "time"

// QuizAttempt represents a row in quiz_attempts.
type QuizAttempt struct {
	ID          int64     `gorm:"primaryKey;generated:identity"`
	UserID      int64     `gorm:"not null;uniqueIndex:quiz_attempts_user_quiz_unique,priority:1;index:quiz_attempts_quiz_user_idx,priority:2"`
	QuizID      int64     `gorm:"not null;uniqueIndex:quiz_attempts_user_quiz_unique,priority:2;index:quiz_attempts_quiz_user_idx,priority:1"`
	Score       string    `gorm:"type:numeric(5,2);not null;check:quiz_attempts_score_range,score BETWEEN 0 AND 100"`
	SubmittedAt time.Time `gorm:"type:timestamptz;not null"`
	User        *User     `gorm:"foreignKey:UserID;references:ID;constraint:quiz_attempts_user_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Quiz        *Quiz     `gorm:"foreignKey:QuizID;references:ID;constraint:quiz_attempts_quiz_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
