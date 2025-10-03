package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// FreeClient uses Ollama HTTP API for quiz generation

type FreeClient struct {
	endpoint string
	model    string
}

// NewFreeClient returns an instance of FreeClient configured for Ollama
func NewFreeClient() *FreeClient {
	endpoint := os.Getenv("OLLAMA_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:11434" // Default Ollama endpoint
	}
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "llama3.2" // Default model
	}
	return &FreeClient{
		endpoint: endpoint,
		model:    model,
	}
}

// ollamaRequest represents the Ollama API request
type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Format string `json:"format,omitempty"`
}

// ollamaResponse represents the Ollama API response
type ollamaResponse struct {
	Response string `json:"response"`
}

// GenerateQuiz calls Ollama HTTP API to generate quiz questions
func (c *FreeClient) GenerateQuiz(ctx context.Context, content string, quizType QuizType) (Quiz, error) {
	// Build prompt requesting JSON output
	prompt := fmt.Sprintf(`Generate a %s quiz from the following content. 
Respond ONLY with valid JSON in this exact format:
{
  "type": "%s",
  "questions": [
    {
      "prompt": "question text here",
      "options": ["option1", "option2", "option3", "option4"],
      "answer": "correct option text"
    }
  ]
}

Content to generate quiz from:
%s

Generate 3-5 questions. Respond with ONLY the JSON, no other text.`, quizType, quizType, content)

	// Prepare Ollama API request
	reqBody := ollamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
		Format: "json",
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return Quiz{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Call Ollama generate endpoint
	req, err := http.NewRequestWithContext(ctx, "POST", c.endpoint+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return Quiz{}, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return Quiz{}, fmt.Errorf("ollama API call failed: %w (ensure Ollama is running at %s)", err, c.endpoint)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return Quiz{}, fmt.Errorf("ollama API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse Ollama response
	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return Quiz{}, fmt.Errorf("failed to decode ollama response: %w", err)
	}

	// Parse the quiz JSON from the response
	cleanedResponse := strings.TrimSpace(ollamaResp.Response)
	var quizResp struct {
		Type      string     `json:"type"`
		Questions []Question `json:"questions"`
	}
	if err := json.Unmarshal([]byte(cleanedResponse), &quizResp); err != nil {
		return Quiz{}, fmt.Errorf("failed to parse quiz JSON: %w\nResponse was: %s", err, cleanedResponse)
	}

	return Quiz{Type: QuizType(quizResp.Type), Questions: quizResp.Questions}, nil
}
