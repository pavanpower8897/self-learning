package llm

import (
	"context"
)

// QuizType represents types of quizzes
// Keep this in sync with models.QuestionType
// TODO: extract a shared enum package

type QuizType string

// Define quiz types
const (
	QuizTypeMultipleChoice QuizType = "multiple_choice"
	QuizTypeTrueFalse      QuizType = "true_false"
	QuizTypeShortAnswer    QuizType = "short_answer"
	QuizTypeFillBlank      QuizType = "fill_blank"
)

// Question represents a quiz question
// TODO: share model between quiz and llm modules

type Question struct {
	Prompt  string
	Options []string
	Answer  string
}

// Quiz represents a generated quiz

type Quiz struct {
	Type      QuizType
	Questions []Question
}

// Client defines the interface for an LLM quiz generator

type Client interface {
	// GenerateQuiz creates a quiz of a given type from the provided content blob
	GenerateQuiz(ctx context.Context, content string, quizType QuizType) (Quiz, error)
}
