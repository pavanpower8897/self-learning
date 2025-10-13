package models

import (
	"fmt"
	"time"
)

// QuizStatus represents the status of a quiz
type QuizStatus string

const (
	QuizStatusUpcoming  QuizStatus = "upcoming"
	QuizStatusActive    QuizStatus = "active"
	QuizStatusCompleted QuizStatus = "completed"
)

// QuestionType represents the type of a question
type QuestionType string

const (
	QuestionTypeMultipleChoice QuestionType = "multiple_choice"
	QuestionTypeTrueFalse      QuestionType = "true_false"
	QuestionTypeShortAnswer    QuestionType = "short_answer"
	QuestionTypeFillBlank      QuestionType = "fill_blank"
)

// Quiz represents a generated quiz
type Quiz struct {
	PK          string     `json:"-" dynamodbav:"pk"`          // partition key: QUIZ#<userID>#<status>#<month>
	SK          string     `json:"-" dynamodbav:"sk"`          // sort key: QUIZ#<scheduledAt>#<quizID>
	EntityType  string     `json:"-" dynamodbav:"entity_type"` // USER_QUIZ
	ID          string     `json:"id" dynamodbav:"id"`
	UserID      string     `json:"user_id" dynamodbav:"user_id"`
	ContentID   string     `json:"content_id" dynamodbav:"content_id"`
	Status      QuizStatus `json:"status" dynamodbav:"status"`                                 // upcoming|active|completed
	Complexity  int        `json:"complexity" dynamodbav:"complexity"`                         // 1=easy,2=med,3=hard
	ScheduledAt time.Time  `json:"scheduled_at" dynamodbav:"scheduled_at"`                     // when quiz is due
	CompletedAt *time.Time `json:"completed_at,omitempty" dynamodbav:"completed_at,omitempty"` // timestamp of completion
	Questions   []Question `json:"questions" dynamodbav:"questions"`
	CreatedAt   time.Time  `json:"created_at" dynamodbav:"created_at"`
	ExpiresAt   time.Time  `json:"expires_at" dynamodbav:"expires_at"`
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

// SetKeys sets the DynamoDB partition and sort keys for Quiz
func (q *Quiz) SetKeys() {
	// build month segment for completed items
	month := ""
	if q.Status == QuizStatusCompleted && q.CompletedAt != nil {
		month = q.CompletedAt.Format("0601") // YYMM
	}
	// PK: QUIZ#<userID>#<status>#<month>
	q.PK = fmt.Sprintf("QUIZ#%s#%s#%s", q.UserID, q.Status, month)
	// SK: QUIZ#<scheduledAt>#<quizID>
	q.SK = fmt.Sprintf("QUIZ#%s#%s", q.ScheduledAt.Format(time.RFC3339), q.ID)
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
