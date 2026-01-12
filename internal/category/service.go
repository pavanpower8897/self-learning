package category

import (
	"self-learning-agent/internal/repositories"
	"self-learning-agent/internal/storage"
	"self-learning-agent/pkg/models"
	"time"
)

// Service handles category-related operations
type Service struct {
	storage            *storage.DynamoDBClient
	categoryRepository *repositories.CategoryRepository
}

// NewService creates a new category service
func NewService(db *storage.DynamoDBClient) *Service {
	return &Service{
		storage:            db,
		categoryRepository: repositories.NewCategoryRepository(db.GetClient(), db.GetTableName()),
	}
}

// GetDefaultCategories returns the system-defined categories
func (s *Service) GetDefaultCategories() []models.Category {
	return []models.Category{
		{ID: "personal", Name: "Personal Notes", Description: "Personal thoughts, ideas, and notes", Color: "#6366f1", IsSystem: true},
		{ID: "learning", Name: "Learning Material", Description: "Educational content and study materials", Color: "#10b981", IsSystem: true},
		{ID: "work", Name: "Work Related", Description: "Professional and work-related content", Color: "#f59e0b", IsSystem: true},
		{ID: "reference", Name: "Reference", Description: "Reference materials and documentation", Color: "#8b5cf6", IsSystem: true},
		{ID: "project", Name: "Project Notes", Description: "Project-specific notes and documentation", Color: "#06b6d4", IsSystem: true},
		{ID: "research", Name: "Research", Description: "Research papers and academic content", Color: "#ef4444", IsSystem: true},
		{ID: "science", Name: "Science", Description: "Scientific concepts and materials", Color: "#3b82f6", IsSystem: true},
		{ID: "technology", Name: "Technology", Description: "Technology, programming, and technical content", Color: "#22c55e", IsSystem: true},
		{ID: "mathematics", Name: "Mathematics", Description: "Mathematical concepts and formulas", Color: "#f97316", IsSystem: true},
		{ID: "history", Name: "History", Description: "Historical events and concepts", Color: "#84cc16", IsSystem: true},
		{ID: "language", Name: "Language & Literature", Description: "Language learning and literature", Color: "#ec4899", IsSystem: true},
		{ID: "business", Name: "Business & Finance", Description: "Business concepts and financial information", Color: "#14b8a6", IsSystem: true},
		{ID: "health", Name: "Health & Wellness", Description: "Health, fitness, and wellness topics", Color: "#f43f5e", IsSystem: true},
		{ID: "arts", Name: "Arts & Culture", Description: "Arts, culture, and creative content", Color: "#a855f7", IsSystem: true},
		{ID: "other", Name: "Other", Description: "Miscellaneous content", Color: "#6b7280", IsSystem: true},
	}
}

// GetUserCategories returns all categories available to a user (default + custom)
func (s *Service) GetUserCategories(userID string) ([]models.Category, error) {
	// Start with default categories
	categories := s.GetDefaultCategories()

	// Get user's custom categories
	customCategories, err := s.categoryRepository.GetUserCategories(userID)
	if err != nil {
		return categories, err // Return defaults even if custom categories fail
	}

	// Append custom categories
	for _, userCat := range customCategories {
		categories = append(categories, userCat.Category)
	}

	return categories, nil
}

// CreateUserCategory creates a new custom category for a user
func (s *Service) CreateUserCategory(userID string, category models.Category) (*models.Category, error) {
	// Set creation time and ensure it's not marked as system category
	category.CreatedAt = time.Now().UTC()
	category.IsSystem = false

	userCategory := &models.UserCategory{
		UserID:    userID,
		Category:  category,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	userCategory.SetKeys()

	err := s.categoryRepository.Create(userCategory)
	if err != nil {
		return nil, err
	}

	return &category, nil
}

// UpdateUserCategory updates an existing user category
func (s *Service) UpdateUserCategory(userID string, categoryID string, updates models.Category) (*models.Category, error) {
	// Get existing category
	userCategory, err := s.categoryRepository.GetUserCategory(userID, categoryID)
	if err != nil {
		return nil, err
	}

	// Update fields
	userCategory.Category.Name = updates.Name
	userCategory.Category.Description = updates.Description
	userCategory.Category.Color = updates.Color
	userCategory.Category.Icon = updates.Icon
	userCategory.UpdatedAt = time.Now().UTC()

	err = s.categoryRepository.Update(userCategory)
	if err != nil {
		return nil, err
	}

	return &userCategory.Category, nil
}

// DeleteUserCategory deletes a user's custom category
func (s *Service) DeleteUserCategory(userID string, categoryID string) error {
	// Don't allow deletion of system categories
	for _, defaultCat := range s.GetDefaultCategories() {
		if defaultCat.ID == categoryID {
			return nil // Silently ignore attempts to delete system categories
		}
	}

	return s.categoryRepository.Delete(userID, categoryID)
}

// GetCategoryByID returns a category by its ID (checks both default and custom)
func (s *Service) GetCategoryByID(userID string, categoryID string) (*models.Category, error) {
	// Check default categories first
	for _, category := range s.GetDefaultCategories() {
		if category.ID == categoryID {
			return &category, nil
		}
	}

	// Check user's custom categories
	userCategory, err := s.categoryRepository.GetUserCategory(userID, categoryID)
	if err != nil {
		return nil, err
	}

	return &userCategory.Category, nil
}