package content

import (
	"crypto/md5"
	"fmt"
	"io"
	"regexp"
	"self-learning-agent/internal/repositories"
	"self-learning-agent/internal/storage"
	"self-learning-agent/pkg/models"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Service handles content processing operations
type Service struct {
	storage            *storage.DynamoDBClient
	contentRepository  *repositories.ContentRepository
	revisionRepository *repositories.RevisionRepository
}

// NewService creates a new content service
func NewService(db *storage.DynamoDBClient) *Service {
	return &Service{
		storage:            db,
		contentRepository:  repositories.NewContentRepository(db.GetClient(), db.GetTableName()),
		revisionRepository: repositories.NewRevisionRepository(db.GetClient(), db.GetTableName()),
	}
}

// CreateContent processes and saves new content
func (s *Service) CreateContent(userID, title, body, category string, tags []string) (*models.Content, error) {
	fmt.Printf("Service.CreateContent: Starting for user %s, title: %s\n", userID, title)

	// Check if content with same title already exists for this user
	existingContent, err := s.contentRepository.ListByUserID(userID)
	if err != nil {
		fmt.Printf("Service.CreateContent: Error checking existing content: %v\n", err)
	} else {
		for _, existing := range existingContent {
			if existing.Title == title {
				fmt.Printf("Service.CreateContent: Content with title '%s' already exists for user %s\n", title, userID)
				return nil, fmt.Errorf("content with title '%s' already exists", title)
			}
		}
	}

	// Process the content
	content, err := s.ProcessTextContent(userID, title, body, category, tags)
	if err != nil {
		fmt.Printf("Service.CreateContent: ProcessTextContent failed: %v\n", err)
		return nil, fmt.Errorf("failed to process content: %w", err)
	}

	fmt.Printf("Service.CreateContent: Content processed, ID: %s\n", content.ID)

	// Save to DynamoDB using repository
	err = s.contentRepository.Create(content)
	if err != nil {
		fmt.Printf("Service.CreateContent: Repository.Create failed: %v\n", err)
		return nil, fmt.Errorf("failed to save content: %w", err)
	}

	fmt.Printf("Service.CreateContent: Content saved to repository\n")

	// Create initial revision item with default scheduling
	err = s.createInitialRevision(content)
	if err != nil {
		fmt.Printf("Service.CreateContent: createInitialRevision failed: %v\n", err)
		return nil, fmt.Errorf("failed to create revision: %w", err)
	}

	return content, nil
}

// createInitialRevision creates the initial revision item for new content
func (s *Service) createInitialRevision(content *models.Content) error {
	// Calculate initial review date (2 days from now as discussed)
	nextReview := time.Now().Add(48 * time.Hour) // 2 days

	revision := &models.RevisionItem{
		ID:              uuid.New().String(),
		UserID:          content.UserID,
		ContentID:       content.ID,
		NextReview:      nextReview,
		Interval:        2,   // 2 days initially
		EaseFactor:      2.5, // SM-2 algorithm default
		RepetitionCount: 0,
		Difficulty:      0,
		Status:          models.RevisionStatusPending,
		CreatedAt:       time.Now().UTC(),
	}

	return s.revisionRepository.Create(revision)
}

// GetUserContent retrieves all content for a user (metadata only for performance)
func (s *Service) GetUserContent(userID string) ([]*models.Content, error) {
	return s.contentRepository.ListSummaryByUserID(userID)
}

// GetContent retrieves a specific content item with full details
func (s *Service) GetContent(userID, contentID string) (*models.Content, error) {
	return s.contentRepository.GetByID(userID, contentID)
}

// UpdateContent updates an existing content item
func (s *Service) UpdateContent(userID, contentID, title, body, category string, tags []string) (*models.Content, error) {
	fmt.Printf("Service.UpdateContent: Starting update for content %s, user %s\n", contentID, userID)

	// First get the existing content to preserve some fields
	existingContent, err := s.contentRepository.GetByID(userID, contentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing content: %w", err)
	}
	if existingContent == nil {
		return nil, nil // Content not found
	}

	// Process the updated content
	updatedContent, err := s.ProcessTextContent(userID, title, body, category, tags)
	if err != nil {
		return nil, fmt.Errorf("failed to process updated content: %w", err)
	}

	// Preserve the original ID and creation time
	updatedContent.ID = contentID
	updatedContent.CreatedAt = existingContent.CreatedAt
	updatedContent.UpdatedAt = time.Now()

	// Update the content
	err = s.contentRepository.Update(updatedContent)
	if err != nil {
		return nil, fmt.Errorf("failed to update content in repository: %w", err)
	}

	fmt.Printf("Service.UpdateContent: Successfully updated content %s\n", contentID)
	return updatedContent, nil
}

// DeleteContent deletes a content item
func (s *Service) DeleteContent(userID, contentID string) error {
	fmt.Printf("Service.DeleteContent: Starting deletion for content %s, user %s\n", contentID, userID)

	err := s.contentRepository.Delete(userID, contentID)
	if err != nil {
		return fmt.Errorf("failed to delete content from repository: %w", err)
	}

	fmt.Printf("Service.DeleteContent: Successfully deleted content %s\n", contentID)
	return nil
}

// ProcessTextContent processes raw text content and prepares it for storage
func (s *Service) ProcessTextContent(userID, title, body, category string, tags []string) (*models.Content, error) {
	// Clean and normalize the text
	cleanedBody := s.cleanText(body)

	// Calculate word count and estimated read time
	wordCount := s.countWords(cleanedBody)
	estimatedReadTime := s.calculateReadTime(wordCount)

	// Generate content ID
	contentID := uuid.New().String()

	// Create content object
	content := &models.Content{
		ID:                contentID,
		UserID:            userID,
		Title:             title,
		Body:              cleanedBody,
		ContentType:       models.ContentTypeText,
		Category:          category,
		Tags:              tags,
		Source:            "manual_input",
		Metadata:          make(map[string]string),
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
		WordCount:         wordCount,
		EstimatedReadTime: estimatedReadTime,
		VectorID:          s.generateVectorID(contentID, cleanedBody),
	}

	return content, nil
}

// ExtractKeyPoints extracts important points and concepts from text
func (s *Service) ExtractKeyPoints(text string) []string {
	// Simple keyword extraction - in production, you'd use more sophisticated NLP
	sentences := strings.Split(text, ".")
	var keyPoints []string

	// Extract sentences with specific patterns (definitions, important statements)
	importantPatterns := []string{
		`\b(is|are|was|were)\s+(?:defined|known|called|considered)\s+as\b`,
		`\b(important|crucial|essential|key|significant)\b`,
		`\b(therefore|thus|hence|consequently)\b`,
		`\b(in conclusion|to summarize|in summary)\b`,
	}

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) < 20 { // Skip very short sentences
			continue
		}

		for _, pattern := range importantPatterns {
			matched, _ := regexp.MatchString(pattern, strings.ToLower(sentence))
			if matched {
				keyPoints = append(keyPoints, sentence+".")
				break
			}
		}
	}

	return keyPoints
}

