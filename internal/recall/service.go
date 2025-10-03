package recall

import (
	"fmt"
	"math/rand"
	"self-learning-agent/pkg/models"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Service handles active recall features like quizzes and flashcards
type Service struct {
	// Dependencies would be injected here
}

// NewService creates a new recall service
func NewService() *Service {
	return &Service{}
}

// QuizOptions holds configuration for quiz generation
type QuizOptions struct {
	QuestionCount  int                   `json:"question_count"`
	QuestionTypes  []models.QuestionType `json:"question_types"`
	Difficulty     int                   `json:"difficulty"` // 1-5 scale
	IncludeImages  bool                  `json:"include_images"`
	TimeLimit      int                   `json:"time_limit"` // minutes
	RandomizeOrder bool                  `json:"randomize_order"`
}

// GetDefaultQuizOptions returns default quiz generation options
func GetDefaultQuizOptions() QuizOptions {
	return QuizOptions{
		QuestionCount: 10,
		QuestionTypes: []models.QuestionType{
			models.QuestionTypeMultipleChoice,
			models.QuestionTypeTrueFalse,
			models.QuestionTypeFillBlank,
		},
		Difficulty:     3, // Medium
		IncludeImages:  false,
		TimeLimit:      15, // 15 minutes
		RandomizeOrder: true,
	}
}

// GenerateQuiz creates a quiz from content
func (s *Service) GenerateQuiz(content *models.Content, options QuizOptions) (*models.Quiz, error) {
	quiz := &models.Quiz{
		ID:        uuid.New().String(),
		UserID:    content.UserID,
		ContentID: content.ID,
		Questions: []models.Question{},
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour), // 24-hour expiry
	}

	// Extract sentences for question generation
	sentences := s.extractSentences(content.Body)

	// Generate different types of questions
	var allQuestions []models.Question

	if s.containsQuestionType(options.QuestionTypes, models.QuestionTypeMultipleChoice) {
		mcQuestions := s.generateMultipleChoiceQuestions(sentences, content, options.Difficulty)
		allQuestions = append(allQuestions, mcQuestions...)
	}

	if s.containsQuestionType(options.QuestionTypes, models.QuestionTypeTrueFalse) {
		tfQuestions := s.generateTrueFalseQuestions(sentences, content, options.Difficulty)
		allQuestions = append(allQuestions, tfQuestions...)
	}

	if s.containsQuestionType(options.QuestionTypes, models.QuestionTypeFillBlank) {
		fillQuestions := s.generateFillBlankQuestions(sentences, content, options.Difficulty)
		allQuestions = append(allQuestions, fillQuestions...)
	}

	if s.containsQuestionType(options.QuestionTypes, models.QuestionTypeShortAnswer) {
		saQuestions := s.generateShortAnswerQuestions(sentences, content, options.Difficulty)
		allQuestions = append(allQuestions, saQuestions...)
	}

	// Select and randomize questions
	selectedQuestions := s.selectQuestions(allQuestions, options.QuestionCount, options.RandomizeOrder)
	quiz.Questions = selectedQuestions

	return quiz, nil
}

