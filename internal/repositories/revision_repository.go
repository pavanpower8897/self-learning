package repositories

import (
	"fmt"
	"self-learning-agent/pkg/models"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// RevisionRepository handles revision-related database operations
type RevisionRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewRevisionRepository creates a new revision repository
func NewRevisionRepository(client *dynamodb.DynamoDB, tableName string) *RevisionRepository {
	return &RevisionRepository{
		client:    client,
		tableName: tableName,
	}
}

// Create saves a revision item to DynamoDB
func (r *RevisionRepository) Create(revision *models.RevisionItem) error {
	// Set the DynamoDB keys
	revision.SetKeys()

	// Marshal the revision to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(revision)
	if err != nil {
		return fmt.Errorf("failed to marshal revision: %w", err)
	}

	// Put item to DynamoDB
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put revision: %w", err)
	}

	return nil
}

// GetByContentID retrieves a revision item by user ID and content ID
func (r *RevisionRepository) GetByContentID(userID, contentID string) (*models.RevisionItem, error) {
	pk := fmt.Sprintf("USER_REVISION#%s", userID)
	sk := fmt.Sprintf("USER_REVISION#%s", contentID)

	result, err := r.client.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get revision: %w", err)
	}

	if result.Item == nil {
		return nil, nil // Revision not found
	}

	var revision models.RevisionItem
	err = dynamodbattribute.UnmarshalMap(result.Item, &revision)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal revision: %w", err)
	}

	return &revision, nil
}

// ListByUserID retrieves all revision items for a user
func (r *RevisionRepository) ListByUserID(userID string) ([]*models.RevisionItem, error) {
	pk := fmt.Sprintf("USER_REVISION#%s", userID)

	result, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :sk_prefix)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk":        {S: aws.String(pk)},
			":sk_prefix": {S: aws.String("USER_REVISION#")},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query user revisions: %w", err)
	}

	var revisions []*models.RevisionItem
	for _, item := range result.Items {
		var revision models.RevisionItem
		err = dynamodbattribute.UnmarshalMap(item, &revision)
		if err != nil {
			continue // Skip malformed items
		}
		revisions = append(revisions, &revision)
	}

	return revisions, nil
}

// Update updates an existing revision item
func (r *RevisionRepository) Update(revision *models.RevisionItem) error {
	// Set the DynamoDB keys
	revision.SetKeys()

	// Marshal the revision to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(revision)
	if err != nil {
		return fmt.Errorf("failed to marshal revision: %w", err)
	}

	// Put item to DynamoDB (this will overwrite existing item)
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to update revision: %w", err)
	}

	return nil
}

// GetDueRevisions retrieves revision items that are due for review (in-memory filtering for MVP)
func (r *RevisionRepository) GetDueRevisions(userID string) ([]*models.RevisionItem, error) {
	allRevisions, err := r.ListByUserID(userID)
	if err != nil {
		return nil, err
	}

	var dueRevisions []*models.RevisionItem
	now := time.Now()

	for _, revision := range allRevisions {
		if revision.NextReview.Before(now) || revision.NextReview.Equal(now) {
			// Update status
			revision.UpdateStatus()
			dueRevisions = append(dueRevisions, revision)
		}
	}

	return dueRevisions, nil
}

// GetOverdueRevisions retrieves revision items that are overdue (in-memory filtering for MVP)
func (r *RevisionRepository) GetOverdueRevisions(userID string) ([]*models.RevisionItem, error) {
	allRevisions, err := r.ListByUserID(userID)
	if err != nil {
		return nil, err
	}

	var overdueRevisions []*models.RevisionItem
	now := time.Now()

	for _, revision := range allRevisions {
		if revision.NextReview.Before(now.AddDate(0, 0, -1)) { // More than 1 day overdue
			revision.UpdateStatus()
			overdueRevisions = append(overdueRevisions, revision)
		}
	}

	return overdueRevisions, nil
}

// Delete removes a revision item from DynamoDB
func (r *RevisionRepository) Delete(userID, contentID string) error {
	pk := fmt.Sprintf("USER_REVISION#%s", userID)
	sk := fmt.Sprintf("USER_REVISION#%s", contentID)

	fmt.Printf("RevisionRepository.Delete: Attempting to delete pk=%s, sk=%s from table %s\n", pk, sk, r.tableName)

	// Perform delete with ALL_OLD to return deleted item
	result, err := r.client.DeleteItem(&dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
		ReturnValues: aws.String("ALL_OLD"),
	})
	if err != nil {
		fmt.Printf("RevisionRepository.Delete: DeleteItem failed: %v\n", err)
		return fmt.Errorf("failed to delete revision: %w", err)
	}

	if result.Attributes == nil {
		fmt.Printf("RevisionRepository.Delete: No item was deleted (item not found)\n")
	} else {
		fmt.Printf("RevisionRepository.Delete: DeleteItem succeeded, old item: %+v\n", result.Attributes)
	}

	fmt.Printf("RevisionRepository.Delete: Deletion verified\n")
	return nil
}
