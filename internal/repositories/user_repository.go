package repositories

import (
	"fmt"
	"self-learning-agent/pkg/models"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// UserRepository handles user-related database operations
type UserRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewUserRepository creates a new user repository
func NewUserRepository(client *dynamodb.DynamoDB, tableName string) *UserRepository {
	return &UserRepository{
		client:    client,
		tableName: tableName,
	}
}

// Create saves a user to DynamoDB
func (r *UserRepository) Create(user *models.User) error {
	// Set the DynamoDB keys
	user.SetKeys()

	// Marshal the user to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	// Put item to DynamoDB
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put user: %w", err)
	}

	return nil
}

// GetByID retrieves a user from DynamoDB
func (r *UserRepository) GetByID(userID string) (*models.User, error) {
	pk := fmt.Sprintf("USER#%s", userID)
	sk := "USER_PROFILE"

	result, err := r.client.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if result.Item == nil {
		return nil, nil // User not found
	}

	var user models.User
	err = dynamodbattribute.UnmarshalMap(result.Item, &user)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a user by email (scan operation for MVP - in production use GSI)
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	result, err := r.client.Scan(&dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("email = :email AND entity_type = :entity_type"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":email":       {S: aws.String(email)},
			":entity_type": {S: aws.String(models.EntityTypeUserProfile)},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan for user by email: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, nil // User not found
	}

	var user models.User
	err = dynamodbattribute.UnmarshalMap(result.Items[0], &user)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// Update updates an existing user
func (r *UserRepository) Update(user *models.User) error {
	// Set the DynamoDB keys
	user.SetKeys()

	// Marshal the user to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	// Put item to DynamoDB (this will overwrite existing item)
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// Delete removes a user from DynamoDB
func (r *UserRepository) Delete(userID string) error {
	pk := fmt.Sprintf("USER#%s", userID)
	sk := "USER_PROFILE"

	_, err := r.client.DeleteItem(&dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {S: aws.String(pk)},
			"sk": {S: aws.String(sk)},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
