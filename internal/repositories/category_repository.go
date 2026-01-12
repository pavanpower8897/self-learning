package repositories

import (
	"errors"
	"self-learning-agent/pkg/models"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// CategoryRepository handles category data persistence
type CategoryRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(client *dynamodb.DynamoDB, tableName string) *CategoryRepository {
	return &CategoryRepository{
		client:    client,
		tableName: tableName,
	}
}

// Create stores a new user category
func (r *CategoryRepository) Create(userCategory *models.UserCategory) error {
	// Marshal the item
	item, err := dynamodbattribute.MarshalMap(userCategory)
	if err != nil {
		return err
	}

	// Put item with condition that it doesn't already exist
	input := &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(pk)"),
	}

	_, err = r.client.PutItem(input)
	return err
}

// Update modifies an existing user category
func (r *CategoryRepository) Update(userCategory *models.UserCategory) error {
	// Marshal the item
	item, err := dynamodbattribute.MarshalMap(userCategory)
	if err != nil {
		return err
	}

	// Put item with condition that it already exists
	input := &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(pk)"),
	}

	_, err = r.client.PutItem(input)
	return err
}

// GetUserCategory retrieves a specific user category
func (r *CategoryRepository) GetUserCategory(userID, categoryID string) (*models.UserCategory, error) {
	pk := "USER_CATEGORY#" + userID
	sk := "USER_CATEGORY#" + categoryID

	input := &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {
				S: aws.String(pk),
			},
			"sk": {
				S: aws.String(sk),
			},
		},
	}

	result, err := r.client.GetItem(input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, errors.New("category not found")
	}

	var userCategory models.UserCategory
	err = dynamodbattribute.UnmarshalMap(result.Item, &userCategory)
	if err != nil {
		return nil, err
	}

	return &userCategory, nil
}

// GetUserCategories retrieves all custom categories for a user
func (r *CategoryRepository) GetUserCategories(userID string) ([]*models.UserCategory, error) {
	pk := "USER_CATEGORY#" + userID

	input := &dynamodb.QueryInput{
		TableName: aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :sk_prefix)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk": {
				S: aws.String(pk),
			},
			":sk_prefix": {
				S: aws.String("USER_CATEGORY#"),
			},
		},
	}

	result, err := r.client.Query(input)
	if err != nil {
		return nil, err
	}

	var userCategories []*models.UserCategory
	for _, item := range result.Items {
		var userCategory models.UserCategory
		err := dynamodbattribute.UnmarshalMap(item, &userCategory)
		if err != nil {
			continue // Skip malformed items
		}
		userCategories = append(userCategories, &userCategory)
	}

	return userCategories, nil
}

// Delete removes a user category
func (r *CategoryRepository) Delete(userID, categoryID string) error {
	pk := "USER_CATEGORY#" + userID
	sk := "USER_CATEGORY#" + categoryID

	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"pk": {
				S: aws.String(pk),
			},
			"sk": {
				S: aws.String(sk),
			},
		},
		ConditionExpression: aws.String("attribute_exists(pk)"),
	}

	_, err := r.client.DeleteItem(input)
	return err
}