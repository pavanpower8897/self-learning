package models

import (
	"fmt"
	"time"
)

// Content represents learning material
type Content struct {
	PK                string            `json:"-" dynamodbav:"pk"`          // USER_CONTENT#user_id
	SK                string            `json:"-" dynamodbav:"sk"`          // USER_CONTENT#content_id
	EntityType        string            `json:"-" dynamodbav:"entity_type"` // USER_CONTENT
	ID                string            `json:"id" dynamodbav:"id"`
	UserID            string            `json:"user_id" dynamodbav:"user_id"`
	Title             string            `json:"title" dynamodbav:"title"`
	Body              string            `json:"body" dynamodbav:"body"`
	ContentType       ContentType       `json:"content_type" dynamodbav:"content_type"`
	Category          string            `json:"category" dynamodbav:"category"`
	Tags              []string          `json:"tags" dynamodbav:"tags"`
	Source            string            `json:"source" dynamodbav:"source"` // file path, URL, etc.
	Metadata          map[string]string `json:"metadata" dynamodbav:"metadata"`
	CreatedAt         time.Time         `json:"created_at" dynamodbav:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at" dynamodbav:"updated_at"`
	VectorID          string            `json:"vector_id" dynamodbav:"vector_id"`
	WordCount         int               `json:"word_count" dynamodbav:"word_count"`
	EstimatedReadTime int               `json:"estimated_read_time" dynamodbav:"estimated_read_time"` // minutes
}

type ContentType string

const (
	ContentTypeText ContentType = "text"
	ContentTypePDF  ContentType = "pdf"
	ContentTypeNote ContentType = "note"
	ContentTypeLink ContentType = "link"
	ContentTypeBook ContentType = "book"
)

// SetKeys sets the DynamoDB partition and sort keys for Content
func (c *Content) SetKeys() {
	c.PK = fmt.Sprintf("USER_CONTENT#%s", c.UserID)
	c.SK = fmt.Sprintf("USER_CONTENT#%s", c.ID)
	c.EntityType = EntityTypeUserContent
}

// GetKeys returns the DynamoDB keys
func (c *Content) GetKeys() (string, string) {
	return c.PK, c.SK
}
