package repositories

import (
	"context"
	"fmt"
	"self-learning-agent/pkg/models"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// QuizRepository handles quiz-related database operations
// Quizzes are partitioned by status and user, and sorted by scheduled time

type QuizRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewQuizRepository creates a new QuizRepository
func NewQuizRepository(client *dynamodb.DynamoDB, tableName string) *QuizRepository {
	return &QuizRepository{client: client, tableName: tableName}
}

// Save stores or updates a quiz in DynamoDB
func (r *QuizRepository) Save(ctx context.Context, quiz *models.Quiz) error {
	// Set DynamoDB keys
	quiz.SetKeys()

	// Marshal to DynamoDB attribute values
	item, err := dynamodbattribute.MarshalMap(quiz)
	if err != nil {
		return fmt.Errorf("failed to marshal quiz: %w", err)
	}

	// Put item in table
	_, err = r.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put quiz: %w", err)
	}

	return nil
}

// GetUpcomingQuizzes retrieves all upcoming quizzes for a user, ordered by scheduled time
func (r *QuizRepository) GetUpcomingQuizzes(ctx context.Context, userID string) ([]*models.Quiz, error) {
	// Build partition key for upcoming status (empty month segment)
	pk := fmt.Sprintf("QUIZ#%s#%s#", userID, models.QuizStatusUpcoming)

	// Query DynamoDB
	resp, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
		},
		ScanIndexForward: aws.Bool(true), // earliest first
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query upcoming quizzes: %w", err)
	}

	var quizzes []*models.Quiz
	for _, item := range resp.Items {
		var q models.Quiz
		if err := dynamodbattribute.UnmarshalMap(item, &q); err != nil {
			continue
		}
		quizzes = append(quizzes, &q)
	}
	return quizzes, nil
}

// GetCompletedQuizzes retrieves completed quizzes for a user for a given month (YYMM), ordered by most recent
func (r *QuizRepository) GetCompletedQuizzes(ctx context.Context, userID, month string) ([]*models.Quiz, error) {
	// Build partition key for completed status with month
	pk := fmt.Sprintf("QUIZ#%s#%s#%s", userID, models.QuizStatusCompleted, month)

	// Query DynamoDB
	resp, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
		},
		ScanIndexForward: aws.Bool(false), // most recent first
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query completed quizzes: %w", err)
	}

	var quizzes []*models.Quiz
	for _, item := range resp.Items {
		var q models.Quiz
		if err := dynamodbattribute.UnmarshalMap(item, &q); err != nil {
			continue
		}
		quizzes = append(quizzes, &q)
	}
	return quizzes, nil
}

// GetQuizzesByContentID retrieves all quizzes for a specific content ID
func (r *QuizRepository) GetQuizzesByContentID(ctx context.Context, userID, contentID string) ([]*models.Quiz, error) {
	var allQuizzes []*models.Quiz

	// Check upcoming
	upcomingPK := fmt.Sprintf("QUIZ#%s#%s#", userID, models.QuizStatusUpcoming)
	upcomingResp, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		FilterExpression:       aws.String("content_id = :cid"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk":  {S: aws.String(upcomingPK)},
			":cid": {S: aws.String(contentID)},
		},
	})
	if err == nil {
		for _, item := range upcomingResp.Items {
			var q models.Quiz
			if err := dynamodbattribute.UnmarshalMap(item, &q); err == nil {
				allQuizzes = append(allQuizzes, &q)
			}
		}
	}

	// Check completed (current month)
	month := time.Now().Format("0601")
	completedPK := fmt.Sprintf("QUIZ#%s#%s#%s", userID, models.QuizStatusCompleted, month)
	completedResp, err := r.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		FilterExpression:       aws.String("content_id = :cid"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk":  {S: aws.String(completedPK)},
			":cid": {S: aws.String(contentID)},
		},
	})
	if err == nil {
		for _, item := range completedResp.Items {
			var q models.Quiz
			if err := dynamodbattribute.UnmarshalMap(item, &q); err == nil {
				allQuizzes = append(allQuizzes, &q)
			}
		}
	}

	return allQuizzes, nil
}
