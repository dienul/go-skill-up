package models

import "time"

// Question represents a row in questions.
type Question struct {
	ID            int64     `gorm:"primaryKey;generated:identity"`
	QuizID        int64     `gorm:"not null;index:questions_quiz_id_idx"`
	QuestionText  string    `gorm:"not null;check:questions_text_not_blank,question_text ~ '[^[:space:]]'"`
	OptionA       string    `gorm:"not null;check:questions_option_a_not_blank,option_a ~ '[^[:space:]]'"`
	OptionB       string    `gorm:"not null;check:questions_option_b_not_blank,option_b ~ '[^[:space:]]'"`
	OptionC       string    `gorm:"not null;check:questions_option_c_not_blank,option_c ~ '[^[:space:]]'"`
	OptionD       string    `gorm:"not null;check:questions_option_d_not_blank,option_d ~ '[^[:space:]]'"`
	CorrectOption string    `gorm:"not null;check:questions_correct_option_valid,correct_option IN ('A', 'B', 'C', 'D')" json:"-"`
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()"`
	Quiz          *Quiz     `gorm:"foreignKey:QuizID;references:ID;constraint:questions_quiz_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
