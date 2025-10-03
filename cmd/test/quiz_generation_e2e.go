package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/google/uuid"

	"self-learning-agent/internal/repositories"
	"self-learning-agent/pkg/llm"
	"self-learning-agent/pkg/models"
)

// Local test script to verify quiz generation end-to-end
func main() {
	fmt.Println("=== Starting Local Quiz Generation Test ===")

	// Configuration
	contentTable := "learning_agent_data"
	quizTable := "learning_agent_data"
	testUserID := "test-user-e2e"

	// AWS session for DynamoDB Local
	sess := session.Must(session.NewSession(&aws.Config{
		Endpoint: aws.String("http://localhost:8000"),
		Region:   aws.String("us-east-1"),
	}))
	db := dynamodb.New(sess)

	// Repositories
	contentRepo := repositories.NewContentRepository(db, contentTable)
	quizRepo := repositories.NewQuizRepository(db, quizTable)

	// LLM Client
	llmClient := llm.NewFreeClient()

	ctx := context.Background()

	// Step 1: Fetch content for test user
	fmt.Printf("\n[1] Fetching content for user: %s\n", testUserID)
	contents, err := contentRepo.ListByUserID(testUserID)
	if err != nil {
		fmt.Printf("❌ Error fetching content: %v\n", err)
		os.Exit(1)
	}
	if len(contents) == 0 {
		fmt.Printf("❌ No content found for user %s. Please upload content first.\n", testUserID)
		os.Exit(1)
	}
	fmt.Printf("✅ Found %d content items\n", len(contents))
	content := contents[0]
	fmt.Printf("   Using content: %s (ID: %s)\n", content.Title, content.ID)

	// Step 2: Check for existing upcoming quizzes
	fmt.Printf("\n[2] Checking for existing upcoming quizzes...\n")
	upcoming, err := quizRepo.GetUpcomingQuizzes(ctx, testUserID)
	if err != nil {
		fmt.Printf("❌ Error fetching upcoming quizzes: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Found %d upcoming quizzes\n", len(upcoming))
	if len(upcoming) > 0 {
		fmt.Println("   (Skipping generation as user already has upcoming quizzes)")
		fmt.Println("\n=== Test Complete: User already has quizzes ===")
		os.Exit(0)
	}

	// Step 3: Generate quiz using LLM
	fmt.Printf("\n[3] Generating quiz using Ollama LLM...\n")
	fmt.Printf("   Content length: %d characters\n", len(content.Body))
	quizType := llm.QuizTypeMultipleChoice
	llmQuiz, err := llmClient.GenerateQuiz(ctx, content.Body, quizType)
	if err != nil {
		fmt.Printf("❌ Error generating quiz: %v\n", err)
		fmt.Println("   Note: Make sure Ollama is installed and running with 'llama2' model")
		fmt.Println("   Install: https://ollama.ai/download")
		fmt.Println("   Pull model: ollama pull llama2")
		os.Exit(1)
	}
	fmt.Printf("✅ Generated %d questions\n", len(llmQuiz.Questions))
	for i, q := range llmQuiz.Questions {
		fmt.Printf("   Q%d: %s\n", i+1, q.Prompt)
	}

	// Step 4: Build and save quiz to DynamoDB
	fmt.Printf("\n[4] Saving quiz to DynamoDB...\n")
	now := time.Now()
	quiz := &models.Quiz{
		ID:          uuid.New().String(),
		UserID:      testUserID,
		ContentID:   content.ID,
		Status:      models.QuizStatusUpcoming,
		Complexity:  1,
		ScheduledAt: now,
		CreatedAt:   now,
		ExpiresAt:   now.Add(24 * time.Hour),
	}

	// Map LLM questions to models.Question
	for _, q := range llmQuiz.Questions {
		quiz.Questions = append(quiz.Questions, models.Question{
			ID:            uuid.New().String(),
			Type:          models.QuestionTypeMultipleChoice,
			Question:      q.Prompt,
			Options:       q.Options,
			CorrectAnswer: q.Answer,
			Difficulty:    1,
			Points:        1,
		})
	}

	err = quizRepo.Save(ctx, quiz)
	if err != nil {
		fmt.Printf("❌ Error saving quiz: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Quiz saved with ID: %s\n", quiz.ID)

	// Step 5: Verify quiz was saved
	fmt.Printf("\n[5] Verifying quiz in DynamoDB...\n")
	verifyQuizzes, err := quizRepo.GetUpcomingQuizzes(ctx, testUserID)
	if err != nil {
		fmt.Printf("❌ Error verifying quiz: %v\n", err)
		os.Exit(1)
	}

	found := false
	for _, q := range verifyQuizzes {
		if q.ID == quiz.ID {
			found = true
			fmt.Printf("✅ Quiz verified in DynamoDB\n")
			fmt.Printf("   Status: %s\n", q.Status)
			fmt.Printf("   Complexity: %d\n", q.Complexity)
			fmt.Printf("   Questions: %d\n", len(q.Questions))
			fmt.Printf("   Scheduled: %s\n", q.ScheduledAt.Format(time.RFC3339))
			break
		}
	}

	if !found {
		fmt.Printf("❌ Quiz not found after save\n")
		os.Exit(1)
	}

	fmt.Println("\n=== ✅ Test Complete: Quiz Generation Successful ===")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Query upcoming quizzes: aws dynamodb query --table-name %s --key-condition-expression \"pk = :pk\" --expression-attribute-values '{\":pk\":{\"S\":\"STATUS#upcoming##%s\"}}' --endpoint-url http://localhost:8000\n", quizTable, testUserID)
	fmt.Printf("2. View quiz in DynamoDB Admin: http://localhost:8001\n")
}
