// API Service - React-ready API layer
class ApiService {
    constructor() {
        this.baseUrl = APP_CONFIG.API_BASE_URL;
        this.defaultUserId = APP_CONFIG.DEFAULT_USER_ID;
    }

    // Generic request method
    async request(endpoint, options = {}) {
        const url = `${this.baseUrl}${endpoint}`;
        
        const config = {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        };

        try {
            console.log(`API Request: ${config.method || 'GET'} ${url}`);
            
            const response = await fetch(url, config);
            
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }

            const data = await response.json();
            console.log('API Response:', data);
            
            return {
                success: true,
                data,
                status: response.status
            };
        } catch (error) {
            console.error('API Error:', error);
            return {
                success: false,
                error: error.message,
                status: error.status || 500
            };
        }
    }

    // Content API methods
    async getContent(contentId, userId = this.defaultUserId) {
        return this.request(`/content/${contentId}?user_id=${userId}`);
    }

    async listContent(userId = this.defaultUserId) {
        return this.request(`/content?user_id=${userId}`);
    }

    async createContent(contentData, userId = this.defaultUserId) {
        return this.request(`/content?user_id=${userId}`, {
            method: 'POST',
            body: JSON.stringify(contentData)
        });
    }

    async updateContent(contentId, contentData, userId = this.defaultUserId) {
        return this.request(`/content/${contentId}?user_id=${userId}`, {
            method: 'PUT',
            body: JSON.stringify(contentData)
        });
    }

    async deleteContent(contentId, userId = this.defaultUserId) {
        return this.request(`/content/${contentId}?user_id=${userId}`, {
            method: 'DELETE'
        });
    }

    async searchContent(query, userId = this.defaultUserId) {
        return this.request(`/content/search?user_id=${userId}`, {
            method: 'POST',
            body: JSON.stringify({ query })
        });
    }

    // Revision API methods
    async getDueRevisions(userId = this.defaultUserId) {
        return this.request(`/revisions/due?user_id=${userId}`);
    }

    async completeRevision(revisionId, userId = this.defaultUserId) {
        return this.request(`/revisions/${revisionId}/complete?user_id=${userId}`, {
            method: 'POST'
        });
    }

    // Analytics API methods
    async getProgress(userId = this.defaultUserId) {
        return this.request(`/analytics/progress?user_id=${userId}`);
    }

    async getRetentionMetrics(userId = this.defaultUserId) {
        return this.request(`/analytics/retention?user_id=${userId}`);
    }

    // File upload method (for future use)
    async uploadFile(file, userId = this.defaultUserId) {
        const formData = new FormData();
        formData.append('file', file);
        formData.append('user_id', userId);

        return this.request('/content/upload', {
            method: 'POST',
            headers: {}, // Remove Content-Type to let browser set it for FormData
            body: formData
        });
    }

    // Batch operations
    async batchCreateContent(contentArray, userId = this.defaultUserId) {
        return this.request(`/content/batch?user_id=${userId}`, {
            method: 'POST',
            body: JSON.stringify({ content: contentArray })
        });
    }

    async batchDeleteContent(contentIds, userId = this.defaultUserId) {
        return this.request(`/content/batch?user_id=${userId}`, {
            method: 'DELETE',
            body: JSON.stringify({ ids: contentIds })
        });
    }
}

// Create global instance
const API = new ApiService();

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = ApiService;
}