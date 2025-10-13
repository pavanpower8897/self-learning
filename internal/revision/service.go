package revision

import (
	"fmt"
	"math"
	"self-learning-agent/internal/repositories"
	"self-learning-agent/internal/storage"
	"self-learning-agent/pkg/models"
	"time"

	"github.com/google/uuid"
)

// Service handles spaced repetition scheduling and algorithms
type Service struct {
	revisionRepository *repositories.RevisionRepository
	contentRepository  *repositories.ContentRepository
}

// NewService creates a new revision service
func NewService(db *storage.DynamoDBClient) *Service {
	return &Service{
		revisionRepository: repositories.NewRevisionRepository(db.GetClient(), db.GetTableName()),
		contentRepository:  repositories.NewContentRepository(db.GetClient(), db.GetTableName()),
	}
}

// SpacedRepetitionConfig holds configuration for the algorithm
type SpacedRepetitionConfig struct {
	InitialInterval   int     // Initial interval in days
	MaxInterval       int     // Maximum interval in days
	EaseFactorDefault float64 // Default ease factor
	EaseFactorMin     float64 // Minimum ease factor
	EaseFactorMax     float64 // Maximum ease factor
}

// GetDefaultConfig returns the default spaced repetition configuration
func GetDefaultConfig() SpacedRepetitionConfig {
	return SpacedRepetitionConfig{
		InitialInterval:   1,
		MaxInterval:       365, // 1 year max
		EaseFactorDefault: 2.5,
		EaseFactorMin:     1.3,
		EaseFactorMax:     4.0,
	}
}

// CreateRevisionItem creates a new revision item for content
func (s *Service) CreateRevisionItem(userID, contentID string) *models.RevisionItem {
	return &models.RevisionItem{
		ID:              uuid.New().String(),
		UserID:          userID,
		ContentID:       contentID,
		NextReview:      time.Now().UTC().AddDate(0, 0, 1), // Review tomorrow
		Interval:        1,
		EaseFactor:      GetDefaultConfig().EaseFactorDefault,
		RepetitionCount: 0,
		Difficulty:      3, // Medium difficulty by default
		LastReviewed:    nil,
		Status:          models.RevisionStatusPending,
		CreatedAt:       time.Now().UTC(),
	}
}

// ReviewQuality represents the quality of a review session
type ReviewQuality int

const (
	ReviewQualityBlackout  ReviewQuality = 0 // Complete blackout
	ReviewQualityIncorrect ReviewQuality = 1 // Incorrect response
	ReviewQualityPartial   ReviewQuality = 2 // Partial recall
	ReviewQualityDifficult ReviewQuality = 3 // Correct with difficulty
	ReviewQualityEasy      ReviewQuality = 4 // Easy recall
	ReviewQualityPerfect   ReviewQuality = 5 // Perfect recall
)

// UpdateRevisionSchedule updates the revision schedule based on review performance
// This implements a modified SM-2 algorithm (SuperMemo 2)
func (s *Service) UpdateRevisionSchedule(item *models.RevisionItem, quality ReviewQuality) *models.RevisionItem {
	config := GetDefaultConfig()
	now := time.Now().UTC()

	// Update repetition count and last reviewed time
	item.RepetitionCount++
	item.LastReviewed = &now

	// Update ease factor based on quality
	item.EaseFactor = s.calculateNewEaseFactor(item.EaseFactor, quality)

	// Calculate new interval based on SM-2 algorithm
	var newInterval int

	if quality < ReviewQualityPartial {
		// Poor performance - restart from beginning
		newInterval = config.InitialInterval
		item.RepetitionCount = 1
	} else {
		// Good performance - calculate next interval
		switch item.RepetitionCount {
		case 1:
			newInterval = config.InitialInterval
		case 2:
			newInterval = 6 // Fixed second interval
		default:
			// Use ease factor for subsequent intervals
			newInterval = int(math.Ceil(float64(item.Interval) * item.EaseFactor))
		}
	}

	// Apply constraints
	if newInterval < config.InitialInterval {
		newInterval = config.InitialInterval
	}
	if newInterval > config.MaxInterval {
		newInterval = config.MaxInterval
	}

	// Update interval and next review date
	item.Interval = newInterval
	item.NextReview = now.AddDate(0, 0, newInterval)

	// Update difficulty based on performance
	item.Difficulty = s.calculateDifficulty(item.Difficulty, quality)

	// Update status
	if quality >= ReviewQualityPartial {
		item.Status = models.RevisionStatusComplete
	} else {
		item.Status = models.RevisionStatusPending
	}

	return item
}

