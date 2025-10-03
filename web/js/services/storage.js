// Storage Service - React-ready local storage management
class StorageService {
    constructor() {
        this.prefix = 'learning_agent_';
    }

    // Get storage key with prefix
    getKey(key) {
        return `${this.prefix}${key}`;
    }

    // Generic storage methods
    get(key, defaultValue = null) {
        try {
            const item = localStorage.getItem(this.getKey(key));
            return item ? JSON.parse(item) : defaultValue;
        } catch (error) {
            console.error('Storage get error:', error);
            return defaultValue;
        }
    }

    set(key, value) {
        try {
            localStorage.setItem(this.getKey(key), JSON.stringify(value));
            return true;
        } catch (error) {
            console.error('Storage set error:', error);
            return false;
        }
    }

    remove(key) {
        try {
            localStorage.removeItem(this.getKey(key));
            return true;
        } catch (error) {
            console.error('Storage remove error:', error);
            return false;
        }
    }

    clear() {
        try {
            const keys = Object.keys(localStorage).filter(key => 
                key.startsWith(this.prefix)
            );
            keys.forEach(key => localStorage.removeItem(key));
            return true;
        } catch (error) {
            console.error('Storage clear error:', error);
            return false;
        }
    }

    // Content draft management
    saveDraft(contentData) {
        const draft = {
            ...contentData,
            timestamp: Date.now(),
            id: contentData.id || 'new'
        };
        return this.set(APP_CONFIG.STORAGE_KEYS.DRAFT, draft);
    }

    getDraft() {
        const draft = this.get(APP_CONFIG.STORAGE_KEYS.DRAFT);
        if (!draft) return null;

        // Check if draft is older than 24 hours
        const ageHours = (Date.now() - draft.timestamp) / (1000 * 60 * 60);
        if (ageHours > 24) {
            this.clearDraft();
            return null;
        }

        return draft;
    }

    clearDraft() {
        return this.remove(APP_CONFIG.STORAGE_KEYS.DRAFT);
    }

    hasDraft() {
        return this.getDraft() !== null;
    }

    // User preferences
    getPreferences() {
        return this.get(APP_CONFIG.STORAGE_KEYS.PREFERENCES, {
            theme: 'light',
            autoSave: true,
            defaultContentType: CONTENT_TYPES.NOTE,
            defaultCategory: '',
            editorToolbar: true,
            wordCountVisible: true
        });
    }

    setPreferences(preferences) {
        const current = this.getPreferences();
        const updated = { ...current, ...preferences };
        return this.set(APP_CONFIG.STORAGE_KEYS.PREFERENCES, updated);
    }

    getPreference(key, defaultValue = null) {
        const preferences = this.getPreferences();
        return preferences[key] !== undefined ? preferences[key] : defaultValue;
    }

    setPreference(key, value) {
        const preferences = this.getPreferences();
        preferences[key] = value;
        return this.setPreferences(preferences);
    }

    // Recent content tracking
    addRecentContent(contentId, title, timestamp = Date.now()) {
        const recent = this.getRecentContent();
        const newItem = { id: contentId, title, timestamp };
        
        // Remove existing entry if it exists
        const filtered = recent.filter(item => item.id !== contentId);
        
        // Add to beginning and limit to 10 items
        const updated = [newItem, ...filtered].slice(0, 10);
        
        return this.set(APP_CONFIG.STORAGE_KEYS.RECENT_CONTENT, updated);
    }

    getRecentContent() {
        return this.get(APP_CONFIG.STORAGE_KEYS.RECENT_CONTENT, []);
    }

    clearRecentContent() {
        return this.remove(APP_CONFIG.STORAGE_KEYS.RECENT_CONTENT);
    }

    // Session management
    setSession(key, value) {
        try {
            sessionStorage.setItem(this.getKey(key), JSON.stringify(value));
            return true;
        } catch (error) {
            console.error('Session storage error:', error);
            return false;
        }
    }

    getSession(key, defaultValue = null) {
        try {
            const item = sessionStorage.getItem(this.getKey(key));
            return item ? JSON.parse(item) : defaultValue;
        } catch (error) {
            console.error('Session storage error:', error);
            return defaultValue;
        }
    }

    removeSession(key) {
        try {
            sessionStorage.removeItem(this.getKey(key));
            return true;
        } catch (error) {
            console.error('Session storage error:', error);
            return false;
        }
    }

    // Export/Import functionality
    exportData() {
        const data = {};
        
        // Get all app data from localStorage
        Object.keys(localStorage).forEach(key => {
            if (key.startsWith(this.prefix)) {
                const cleanKey = key.replace(this.prefix, '');
                try {
                    data[cleanKey] = JSON.parse(localStorage.getItem(key));
                } catch (error) {
                    data[cleanKey] = localStorage.getItem(key);
                }
            }
        });

        return {
            data,
            timestamp: Date.now(),
            version: '1.0'
        };
    }

    importData(exportedData) {
        try {
            if (!exportedData || !exportedData.data) {
                throw new Error('Invalid export data format');
            }

            // Clear existing data
            this.clear();

            // Import new data
            Object.entries(exportedData.data).forEach(([key, value]) => {
                this.set(key, value);
            });

            return { success: true };
        } catch (error) {
            console.error('Import error:', error);
            return { success: false, error: error.message };
        }
    }

    // Utility methods
    getStorageSize() {
        let total = 0;
        Object.keys(localStorage).forEach(key => {
            if (key.startsWith(this.prefix)) {
                total += localStorage.getItem(key).length;
            }
        });
        return total;
    }

    isStorageAvailable() {
        try {
            const testKey = this.getKey('test');
            localStorage.setItem(testKey, 'test');
            localStorage.removeItem(testKey);
            return true;
        } catch (error) {
            return false;
        }
    }
}

// Create global instance
const Storage = new StorageService();

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = StorageService;
}