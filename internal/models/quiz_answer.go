package models

// QuizAnswer represents a row in quiz_answers.
type QuizAnswer struct {
	ID             int64        `gorm:"primaryKey;generated:identity"`
	AttemptID      int64        `gorm:"not null;uniqueIndex:quiz_answers_attempt_question_unique,priority:1"`
	QuestionID     int64        `gorm:"not null;uniqueIndex:quiz_answers_attempt_question_unique,priority:2;index:quiz_answers_question_id_idx"`
	SelectedOption *string      `gorm:"check:quiz_answers_selected_option_valid,selected_option IS NULL OR selected_option IN ('A', 'B', 'C', 'D')"`
	Attempt        *QuizAttempt `gorm:"foreignKey:AttemptID;references:ID;constraint:quiz_answers_attempt_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Question       *Question    `gorm:"foreignKey:QuestionID;references:ID;constraint:quiz_answers_question_fk,OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}
