package analytics

import (
	"math"
	"self-learning-agent/pkg/models"
	"time"
)

// Service handles learning analytics and progress tracking
type Service struct {
	// Dependencies would be injected here
}

// NewService creates a new analytics service
func NewService() *Service {
	return &Service{}
}

// LearningInsights represents comprehensive learning analytics
type LearningInsights struct {
	UserID             string              `json:"user_id"`
	GeneratedAt        time.Time           `json:"generated_at"`
	OverallProgress    OverallProgress     `json:"overall_progress"`
	RetentionMetrics   RetentionMetrics    `json:"retention_metrics"`
	StudyPatterns      StudyPatterns       `json:"study_patterns"`
	PerformanceByTopic []TopicPerformance  `json:"performance_by_topic"`
	WeakAreas          []WeakArea          `json:"weak_areas"`
	Streaks            StreakInfo          `json:"streaks"`
	Recommendations    []Recommendation    `json:"recommendations"`
	Predictions        LearningPredictions `json:"predictions"`
}

type OverallProgress struct {
	TotalContentItems int     `json:"total_content_items"`
	MasteredItems     int     `json:"mastered_items"`
	InProgressItems   int     `json:"in_progress_items"`
	NewItems          int     `json:"new_items"`
	CompletionRate    float64 `json:"completion_rate"`
	AverageScore      float64 `json:"average_score"`
	TotalStudyTime    int     `json:"total_study_time_minutes"`
}

type RetentionMetrics struct {
	ShortTermRetention  float64          `json:"short_term_retention"`  // 1-7 days
	MediumTermRetention float64          `json:"medium_term_retention"` // 1-4 weeks
	LongTermRetention   float64          `json:"long_term_retention"`   // 1+ months
	ForgettingCurve     []RetentionPoint `json:"forgetting_curve"`
	OptimalInterval     int              `json:"optimal_interval_days"`
}

type RetentionPoint struct {
	DaysAfterLearning int     `json:"days_after_learning"`
	RetentionRate     float64 `json:"retention_rate"`
}

type StudyPatterns struct {
	PreferredTimeSlots   []int     `json:"preferred_time_slots"` // Hours of day
	AverageSessionLength int       `json:"average_session_length_minutes"`
	StudyFrequency       float64   `json:"study_frequency_per_week"`
	ProductiveHours      []int     `json:"productive_hours"`
	MotivationTrends     []float64 `json:"motivation_trends"` // Daily motivation scores
	ConsistencyScore     float64   `json:"consistency_score"` // 0-100
}

type TopicPerformance struct {
	Topic          string  `json:"topic"`
	Category       string  `json:"category"`
	TotalItems     int     `json:"total_items"`
	MasteredItems  int     `json:"mastered_items"`
	AverageScore   float64 `json:"average_score"`
	TimeSpent      int     `json:"time_spent_minutes"`
	Difficulty     int     `json:"difficulty"`
	TrendDirection string  `json:"trend_direction"` // improving, declining, stable
}

type WeakArea struct {
	Area              string    `json:"area"`
	Category          string    `json:"category"`
	AverageScore      float64   `json:"average_score"`
	FailureCount      int       `json:"failure_count"`
	LastAttempted     time.Time `json:"last_attempted"`
	RecommendedAction string    `json:"recommended_action"`
	Priority          int       `json:"priority"` // 1-5, 5 being highest
}

type StreakInfo struct {
	CurrentStreak int       `json:"current_streak"`
	LongestStreak int       `json:"longest_streak"`
	LastStudyDate time.Time `json:"last_study_date"`
	StreakGoal    int       `json:"streak_goal"`
	StreakHistory []int     `json:"streak_history"` // Last 30 days
}

type Recommendation struct {
	Type        string    `json:"type"` // study_schedule, content_review, difficulty_adjustment
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    int       `json:"priority"`
	ActionItems []string  `json:"action_items"`
	CreatedAt   time.Time `json:"created_at"`
}

type LearningPredictions struct {
	MasteryPredictions   []MasteryPrediction `json:"mastery_predictions"`
	OptimalStudySchedule []StudySlot         `json:"optimal_study_schedule"`
	RiskOfForgetting     []ForgetRisk        `json:"risk_of_forgetting"`
	TimeToMastery        map[string]int      `json:"time_to_mastery"` // Topic -> days
}

