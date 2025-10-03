package repositories

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/google/uuid"

	"self-learning-agent/pkg/llm"
	"self-learning-agent/pkg/models"
)

// E2E test: generates a quiz using Ollama via FreeClient and writes to DynamoDB, then verifies persistence
func TestE2EQuizGenerationAndPersistence(t *testing.T) {
	quizTable := os.Getenv("QUIZ_TABLE_TEST")
	if quizTable == "" {
		t.Skip("QUIZ_TABLE_TEST env var not set, skipping E2E quiz persistence test")
	}
	userID := os.Getenv("E2E_USER_ID")
	if userID == "" {
		t.Skip("E2E_USER_ID env var not set, skipping E2E quiz persistence test")
	}

	// AWS session and DynamoDB client
	sess := session.Must(session.NewSession())
	db := dynamodb.New(sess)
	repo := NewQuizRepository(db, quizTable)

	// Use Ollama-backed LLM client
	llmClient := llm.NewFreeClient()

	// Sample content for quiz generation
	content := "Go is an open source programming language that makes it easy to build simple, reliable, and efficient software."

	// Generate quiz
	llmQuiz, err := llmClient.GenerateQuiz(context.Background(), content, llm.QuizTypeMultipleChoice)
	if err != nil {
		t.Fatalf("LLM GenerateQuiz error: %v", err)
	}

	now := time.Now()
	// Build models.Quiz
	quiz := &models.Quiz{
		ID:          uuid.New().String(),
		UserID:      userID,
		ContentID:   "e2e-content",
		Status:      models.QuizStatusUpcoming,
		Complexity:  1,
		ScheduledAt: now,
		CreatedAt:   now,
		ExpiresAt:   now.Add(24 * time.Hour),
	}
	// Map LLM questions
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

	// Persist quiz
	if err := repo.Save(context.Background(), quiz); err != nil {
		t.Fatalf("Failed to save quiz: %v", err)
	}

	// Retrieve upcoming quizzes
	list, err := repo.GetUpcomingQuizzes(context.Background(), userID)
	if err != nil {
		t.Fatalf("Failed to query upcoming quizzes: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("Expected at least one upcoming quiz, got 0")
	}
	found := false
	for _, item := range list {
		if item.ID == quiz.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Saved quiz ID %s not found in upcoming list", quiz.ID)
	}

	// Cleanup: mark as completed
	quiz.Status = models.QuizStatusCompleted
	quiz.CompletedAt = &now
	if err := repo.Save(context.Background(), quiz); err != nil {
		t.Fatalf("Failed to mark quiz completed: %v", err)
	}

	// Verify in completed
	month := now.Format("0601")
	completed, err := repo.GetCompletedQuizzes(context.Background(), userID, month)
	if err != nil {
		t.Fatalf("Failed to query completed quizzes: %v", err)
	}
	if len(completed) == 0 {
		t.Fatalf("Expected at least one completed quiz, got 0")
	}
}