// GetDueItems returns items that are due for review
func (s *Service) GetDueItems(userID string, limit int) ([]*models.RevisionItem, error) {
	// Get all revision items for the user
	allItems, err := s.revisionRepository.ListByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get revision items: %w", err)
	}

	// Filter items that are due for review
	var dueItems []*models.RevisionItem

	for _, item := range allItems {
		if item.IsDue() && (item.Status == models.RevisionStatusPending || item.Status == models.RevisionStatusDue) {
			dueItems = append(dueItems, item)
		}
	}

	// Prioritize the items
	dueItems = s.PrioritizeRevisions(dueItems)

	// Apply limit if specified
	if limit > 0 && len(dueItems) > limit {
		dueItems = dueItems[:limit]
	}

	return dueItems, nil
}

// UpdateRevisionItem saves the updated revision item to the database
func (s *Service) UpdateRevisionItem(item *models.RevisionItem) error {
	return s.revisionRepository.Update(item)
}

// GetRevisionByContentID gets a revision item by content ID
func (s *Service) GetRevisionByContentID(userID, contentID string) (*models.RevisionItem, error) {
	return s.revisionRepository.GetByContentID(userID, contentID)
}

// GetContentForRevision gets content data for a revision session
func (s *Service) GetContentForRevision(userID, contentID string) (*models.Content, error) {
	return s.contentRepository.GetByID(userID, contentID)
}

// GetAllRevisionItems returns all revision items for a user (including future ones)
func (s *Service) GetAllRevisionItems(userID string) ([]*models.RevisionItem, error) {
	// Get all revision items for the user from the repository
	return s.revisionRepository.ListByUserID(userID)
}

// ScheduleNewContent creates revision schedules for new content
func (s *Service) ScheduleNewContent(userID, contentID string, userPreferences *models.UserPreferences) *models.RevisionItem {
	item := s.CreateRevisionItem(userID, contentID)

	// Adjust initial scheduling based on user preferences
	if userPreferences != nil {
		switch userPreferences.DifficultyPreference {
		case "easy":
			item.Interval = 2 // Start with 2-day interval for easy mode
		case "hard":
			item.Interval = 1 // Start with 1-day interval for hard mode
		case "adaptive":
			// Keep default - will adapt based on performance
		}
	}

	return item
}

// GetRevisionStatistics calculates statistics for a user's revision performance
func (s *Service) GetRevisionStatistics(userID string, sessions []*models.LearningSession) RevisionStats {
	stats := RevisionStats{
		UserID: userID,
	}

	var totalScore, totalTime float64
	var correctCount, totalCount int

	for _, session := range sessions {
		if session.SessionType == models.SessionTypeRevision {
			stats.TotalSessions++
			totalTime += session.Duration.Seconds()
			totalScore += session.OverallScore

			for _, item := range session.Items {
				totalCount++
				if item.Correct {
					correctCount++
				}
			}
		}
	}

	if stats.TotalSessions > 0 {
		stats.AverageScore = totalScore / float64(stats.TotalSessions)
		stats.AverageTimePerSession = time.Duration(totalTime / float64(stats.TotalSessions))
	}

	if totalCount > 0 {
		stats.AccuracyRate = float64(correctCount) / float64(totalCount) * 100
	}

	return stats
}

