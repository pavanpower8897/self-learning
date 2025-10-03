package models

import (
	"fmt"
	"time"
)

// Flashcard represents a flashcard
type Flashcard struct {
	PK         string    `json:"-" dynamodbav:"pk"`          // USER_FLASHCARD#user_id
	SK         string    `json:"-" dynamodbav:"sk"`          // USER_FLASHCARD#flashcard_id
	EntityType string    `json:"-" dynamodbav:"entity_type"` // USER_FLASHCARD
	ID         string    `json:"id" dynamodbav:"id"`
	UserID     string    `json:"user_id" dynamodbav:"user_id"`
	ContentID  string    `json:"content_id" dynamodbav:"content_id"`
	Front      string    `json:"front" dynamodbav:"front"`
	Back       string    `json:"back" dynamodbav:"back"`
	Tags       []string  `json:"tags" dynamodbav:"tags"`
	Difficulty int       `json:"difficulty" dynamodbav:"difficulty"`
	CreatedAt  time.Time `json:"created_at" dynamodbav:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" dynamodbav:"updated_at"`
}

// SetKeys sets the DynamoDB partition and sort keys for Flashcard
func (f *Flashcard) SetKeys() {
	f.PK = fmt.Sprintf("USER_FLASHCARD#%s", f.UserID)
	f.SK = fmt.Sprintf("USER_FLASHCARD#%s", f.ID)
	f.EntityType = EntityTypeUserFlashcard
}

// GetKeys returns the DynamoDB keys
func (f *Flashcard) GetKeys() (string, string) {
	return f.PK, f.SK
}
