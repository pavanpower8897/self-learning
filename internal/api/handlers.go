package api

import (
	"fmt"
	"log"
	"net/http"
	"self-learning-agent/internal/category"
	"self-learning-agent/internal/content"
	"self-learning-agent/internal/quiz"
	"self-learning-agent/internal/revision"
	"self-learning-agent/pkg/config"
	"self-learning-agent/pkg/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler holds dependencies for API handlers
type Handler struct {
	config          *config.Config
	contentService  *content.Service
	quizService     *quiz.Service
	revisionService *revision.Service
	categoryService *category.Service
}

// NewHandler creates a new API handler instance
func NewHandler(cfg *config.Config, contentService *content.Service, quizService *quiz.Service, revisionService *revision.Service, categoryService *category.Service) *Handler {
	return &Handler{
		config:          cfg,
		contentService:  contentService,
		quizService:     quizService,
		revisionService: revisionService,
		categoryService: categoryService,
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

	// Category routes
	categories := api.Group("/categories")
	{
		categories.GET("", handler.GetCategories)
		categories.POST("", handler.CreateCategory)
		categories.GET("/stats", handler.GetCategoryStats)
		categories.GET("/:category/content", handler.GetContentByCategory)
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
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Parse limit parameter (optional)
	limit := 10 // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	dueItems, err := h.revisionService.GetDueItems(userID, limit)
	if err != nil {
		log.Printf("GetDueRevisions: Error getting due items: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get due revisions"})
		return
	}

	// Enrich the response with content data
	type RevisionWithContent struct {
		*models.RevisionItem
		Content *models.Content `json:"content"`
	}

	var response []RevisionWithContent
	for _, item := range dueItems {
		content, err := h.revisionService.GetContentForRevision(userID, item.ContentID)
		if err != nil {
			log.Printf("GetDueRevisions: Error getting content for %s: %v", item.ContentID, err)
			// Include revision without content if content fetch fails
			response = append(response, RevisionWithContent{
				RevisionItem: item,
				Content:      nil,
			})
			continue
		}

		response = append(response, RevisionWithContent{
			RevisionItem: item,
			Content:      content,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"revisions": response,
		"count":     len(response),
		"has_more":  len(dueItems) == limit,
	})
}

func (h *Handler) CompleteRevision(c *gin.Context) {
	revisionID := c.Param("id")
	if revisionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "revision ID is required"})
		return
	}

	var req struct {
		UserID  string `json:"user_id" binding:"required"`
		Quality int    `json:"quality" binding:"required,min=0,max=5"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// Get the revision item first
	revisionItem, err := h.revisionService.GetRevisionByContentID(req.UserID, revisionID)
	if err != nil {
		log.Printf("CompleteRevision: Error getting revision: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get revision"})
		return
	}

	if revisionItem == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Revision not found"})
		return
	}

	// Update the revision based on quality
	quality := revision.ReviewQuality(req.Quality)
	updatedRevision := h.revisionService.UpdateRevisionSchedule(revisionItem, quality)

	// Save the updated revision
	err = h.revisionService.UpdateRevisionItem(updatedRevision)
	if err != nil {
		log.Printf("CompleteRevision: Error updating revision: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update revision"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Revision completed successfully",
		"next_review": updatedRevision.NextReview,
		"interval":    updatedRevision.Interval,
		"ease_factor": updatedRevision.EaseFactor,
		"repetitions": updatedRevision.RepetitionCount,
	})
}

func (h *Handler) GetRevisionSchedule(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Get all revision items for the user (including future ones)
	allItems, err := h.revisionService.GetAllRevisionItems(userID)
	if err != nil {
		log.Printf("GetRevisionSchedule: Error getting revision items: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get revision schedule"})
		return
	}

	type ScheduleItem struct {
		*models.RevisionItem
		ContentTitle string `json:"content_title"`
		ContentType  string `json:"content_type"`
	}

	var schedule []ScheduleItem
	for _, item := range allItems {
		content, err := h.revisionService.GetContentForRevision(userID, item.ContentID)

		scheduleItem := ScheduleItem{
			RevisionItem: item,
			ContentTitle: "Unknown Content",
			ContentType:  "text",
		}

		if err == nil && content != nil {
			scheduleItem.ContentTitle = content.Title
			scheduleItem.ContentType = string(content.ContentType)
		}

		schedule = append(schedule, scheduleItem)
	}

	c.JSON(http.StatusOK, gin.H{
		"schedule": schedule,
		"count":    len(schedule),
	})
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