// RevisionStats holds statistics about revision performance
type RevisionStats struct {
	UserID                string        `json:"user_id"`
	TotalSessions         int           `json:"total_sessions"`
	AverageScore          float64       `json:"average_score"`
	AccuracyRate          float64       `json:"accuracy_rate"`
	AverageTimePerSession time.Duration `json:"average_time_per_session"`
	StreakDays            int           `json:"streak_days"`
}

// Helper functions

func (s *Service) calculateNewEaseFactor(currentEF float64, quality ReviewQuality) float64 {
	config := GetDefaultConfig()

	// SM-2 formula: EF' = EF + (0.1 - (5-q) * (0.08 + (5-q) * 0.02))
	q := float64(quality)
	newEF := currentEF + (0.1 - (5-q)*(0.08+(5-q)*0.02))

	// Apply constraints
	if newEF < config.EaseFactorMin {
		newEF = config.EaseFactorMin
	}
	if newEF > config.EaseFactorMax {
		newEF = config.EaseFactorMax
	}

	return newEF
}

func (s *Service) calculateDifficulty(currentDifficulty int, quality ReviewQuality) int {
	// Adjust difficulty based on performance
	newDifficulty := currentDifficulty

	switch quality {
	case ReviewQualityBlackout, ReviewQualityIncorrect:
		// Increase difficulty (make easier)
		if newDifficulty > 1 {
			newDifficulty--
		}
	case ReviewQualityPartial:
		// Keep same difficulty
	case ReviewQualityDifficult:
		// Slight increase in difficulty level
		if newDifficulty < 5 {
			newDifficulty++
		}
	case ReviewQualityEasy, ReviewQualityPerfect:
		// Increase difficulty (make harder)
		if newDifficulty < 5 {
			newDifficulty++
		}
	}

	return newDifficulty
}

// OptimalReviewTime suggests the best time for reviews based on user preferences
func (s *Service) OptimalReviewTime(preferences *models.UserPreferences, dueItems []*models.RevisionItem) time.Time {
	now := time.Now()

	// If no preferences, suggest next available time
	if preferences == nil || len(preferences.PreferredStudyTimes) == 0 {
		return now.Add(time.Hour)
	}

	// Find the next preferred study time
	currentHour := now.Hour()

	for _, preferredHour := range preferences.PreferredStudyTimes {
		if preferredHour > currentHour {
			// Today at preferred time
			return time.Date(now.Year(), now.Month(), now.Day(), preferredHour, 0, 0, 0, now.Location())
		}
	}

	// No more preferred times today, suggest tomorrow's first preferred time
	if len(preferences.PreferredStudyTimes) > 0 {
		tomorrow := now.AddDate(0, 0, 1)
		return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), preferences.PreferredStudyTimes[0], 0, 0, 0, now.Location())
	}

	return now.Add(time.Hour)
}

// PrioritizeRevisions sorts revision items by priority (overdue items first, then by ease factor)
func (s *Service) PrioritizeRevisions(items []*models.RevisionItem) []*models.RevisionItem {
	now := time.Now().UTC()

	// Separate overdue and due items
	var overdue, due []*models.RevisionItem

	for _, item := range items {
		if item.NextReview.Before(now.AddDate(0, 0, -1)) {
			// Overdue (more than 1 day past due)
			overdue = append(overdue, item)
		} else {
			due = append(due, item)
		}
	}

	// Sort overdue by how overdue they are (most overdue first)
	for i := 0; i < len(overdue)-1; i++ {
		for j := i + 1; j < len(overdue); j++ {
			if overdue[i].NextReview.After(overdue[j].NextReview) {
				overdue[i], overdue[j] = overdue[j], overdue[i]
			}
		}
	}

	// Sort due items by ease factor (lower ease factor = more difficult = higher priority)
	for i := 0; i < len(due)-1; i++ {
		for j := i + 1; j < len(due); j++ {
			if due[i].EaseFactor > due[j].EaseFactor {
				due[i], due[j] = due[j], due[i]
			}
		}
	}

	// Combine overdue and due
	result := make([]*models.RevisionItem, 0, len(overdue)+len(due))
	result = append(result, overdue...)
	result = append(result, due...)

	return result
}
