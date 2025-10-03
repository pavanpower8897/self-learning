package llm

import (
	"context"
	"testing"
)

func TestFreeClientGenerateQuiz(t *testing.T) {
	client := NewFreeClient()
	content := "This is a sample content to generate a quiz about."
	quiz, err := client.GenerateQuiz(context.Background(), content, QuizTypeMultipleChoice)
	if err != nil {
		t.Fatalf("GenerateQuiz returned error: %v", err)
	}
	if quiz.Type != QuizTypeMultipleChoice {
		t.Errorf("expected quiz type %s, got %s", QuizTypeMultipleChoice, quiz.Type)
	}
	if len(quiz.Questions) == 0 {
		t.Errorf("expected at least one question, got 0")
	}
	for i, q := range quiz.Questions {
		if q.Prompt == "" {
			t.Errorf("question %d has empty prompt", i)
		}
		// Options should be non-empty for MCQ
		if len(q.Options) < 2 {
			t.Errorf("question %d expected multiple options, got %d", i, len(q.Options))
		}
		if q.Answer == "" {
			t.Errorf("question %d has empty answer", i)
		}
	}
}
