package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for our application
type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Vector   VectorConfig   `json:"vector"`
	AI       AIConfig       `json:"ai"`
}

type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	Environment  string        `json:"environment"`
}

type DatabaseConfig struct {
	DynamoDBEndpoint string `json:"dynamodb_endpoint"`
	Region           string `json:"region"`
	TablePrefix      string `json:"table_prefix"`
	RedisURL         string `json:"redis_url"`
}

type VectorConfig struct {
	IndexPath  string `json:"index_path"`
	Dimension  int    `json:"dimension"`
	IndexType  string `json:"index_type"`
	MetricType string `json:"metric_type"`
}

type AIConfig struct {
	OpenAIKey   string  `json:"openai_key"`
	ModelName   string  `json:"model_name"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float32 `json:"temperature"`
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "localhost"),
			Port:         getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:  getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			Environment:  getEnv("ENVIRONMENT", "development"),
		},
		Database: DatabaseConfig{
			DynamoDBEndpoint: getEnv("DYNAMODB_ENDPOINT", "http://localhost:8000"),
			Region:           getEnv("AWS_REGION", "us-west-2"),
			TablePrefix:      getEnv("TABLE_PREFIX", "learning_agent"),
			RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379"),
		},
		Vector: VectorConfig{
			IndexPath:  getEnv("VECTOR_INDEX_PATH", "./data/vector_index"),
			Dimension:  getEnvAsInt("VECTOR_DIMENSION", 768),
			IndexType:  getEnv("VECTOR_INDEX_TYPE", "Flat"),
			MetricType: getEnv("VECTOR_METRIC_TYPE", "METRIC_INNER_PRODUCT"),
		},
		AI: AIConfig{
			OpenAIKey:   getEnv("OPENAI_API_KEY", ""),
			ModelName:   getEnv("AI_MODEL_NAME", "gpt-3.5-turbo"),
			MaxTokens:   getEnvAsInt("AI_MAX_TOKENS", 2000),
			Temperature: getEnvAsFloat32("AI_TEMPERATURE", 0.7),
		},
	}
}

// Helper functions for environment variable parsing
func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultVal
}

func getEnvAsFloat32(key string, defaultVal float32) float32 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 32); err == nil {
			return float32(floatVal)
		}
	}
	return defaultVal
}