// GenerateFlashcards creates flashcards from content
func (s *Service) GenerateFlashcards(content *models.Content) ([]models.Flashcard, error) {
	var flashcards []models.Flashcard

	// Extract key concepts and definitions
	concepts := s.extractConcepts(content.Body)

	for i, concept := range concepts {
		flashcard := models.Flashcard{
			ID:         fmt.Sprintf("fc_%s_%d", content.ID, i),
			UserID:     content.UserID,
			ContentID:  content.ID,
			Front:      concept.Question,
			Back:       concept.Answer,
			Tags:       append(content.Tags, concept.Category),
			Difficulty: s.calculateConceptDifficulty(concept),
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		flashcards = append(flashcards, flashcard)
	}

	return flashcards, nil
}

// EvaluateQuizSubmission evaluates a submitted quiz
func (s *Service) EvaluateQuizSubmission(quiz *models.Quiz, answers map[string]string) QuizResult {
	result := QuizResult{
		QuizID:          quiz.ID,
		UserID:          quiz.UserID,
		TotalQuestions:  len(quiz.Questions),
		SubmittedAt:     time.Now().UTC(),
		QuestionResults: make([]QuestionResult, 0, len(quiz.Questions)),
	}

	correctCount := 0
	totalPoints := 0
	earnedPoints := 0

	for _, question := range quiz.Questions {
		userAnswer, exists := answers[question.ID]
		isCorrect := exists && s.isAnswerCorrect(question, userAnswer)

		questionResult := QuestionResult{
			QuestionID:    question.ID,
			UserAnswer:    userAnswer,
			CorrectAnswer: question.CorrectAnswer,
			IsCorrect:     isCorrect,
			Points:        question.Points,
		}

		if isCorrect {
			correctCount++
			earnedPoints += question.Points
		}

		totalPoints += question.Points
		result.QuestionResults = append(result.QuestionResults, questionResult)
	}

	result.CorrectAnswers = correctCount
	result.Score = float64(earnedPoints) / float64(totalPoints) * 100
	result.Percentage = float64(correctCount) / float64(len(quiz.Questions)) * 100

	return result
}

// Data structures for internal use

type Concept struct {
	Question   string  `json:"question"`
	Answer     string  `json:"answer"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
}

type QuizResult struct {
	QuizID          string           `json:"quiz_id"`
	UserID          string           `json:"user_id"`
	TotalQuestions  int              `json:"total_questions"`
	CorrectAnswers  int              `json:"correct_answers"`
	Score           float64          `json:"score"`      // Weighted score based on points
	Percentage      float64          `json:"percentage"` // Simple percentage
	SubmittedAt     time.Time        `json:"submitted_at"`
	QuestionResults []QuestionResult `json:"question_results"`
}

type QuestionResult struct {
	QuestionID    string `json:"question_id"`
	UserAnswer    string `json:"user_answer"`
	CorrectAnswer string `json:"correct_answer"`
	IsCorrect     bool   `json:"is_correct"`
	Points        int    `json:"points"`
}

// Question generation methods

func (s *Service) generateMultipleChoiceQuestions(sentences []string, content *models.Content, difficulty int) []models.Question {
	var questions []models.Question

	for i, sentence := range sentences {
		if len(sentence) < 50 || len(sentence) > 200 { // Skip very short or long sentences
			continue
		}

		// Find key terms in the sentence
		keyTerms := s.extractKeyTerms(sentence)
		if len(keyTerms) == 0 {
			continue
		}

		// Create a question by blanking out a key term
		keyTerm := keyTerms[0]
		questionText := strings.Replace(sentence, keyTerm, "______", 1)

		// Generate distractors
		options := s.generateDistractors(keyTerm, content.Body, 3)
		options = append(options, keyTerm) // Add correct answer

		// Shuffle options
		s.shuffleStrings(options)

		question := models.Question{
			ID:            fmt.Sprintf("mc_%s_%d", content.ID, i),
			Type:          models.QuestionTypeMultipleChoice,
			Question:      questionText + "\n\nChoose the correct answer:",
			Options:       options,
			CorrectAnswer: keyTerm,
			Difficulty:    difficulty,
			Points:        s.calculatePoints(difficulty),
		}

		questions = append(questions, question)

		if len(questions) >= 5 { // Limit multiple choice questions
			break
		}
	}

	return questions
}

func (s *Service) generateTrueFalseQuestions(sentences []string, content *models.Content, difficulty int) []models.Question {
	var questions []models.Question

	for i, sentence := range sentences {
		if len(sentence) < 30 { // Skip very short sentences
			continue
		}

		// Create a true statement (original sentence)
		trueQuestion := models.Question{
			ID:            fmt.Sprintf("tf_true_%s_%d", content.ID, i),
			Type:          models.QuestionTypeTrueFalse,
			Question:      sentence + "\n\nTrue or False?",
			Options:       []string{"True", "False"},
			CorrectAnswer: "True",
			Difficulty:    difficulty,
			Points:        s.calculatePoints(difficulty) / 2, // Lower points for T/F
		}
		questions = append(questions, trueQuestion)

		// Create a false statement by modifying the sentence
		falseStatement := s.createFalseStatement(sentence)
		if falseStatement != "" {
			falseQuestion := models.Question{
				ID:            fmt.Sprintf("tf_false_%s_%d", content.ID, i),
				Type:          models.QuestionTypeTrueFalse,
				Question:      falseStatement + "\n\nTrue or False?",
				Options:       []string{"True", "False"},
				CorrectAnswer: "False",
				Difficulty:    difficulty,
				Points:        s.calculatePoints(difficulty) / 2,
			}
			questions = append(questions, falseQuestion)
		}

		if len(questions) >= 6 { // Limit T/F questions
			break
		}
	}

	return questions
}

func (s *Service) generateFillBlankQuestions(sentences []string, content *models.Content, difficulty int) []models.Question {
	var questions []models.Question

	for i, sentence := range sentences {
		if len(sentence) < 40 { // Skip very short sentences
			continue
		}

		// Find words to blank out
		words := strings.Fields(sentence)
		if len(words) < 5 {
			continue
		}

		// Choose a word to blank out (prefer nouns and important terms)
		blankIndex := s.chooseBestBlankWord(words)
		if blankIndex == -1 {
			continue
		}

		correctAnswer := words[blankIndex]
		words[blankIndex] = "______"

		question := models.Question{
			ID:            fmt.Sprintf("fb_%s_%d", content.ID, i),
			Type:          models.QuestionTypeFillBlank,
			Question:      strings.Join(words, " "),
			CorrectAnswer: correctAnswer,
			Difficulty:    difficulty,
			Points:        s.calculatePoints(difficulty),
		}

		questions = append(questions, question)

		if len(questions) >= 4 { // Limit fill-in-blank questions
			break
		}
	}

	return questions
}

func (s *Service) generateShortAnswerQuestions(sentences []string, content *models.Content, difficulty int) []models.Question {
	var questions []models.Question

	// Generate questions based on content patterns
	questionStarters := []string{
		"What is",
		"How does",
		"Why is",
		"When did",
		"Where does",
		"Who was",
	}

	for i, sentence := range sentences {
		if len(sentence) < 50 {
			continue
		}

		// Try to create a question from the sentence
		for j, starter := range questionStarters {
			if questionText := s.createQuestionFromSentence(sentence, starter); questionText != "" {
				question := models.Question{
					ID:            fmt.Sprintf("sa_%s_%d_%d", content.ID, i, j),
					Type:          models.QuestionTypeShortAnswer,
					Question:      questionText,
					CorrectAnswer: sentence,       // Store original sentence as reference
					Difficulty:    difficulty + 1, // Short answer is typically harder
					Points:        s.calculatePoints(difficulty + 1),
				}

				questions = append(questions, question)
				break // Only one question per sentence
			}
		}

		if len(questions) >= 3 { // Limit short answer questions
			break
		}
	}

	return questions
}

// Helper methods

func (s *Service) extractSentences(text string) []string {
	sentences := strings.Split(text, ".")
	var cleanSentences []string

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) > 20 { // Filter out very short fragments
			cleanSentences = append(cleanSentences, sentence)
		}
	}

	return cleanSentences
}

func (s *Service) extractConcepts(text string) []Concept {
	var concepts []Concept

	// Look for definition patterns
	definitionPatterns := []string{
		" is defined as ",
		" means ",
		" refers to ",
		" is called ",
		" is known as ",
	}

	sentences := s.extractSentences(text)

	for _, sentence := range sentences {
		for _, pattern := range definitionPatterns {
			if strings.Contains(strings.ToLower(sentence), pattern) {
				parts := strings.Split(strings.ToLower(sentence), pattern)
				if len(parts) >= 2 {
					question := strings.TrimSpace(parts[0])
					answer := strings.TrimSpace(parts[1])

					if len(question) > 5 && len(answer) > 5 {
						concept := Concept{
							Question:   "What " + question + "?",
							Answer:     answer,
							Category:   "definition",
							Confidence: 0.8,
						}
						concepts = append(concepts, concept)
					}
				}
			}
		}
	}

	return concepts
}

func (s *Service) extractKeyTerms(sentence string) []string {
	words := strings.Fields(sentence)
	var keyTerms []string

	// Simple heuristic: look for capitalized words and longer words
	for _, word := range words {
		word = strings.Trim(word, ".,!?;:")
		if len(word) > 4 && (s.isCapitalized(word) || len(word) > 8) {
			keyTerms = append(keyTerms, word)
		}
	}

	return keyTerms
}

func (s *Service) generateDistractors(correctAnswer, context string, count int) []string {
	// Simple distractor generation - in production, use more sophisticated methods
	words := strings.Fields(context)
	var distractors []string

	for _, word := range words {
		word = strings.Trim(word, ".,!?;:")
		if word != correctAnswer && len(word) > 3 && len(word) < 15 {
			distractors = append(distractors, word)
			if len(distractors) >= count {
				break
			}
		}
	}

	// Pad with generic distractors if needed
	genericDistractors := []string{"None of the above", "All of the above", "Cannot be determined"}
	for len(distractors) < count && len(genericDistractors) > 0 {
		distractors = append(distractors, genericDistractors[0])
		genericDistractors = genericDistractors[1:]
	}

	return distractors
}

func (s *Service) shuffleStrings(slice []string) {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(slice), func(i, j int) {
		slice[i], slice[j] = slice[j], slice[i]
	})
}

func (s *Service) calculateConceptDifficulty(concept Concept) int {
	// Simple difficulty calculation based on answer length and confidence
	difficulty := 3 // Default medium

	if len(concept.Answer) > 100 {
		difficulty++
	}

	if concept.Confidence < 0.5 {
		difficulty++
	}

	if difficulty > 5 {
		difficulty = 5
	}

	return difficulty
}

func (s *Service) calculatePoints(difficulty int) int {
	return difficulty * 2 // 2, 4, 6, 8, 10 points
}

func (s *Service) isAnswerCorrect(question models.Question, userAnswer string) bool {
	userAnswer = strings.TrimSpace(strings.ToLower(userAnswer))
	correctAnswer := strings.TrimSpace(strings.ToLower(question.CorrectAnswer))

	switch question.Type {
	case models.QuestionTypeMultipleChoice, models.QuestionTypeTrueFalse:
		return userAnswer == correctAnswer
	case models.QuestionTypeFillBlank:
		// Allow for some flexibility in fill-in-the-blank
		return userAnswer == correctAnswer || s.isCloseMatch(userAnswer, correctAnswer)
	case models.QuestionTypeShortAnswer:
		// Simple keyword matching for short answers
		return s.containsKeywords(userAnswer, correctAnswer)
	}

	return false
}

func (s *Service) isCloseMatch(answer1, answer2 string) bool {
	// Simple string similarity - could be improved with Levenshtein distance
	if len(answer1) == 0 || len(answer2) == 0 {
		return false
	}

	// Check if they're similar enough (simple character overlap)
	common := 0
	for _, char1 := range answer1 {
		for _, char2 := range answer2 {
			if char1 == char2 {
				common++
				break
			}
		}
	}

	similarity := float64(common) / float64(len(answer2))
	return similarity > 0.8
}

func (s *Service) containsKeywords(userAnswer, referenceAnswer string) bool {
	userWords := strings.Fields(userAnswer)
	refWords := strings.Fields(referenceAnswer)

	if len(refWords) == 0 {
		return false
	}

	matches := 0
	for _, refWord := range refWords {
		if len(refWord) > 3 { // Only check significant words
			for _, userWord := range userWords {
				if refWord == userWord {
					matches++
					break
				}
			}
		}
	}

	return float64(matches)/float64(len(refWords)) > 0.3 // 30% keyword overlap
}

func (s *Service) containsQuestionType(types []models.QuestionType, target models.QuestionType) bool {
	for _, t := range types {
		if t == target {
			return true
		}
	}
	return false
}

func (s *Service) selectQuestions(allQuestions []models.Question, count int, randomize bool) []models.Question {
	if len(allQuestions) <= count {
		if randomize {
			s.shuffleQuestions(allQuestions)
		}
		return allQuestions
	}

	if randomize {
		s.shuffleQuestions(allQuestions)
	}

	return allQuestions[:count]
}

func (s *Service) shuffleQuestions(questions []models.Question) {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(questions), func(i, j int) {
		questions[i], questions[j] = questions[j], questions[i]
	})
}

func (s *Service) createFalseStatement(sentence string) string {
	// Simple method to create false statements
	words := strings.Fields(sentence)
	if len(words) < 5 {
		return ""
	}

	// Replace key terms with opposites or random terms
	opposites := map[string]string{
		"is":       "is not",
		"are":      "are not",
		"can":      "cannot",
		"will":     "will not",
		"always":   "never",
		"never":    "always",
		"increase": "decrease",
		"decrease": "increase",
		"hot":      "cold",
		"cold":     "hot",
		"large":    "small",
		"small":    "large",
	}

	for i, word := range words {
		lowerWord := strings.ToLower(word)
		if opposite, exists := opposites[lowerWord]; exists {
			words[i] = opposite
			return strings.Join(words, " ")
		}
	}

	return ""
}

func (s *Service) chooseBestBlankWord(words []string) int {
	// Prefer longer words and avoid common words
	commonWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"but": true, "in": true, "on": true, "at": true, "to": true,
		"for": true, "of": true, "with": true, "by": true, "is": true,
		"are": true, "was": true, "were": true, "be": true, "been": true,
	}

	bestIndex := -1
	bestScore := 0

	for i, word := range words {
		word = strings.ToLower(strings.Trim(word, ".,!?;:"))
		if commonWords[word] {
			continue
		}

		score := len(word)
		if s.isCapitalized(word) {
			score += 3 // Bonus for proper nouns
		}

		if score > bestScore {
			bestScore = score
			bestIndex = i
		}
	}

	return bestIndex
}

func (s *Service) createQuestionFromSentence(sentence, starter string) string {
	// Simple question generation - in production, use NLP
	if strings.Contains(strings.ToLower(sentence), " is ") {
		parts := strings.Split(sentence, " is ")
		if len(parts) >= 2 {
			return starter + " " + strings.ToLower(parts[0]) + "?"
		}
	}

	return ""
}

func (s *Service) isCapitalized(word string) bool {
	return len(word) > 0 && word[0] >= 'A' && word[0] <= 'Z'
}
