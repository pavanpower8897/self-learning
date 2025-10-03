package models

import (
	"fmt"
	"time"
)

// LearningSession represents a study session
type LearningSession struct {
	PK           string        `json:"-" dynamodbav:"pk"`          // USER_SESSION#user_id
	SK           string        `json:"-" dynamodbav:"sk"`          // USER_SESSION#session_id
	EntityType   string        `json:"-" dynamodbav:"entity_type"` // USER_SESSION
	ID           string        `json:"id" dynamodbav:"id"`
	UserID       string        `json:"user_id" dynamodbav:"user_id"`
	Date         time.Time     `json:"date" dynamodbav:"date"`
	StartTime    time.Time     `json:"start_time" dynamodbav:"start_time"`
	EndTime      *time.Time    `json:"end_time" dynamodbav:"end_time"`
	Duration     time.Duration `json:"duration" dynamodbav:"duration"`
	Items        []SessionItem `json:"items" dynamodbav:"items"`
	OverallScore float64       `json:"overall_score" dynamodbav:"overall_score"`
	SessionType  SessionType   `json:"session_type" dynamodbav:"session_type"`
	CreatedAt    time.Time     `json:"created_at" dynamodbav:"created_at"`
}

type SessionItem struct {
	ContentID    string    `json:"content_id"`
	ActivityType string    `json:"activity_type"` // revision, quiz, flashcard, reading
	Score        float64   `json:"score"`
	TimeSpent    int       `json:"time_spent"` // seconds
	Correct      bool      `json:"correct"`
	Difficulty   int       `json:"difficulty"`
	Timestamp    time.Time `json:"timestamp"`
}

type SessionType string

const (
	SessionTypeRevision   SessionType = "revision"
	SessionTypeNewContent SessionType = "new_content"
	SessionTypeQuiz       SessionType = "quiz"
	SessionTypeFlashcards SessionType = "flashcards"
	SessionTypeMixed      SessionType = "mixed"
)

// SetKeys sets the DynamoDB partition and sort keys for LearningSession
func (s *LearningSession) SetKeys() {
	s.PK = fmt.Sprintf("USER_SESSION#%s", s.UserID)
	s.SK = fmt.Sprintf("USER_SESSION#%s", s.ID)
	s.EntityType = EntityTypeUserSession
}

// GetKeys returns the DynamoDB keys
func (s *LearningSession) GetKeys() (string, string) {
	return s.PK, s.SK
}

// CalculateDuration calculates the session duration
func (s *LearningSession) CalculateDuration() {
	if s.EndTime != nil {
		s.Duration = s.EndTime.Sub(s.StartTime)
	}
}

// AddItem adds a session item and updates overall score
func (s *LearningSession) AddItem(item SessionItem) {
	s.Items = append(s.Items, item)
	s.calculateOverallScore()
}

func (s *LearningSession) calculateOverallScore() {
	if len(s.Items) == 0 {
		s.OverallScore = 0
		return
	}

	total := 0.0
	for _, item := range s.Items {
		total += item.Score
	}
	s.OverallScore = total / float64(len(s.Items))
}
