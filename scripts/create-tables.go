package main

import (
	"fmt"
	"log"
	"self-learning-agent/internal/storage"
	"self-learning-agent/pkg/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Create DynamoDB client
	db, err := storage.NewDynamoDBClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create DynamoDB client: %v", err)
	}

	// Create tables
	fmt.Println("Creating DynamoDB tables...")
	err = db.CreateTables()
	if err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	fmt.Println("✅ All tables created successfully!")
}
