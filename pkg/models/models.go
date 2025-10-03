package models

// DynamoDB single table name
const (
	TableName = "learning_agent_data"
)

// Entity type constants for DynamoDB single table design
const (
	EntityTypeUserProfile     = "USER_PROFILE"
	EntityTypeUserPreferences = "USER_PREFERENCES"
	EntityTypeUserContent     = "USER_CONTENT"
	EntityTypeUserRevision    = "USER_REVISION"
	EntityTypeUserSession     = "USER_SESSION"
	EntityTypeUserQuiz        = "USER_QUIZ"
	EntityTypeUserFlashcard   = "USER_FLASHCARD"
	EntityTypeUserProgress    = "USER_PROGRESS"
)
