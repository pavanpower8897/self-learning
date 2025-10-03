package repositories

import (
	"fmt"
	"self-learning-agent/pkg/models"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// ContentRepository handles content-related database operations
type ContentRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewContentRepository creates a new content repository
func NewContentRepository(client *dynamodb.DynamoDB, tableName string) *ContentRepository {
	return &ContentRepository{
		client:    client,
		tableName: tableName,
	}
}

// CreateContent saves a content item to DynamoDB
func (r *ContentRepository) Create(content *models.Content) error {
	fmt.Printf("ContentRepository.Create: Starting for content ID %s, UserID: %s\n", content.ID, content.UserID)

	// Set the DynamoDB keys
	content.SetKeys()
	fmt.Printf("ContentRepository.Create: Keys set - PK: %s, SK: %s\n", content.PK, content.SK)

	// Marshal the content to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(content)
	if err != nil {
		fmt.Printf("ContentRepository.Create: Marshal failed: %v\n", err)
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	fmt.Printf("ContentRepository.Create: Content marshalled, putting to table: %s\n", r.tableName)

	// Put item to DynamoDB
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		fmt.Printf("ContentRepository.Create: PutItem failed: %v\n", err)
		return fmt.Errorf("failed to put content: %w", err)
	}

	fmt.Printf("ContentRepository.Create: Successfully saved content to DynamoDB\n")
	return nil
}

// GetByID retrieves a content item from DynamoDB by user ID and content ID
func (r *ContentRepository) GetByID(userID, contentID string) (*models.Content, error) {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)
	sk := fmt.Sprintf("USER_CONTENT#%s", contentID)

	result, err := r.client.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	if result.Item == nil {
		return nil, nil // Content not found
	}

	var content models.Content
	err = dynamodbattribute.UnmarshalMap(result.Item, &content)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal content: %w", err)
	}

	return &content, nil
}

// ListByUserID retrieves all content for a user
func (r *ContentRepository) ListByUserID(userID string) ([]*models.Content, error) {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)

	result, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :sk_prefix)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk":        {S: aws.String(pk)},
			":sk_prefix": {S: aws.String("USER_CONTENT#")},
		},
		ScanIndexForward: aws.Bool(false), // Latest first
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query user content: %w", err)
	}

	var contents []*models.Content
	for _, item := range result.Items {
		var content models.Content
		err = dynamodbattribute.UnmarshalMap(item, &content)
		if err != nil {
			continue // Skip malformed items
		}
		contents = append(contents, &content)
	}

	return contents, nil
}

// ListSummaryByUserID retrieves content metadata without body for efficient listing
func (r *ContentRepository) ListSummaryByUserID(userID string) ([]*models.Content, error) {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)

	result, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :sk_prefix)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk":        {S: aws.String(pk)},
			":sk_prefix": {S: aws.String("USER_CONTENT#")},
		},
		// Exclude the body field for efficiency
		ProjectionExpression: aws.String("pk, sk, entity_type, id, user_id, title, content_type, category, tags, #src, metadata, created_at, updated_at, vector_id, word_count, estimated_read_time"),
		ExpressionAttributeNames: map[string]*string{
			"#src": aws.String("source"), // 'source' is a reserved keyword
		},
		ScanIndexForward: aws.Bool(false), // Latest first
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query user content summary: %w", err)
	}

	var contents []*models.Content
	for _, item := range result.Items {
		var content models.Content
		err = dynamodbattribute.UnmarshalMap(item, &content)
		if err != nil {
			continue // Skip malformed items
		}
		// Body will be empty - this is intentional for summary view
		contents = append(contents, &content)
	}

	return contents, nil
}

// Update updates an existing content item
func (r *ContentRepository) Update(content *models.Content) error {
	// Set the DynamoDB keys
	content.SetKeys()

	// Marshal the content to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	// Put item to DynamoDB (this will overwrite existing item)
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to update content: %w", err)
	}

	return nil
}

// Delete removes a content item from DynamoDB
func (r *ContentRepository) Delete(userID, contentID string) error {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)
	sk := fmt.Sprintf("USER_CONTENT#%s", contentID)

	fmt.Printf("ContentRepository.Delete: Attempting to delete pk=%s, sk=%s\n", pk, sk)
	result, err := r.client.DeleteItem(&dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
		ReturnValues: aws.String("ALL_OLD"),
	})
	if err != nil {
		fmt.Printf("ContentRepository.Delete: DeleteItem error: %v\n", err)
		return fmt.Errorf("failed to delete content: %w", err)
	}
	if result.Attributes == nil {
		fmt.Printf("ContentRepository.Delete: No item was deleted (item not found)\n")
	} else {
		fmt.Printf("ContentRepository.Delete: DeleteItem succeeded, old item: %+v\n", result.Attributes)
	}
	fmt.Printf("ContentRepository.Delete: Deletion verified\n")
	return nil
}

// ListByCategory retrieves content filtered by category (in-memory filtering for MVP)
func (r *ContentRepository) ListByCategory(userID, category string) ([]*models.Content, error) {
	allContent, err := r.ListByUserID(userID)
	if err != nil {
		return nil, err
	}

	var filteredContent []*models.Content
	for _, content := range allContent {
		if content.Category == category {
			filteredContent = append(filteredContent, content)
		}
	}

	return filteredContent, nil
}

// SearchByText searches content by title and body text (in-memory search for MVP)
func (r *ContentRepository) SearchByText(userID, searchText string) ([]*models.Content, error) {
	allContent, err := r.ListByUserID(userID)
	if err != nil {
		return nil, err
	}

	var results []*models.Content
	for _, content := range allContent {
		// Simple text matching - case insensitive
		if contains(content.Title, searchText) || contains(content.Body, searchText) {
			results = append(results, content)
		}
	}

	return results, nil
}

// Helper function for case-insensitive string matching
func contains(text, substr string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(substr))
}
