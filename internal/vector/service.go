package vector

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"self-learning-agent/pkg/models"
	"sync"
)

// VectorStore represents a vector with its metadata
type VectorStore struct {
	ID       string                 `json:"id"`
	Vector   []float32              `json:"vector"`
	Metadata map[string]interface{} `json:"metadata"`
}

// SearchResult represents a search result with similarity score
type SearchResult struct {
	ID       string                 `json:"id"`
	Score    float32                `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

// Service handles vector operations and similarity search
// This is a simple in-memory implementation - in production, you'd use FAISS
type Service struct {
	vectors   map[string]VectorStore
	dimension int
	indexPath string
	mutex     sync.RWMutex
}

// NewService creates a new vector service
func NewService(dimension int, indexPath string) *Service {
	service := &Service{
		vectors:   make(map[string]VectorStore),
		dimension: dimension,
		indexPath: indexPath,
	}

	// Try to load existing index
	service.loadIndex()

	return service
}

// AddVector adds a vector to the index
func (s *Service) AddVector(id string, vector []float32, metadata map[string]interface{}) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(vector) != s.dimension {
		return fmt.Errorf("vector dimension mismatch: expected %d, got %d", s.dimension, len(vector))
	}

	// Normalize vector
	normalizedVector := s.normalizeVector(vector)

	s.vectors[id] = VectorStore{
		ID:       id,
		Vector:   normalizedVector,
		Metadata: metadata,
	}

	// Save index after adding vector
	return s.saveIndex()
}

// Search performs similarity search and returns top K results
func (s *Service) Search(queryVector []float32, topK int) ([]SearchResult, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if len(queryVector) != s.dimension {
		return nil, fmt.Errorf("query vector dimension mismatch: expected %d, got %d", s.dimension, len(queryVector))
	}

	// Normalize query vector
	normalizedQuery := s.normalizeVector(queryVector)

	// Calculate similarity scores for all vectors
	var results []SearchResult
	for _, vectorStore := range s.vectors {
		score := s.cosineSimilarity(normalizedQuery, vectorStore.Vector)
		results = append(results, SearchResult{
			ID:       vectorStore.ID,
			Score:    score,
			Metadata: vectorStore.Metadata,
		})
	}

	// Sort by score (highest first)
	s.sortResults(results)

	// Return top K results
	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK], nil
}

// SearchByText performs text-based semantic search
func (s *Service) SearchByText(query string, topK int, contentFilter map[string]interface{}) ([]SearchResult, error) {
	// In a real implementation, you'd:
	// 1. Convert text to embedding using a model like sentence-transformers
	// 2. Perform vector search
	// For now, we'll do a simple keyword-based search simulation

	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var results []SearchResult

	// Simple keyword matching as placeholder
	for _, vectorStore := range s.vectors {
		score := s.calculateTextSimilarity(query, vectorStore.Metadata)

		// Apply filters
		if s.matchesFilter(vectorStore.Metadata, contentFilter) {
			results = append(results, SearchResult{
				ID:       vectorStore.ID,
				Score:    score,
				Metadata: vectorStore.Metadata,
			})
		}
	}

	// Sort by score
	s.sortResults(results)

	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK], nil
}

// GetVector retrieves a vector by ID
func (s *Service) GetVector(id string) (*VectorStore, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	vector, exists := s.vectors[id]
	if !exists {
		return nil, fmt.Errorf("vector with ID %s not found", id)
	}

	return &vector, nil
}

// DeleteVector removes a vector from the index
func (s *Service) DeleteVector(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.vectors, id)
	return s.saveIndex()
}

// GetSimilarContent finds content similar to a given content item
func (s *Service) GetSimilarContent(contentID string, topK int) ([]*models.Content, error) {
	// Get the vector for the given content
	vector, err := s.GetVector(contentID)
	if err != nil {
		return nil, err
	}

	// Search for similar vectors
	results, err := s.Search(vector.Vector, topK+1) // +1 to exclude self
	if err != nil {
		return nil, err
	}

	// Convert results to content items (excluding the original)
	var similarContent []*models.Content
	for _, result := range results {
		if result.ID != contentID { // Exclude the original content
			// In a real implementation, you'd fetch the full content from database
			// For now, create a basic content object from metadata
			content := &models.Content{
				ID:    result.ID,
				Title: getStringFromMetadata(result.Metadata, "title"),
				Body:  getStringFromMetadata(result.Metadata, "body"),
				// ... other fields would be populated from database
			}
			similarContent = append(similarContent, content)
		}
	}

	return similarContent, nil
}

// Helper functions

func (s *Service) normalizeVector(vector []float32) []float32 {
	var magnitude float32
	for _, val := range vector {
		magnitude += val * val
	}
	magnitude = float32(math.Sqrt(float64(magnitude)))

	if magnitude == 0 {
		return vector
	}

	normalized := make([]float32, len(vector))
	for i, val := range vector {
		normalized[i] = val / magnitude
	}

	return normalized
}

func (s *Service) cosineSimilarity(vec1, vec2 []float32) float32 {
	if len(vec1) != len(vec2) {
		return 0
	}

	var dotProduct float32
	for i := range vec1 {
		dotProduct += vec1[i] * vec2[i]
	}

	return dotProduct // Vectors are already normalized
}

func (s *Service) calculateTextSimilarity(query string, metadata map[string]interface{}) float32 {
	// Simple text similarity based on keyword matching
	// In production, you'd use proper text similarity algorithms

	title := getStringFromMetadata(metadata, "title")
	body := getStringFromMetadata(metadata, "body")
	tags := getStringSliceFromMetadata(metadata, "tags")

	allText := title + " " + body + " " + joinStrings(tags, " ")

	// Count keyword matches (case-insensitive)
	matches := 0
	queryWords := splitWords(query)
	textWords := splitWords(allText)

	for _, qWord := range queryWords {
		for _, tWord := range textWords {
			if qWord == tWord {
				matches++
			}
		}
	}

	if len(queryWords) == 0 {
		return 0
	}

	return float32(matches) / float32(len(queryWords))
}

func (s *Service) matchesFilter(metadata map[string]interface{}, filter map[string]interface{}) bool {
	if filter == nil {
		return true
	}

	for key, expectedValue := range filter {
		actualValue, exists := metadata[key]
		if !exists {
			return false
		}

		if actualValue != expectedValue {
			return false
		}
	}

	return true
}

func (s *Service) sortResults(results []SearchResult) {
	// Simple bubble sort by score (descending)
	n := len(results)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if results[j].Score < results[j+1].Score {
				results[j], results[j+1] = results[j+1], results[j]
			}
		}
	}
}

func (s *Service) saveIndex() error {
	if s.indexPath == "" {
		return nil
	}

	// Ensure directory exists
	dir := filepath.Dir(s.indexPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Save to JSON file
	file, err := os.Create(s.indexPath + ".json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(s.vectors)
}

func (s *Service) loadIndex() error {
	if s.indexPath == "" {
		return nil
	}

	filename := s.indexPath + ".json"
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil // No existing index
	}

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(&s.vectors)
}

// Utility functions for metadata handling

func getStringFromMetadata(metadata map[string]interface{}, key string) string {
	if val, exists := metadata[key]; exists {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getStringSliceFromMetadata(metadata map[string]interface{}, key string) []string {
	if val, exists := metadata[key]; exists {
		if slice, ok := val.([]interface{}); ok {
			var result []string
			for _, item := range slice {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
		if slice, ok := val.([]string); ok {
			return slice
		}
	}
	return []string{}
}

func joinStrings(strs []string, separator string) string {
	if len(strs) == 0 {
		return ""
	}

	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += separator + strs[i]
	}
	return result
}

func splitWords(text string) []string {
	// Simple word splitting - in production, you'd use proper tokenization
	words := []string{}
	word := ""

	for _, r := range text {
		if r == ' ' || r == '\t' || r == '\n' {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(r)
		}
	}

	if word != "" {
		words = append(words, word)
	}

	return words
}

// GenerateEmbedding is a placeholder for text embedding generation
// In production, you'd use a proper embedding model
func (s *Service) GenerateEmbedding(text string) ([]float32, error) {
	// Simple hash-based embedding for demonstration
	// In production, use sentence-transformers, OpenAI embeddings, etc.

	if text == "" {
		return nil, errors.New("text cannot be empty")
	}

	// Create a simple embedding based on character frequencies
	embedding := make([]float32, s.dimension)

	for _, char := range text {
		index := int(char) % s.dimension
		embedding[index] += 1.0
	}

	// Add some randomness based on text length
	textLen := float32(len(text))
	for i := range embedding {
		embedding[i] = embedding[i]/textLen + float32(i)/float32(s.dimension)
	}

	return s.normalizeVector(embedding), nil
}
