# Getting Started Guide

## Quick Setup

### Prerequisites
- Go 1.21 or higher
- Docker and Docker Compose
- Git

### Installation

1. **Clone and enter the project directory:**
   ```bash
   cd self-learning-agent
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Set up environment:**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Start infrastructure services:**
   ```bash
   docker-compose up -d
   ```

5. **Create database tables:**
   ```bash
   go run scripts/create-tables.go
   ```

6. **Start the application:**
   ```bash
   go run cmd/api/main.go
   ```

7. **Open your browser:**
   Navigate to `http://localhost:8080` to access the web interface.

## API Endpoints

### Content Management
- `POST /api/v1/content` - Upload new learning content
- `GET /api/v1/content` - List all content
- `GET /api/v1/content/:id` - Get specific content
- `PUT /api/v1/content/:id` - Update content
- `DELETE /api/v1/content/:id` - Delete content
- `POST /api/v1/content/search` - Search content semantically

### Revision System
- `GET /api/v1/revisions/due` - Get items due for review
- `POST /api/v1/revisions/:id/complete` - Mark revision complete
- `GET /api/v1/revisions/schedule` - Get revision schedule

### Active Recall
- `GET /api/v1/recall/quiz/:content_id` - Generate quiz from content
- `POST /api/v1/recall/quiz/submit` - Submit quiz answers
- `GET /api/v1/recall/flashcards/:content_id` - Get flashcards

### Analytics
- `GET /api/v1/analytics/progress` - Get learning progress
- `GET /api/v1/analytics/retention` - Get retention metrics
- `GET /api/v1/analytics/insights` - Get learning insights

## Usage Examples

### Adding Content via API

```bash
curl -X POST http://localhost:8080/api/v1/content \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Introduction to Machine Learning",
    "content": "Machine learning is a subset of artificial intelligence...",
    "category": "Technology",
    "tags": ["AI", "ML", "fundamentals"]
  }'
```

### Getting Due Revisions

```bash
curl http://localhost:8080/api/v1/revisions/due
```

## Development

### Project Structure
```
self-learning-agent/
├── cmd/                    # Application entry points
├── internal/              # Private application code
│   ├── api/               # HTTP handlers
│   ├── content/           # Content processing
│   ├── revision/          # Spaced repetition
│   ├── recall/            # Active recall features
│   ├── analytics/         # Progress tracking
│   ├── storage/           # Database layer
│   └── vector/            # Vector operations
├── pkg/                   # Public packages
│   ├── models/            # Data models
│   ├── config/            # Configuration
│   └── utils/             # Utilities
└── web/                   # Frontend assets
```

## Quiz Generation Worker

This worker runs as a cron job to generate daily multiple-choice quizzes for users based on their uploaded content.

1. **Configure environment** (add to your `.env` or export manually):
   ```bash
   export CONTENT_TABLE=<Your_Content_DynamoDB_Table>
   export QUIZ_TABLE=<Your_Quiz_DynamoDB_Table>
   export USER_IDS=user1,user2,...   # comma-separated user IDs to generate quizzes for
   ```

2. **Run the worker**:
   ```bash
   go run cmd/worker/quiz_generator/main.go
   ```

The worker uses `robfig/cron` to schedule quiz generation (@daily) and enqueues one upcoming quiz per user.

### Running Tests
```bash
go test ./...
```

### Building for Production
```bash
go build -o bin/learning-agent cmd/api/main.go
```

## Next Steps

1. **Add your first content** using the web interface
2. **Configure your OpenAI API key** in `.env` for AI-powered features
3. **Customize spaced repetition settings** based on your learning preferences
4. **Explore the analytics dashboard** to track your progress

## Troubleshooting

### Common Issues

1. **Port 8080 already in use:**
   ```bash
   # Change SERVER_PORT in .env file
   SERVER_PORT=8081
   ```

2. **DynamoDB connection failed:**
   ```bash
   # Restart Docker services
   docker-compose restart
   ```

3. **Module import errors:**
   ```bash
   # Ensure you're in the project root and run:
   go mod tidy
   ```

## Support

For questions and support:
- Check the documentation in `docs/`
- Review the code examples in `internal/`
- Ensure all dependencies are correctly installed