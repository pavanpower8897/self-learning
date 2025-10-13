package quiz

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"self-learning-agent/internal/repositories"
	"self-learning-agent/pkg/llm"
	"self-learning-agent/pkg/models"
)

// Service handles quiz business logic
type Service struct {
	repo        *repositories.QuizRepository
	contentRepo *repositories.ContentRepository
	llmClient   llm.Client
}

// NewService creates a new quiz service
func NewService(repo *repositories.QuizRepository, contentRepo *repositories.ContentRepository, llmClient llm.Client) *Service {
	return &Service{
		repo:        repo,
		contentRepo: contentRepo,
		llmClient:   llmClient,
	}
}

// GetUpcomingQuizzes retrieves upcoming quizzes for a user
func (s *Service) GetUpcomingQuizzes(ctx context.Context, userID string) ([]*models.Quiz, error) {
	return s.repo.GetUpcomingQuizzes(ctx, userID)
}

// GetCompletedQuizzes retrieves completed quizzes for a user for the current month
func (s *Service) GetCompletedQuizzes(ctx context.Context, userID string) ([]*models.Quiz, error) {
	// Default to current month
	month := time.Now().Format("0601")
	return s.repo.GetCompletedQuizzes(ctx, userID, month)
}

// GetCompletedQuizzesForMonth retrieves completed quizzes for a specific month
func (s *Service) GetCompletedQuizzesForMonth(ctx context.Context, userID, month string) ([]*models.Quiz, error) {
	return s.repo.GetCompletedQuizzes(ctx, userID, month)
}

// GenerateQuizOnDemand generates a quiz for the latest content that doesn't have one yet
func (s *Service) GenerateQuizOnDemand(ctx context.Context, userID string) (*models.Quiz, error) {
	// Get all user content, sorted by most recent
	contents, err := s.contentRepo.ListByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user content: %w", err)
	}

	if len(contents) == 0 {
		return nil, fmt.Errorf("no content found for user")
	}

	// Find the first content without a quiz
	var targetContent *models.Content
	for _, content := range contents {
		quizzes, err := s.repo.GetQuizzesByContentID(ctx, userID, content.ID)
		if err != nil {
			continue
		}
		if len(quizzes) == 0 {
			targetContent = content
			break
		}
	}

	if targetContent == nil {
		return nil, fmt.Errorf("all content already has quizzes")
	}

	// Generate quiz using LLM
	llmQuiz, err := s.llmClient.GenerateQuiz(ctx, targetContent.Body, llm.QuizTypeMultipleChoice)
	if err != nil {
		return nil, fmt.Errorf("failed to generate quiz: %w", err)
	}

	// Build quiz model
	now := time.Now()
	quiz := &models.Quiz{
		ID:          uuid.New().String(),
		UserID:      userID,
		ContentID:   targetContent.ID,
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

	// Save quiz
	if err := s.repo.Save(ctx, quiz); err != nil {
		return nil, fmt.Errorf("failed to save quiz: %w", err)
	}

	return quiz, nil
}
