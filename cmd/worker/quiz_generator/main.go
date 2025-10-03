package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	"self-learning-agent/internal/repositories"
	"self-learning-agent/pkg/llm"
	"self-learning-agent/pkg/models"
)

func main() {
	// Load config from environment
	contentTable := os.Getenv("CONTENT_TABLE")
	quizTable := os.Getenv("QUIZ_TABLE")
	userIDsEnv := os.Getenv("USER_IDS") // comma-separated user IDs
	if contentTable == "" || quizTable == "" || userIDsEnv == "" {
		fmt.Println("Missing required env vars: CONTENT_TABLE, QUIZ_TABLE, USER_IDS")
		os.Exit(1)
	}
	userIDs := strings.Split(userIDsEnv, ",")

	// AWS session and DynamoDB client
	sess := session.Must(session.NewSession(&aws.Config{
		Endpoint: aws.String("http://localhost:8000"),
		Region:   aws.String("us-east-1"),
	}))
	db := dynamodb.New(sess)

	// Repositories and LLM client
	contentRepo := repositories.NewContentRepository(db, contentTable)
	quizRepo := repositories.NewQuizRepository(db, quizTable)
	llmClient := llm.NewFreeClient()

	// Run once immediately for testing
	fmt.Println("Running quiz generation immediately...")
	generateQuizzes(context.Background(), contentRepo, quizRepo, llmClient, userIDs)
	fmt.Println("Initial quiz generation complete.")

	// Cron setup
	c := cron.New()
	// Run every day at 00:00
	c.AddFunc("@daily", func() {
		generateQuizzes(context.Background(), contentRepo, quizRepo, llmClient, userIDs)
	})
	c.Start()

	fmt.Println("Quiz generator started. Waiting for scheduled jobs...")
}

func generateQuizzes(ctx context.Context, contentRepo *repositories.ContentRepository, quizRepo *repositories.QuizRepository, llmClient llm.Client, userIDs []string) {
	for _, userID := range userIDs {
		// Check if user already has an upcoming quiz
		upcoming, err := quizRepo.GetUpcomingQuizzes(ctx, userID)
		if err != nil {
			fmt.Printf("Error fetching upcoming quizzes for %s: %v\n", userID, err)
			continue
		}
		if len(upcoming) > 0 {
			continue // skip user with pending quiz
		}

		// List content for user and pick the first
		contents, err := contentRepo.ListByUserID(userID)
		if err != nil {
			fmt.Printf("Error listing content for %s: %v\n", userID, err)
			continue
		}
		if len(contents) == 0 {
			continue // no content
		}
		content := contents[0]

		// Generate a multiple choice quiz
		quizType := llm.QuizTypeMultipleChoice
		llmQuiz, err := llmClient.GenerateQuiz(ctx, content.Body, quizType)
		if err != nil {
			fmt.Printf("Error generating quiz for %s: %v\n", userID, err)
			continue
		}

		// Build models.Quiz
		now := time.Now()
		quiz := &models.Quiz{
			ID:          uuid.New().String(),
			UserID:      userID,
			ContentID:   content.ID,
			Status:      models.QuizStatusUpcoming,
			Complexity:  1,
			ScheduledAt: now,
			CreatedAt:   now,
			ExpiresAt:   now.Add(24 * time.Hour),
		}
		// Map questions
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

		// Save to DynamoDB
		if err := quizRepo.Save(ctx, quiz); err != nil {
			fmt.Printf("Error saving quiz for %s: %v\n", userID, err)
			continue
		}
		fmt.Printf("Enqueued quiz %s for user %s\n", quiz.ID, userID)
	}
}