type MasteryPrediction struct {
	ContentID        string  `json:"content_id"`
	Title            string  `json:"title"`
	CurrentMastery   float64 `json:"current_mastery"`
	PredictedMastery float64 `json:"predicted_mastery"`
	DaysToMastery    int     `json:"days_to_mastery"`
	Confidence       float64 `json:"confidence"`
}

type StudySlot struct {
	Date                time.Time `json:"date"`
	OptimalStartTime    int       `json:"optimal_start_time"` // Hour of day
	RecommendedDuration int       `json:"recommended_duration_minutes"`
	FocusAreas          []string  `json:"focus_areas"`
	ExpectedEfficiency  float64   `json:"expected_efficiency"`
}

type ForgetRisk struct {
	ContentID          string    `json:"content_id"`
	Title              string    `json:"title"`
	RiskScore          float64   `json:"risk_score"` // 0-1, 1 being highest risk
	DaysUntilForgotten int       `json:"days_until_forgotten"`
	LastReviewed       time.Time `json:"last_reviewed"`
	RecommendedAction  string    `json:"recommended_action"`
}

// GenerateInsights creates comprehensive learning analytics
func (s *Service) GenerateInsights(userID string, sessions []*models.LearningSession,
	content []*models.Content, revisions []*models.RevisionItem) *LearningInsights {

	insights := &LearningInsights{
		UserID:      userID,
		GeneratedAt: time.Now().UTC(),
	}

	// Calculate overall progress
	insights.OverallProgress = s.calculateOverallProgress(content, revisions, sessions)

	// Calculate retention metrics
	insights.RetentionMetrics = s.calculateRetentionMetrics(sessions, revisions)

	// Analyze study patterns
	insights.StudyPatterns = s.analyzeStudyPatterns(sessions)

	// Performance by topic
	insights.PerformanceByTopic = s.analyzeTopicPerformance(content, sessions)

	// Identify weak areas
	insights.WeakAreas = s.identifyWeakAreas(sessions, revisions)

	// Calculate streaks
	insights.Streaks = s.calculateStreaks(sessions)

	// Generate recommendations
	insights.Recommendations = s.generateRecommendations(insights)

	// Make predictions
	insights.Predictions = s.makePredictions(content, sessions, revisions)

	return insights
}

// CalculateRetentionRate calculates retention rate for a time period
func (s *Service) CalculateRetentionRate(sessions []*models.LearningSession, days int) float64 {
	now := time.Now().UTC()
	cutoffDate := now.AddDate(0, 0, -days)

	var total, correct int

	for _, session := range sessions {
		if session.Date.Before(cutoffDate) {
			continue
		}

		for _, item := range session.Items {
			if item.ActivityType == "revision" {
				total++
				if item.Correct {
					correct++
				}
			}
		}
	}

	if total == 0 {
		return 0
	}

	return float64(correct) / float64(total) * 100
}

// GetProgressMetrics calculates daily progress metrics
func (s *Service) GetProgressMetrics(userID string, date time.Time, sessions []*models.LearningSession) *models.ProgressMetrics {
	metrics := &models.ProgressMetrics{
		UserID:    userID,
		Date:      date,
		UpdatedAt: time.Now().UTC(),
	}

	// Find sessions for the given date
	var daySessions []*models.LearningSession
	for _, session := range sessions {
		if s.isSameDay(session.Date, date) {
			daySessions = append(daySessions, session)
		}
	}

	// Calculate metrics
	var totalScore float64
	var totalTime time.Duration
	var totalItems, newItems, reviewedItems int

	for _, session := range daySessions {
		totalTime += session.Duration
		totalScore += session.OverallScore
		totalItems += len(session.Items)

		switch session.SessionType {
		case models.SessionTypeNewContent:
			newItems += len(session.Items)
		case models.SessionTypeRevision:
			reviewedItems += len(session.Items)
		}
	}

	if len(daySessions) > 0 {
		metrics.AverageScore = totalScore / float64(len(daySessions))
	}

	metrics.StudyTimeMinutes = int(totalTime.Minutes())
	metrics.NewItemsLearned = newItems
	metrics.ReviewedItems = reviewedItems
	metrics.TotalContentItems = totalItems

	// Calculate retention rate (simplified)
	metrics.RetentionRate = s.CalculateRetentionRate(sessions, 7) // 7-day retention

	// Calculate streak
	metrics.StreakDays = s.calculateCurrentStreak(sessions, date)

	return metrics
}

// Implementation of helper methods

