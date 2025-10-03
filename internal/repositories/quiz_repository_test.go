package repositories

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/google/uuid"

	"self-learning-agent/pkg/models"
)

func setupTestDB(t *testing.T) *dynamodb.DynamoDB {
	tableName := os.Getenv("QUIZ_TABLE_TEST")
	if tableName == "" {
		t.Skip("QUIZ_TABLE_TEST env var not set, skipping QuizRepository integration tests")
	}
	sess := session.Must(session.NewSession())
	return dynamodb.New(sess)
}

func TestQuizRepositorySaveAndGet(t *testing.T) {
	db := setupTestDB(t)
	repo := NewQuizRepository(db, os.Getenv("QUIZ_TABLE_TEST"))

	now := time.Now()
	quiz := &models.Quiz{
		ID:          uuid.New().String(),
		UserID:      "test-user",
		ContentID:   "test-content",
		Status:      models.QuizStatusUpcoming,
		Complexity:  1,
		ScheduledAt: now,
		CreatedAt:   now,
		ExpiresAt:   now.Add(time.Hour),
		Questions: []models.Question{{
			ID:            uuid.New().String(),
			Type:          models.QuestionTypeMultipleChoice,
			Question:      "Test?",
			Options:       []string{"A", "B"},
			CorrectAnswer: "A",
			Difficulty:    1,
			Points:        1,
		}},
	}

	err := repo.Save(context.Background(), quiz)
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	upcoming, err := repo.GetUpcomingQuizzes(context.Background(), "test-user")
	if err != nil {
		t.Fatalf("GetUpcomingQuizzes returned error: %v", err)
	}
	if len(upcoming) == 0 {
		t.Fatalf("expected upcoming quizzes, got none")
	}
	// Clean up
	err = repo.Save(context.Background(), &models.Quiz{
		ID:          quiz.ID,
		UserID:      quiz.UserID,
		ContentID:   quiz.ContentID,
		Status:      models.QuizStatusCompleted,
		Complexity:  quiz.Complexity,
		ScheduledAt: quiz.ScheduledAt,
		CompletedAt: &now,
		CreatedAt:   quiz.CreatedAt,
		ExpiresAt:   quiz.ExpiresAt,
		Questions:   quiz.Questions,
	})
	if err != nil {
		t.Fatalf("Marking completed returned error: %v", err)
	}

	month := now.Format("0601")
	completed, err := repo.GetCompletedQuizzes(context.Background(), "test-user", month)
	if err != nil {
		t.Fatalf("GetCompletedQuizzes returned error: %v", err)
	}
	if len(completed) == 0 {
		t.Fatalf("expected completed quizzes, got none")
	}
}
