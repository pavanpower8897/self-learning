# How to Create Categories in Your AI Learning Agent

Your AI-Powered Personal Learning Agent now has a comprehensive category management system that allows you to organize your learning content effectively. Here's everything you need to know about creating and managing categories.

## Overview

The category system supports:
- **System Categories**: Pre-defined categories with automatic content classification
- **Custom Categories**: User-created categories for personalized organization
- **Category Statistics**: Track content count, word count, and activity per category
- **Content Filtering**: View content by specific categories

## System Architecture

### Models
- `Category`: Basic category information (ID, name, description, color, icon)
- `CategoryStats`: Statistics for each category (content count, total words, last updated)
- `UserCategory`: User-specific category storage in DynamoDB

### Services
- `CategoryService`: Business logic for category management
- `CategoryRepository`: Data persistence layer for DynamoDB operations

### API Endpoints
- `GET /api/v1/categories` - List all available categories
- `POST /api/v1/categories` - Create a new custom category
- `GET /api/v1/categories/stats` - Get category statistics
- `GET /api/v1/categories/:category/content` - Get content by category

## Methods to Create Categories

### 1. Using Predefined System Categories

The system comes with 15 built-in categories that are automatically available:

```javascript
const systemCategories = [
    'personal', 'learning', 'work', 'reference', 'project', 'research',
    'science', 'technology', 'mathematics', 'history', 'language', 
    'business', 'health', 'arts', 'other'
]
```

**When creating content, simply specify one of these categories:**

```bash
curl -X POST http://localhost:8080/api/v1/content \\
  -H "Content-Type: application/json" \\
  -d '{
    "title": "Machine Learning Basics",
    "content": "Machine learning is a subset of artificial intelligence...",
    "category": "technology",  # <- Use system category
    "tags": ["AI", "ML", "fundamentals"]
  }'
```

### 2. Automatic Category Assignment

The system includes intelligent category detection based on content analysis:

```go
// Example: Content about "neural networks" will automatically be categorized as "technology"
// Content about "World War II" will be categorized as "history"
```

**Keywords trigger automatic categorization:**
- **Science**: "research", "experiment", "hypothesis", "theory"
- **Technology**: "programming", "software", "AI", "database"
- **Mathematics**: "equation", "formula", "theorem", "statistics"
- **Business**: "management", "strategy", "marketing", "finance"

### 3. Creating Custom Categories via API

**Create a new custom category:**

```bash
curl -X POST http://localhost:8080/api/v1/categories \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Photography",
    "description": "Photography techniques and equipment",
    "color": "#ff6b35",
    "icon": "📸"
  }'
```

**Response:**
```json
{
  "message": "Category created successfully",
  "category": {
    "id": "photography",
    "name": "Photography",
    "description": "Photography techniques and equipment",
    "color": "#ff6b35",
    "icon": "📸",
    "is_system": false,
    "created_at": "2026-01-12T10:30:00Z"
  }
}
```

### 4. Using the Web Interface

The web interface (`/web/edit.html`) provides a dropdown with all available categories:

```html
<select id="category" name="category" class="form-select">
    <option value="">Select category...</option>
    <option value="personal">Personal Notes</option>
    <option value="learning">Learning Material</option>
    <!-- ... more system categories -->
    <option value="photography">Photography</option> <!-- Custom category -->
</select>
```

## API Usage Examples

### Get All Categories
```bash
curl http://localhost:8080/api/v1/categories?user_id=user_123
```

### Get Category Statistics
```bash
curl http://localhost:8080/api/v1/categories/stats?user_id=user_123
```

**Response:**
```json
{
  "category_stats": [
    {
      "category": {
        "id": "technology",
        "name": "Technology",
        "color": "#22c55e"
      },
      "content_count": 15,
      "total_words": 12500,
      "last_updated": "2026-01-12T09:15:00Z"
    }
  ]
}
```

### Get Content by Category
```bash
curl http://localhost:8080/api/v1/categories/technology/content?user_id=user_123
```

## Frontend Integration

### Update Category Dropdown
The frontend categories are defined in `/web/js/utils/constants.js`:

```javascript
const CATEGORIES = [
    { value: 'technology', label: 'Technology' },
    { value: 'science', label: 'Science' },
    // Add your custom categories here
];
```

### Dynamic Category Loading
For dynamic category loading from the API:

```javascript
// Load categories from API
async function loadCategories() {
    try {
        const response = await API.request('/categories');
        const categories = response.categories;
        
        // Populate dropdown
        const categorySelect = document.getElementById('category');
        categories.forEach(cat => {
            const option = new Option(cat.name, cat.id);
            categorySelect.add(option);
        });
    } catch (error) {
        console.error('Failed to load categories:', error);
    }
}
```

## Database Storage

Categories are stored in DynamoDB using the single-table design pattern:

```
PK: USER_CATEGORY#user_123
SK: USER_CATEGORY#photography
entity_type: USER_CATEGORY
category: {
  id: "photography",
  name: "Photography", 
  description: "Photography techniques and equipment",
  color: "#ff6b35",
  is_system: false
}
```

## Best Practices

### 1. Category Naming
- Use clear, descriptive names
- Keep names concise (2-3 words max)
- Use consistent capitalization

### 2. Color Coding
- Use distinct colors for easy visual identification
- Consider accessibility (color contrast)
- Use hex color codes for consistency

### 3. Category Organization
- Start with system categories
- Create custom categories only when needed
- Group related content logically

### 4. Content Assignment
- Be consistent with category assignment
- Use tags for more granular organization
- Let automatic categorization handle obvious cases

## Testing the Category System

### 1. Start the Application
```bash
cd /path/to/self-learning-agent
docker-compose up -d
go run cmd/api/main.go
```

### 2. Test Category Creation
```bash
# Create a custom category
curl -X POST http://localhost:8080/api/v1/categories \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Cooking",
    "description": "Recipes and cooking techniques",
    "color": "#f97316",
    "icon": "🍳"
  }'

# List all categories
curl http://localhost:8080/api/v1/categories

# Create content with the new category
curl -X POST http://localhost:8080/api/v1/content \\
  -H "Content-Type: application/json" \\
  -d '{
    "title": "Perfect Pasta Recipe",
    "content": "Here is how to make perfect pasta...",
    "category": "cooking"
  }'
```

### 3. Verify Category Statistics
```bash
curl http://localhost:8080/api/v1/categories/stats
```

## Troubleshooting

### Common Issues

1. **Category not found error**: Ensure the category ID matches exactly
2. **Permission denied**: Verify user authentication (currently uses user_123 for testing)
3. **Category already exists**: Use PUT to update existing categories
4. **Invalid color format**: Use valid hex color codes (#rrggbb)

### Debugging

Check application logs for detailed error messages:
```bash
tail -f server.log
```

## Future Enhancements

The category system is designed to be extensible. Potential future features include:

- **Category hierarchies** (parent/child relationships)
- **Category permissions** (shared vs private categories)
- **Category templates** (predefined category sets for different domains)
- **Smart category suggestions** based on content analysis
- **Category analytics** (trending categories, usage patterns)

This comprehensive category system provides a solid foundation for organizing your learning content and can grow with your needs as the application evolves.