// GenerateQuestions creates potential quiz questions from content
func (s *Service) GenerateQuestions(content *models.Content) []models.Question {
	// Simple question generation - in production, you'd use AI/NLP models
	var questions []models.Question

	// Extract sentences that might be good for questions
	sentences := strings.Split(content.Body, ".")

	for i, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) < 30 {
			continue
		}

		// Generate fill-in-the-blank questions
		if strings.Contains(strings.ToLower(sentence), " is ") ||
			strings.Contains(strings.ToLower(sentence), " are ") {

			question := models.Question{
				ID:            fmt.Sprintf("q_%s_%d", content.ID, i),
				Type:          models.QuestionTypeFillBlank,
				Question:      s.createFillInBlank(sentence),
				CorrectAnswer: sentence,
				Difficulty:    2, // Medium difficulty
				Points:        10,
			}
			questions = append(questions, question)
		}
	}

	return questions
}

// CreateFlashcards generates flashcards from content
func (s *Service) CreateFlashcards(content *models.Content) []models.Flashcard {
	var flashcards []models.Flashcard
	keyPoints := s.ExtractKeyPoints(content.Body)

	for i, keyPoint := range keyPoints {
		// Simple front/back creation - could be more sophisticated
		parts := strings.Split(keyPoint, " is ")
		if len(parts) >= 2 {
			front := parts[0]
			back := strings.Join(parts[1:], " is ")

			flashcard := models.Flashcard{
				ID:         fmt.Sprintf("fc_%s_%d", content.ID, i),
				UserID:     content.UserID,
				ContentID:  content.ID,
				Front:      front + "?",
				Back:       back,
				Tags:       content.Tags,
				Difficulty: 2,
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}
			flashcards = append(flashcards, flashcard)
		}
	}

	return flashcards
}

