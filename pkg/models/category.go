package models

import "time"

// Category represents a content category
type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`       // Hex color for UI
	Icon        string `json:"icon,omitempty"` // Optional emoji or icon
	IsSystem    bool   `json:"is_system"`   // Whether it's a system-defined category
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

// CategoryStats provides statistics for a category
type CategoryStats struct {
	Category     Category   `json:"category"`
	ContentCount int        `json:"content_count"`
	TotalWords   int        `json:"total_words"`
	LastUpdated  *time.Time `json:"last_updated,omitempty"`
	AvgReadTime  int        `json:"avg_read_time_minutes,omitempty"`
}

// UserCategory represents a user's custom category
type UserCategory struct {
	PK          string    `json:"-" dynamodbav:"pk"`          // USER_CATEGORY#user_id
	SK          string    `json:"-" dynamodbav:"sk"`          // USER_CATEGORY#category_id
	EntityType  string    `json:"-" dynamodbav:"entity_type"` // USER_CATEGORY
	UserID      string    `json:"user_id" dynamodbav:"user_id"`
	Category    Category  `json:"category" dynamodbav:"category"`
	CreatedAt   time.Time `json:"created_at" dynamodbav:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" dynamodbav:"updated_at"`
}

// SetKeys sets the DynamoDB partition and sort keys for UserCategory
func (uc *UserCategory) SetKeys() {
	uc.PK = "USER_CATEGORY#" + uc.UserID
	uc.SK = "USER_CATEGORY#" + uc.Category.ID
	uc.EntityType = "USER_CATEGORY"
}

// GetKeys returns the DynamoDB keys
func (uc *UserCategory) GetKeys() (string, string) {
	return uc.PK, uc.SK
}