func (s *Service) calculateOverallProgress(content []*models.Content, revisions []*models.RevisionItem, sessions []*models.LearningSession) OverallProgress {
	progress := OverallProgress{
		TotalContentItems: len(content),
	}

	// Count mastered items (high ease factor, low difficulty)
	masteredCount := 0
	inProgressCount := 0

	for _, revision := range revisions {
		if revision.EaseFactor > 2.8 && revision.RepetitionCount > 3 {
			masteredCount++
		} else if revision.RepetitionCount > 0 {
			inProgressCount++
		}
	}

	progress.MasteredItems = masteredCount
	progress.InProgressItems = inProgressCount
	progress.NewItems = progress.TotalContentItems - masteredCount - inProgressCount

	if progress.TotalContentItems > 0 {
		progress.CompletionRate = float64(masteredCount) / float64(progress.TotalContentItems) * 100
	}

	// Calculate average score from sessions
	var totalScore float64
	sessionCount := 0
	totalTime := time.Duration(0)

	for _, session := range sessions {
		totalScore += session.OverallScore
		sessionCount++
		totalTime += session.Duration
	}

	if sessionCount > 0 {
		progress.AverageScore = totalScore / float64(sessionCount)
	}
	progress.TotalStudyTime = int(totalTime.Minutes())

	return progress
}

func (s *Service) calculateRetentionMetrics(sessions []*models.LearningSession, revisions []*models.RevisionItem) RetentionMetrics {
	metrics := RetentionMetrics{
		ShortTermRetention:  s.CalculateRetentionRate(sessions, 7),
		MediumTermRetention: s.CalculateRetentionRate(sessions, 30),
		LongTermRetention:   s.CalculateRetentionRate(sessions, 90),
		OptimalInterval:     s.calculateOptimalInterval(revisions),
	}

	// Generate forgetting curve
	metrics.ForgettingCurve = s.generateForgettingCurve(sessions)

	return metrics
}

func (s *Service) analyzeStudyPatterns(sessions []*models.LearningSession) StudyPatterns {
	patterns := StudyPatterns{}

	if len(sessions) == 0 {
		return patterns
	}

	// Calculate preferred time slots
	hourCounts := make(map[int]int)
	var totalDuration time.Duration

	for _, session := range sessions {
		hour := session.StartTime.Hour()
		hourCounts[hour]++
		totalDuration += session.Duration
	}

	// Find preferred hours (top 3)
	for hour, count := range hourCounts {
		if count >= 2 { // At least 2 sessions at this hour
			patterns.PreferredTimeSlots = append(patterns.PreferredTimeSlots, hour)
		}
	}

	// Calculate averages
	patterns.AverageSessionLength = int(totalDuration.Minutes()) / len(sessions)

	// Calculate study frequency (sessions per week)
	if len(sessions) > 0 {
		firstSession := sessions[0].Date
		lastSession := sessions[len(sessions)-1].Date
		weeks := lastSession.Sub(firstSession).Hours() / (24 * 7)
		if weeks > 0 {
			patterns.StudyFrequency = float64(len(sessions)) / weeks
		}
	}

	// Calculate consistency score
	patterns.ConsistencyScore = s.calculateConsistencyScore(sessions)

	return patterns
}

func (s *Service) analyzeTopicPerformance(content []*models.Content, sessions []*models.LearningSession) []TopicPerformance {
	topicMap := make(map[string]*TopicPerformance)

	// Initialize topics from content
	for _, c := range content {
		if _, exists := topicMap[c.Category]; !exists {
			topicMap[c.Category] = &TopicPerformance{
				Topic:    c.Category,
				Category: c.Category,
			}
		}
		topicMap[c.Category].TotalItems++
	}

	// Add performance data from sessions
	for _, session := range sessions {
		for _, item := range session.Items {
			// Find the content to get its category
			for _, c := range content {
				if c.ID == item.ContentID {
					if perf, exists := topicMap[c.Category]; exists {
						perf.TimeSpent += item.TimeSpent / 60 // Convert to minutes
						if item.Correct {
							perf.MasteredItems++
						}
						// Update average score (simplified)
						perf.AverageScore = (perf.AverageScore + item.Score) / 2
					}
					break
				}
			}
		}
	}

	// Convert map to slice
	var performances []TopicPerformance
	for _, perf := range topicMap {
		performances = append(performances, *perf)
	}

	return performances
}