// CategorizeContent automatically categorizes content based on its text
func (s *Service) CategorizeContent(title, body string) string {
	text := strings.ToLower(title + " " + body)

	// Simple keyword-based categorization
	categories := map[string][]string{
		"Science":     {"science", "research", "experiment", "hypothesis", "theory", "physics", "chemistry", "biology"},
		"Technology":  {"technology", "computer", "software", "programming", "algorithm", "database", "AI", "machine learning"},
		"History":     {"history", "historical", "century", "war", "ancient", "medieval", "civilization"},
		"Mathematics": {"math", "mathematics", "equation", "formula", "theorem", "proof", "statistics"},
		"Language":    {"language", "grammar", "vocabulary", "literature", "writing", "communication"},
		"Business":    {"business", "management", "strategy", "marketing", "finance", "economics", "entrepreneurship"},
	}

	maxScore := 0
	selectedCategory := "General"

	for category, keywords := range categories {
		score := 0
		for _, keyword := range keywords {
			if strings.Contains(text, keyword) {
				score++
			}
		}
		if score > maxScore {
			maxScore = score
			selectedCategory = category
		}
	}

	return selectedCategory
}

// Helper functions
func (s *Service) cleanText(text string) string {
	// Preserve line breaks and paragraph structure while cleaning up excessive whitespace

	// First, normalize different types of line breaks to \n
	text = regexp.MustCompile(`\r\n|\r`).ReplaceAllString(text, "\n")

	// Remove excessive spaces within lines (multiple spaces become single space)
	text = regexp.MustCompile(`[ \t]+`).ReplaceAllString(text, " ")

	// Preserve intentional line breaks but clean up excessive empty lines (more than 2 consecutive newlines)
	text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")

	// Remove leading/trailing spaces from each line while preserving the line structure
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	text = strings.Join(lines, "\n")

	return strings.TrimSpace(text)
}

func (s *Service) countWords(text string) int {
	words := strings.Fields(text)
	return len(words)
}

func (s *Service) calculateReadTime(wordCount int) int {
	// Average reading speed: 200-250 words per minute
	// Using 225 as average
	readTimeMinutes := wordCount / 225
	if readTimeMinutes < 1 {
		return 1
	}
	return readTimeMinutes
}

func (s *Service) generateVectorID(contentID, text string) string {
	// Generate a hash for the vector ID
	h := md5.New()
	io.WriteString(h, contentID+text)
	return fmt.Sprintf("vec_%x", h.Sum(nil))[:16]
}

func (s *Service) createFillInBlank(sentence string) string {
	// Simple fill-in-the-blank generation
	words := strings.Fields(sentence)
	if len(words) < 5 {
		return sentence
	}

	// Replace a word in the middle with blank
	blankIndex := len(words) / 2
	words[blankIndex] = "______"

	return strings.Join(words, " ")
}

// ChunkText splits large text into smaller chunks for vector processing
func (s *Service) ChunkText(text string, maxChunkSize int) []string {
	sentences := strings.Split(text, ".")
	var chunks []string
	var currentChunk strings.Builder

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if sentence == "" {
			continue
		}

		// If adding this sentence would exceed max chunk size, start a new chunk
		if currentChunk.Len()+len(sentence) > maxChunkSize && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
		}

		if currentChunk.Len() > 0 {
			currentChunk.WriteString(". ")
		}
		currentChunk.WriteString(sentence)
	}

	// Add the last chunk if it has content
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}
