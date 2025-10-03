package models

import (
	"fmt"
	"time"
)

// Quiz represents a generated quiz
type Quiz struct {
	PK         string     `json:"-" dynamodbav:"pk"`          // USER_QUIZ#user_id
	SK         string     `json:"-" dynamodbav:"sk"`          // USER_QUIZ#quiz_id
	EntityType string     `json:"-" dynamodbav:"entity_type"` // USER_QUIZ
	ID         string     `json:"id" dynamodbav:"id"`
	UserID     string     `json:"user_id" dynamodbav:"user_id"`
	ContentID  string     `json:"content_id" dynamodbav:"content_id"`
	Questions  []Question `json:"questions" dynamodbav:"questions"`
	CreatedAt  time.Time  `json:"created_at" dynamodbav:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at" dynamodbav:"expires_at"`
}

type Question struct {
	ID            string       `json:"id"`
	Type          QuestionType `json:"type"`
	Question      string       `json:"question"`
	Options       []string     `json:"options,omitempty"`
	CorrectAnswer string       `json:"correct_answer"`
	Explanation   string       `json:"explanation,omitempty"`
	Difficulty    int          `json:"difficulty"`
	Points        int          `json:"points"`
}

type QuestionType string

const (
	QuestionTypeMultipleChoice QuestionType = "multiple_choice"
	QuestionTypeTrueFalse      QuestionType = "true_false"
	QuestionTypeShortAnswer    QuestionType = "short_answer"
	QuestionTypeFillBlank      QuestionType = "fill_blank"
)

// SetKeys sets the DynamoDB partition and sort keys for Quiz
func (q *Quiz) SetKeys() {
	q.PK = fmt.Sprintf("USER_QUIZ#%s", q.UserID)
	q.SK = fmt.Sprintf("USER_QUIZ#%s", q.ID)
	q.EntityType = EntityTypeUserQuiz
}

// GetKeys returns the DynamoDB keys
func (q *Quiz) GetKeys() (string, string) {
	return q.PK, q.SK
}

// IsExpired checks if the quiz has expired
func (q *Quiz) IsExpired() bool {
	return time.Now().After(q.ExpiresAt)
}
