# System Architecture

## High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Client    │    │   Mobile App    │    │   CLI Tool      │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌─────────────┴─────────────┐
                    │      API Gateway          │
                    │   (Authentication,        │
                    │    Rate Limiting)         │
                    └─────────────┬─────────────┘
                                  │
         ┌────────────────────────┼────────────────────────┐
         │                       │                        │
┌────────▼────────┐    ┌────────▼────────┐    ┌────────▼────────┐
│ Content Service │    │Revision Service │    │ Recall Service  │
│                 │    │                 │    │                 │
│ - Ingestion     │    │ - Scheduling    │    │ - Quiz Gen      │
│ - Parsing       │    │ - Algorithms    │    │ - Flashcards    │
│ - Vectorization │    │ - Difficulty    │    │ - Summarization │
└────────┬────────┘    └────────┬────────┘    └────────┬────────┘
         │                      │                       │
         └──────────────────────┼───────────────────────┘
                                │
                    ┌───────────▼────────────┐
                    │   Analytics Service    │
                    │                        │
                    │ - Progress Tracking    │
                    │ - Metrics Collection   │
                    │ - Visualization Data   │
                    └───────────┬────────────┘
                                │
    ┌───────────────────────────┼───────────────────────────┐
    │                           │                           │
┌───▼────┐              ┌──────▼──────┐            ┌──────▼──────┐
│DynamoDB│              │    FAISS    │            │   Cache     │
│        │              │   Vector    │            │   (Redis)   │
│- Users │              │   Store     │            │             │
│- Content│             │             │            │- Sessions   │
│- Revisions│           │- Embeddings │            │- Temp Data  │
│- Progress│            │- Similarity │            │             │
└────────┘              └─────────────┘            └─────────────┘
```

## Data Flow

### Content Ingestion Flow
1. User uploads content via API
2. Content Service parses and extracts text
3. Text is chunked and vectorized using embeddings
4. Vectors stored in FAISS, metadata in DynamoDB
5. Content automatically categorized and tagged

### Revision Scheduling Flow
1. Revision Service monitors user progress
2. Spaced repetition algorithm calculates next review dates
3. Difficulty adjustments based on recall performance
4. Scheduled revisions stored in DynamoDB

### Active Recall Flow
1. Recall Service generates questions/flashcards from content
2. User interacts with recall exercises
3. Performance tracked and fed back to Revision Service
4. Analytics Service aggregates performance metrics

## Core Data Models

### Content
```go
type Content struct {
    ID          string    `json:"id" dynamodbav:"pk"`
    UserID      string    `json:"user_id" dynamodbav:"user_id"`
    Title       string    `json:"title"`
    Body        string    `json:"body"`
    ContentType string    `json:"content_type"` // text, pdf, note, link
    Category    string    `json:"category"`
    Tags        []string  `json:"tags"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    VectorID    string    `json:"vector_id"` // Reference to FAISS vector
}
```

### Revision Schedule
```go
type RevisionItem struct {
    ID            string    `json:"id" dynamodbav:"pk"`
    UserID        string    `json:"user_id" dynamodbav:"user_id"`
    ContentID     string    `json:"content_id"`
    NextReview    time.Time `json:"next_review"`
    Interval      int       `json:"interval"` // days
    EaseFactor    float64   `json:"ease_factor"`
    RepetitionCount int     `json:"repetition_count"`
    Difficulty    int       `json:"difficulty"` // 1-5 scale
    LastReviewed  time.Time `json:"last_reviewed"`
}
```

### Progress Tracking
```go
type LearningSession struct {
    ID        string            `json:"id" dynamodbav:"pk"`
    UserID    string            `json:"user_id" dynamodbav:"user_id"`
    Date      time.Time         `json:"date"`
    Duration  time.Duration     `json:"duration"`
    Items     []SessionItem     `json:"items"`
    Score     float64           `json:"score"`
    Type      string            `json:"type"` // revision, new_content, quiz
}

type SessionItem struct {
    ContentID string  `json:"content_id"`
    Score     float64 `json:"score"`
    TimeSpent int     `json:"time_spent"` // seconds
    Correct   bool    `json:"correct"`
}
```

## API Endpoints

### Content Management
- `POST /api/v1/content` - Upload new content
- `GET /api/v1/content` - List user content
- `GET /api/v1/content/{id}` - Get specific content
- `PUT /api/v1/content/{id}` - Update content
- `DELETE /api/v1/content/{id}` - Delete content
- `POST /api/v1/content/search` - Semantic search

### Revision System
- `GET /api/v1/revisions/due` - Get items due for revision
- `POST /api/v1/revisions/{id}/complete` - Mark revision complete
- `GET /api/v1/revisions/schedule` - Get revision schedule

### Active Recall
- `GET /api/v1/recall/quiz/{content_id}` - Generate quiz
- `POST /api/v1/recall/quiz/submit` - Submit quiz answers
- `GET /api/v1/recall/flashcards/{content_id}` - Get flashcards

### Analytics
- `GET /api/v1/analytics/progress` - Get learning progress
- `GET /api/v1/analytics/retention` - Get retention metrics
- `GET /api/v1/analytics/insights` - Get learning insights

## Technology Decisions

### Why Go?
- Excellent concurrency support for background processing
- Strong performance for vector operations
- Great ecosystem for APIs and microservices
- Easy deployment and container support

### Why DynamoDB?
- Horizontal scalability for growing user data
- Flexible schema for diverse content types
- Fast queries with proper indexing
- Serverless scaling capabilities

### Why FAISS?
- State-of-the-art vector similarity search
- Optimized for large-scale similarity operations
- Multiple indexing algorithms for different use cases
- Excellent performance for semantic search