package api

import (
	"fmt"
	"log"
	"net/http"
	"self-learning-agent/internal/content"
	"self-learning-agent/internal/quiz"
	"self-learning-agent/pkg/config"
	"self-learning-agent/pkg/models"

	"github.com/gin-gonic/gin"
)

// Handler holds dependencies for API handlers
type Handler struct {
	config         *config.Config
	contentService *content.Service
	quizService    *quiz.Service
}

// NewHandler creates a new API handler instance
func NewHandler(cfg *config.Config, contentService *content.Service, quizService *quiz.Service) *Handler {
	return &Handler{
		config:         cfg,
		contentService: contentService,
		quizService:    quizService,
	}
}

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, handler *Handler) {
	// Serve static files
	router.Static("/static", "./web")
	router.StaticFile("/", "./web/index.html")

	api := router.Group("/api/v1")

	// Content management routes
	content := api.Group("/content")
	{
		content.GET("", handler.ListContent)
		content.POST("", handler.CreateContent)
		content.GET("/:id", handler.GetContent)
		content.PUT("/:id", handler.UpdateContent)
		content.DELETE("/:id", handler.DeleteContent)
		content.POST("/search", handler.SearchContent)
		content.POST("/cleanup-duplicates", handler.CleanupDuplicates)
	}

	// Revision system routes
	revisions := api.Group("/revisions")
	{
		revisions.GET("/due", handler.GetDueRevisions)
		revisions.POST("/:id/complete", handler.CompleteRevision)
		revisions.GET("/schedule", handler.GetRevisionSchedule)
	}

	// Active recall routes
	recall := api.Group("/recall")
	{
		recall.GET("/quiz/:content_id", handler.GenerateQuiz)
		recall.POST("/quiz/submit", handler.SubmitQuiz)
		recall.GET("/flashcards/:content_id", handler.GetFlashcards)
	}

	// Quiz routes
	quizAPI := api.Group("/quiz")
	{
		quizAPI.GET("/upcoming", handler.GetUpcomingQuizzes)
		quizAPI.GET("/completed", handler.GetCompletedQuizzes)
		quizAPI.POST("/generate", handler.GenerateQuizOnDemand)
	}

	// Analytics routes
	analytics := api.Group("/analytics")
	{
		analytics.GET("/progress", handler.GetProgress)
		analytics.GET("/retention", handler.GetRetentionMetrics)
		analytics.GET("/insights", handler.GetLearningInsights)
	}
}

// Content handlers
func (h *Handler) ListContent(c *gin.Context) {
	// For now, use a dummy user ID - in production, get from auth context
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	contents, err := h.contentService.GetUserContent(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve content",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"content": contents,
		"count":   len(contents),
	})
}

func (h *Handler) CreateContent(c *gin.Context) {
	log.Printf("CreateContent: Starting content creation request")

	var req struct {
		UserID   string   `json:"user_id,omitempty"`
		Title    string   `json:"title" binding:"required"`
		Body     string   `json:"body" binding:"required"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreateContent: JSON binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Use provided user_id or default for testing
	if req.UserID == "" {
		req.UserID = "user_123" // Default for testing
	}

	log.Printf("CreateContent: Creating content for user %s, title: %s", req.UserID, req.Title)

	// Create the content
	content, err := h.contentService.CreateContent(req.UserID, req.Title, req.Body, req.Category, req.Tags)
	if err != nil {
		log.Printf("CreateContent: Service error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create content",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Content created successfully",
		"content": content,
	})
}

func (h *Handler) GetContent(c *gin.Context) {
	contentID := c.Param("id")
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	content, err := h.contentService.GetContent(userID, contentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve content",
		})
		return
	}

	if content == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Content not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"content": content,
	})
}

func (h *Handler) UpdateContent(c *gin.Context) {
	contentID := c.Param("id")
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	log.Printf("UpdateContent: Starting update for content %s, user %s", contentID, userID)

	var request struct {
		Title    string   `json:"title"`
		Body     string   `json:"body"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("UpdateContent: Invalid request data: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	log.Printf("UpdateContent: Processing update with title: %s", request.Title)

	content, err := h.contentService.UpdateContent(userID, contentID, request.Title, request.Body, request.Category, request.Tags)
	if err != nil {
		log.Printf("UpdateContent: Failed to update content: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update content",
		})
		return
	}

	if content == nil {
		log.Printf("UpdateContent: Content not found for ID: %s", contentID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Content not found",
		})
		return
	}

	log.Printf("UpdateContent: Successfully updated content %s", contentID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Content updated successfully",
		"content": content,
	})
}

