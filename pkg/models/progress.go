package models

import (
	"fmt"
	"time"
)

// ProgressMetrics represents user learning progress
type ProgressMetrics struct {
	PK                string    `json:"-" dynamodbav:"pk"`          // USER_PROGRESS#user_id
	SK                string    `json:"-" dynamodbav:"sk"`          // USER_PROGRESS#date
	EntityType        string    `json:"-" dynamodbav:"entity_type"` // USER_PROGRESS
	UserID            string    `json:"user_id" dynamodbav:"user_id"`
	Date              time.Time `json:"date" dynamodbav:"date"`
	TotalContentItems int       `json:"total_content_items" dynamodbav:"total_content_items"`
	ReviewedItems     int       `json:"reviewed_items" dynamodbav:"reviewed_items"`
	NewItemsLearned   int       `json:"new_items_learned" dynamodbav:"new_items_learned"`
	StudyTimeMinutes  int       `json:"study_time_minutes" dynamodbav:"study_time_minutes"`
	AverageScore      float64   `json:"average_score" dynamodbav:"average_score"`
	StreakDays        int       `json:"streak_days" dynamodbav:"streak_days"`
	RetentionRate     float64   `json:"retention_rate" dynamodbav:"retention_rate"`
	WeakAreas         []string  `json:"weak_areas" dynamodbav:"weak_areas"`
	StrongAreas       []string  `json:"strong_areas" dynamodbav:"strong_areas"`
	UpdatedAt         time.Time `json:"updated_at" dynamodbav:"updated_at"`
}

// SetKeys sets the DynamoDB partition and sort keys for ProgressMetrics
func (p *ProgressMetrics) SetKeys() {
	dateStr := p.Date.Format("2006-01-02")
	p.PK = fmt.Sprintf("USER_PROGRESS#%s", p.UserID)
	p.SK = fmt.Sprintf("USER_PROGRESS#%s", dateStr)
	p.EntityType = EntityTypeUserProgress
}

// GetKeys returns the DynamoDB keys
func (p *ProgressMetrics) GetKeys() (string, string) {
	return p.PK, p.SK
}

// CalculateRetentionRate calculates retention rate based on correct answers
func (p *ProgressMetrics) CalculateRetentionRate() {
	if p.ReviewedItems == 0 {
		p.RetentionRate = 0
		return
	}
	// This is a simplified calculation - in reality you'd track correct/incorrect answers
	p.RetentionRate = p.AverageScore / 100.0
}
