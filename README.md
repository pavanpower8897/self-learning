# AI-Powered Personal Learning Agent

A sophisticated learning and revision system that transforms daily content intake into long-term memorized knowledge using spaced repetition and active recall techniques.

## Phase 1 Features

### Core Capabilities
- **Content Intake**: Upload/provide learning materials (text, PDFs, notes, links)
- **Smart Categorization**: Automatic tagging by subject, topic, and subtopic with 15+ predefined categories
- **Custom Categories**: Create and manage personal categories with color coding and icons  
- **Spaced Repetition**: Personalized revision scheduling for maximum retention
- **Active Recall**: Quizzes, flashcards, and summarization prompts
- **Progress Tracking**: Learning analytics and retention visualization
- **Intelligent Queries**: Search and retrieve past learning content

### Tech Stack
- **Backend**: Go (Golang)
- **Database**: DynamoDB for scalable NoSQL storage
- **Vector Search**: FAISS for semantic content search
- **Architecture**: Microservices with REST APIs

## Project Structure

```
self-learning-agent/
├── cmd/                    # Application entry points
│   ├── api/               # HTTP API server
│   └── worker/            # Background processing worker
├── internal/              # Private application code
│   ├── api/               # HTTP handlers and routes
│   ├── auth/              # Authentication and authorization
│   ├── content/           # Content processing and management
│   ├── revision/          # Spaced repetition and scheduling
│   ├── recall/            # Active recall features (quizzes, flashcards)
│   ├── analytics/         # Progress tracking and metrics
│   ├── storage/           # Database interactions
│   └── vector/            # FAISS vector operations
├── pkg/                   # Public packages
│   ├── models/            # Data models and schemas
│   ├── utils/             # Utility functions
│   └── config/            # Configuration management
├── web/                   # Frontend assets (basic UI)
├── scripts/               # Development and deployment scripts
├── docs/                  # Documentation
└── docker-compose.yml     # Local development environment
```

## Development Phases

### Phase 1: Core Learning System (6-8 weeks)
1. **Architecture & Setup** (Week 1-2)
2. **Content Processing** (Week 3-4)  
3. **Spaced Repetition** (Week 5-6)
4. **API & UI** (Week 7-8)

### Phase 2: Knowledge Expansion (Future)
- External content scraping and curation
- Intelligent research capabilities
- Adaptive learning recommendations

## Getting Started

```bash
# Clone and setup
cd self-learning-agent
go mod init self-learning-agent

# Start local development environment
docker-compose up -d

# Run the application
go run cmd/api/main.go
```

## Architecture Overview

The system is designed around event-driven microservices:

1. **Content Service**: Handles content ingestion, parsing, and vectorization
2. **Revision Service**: Manages spaced repetition scheduling and algorithms
3. **Recall Service**: Generates active recall exercises and tracks performance
4. **Analytics Service**: Provides learning insights and progress visualization
5. **Vector Service**: Manages semantic search and content similarity

Each service communicates via well-defined APIs and shares data through DynamoDB tables optimized for specific access patterns.