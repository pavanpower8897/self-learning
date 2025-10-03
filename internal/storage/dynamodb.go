package storage

import (
	"fmt"
	"self-learning-agent/pkg/config"
	"self-learning-agent/pkg/models"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// DynamoDBClient wraps the AWS DynamoDB client for single table design
type DynamoDBClient struct {
	client    *dynamodb.DynamoDB
	tableName string
}

// NewDynamoDBClient creates a new DynamoDB client
func NewDynamoDBClient(cfg *config.Config) (*DynamoDBClient, error) {
	// Configure AWS session with debug logging
	fmt.Printf("NewDynamoDBClient: region=%s, endpoint=%s\n", cfg.Database.Region, cfg.Database.DynamoDBEndpoint)
	awsConfig := &aws.Config{
		Region: aws.String(cfg.Database.Region),
		// Log all HTTP requests and errors for debugging
		LogLevel: aws.LogLevel(aws.LogDebugWithRequestRetries | aws.LogDebugWithRequestErrors | aws.LogDebugWithHTTPBody),
	}

	// For local development with DynamoDB Local, use fake credentials
	if cfg.Database.DynamoDBEndpoint != "" {
		// Use local endpoint for DynamoDB Local with fake credentials
		awsConfig.Endpoint = aws.String(cfg.Database.DynamoDBEndpoint)
		awsConfig.Credentials = credentials.NewStaticCredentials("fake", "fake", "")
		fmt.Printf("NewDynamoDBClient: using local DynamoDB endpoint %s with static credentials\n", cfg.Database.DynamoDBEndpoint)
	}

	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return nil, err
	}

	return &DynamoDBClient{
		client:    dynamodb.New(sess),
		tableName: models.TableName,
	}, nil
}

// GetClient returns the DynamoDB client
func (db *DynamoDBClient) GetClient() *dynamodb.DynamoDB {
	return db.client
}

// GetTableName returns the table name
func (db *DynamoDBClient) GetTableName() string {
	return db.tableName
}

// CreateTables creates the single DynamoDB table
func (db *DynamoDBClient) CreateTables() error {
	// Single table schema
	input := &dynamodb.CreateTableInput{
		AttributeDefinitions: []*dynamodb.AttributeDefinition{
			{
				AttributeName: aws.String("pk"),
				AttributeType: aws.String("S"),
			},
			{
				AttributeName: aws.String("sk"),
				AttributeType: aws.String("S"),
			},
		},
		KeySchema: []*dynamodb.KeySchemaElement{
			{
				AttributeName: aws.String("pk"),
				KeyType:       aws.String("HASH"),
			},
			{
				AttributeName: aws.String("sk"),
				KeyType:       aws.String("RANGE"),
			},
		},
		TableName: aws.String(db.tableName),
		ProvisionedThroughput: &dynamodb.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	}

	_, err := db.client.CreateTable(input)
	if err != nil {
		// Ignore ResourceInUseException (table already exists)
		errStr := err.Error()
		if strings.Contains(errStr, "ResourceInUseException") ||
			strings.Contains(errStr, "Cannot create preexisting table") ||
			strings.Contains(errStr, "table already exists") {
			return nil // Table already exists, which is fine
		}
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// CreateContent saves a content item to DynamoDB
func (db *DynamoDBClient) CreateContent(content *models.Content) error {
	// Set the DynamoDB keys
	content.SetKeys()

	// Marshal the content to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	// Put item to DynamoDB
	_, err = db.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(db.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put content: %w", err)
	}

	return nil
}

// GetContent retrieves a content item from DynamoDB
func (db *DynamoDBClient) GetContent(userID, contentID string) (*models.Content, error) {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)
	sk := fmt.Sprintf("USER_CONTENT#%s", contentID)

	result, err := db.client.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(db.tableName),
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

// ListUserContent retrieves all content for a user
func (db *DynamoDBClient) ListUserContent(userID string) ([]*models.Content, error) {
	pk := fmt.Sprintf("USER_CONTENT#%s", userID)

	result, err := db.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(db.tableName),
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

// CreateRevisionItem saves a revision item to DynamoDB
func (db *DynamoDBClient) CreateRevisionItem(revision *models.RevisionItem) error {
	// Set the DynamoDB keys
	revision.SetKeys()

	// Marshal the revision to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(revision)
	if err != nil {
		return fmt.Errorf("failed to marshal revision: %w", err)
	}

	// Put item to DynamoDB
	_, err = db.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(db.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put revision: %w", err)
	}

	return nil
}

// GetUserRevisions retrieves all revision items for a user
func (db *DynamoDBClient) GetUserRevisions(userID string) ([]*models.RevisionItem, error) {
	pk := fmt.Sprintf("USER_REVISION#%s", userID)

	result, err := db.client.Query(&dynamodb.QueryInput{
		TableName:              aws.String(db.tableName),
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

// CreateUser saves a user to DynamoDB
func (db *DynamoDBClient) CreateUser(user *models.User) error {
	// Set the DynamoDB keys
	user.SetKeys()

	// Marshal the user to DynamoDB format
	item, err := dynamodbattribute.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	// Put item to DynamoDB
	_, err = db.client.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(db.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to put user: %w", err)
	}

	return nil
}

// GetUser retrieves a user from DynamoDB
func (db *DynamoDBClient) GetUser(userID string) (*models.User, error) {
	pk := fmt.Sprintf("USER#%s", userID)
	sk := "USER_PROFILE"

	result, err := db.client.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(db.tableName),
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
