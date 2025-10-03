package main

import (
	"context"
	"fmt"
	"time"

	"self-learning-agent/pkg/llm"
)

func main() {
	fmt.Println("=== Testing Ollama LLM Integration ===\n")

	client := llm.NewFreeClient()

	content := "Go is an open source programming language that makes it easy to build simple, reliable, and efficient software."

	fmt.Println("Generating quiz with Ollama llama3.2...")
	fmt.Printf("Content: %s\n\n", content)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := time.Now()
	quiz, err := client.GenerateQuiz(ctx, content, llm.QuizTypeMultipleChoice)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		fmt.Println("\nTroubleshooting:")
		fmt.Println("1. Check Ollama is running: ollama list")
		fmt.Println("2. Pull llama3.2: ollama pull llama3.2")
		fmt.Println("3. Test manually: ollama run llama3.2 'Hello'")
		return
	}

	fmt.Printf("✅ Success! (took %v)\n\n", elapsed)
	fmt.Printf("Quiz Type: %s\n", quiz.Type)
	fmt.Printf("Questions Generated: %d\n\n", len(quiz.Questions))

	for i, q := range quiz.Questions {
		fmt.Printf("Question %d:\n", i+1)
		fmt.Printf("  Prompt: %s\n", q.Prompt)
		fmt.Printf("  Options: %v\n", q.Options)
		fmt.Printf("  Answer: %s\n\n", q.Answer)
	}
}
