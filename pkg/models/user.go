package models

import (
	"fmt"
	"time"
)

// User represents a user in the system
type User struct {
	PK           string          `json:"-" dynamodbav:"pk"`          // USER#user_id
	SK           string          `json:"-" dynamodbav:"sk"`          // USER_PROFILE
	EntityType   string          `json:"-" dynamodbav:"entity_type"` // USER_PROFILE
	ID           string          `json:"id" dynamodbav:"id"`
	Email        string          `json:"email" dynamodbav:"email"`
	Name         string          `json:"name" dynamodbav:"name"`
	PasswordHash string          `json:"-" dynamodbav:"password_hash"`
	CreatedAt    time.Time       `json:"created_at" dynamodbav:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" dynamodbav:"updated_at"`
	LastActiveAt time.Time       `json:"last_active_at" dynamodbav:"last_active_at"`
	Preferences  UserPreferences `json:"preferences" dynamodbav:"preferences"`
}

type UserPreferences struct {
	StudyReminders       bool   `json:"study_reminders"`
	DailyGoalMinutes     int    `json:"daily_goal_minutes"`
	PreferredStudyTimes  []int  `json:"preferred_study_times"` // Hours in 24h format
	DifficultyPreference string `json:"difficulty_preference"` // easy, medium, hard, adaptive
	NotificationEmail    bool   `json:"notification_email"`
	NotificationPush     bool   `json:"notification_push"`
}

// SetKeys sets the DynamoDB partition and sort keys for User
func (u *User) SetKeys() {
	u.PK = fmt.Sprintf("USER#%s", u.ID)
	u.SK = "USER_PROFILE"
	u.EntityType = EntityTypeUserProfile
}

// GetKeys returns the DynamoDB keys
func (u *User) GetKeys() (string, string) {
	return u.PK, u.SK
}
