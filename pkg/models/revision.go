package models

import (
	"fmt"
	"time"
)

// RevisionItem represents an item in the spaced repetition schedule
type RevisionItem struct {
	PK              string         `json:"-" dynamodbav:"pk"`          // USER_REVISION#user_id
	SK              string         `json:"-" dynamodbav:"sk"`          // USER_REVISION#content_id
	EntityType      string         `json:"-" dynamodbav:"entity_type"` // USER_REVISION
	ID              string         `json:"id" dynamodbav:"id"`
	UserID          string         `json:"user_id" dynamodbav:"user_id"`
	ContentID       string         `json:"content_id" dynamodbav:"content_id"`
	NextReview      time.Time      `json:"next_review" dynamodbav:"next_review"`
	Interval        int            `json:"interval" dynamodbav:"interval"` // days
	EaseFactor      float64        `json:"ease_factor" dynamodbav:"ease_factor"`
	RepetitionCount int            `json:"repetition_count" dynamodbav:"repetition_count"`
	Difficulty      int            `json:"difficulty" dynamodbav:"difficulty"` // 1-5 scale
	LastReviewed    *time.Time     `json:"last_reviewed" dynamodbav:"last_reviewed"`
	Status          RevisionStatus `json:"status" dynamodbav:"status"`
	CreatedAt       time.Time      `json:"created_at" dynamodbav:"created_at"`
}

type RevisionStatus string

const (
	RevisionStatusPending   RevisionStatus = "pending"
	RevisionStatusDue       RevisionStatus = "due"
	RevisionStatusOverdue   RevisionStatus = "overdue"
	RevisionStatusComplete  RevisionStatus = "complete"
	RevisionStatusScheduled RevisionStatus = "scheduled"
)

// SetKeys sets the DynamoDB partition and sort keys for RevisionItem
func (r *RevisionItem) SetKeys() {
	r.PK = fmt.Sprintf("USER_REVISION#%s", r.UserID)
	r.SK = fmt.Sprintf("USER_REVISION#%s", r.ContentID)
	r.EntityType = EntityTypeUserRevision
}

// GetKeys returns the DynamoDB keys
func (r *RevisionItem) GetKeys() (string, string) {
	return r.PK, r.SK
}

// IsDue checks if the revision item is due for review
func (r *RevisionItem) IsDue() bool {
	return r.NextReview.Before(time.Now()) || r.NextReview.Equal(time.Now())
}

// IsOverdue checks if the revision item is overdue
func (r *RevisionItem) IsOverdue() bool {
	return r.NextReview.Before(time.Now().AddDate(0, 0, -1)) // More than 1 day overdue
}

// UpdateStatus updates the status based on the next review date
func (r *RevisionItem) UpdateStatus() {
	if r.IsOverdue() {
		r.Status = RevisionStatusOverdue
	} else if r.IsDue() {
		r.Status = RevisionStatusDue
	} else if r.NextReview.After(time.Now()) {
		r.Status = RevisionStatusScheduled
	} else {
		r.Status = RevisionStatusPending
	}
}
