package api

import (
	"net/http"
	"self-learning-agent/pkg/models"
	"strings"

	"github.com/gin-gonic/gin"
)

// GetCategories returns all available categories for a user
func (h *Handler) GetCategories(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	categories, err := h.categoryService.GetUserCategories(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve categories",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
	})
}

// GetCategoryStats returns statistics for each category
func (h *Handler) GetCategoryStats(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	// Get all categories
	categories, err := h.categoryService.GetUserCategories(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve categories",
		})
		return
	}

	// Get all user content
	contents, err := h.contentService.GetUserContent(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve content statistics",
		})
		return
	}

	// Calculate stats for each category
	categoryStats := make(map[string]models.CategoryStats)

	// Initialize stats for all categories
	for _, category := range categories {
		categoryStats[category.ID] = models.CategoryStats{
			Category:     category,
			ContentCount: 0,
			TotalWords:   0,
			LastUpdated:  nil,
		}
	}

	// Aggregate content statistics
	for _, content := range contents {
		if stats, exists := categoryStats[content.Category]; exists {
			stats.ContentCount++
			stats.TotalWords += content.WordCount
			if stats.LastUpdated == nil || content.UpdatedAt.After(*stats.LastUpdated) {
				stats.LastUpdated = &content.UpdatedAt
			}
			categoryStats[content.Category] = stats
		}
	}

	// Convert to slice for JSON response
	var statsSlice []models.CategoryStats
	for _, stats := range categoryStats {
		statsSlice = append(statsSlice, stats)
	}

	c.JSON(http.StatusOK, gin.H{
		"category_stats": statsSlice,
	})
}

// GetContentByCategory returns content filtered by category
func (h *Handler) GetContentByCategory(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	category := c.Param("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Category parameter is required",
		})
		return
	}

	// Get all content and filter by category
	contents, err := h.contentService.GetUserContent(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve content",
		})
		return
	}

	// Filter by category
	var filteredContent []*models.Content
	for _, content := range contents {
		if content.Category == category {
			filteredContent = append(filteredContent, content)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"category": category,
		"content":  filteredContent,
		"count":    len(filteredContent),
	})
}

// CreateCategory creates a new custom category for a user
func (h *Handler) CreateCategory(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		userID = "user_123" // Default for testing
	}

	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Color       string `json:"color"`
		Icon        string `json:"icon"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	category := models.Category{
		ID:          generateCategoryID(req.Name), // Simple ID generation
		Name:        req.Name,
		Description: req.Description,
		Color:       req.Color,
		Icon:        req.Icon,
		IsSystem:    false,
	}

	createdCategory, err := h.categoryService.CreateUserCategory(userID, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create category",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Category created successfully",
		"category": createdCategory,
	})
}

// Helper function to generate category ID from name
func generateCategoryID(name string) string {
	// Simple ID generation - replace spaces with underscores and make lowercase
	return strings.ToLower(strings.ReplaceAll(name, " ", "_"))
}