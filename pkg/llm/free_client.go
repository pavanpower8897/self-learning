package llm

import (
	"context"
)

// FreeClient is a stub LLM client returning dummy quiz data

type FreeClient struct{}

// NewFreeClient returns an instance of FreeClient

func NewFreeClient() *FreeClient {
	return &FreeClient{}
}

// GenerateQuiz returns dummy questions based on the requested type

func (c *FreeClient) GenerateQuiz(ctx context.Context, content string, quizType QuizType) (Quiz, error) {
	// TODO: integrate with a free LLM API or replace with actual calls
	// For now, return a placeholder quiz
	return Quiz{
		Type: quizType,
		Questions: []Question{
			{Prompt: "[placeholder] What is this about?", Options: []string{"A","B","C","D"}, Answer: "A"},
		},
	}, nil
}