// Constants - React-ready constants and configuration
const APP_CONFIG = {
    API_BASE_URL: 'http://localhost:8080/api/v1',
    DEFAULT_USER_ID: 'user_123',
    AUTO_SAVE_INTERVAL: 30000, // 30 seconds
    STORAGE_KEYS: {
        DRAFT: 'content_draft',
        PREFERENCES: 'user_preferences',
        RECENT_CONTENT: 'recent_content'
    }
};

const CONTENT_TYPES = {
    NOTE: 'note',
    ARTICLE: 'article', 
    REFERENCE: 'reference',
    SNIPPET: 'snippet'
};

const CONTENT_TYPE_CONFIG = {
    [CONTENT_TYPES.NOTE]: {
        name: 'Quick Note',
        icon: '📝',
        description: 'Short thoughts, reminders, or key points',
        minHeight: '200px',
        maxWords: 500,
        features: ['basic_formatting', 'tags', 'priority']
    },
    [CONTENT_TYPES.ARTICLE]: {
        name: 'Article/Document',
        icon: '📄',
        description: 'Long-form content with rich formatting',
        minHeight: '400px',
        maxWords: null,
        features: ['rich_formatting', 'headings', 'lists', 'links', 'tags', 'toc']
    },
    [CONTENT_TYPES.REFERENCE]: {
        name: 'Reference Material',
        icon: '📚',
        description: 'Structured information for study',
        minHeight: '300px',
        maxWords: null,
        features: ['structured_formatting', 'definitions', 'examples', 'tags', 'difficulty']
    },
    [CONTENT_TYPES.SNIPPET]: {
        name: 'Code/Snippet',
        icon: '💻',
        description: 'Code examples or technical notes',
        minHeight: '250px',
        maxWords: null,
        features: ['code_highlighting', 'language_detection', 'tags', 'execution']
    }
};

const PRIORITY_LEVELS = {
    LOW: 'low',
    NORMAL: 'normal',
    HIGH: 'high'
};

const CATEGORIES = [
    { value: '', label: 'Select category...' },
    { value: 'personal', label: 'Personal Notes' },
    { value: 'learning', label: 'Learning Material' },
    { value: 'work', label: 'Work Related' },
    { value: 'reference', label: 'Reference' },
    { value: 'project', label: 'Project Notes' },
    { value: 'research', label: 'Research' },
    { value: 'science', label: 'Science' },
    { value: 'technology', label: 'Technology' },
    { value: 'mathematics', label: 'Mathematics' },
    { value: 'history', label: 'History' },
    { value: 'language', label: 'Language & Literature' },
    { value: 'business', label: 'Business & Finance' },
    { value: 'health', label: 'Health & Wellness' },
    { value: 'arts', label: 'Arts & Culture' },
    { value: 'other', label: 'Other' }
];

const UI_STATES = {
    LOADING: 'loading',
    IDLE: 'idle',
    SAVING: 'saving',
    ERROR: 'error',
    SUCCESS: 'success'
};

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
        APP_CONFIG,
        CONTENT_TYPES,
        CONTENT_TYPE_CONFIG,
        PRIORITY_LEVELS,
        CATEGORIES,
        UI_STATES
    };
}