func (h *Handler) DeleteContent(c *gin.Context) {
	contentID := c.Param("id")
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	log.Printf("DeleteContent: Starting deletion for content %s, user %s", contentID, userID)

	err := h.contentService.DeleteContent(userID, contentID)
	if err != nil {
		log.Printf("DeleteContent: Failed to delete content: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete content",
		})
		return
	}

	log.Printf("DeleteContent: Successfully deleted content %s", contentID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Content deleted successfully",
	})
}

func (h *Handler) SearchContent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Search content - not implemented yet"})
}

// Revision handlers
func (h *Handler) GetDueRevisions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get due revisions - not implemented yet"})
}

func (h *Handler) CompleteRevision(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Complete revision - not implemented yet"})
}

func (h *Handler) GetRevisionSchedule(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get revision schedule - not implemented yet"})
}

// Recall handlers
func (h *Handler) GenerateQuiz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Generate quiz - not implemented yet"})
}

func (h *Handler) SubmitQuiz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Submit quiz - not implemented yet"})
}

func (h *Handler) GetFlashcards(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get flashcards - not implemented yet"})
}

// Analytics handlers
func (h *Handler) GetProgress(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get progress - not implemented yet"})
}

func (h *Handler) GetRetentionMetrics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get retention metrics - not implemented yet"})
}

func (h *Handler) GetLearningInsights(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get learning insights - not implemented yet"})
}

// Quiz handlers
func (h *Handler) GetUpcomingQuizzes(c *gin.Context) {
	// Get user ID from query params
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	quizzes, err := h.quizService.GetUpcomingQuizzes(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve upcoming quizzes",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"quizzes": quizzes,
		"count":   len(quizzes),
	})
}

func (h *Handler) GetCompletedQuizzes(c *gin.Context) {
	// Get user ID and optional month from query params
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}
	month := c.Query("month") // Optional YYMM format

	var quizzes []*models.Quiz
	var err error

	if month != "" {
		quizzes, err = h.quizService.GetCompletedQuizzesForMonth(c.Request.Context(), userID, month)
	} else {
		quizzes, err = h.quizService.GetCompletedQuizzes(c.Request.Context(), userID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve completed quizzes",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"quizzes": quizzes,
		"count":   len(quizzes),
		"month":   month,
	})
}

func (h *Handler) GenerateQuizOnDemand(c *gin.Context) {
	// Get user ID from request body or query params
	userID := c.Query("user_id")
	if userID == "" {
		var req struct {
			UserID string `json:"user_id"`
		}
		if err := c.ShouldBindJSON(&req); err == nil {
			userID = req.UserID
		}
	}
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	quiz, err := h.quizService.GenerateQuizOnDemand(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to generate quiz: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"quiz":    quiz,
		"message": "Quiz generated successfully",
	})
}

func (h *Handler) CleanupDuplicates(c *gin.Context) {
	var req struct {
		UserID string `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	if req.UserID == "" {
		req.UserID = "user_123" // Default for testing
	}

	// Get all content for the user
	allContent, err := h.contentService.GetUserContent(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to get content: %v", err),
		})
		return
	}

	// Track duplicates by title
	seen := make(map[string]*models.Content)
	duplicates := []string{}

	for _, content := range allContent {
		if existing, exists := seen[content.Title]; exists {
			// Keep the one with earlier created_at, delete the other
			var toDelete *models.Content
			if content.CreatedAt.Before(existing.CreatedAt) {
				toDelete = existing
				seen[content.Title] = content
			} else {
				toDelete = content
			}

			// Delete the duplicate
			err := h.contentService.DeleteContent(toDelete.UserID, toDelete.ID)
			if err != nil {
				log.Printf("Failed to delete duplicate content %s: %v", toDelete.ID, err)
			} else {
				duplicates = append(duplicates, toDelete.ID)
				log.Printf("Deleted duplicate content: %s (title: %s)", toDelete.ID, toDelete.Title)
			}
		} else {
			seen[content.Title] = content
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":            "Cleanup completed",
		"duplicates_removed": len(duplicates),
		"removed_ids":        duplicates,
	})
}