func (s *Service) identifyWeakAreas(sessions []*models.LearningSession, revisions []*models.RevisionItem) []WeakArea {
	var weakAreas []WeakArea

	// Track performance by content
	contentPerformance := make(map[string]*WeakArea)

	for _, session := range sessions {
		for _, item := range session.Items {
			if _, exists := contentPerformance[item.ContentID]; !exists {
				contentPerformance[item.ContentID] = &WeakArea{
					Area:          item.ContentID,
					LastAttempted: time.Time{},
				}
			}

			area := contentPerformance[item.ContentID]
			area.AverageScore = (area.AverageScore + item.Score) / 2

			if !item.Correct {
				area.FailureCount++
			}

			if session.Date.After(area.LastAttempted) {
				area.LastAttempted = session.Date
			}
		}
	}

	// Identify weak areas (low score, high failures)
	for _, area := range contentPerformance {
		if area.AverageScore < 70 || area.FailureCount > 2 {
			area.Priority = s.calculateWeakAreaPriority(area)
			area.RecommendedAction = s.getRecommendedAction(area)
			weakAreas = append(weakAreas, *area)
		}
	}

	return weakAreas
}

func (s *Service) calculateStreaks(sessions []*models.LearningSession) StreakInfo {
	if len(sessions) == 0 {
		return StreakInfo{}
	}

	// Sort sessions by date
	sortedSessions := make([]*models.LearningSession, len(sessions))
	copy(sortedSessions, sessions)

	// Simple bubble sort by date
	for i := 0; i < len(sortedSessions)-1; i++ {
		for j := 0; j < len(sortedSessions)-i-1; j++ {
			if sortedSessions[j].Date.After(sortedSessions[j+1].Date) {
				sortedSessions[j], sortedSessions[j+1] = sortedSessions[j+1], sortedSessions[j]
			}
		}
	}

	currentStreak := s.calculateCurrentStreak(sessions, time.Now())
	longestStreak := s.calculateLongestStreak(sortedSessions)

	return StreakInfo{
		CurrentStreak: currentStreak,
		LongestStreak: longestStreak,
		LastStudyDate: sortedSessions[len(sortedSessions)-1].Date,
		StreakGoal:    30, // Default goal
		StreakHistory: s.getStreakHistory(sessions, 30),
	}
}

func (s *Service) generateRecommendations(insights *LearningInsights) []Recommendation {
	var recommendations []Recommendation

	// Study schedule recommendations
	if insights.StudyPatterns.ConsistencyScore < 70 {
		rec := Recommendation{
			Type:        "study_schedule",
			Title:       "Improve Study Consistency",
			Description: "Your study consistency is below optimal. Try to establish a regular study routine.",
			Priority:    4,
			ActionItems: []string{
				"Set a fixed time for daily study sessions",
				"Start with shorter, consistent sessions",
				"Use reminders to maintain routine",
			},
			CreatedAt: time.Now().UTC(),
		}
		recommendations = append(recommendations, rec)
	}

	// Weak areas recommendations
	if len(insights.WeakAreas) > 0 {
		rec := Recommendation{
			Type:        "content_review",
			Title:       "Focus on Weak Areas",
			Description: "You have some topics that need additional attention.",
			Priority:    5,
			ActionItems: []string{
				"Review identified weak topics daily",
				"Use spaced repetition for difficult content",
				"Consider alternative learning methods",
			},
			CreatedAt: time.Now().UTC(),
		}
		recommendations = append(recommendations, rec)
	}

	// Retention recommendations
	if insights.RetentionMetrics.LongTermRetention < 80 {
		rec := Recommendation{
			Type:        "difficulty_adjustment",
			Title:       "Improve Long-term Retention",
			Description: "Your long-term retention could be improved with better spaced repetition.",
			Priority:    3,
			ActionItems: []string{
				"Increase review frequency for older content",
				"Focus on understanding over memorization",
				"Use active recall techniques",
			},
			CreatedAt: time.Now().UTC(),
		}
		recommendations = append(recommendations, rec)
	}

	return recommendations
}

func (s *Service) makePredictions(content []*models.Content, sessions []*models.LearningSession, revisions []*models.RevisionItem) LearningPredictions {
	predictions := LearningPredictions{
		TimeToMastery: make(map[string]int),
	}

	// Simple mastery predictions
	for _, revision := range revisions {
		if revision.RepetitionCount > 0 {
			// Simple linear prediction based on current progress
			masteryProgress := math.Min(float64(revision.RepetitionCount)*20, 100) // 20% per repetition
			daysToMastery := int((100 - masteryProgress) / 5)                      // 5% progress per day

			prediction := MasteryPrediction{
				ContentID:        revision.ContentID,
				CurrentMastery:   masteryProgress,
				PredictedMastery: 100,
				DaysToMastery:    daysToMastery,
				Confidence:       0.75,
			}
			predictions.MasteryPredictions = append(predictions.MasteryPredictions, prediction)
		}
	}

	return predictions
}

// Helper methods

func (s *Service) isSameDay(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

func (s *Service) calculateCurrentStreak(sessions []*models.LearningSession, endDate time.Time) int {
	if len(sessions) == 0 {
		return 0
	}

	// Count consecutive days with sessions
	streak := 0
	currentDate := endDate

	for i := 0; i < 365; i++ { // Check up to a year back
		hasSession := false
		for _, session := range sessions {
			if s.isSameDay(session.Date, currentDate) {
				hasSession = true
				break
			}
		}

		if hasSession {
			streak++
		} else {
			break
		}

		currentDate = currentDate.AddDate(0, 0, -1)
	}

	return streak
}

func (s *Service) calculateLongestStreak(sortedSessions []*models.LearningSession) int {
	if len(sortedSessions) == 0 {
		return 0
	}

	longest := 0
	current := 1

	for i := 1; i < len(sortedSessions); i++ {
		prevDate := sortedSessions[i-1].Date
		currDate := sortedSessions[i].Date

		if currDate.Sub(prevDate).Hours() <= 24 { // Next day or same day
			current++
		} else {
			if current > longest {
				longest = current
			}
			current = 1
		}
	}

	if current > longest {
		longest = current
	}

	return longest
}

func (s *Service) getStreakHistory(sessions []*models.LearningSession, days int) []int {
	history := make([]int, days)
	today := time.Now()

	for i := 0; i < days; i++ {
		date := today.AddDate(0, 0, -i)
		for _, session := range sessions {
			if s.isSameDay(session.Date, date) {
				history[days-1-i] = 1
				break
			}
		}
	}

	return history
}

func (s *Service) calculateOptimalInterval(revisions []*models.RevisionItem) int {
	if len(revisions) == 0 {
		return 7 // Default
	}

	var totalInterval int
	count := 0

	for _, revision := range revisions {
		if revision.RepetitionCount > 1 && revision.EaseFactor > 2.0 {
			totalInterval += revision.Interval
			count++
		}
	}

	if count == 0 {
		return 7
	}

	return totalInterval / count
}

func (s *Service) generateForgettingCurve(sessions []*models.LearningSession) []RetentionPoint {
	points := []RetentionPoint{
		{DaysAfterLearning: 1, RetentionRate: s.CalculateRetentionRate(sessions, 1)},
		{DaysAfterLearning: 7, RetentionRate: s.CalculateRetentionRate(sessions, 7)},
		{DaysAfterLearning: 30, RetentionRate: s.CalculateRetentionRate(sessions, 30)},
		{DaysAfterLearning: 90, RetentionRate: s.CalculateRetentionRate(sessions, 90)},
	}

	return points
}

func (s *Service) calculateConsistencyScore(sessions []*models.LearningSession) float64 {
	if len(sessions) < 7 {
		return 0
	}

	// Calculate how many days in the last month had study sessions
	now := time.Now()
	daysWithSessions := 0

	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -i)
		for _, session := range sessions {
			if s.isSameDay(session.Date, date) {
				daysWithSessions++
				break
			}
		}
	}

	return float64(daysWithSessions) / 30.0 * 100
}

func (s *Service) calculateWeakAreaPriority(area *WeakArea) int {
	priority := 1

	if area.AverageScore < 50 {
		priority += 2
	} else if area.AverageScore < 70 {
		priority += 1
	}

	if area.FailureCount > 5 {
		priority += 2
	} else if area.FailureCount > 2 {
		priority += 1
	}

	if priority > 5 {
		priority = 5
	}

	return priority
}

func (s *Service) getRecommendedAction(area *WeakArea) string {
	if area.AverageScore < 50 {
		return "Schedule intensive review sessions and consider alternative learning methods"
	} else if area.AverageScore < 70 {
		return "Increase review frequency and focus on understanding concepts"
	} else {
		return "Regular review with spaced repetition"
	}
}
