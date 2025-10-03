// Main App - React-ready application entry point
class App {
    constructor() {
        this.isInitialized = false;
        this.components = {};
    }

    // Initialize the application
    async init() {
        if (this.isInitialized) return;

        try {
            console.log('Initializing AI Learning Agent...');
            
            // Check browser compatibility
            this.checkBrowserCompatibility();
            
            // Initialize core services
            this.initializeServices();
            
            // Initialize components based on current page
            await this.initializeComponents();
            
            // Set up global event handlers
            this.setupGlobalEvents();
            
            // Initialize router
            AppRouter.init();
            
            this.isInitialized = true;
            console.log('AI Learning Agent initialized successfully');
            
        } catch (error) {
            console.error('App initialization failed:', error);
            Utils.showNotification('Application failed to initialize', 'error');
        }
    }

    // Check browser compatibility
    checkBrowserCompatibility() {
        const requiredFeatures = [
            'fetch',
            'localStorage',
            'Promise',
            'URLSearchParams'
        ];

        const missingFeatures = requiredFeatures.filter(feature => {
            return typeof window[feature] === 'undefined';
        });

        if (missingFeatures.length > 0) {
            const message = `Your browser is missing required features: ${missingFeatures.join(', ')}`;
            throw new Error(message);
        }
    }

    // Initialize core services
    initializeServices() {
        // Storage service is already initialized globally
        
        // API service is already initialized globally
        
        // Check storage availability
        if (!Storage.isStorageAvailable()) {
            console.warn('Local storage is not available. Some features may not work properly.');
        }
        
        // Set up error handling
        window.addEventListener('error', (event) => {
            console.error('Global error:', event.error);
            Utils.handleError(event.error, 'Application');
        });

        // Set up unhandled promise rejection handling
        window.addEventListener('unhandledrejection', (event) => {
            console.error('Unhandled promise rejection:', event.reason);
            Utils.handleError(event.reason, 'Promise');
            event.preventDefault();
        });
    }

    // Initialize components based on current page
    async initializeComponents() {
        const currentPath = window.location.pathname;
        
        if (currentPath.includes('edit') || currentPath.includes('edit.html')) {
            // Initialize edit page components
            await this.initializeEditPage();
        } else {
            // Initialize dashboard components
            await this.initializeDashboard();
        }
    }

    // Initialize edit page components
    async initializeEditPage() {
        try {
            // Initialize content editor
            if (typeof ContentEditor !== 'undefined') {
                await ContentEditor.init();
                this.components.contentEditor = ContentEditor;
            }

            // Initialize editor actions
            if (typeof EditorActions !== 'undefined') {
                EditorActions.init();
                this.components.editorActions = EditorActions;
            }

            console.log('Edit page components initialized');
        } catch (error) {
            console.error('Edit page initialization failed:', error);
            throw error;
        }
    }

    // Initialize dashboard components
    async initializeDashboard() {
        try {
            // Initialize dashboard-specific functionality
            if (typeof loadDashboardData !== 'undefined') {
                await loadDashboardData();
            }

            if (typeof loadContentLibrary !== 'undefined') {
                await loadContentLibrary();
            }

            console.log('Dashboard components initialized');
        } catch (error) {
            console.error('Dashboard initialization failed:', error);
            throw error;
        }
    }

    // Set up global event handlers
    setupGlobalEvents() {
        // Keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            // Global shortcuts (Ctrl/Cmd + key)
            if (e.ctrlKey || e.metaKey) {
                switch (e.key.toLowerCase()) {
                    case 'k':
                        e.preventDefault();
                        this.openCommandPalette();
                        break;
                    case '/':
                        e.preventDefault();
                        this.openSearch();
                        break;
                    case 'n':
                        e.preventDefault();
                        this.createNewContent();
                        break;
                }
            }

            // Escape key handling
            if (e.key === 'Escape') {
                this.handleEscapeKey();
            }
        });

        // Handle online/offline status
        window.addEventListener('online', () => {
            Utils.showNotification('Connection restored', 'success', 3000);
        });

        window.addEventListener('offline', () => {
            Utils.showNotification('Connection lost - working offline', 'warning', 5000);
        });

        // Handle visibility change (tab switching)
        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                this.handleAppPause();
            } else {
                this.handleAppResume();
            }
        });
    }

    // Command palette functionality
    openCommandPalette() {
        // TODO: Implement command palette
        console.log('Command palette not yet implemented');
        Utils.showNotification('Command palette coming soon!', 'info');
    }

    // Global search functionality
    openSearch() {
        // TODO: Implement global search
        console.log('Global search not yet implemented');
        Utils.showNotification('Global search coming soon!', 'info');
    }

    // Create new content shortcut
    createNewContent() {
        if (AppRouter.isCurrentRoute('/edit')) {
            // Already on edit page, just clear the form
            if (ContentEditor.state.ui.hasChanges) {
                if (confirm('Discard current changes and create new content?')) {
                    window.location.href = '/edit.html';
                }
            } else {
                window.location.href = '/edit.html';
            }
        } else {
            AppRouter.navigate('/edit');
        }
    }

    // Handle escape key
    handleEscapeKey() {
        // Close any open modals
        const modals = Utils.querySelectorAll('.modal.active');
        modals.forEach(modal => {
            modal.classList.remove('active');
        });

        // Close any open dropdowns
        const dropdowns = Utils.querySelectorAll('.dropdown.open');
        dropdowns.forEach(dropdown => {
            dropdown.classList.remove('open');
        });
    }

    // Handle app pause (tab hidden)
    handleAppPause() {
        // Save draft if on edit page
        if (ContentEditor && ContentEditor.state.ui.hasChanges) {
            ContentEditor.saveDraft();
        }
    }

    // Handle app resume (tab visible)
    handleAppResume() {
        // Refresh data if needed
        const lastActivity = Storage.getSession('lastActivity', 0);
        const fiveMinutesAgo = Date.now() - 5 * 60 * 1000;
        
        if (lastActivity < fiveMinutesAgo) {
            // Refresh data if it's been more than 5 minutes
            this.refreshAppData();
        }
        
        Storage.setSession('lastActivity', Date.now());
    }

    // Refresh app data
    async refreshAppData() {
        try {
            if (AppRouter.isCurrentRoute('/')) {
                // Refresh dashboard
                if (typeof updateDashboardStats !== 'undefined') {
                    await updateDashboardStats();
                }
                if (typeof loadContentLibrary !== 'undefined') {
                    await loadContentLibrary();
                }
            }
        } catch (error) {
            console.error('Data refresh failed:', error);
        }
    }

    // Get app info
    getAppInfo() {
        return {
            version: '2.0.0',
            initialized: this.isInitialized,
            currentRoute: AppRouter.getCurrentRoute(),
            components: Object.keys(this.components),
            storageSize: Storage.getStorageSize(),
            preferences: Storage.getPreferences()
        };
    }

    // Update app preferences
    updatePreferences(preferences) {
        const updated = Storage.setPreferences(preferences);
        if (updated) {
            Utils.showNotification('Preferences updated', 'success');
            this.applyPreferences();
        }
        return updated;
    }

    // Apply current preferences
    applyPreferences() {
        const preferences = Storage.getPreferences();
        
        // Apply theme
        if (preferences.theme) {
            document.body.setAttribute('data-theme', preferences.theme);
        }
        
        // Apply other preferences as needed
    }

    // Export app data
    async exportAppData() {
        try {
            const exportData = Storage.exportData();
            
            // Create and download file
            const blob = new Blob([JSON.stringify(exportData, null, 2)], {
                type: 'application/json'
            });
            
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = `learning-agent-backup-${new Date().toISOString().split('T')[0]}.json`;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            URL.revokeObjectURL(url);
            
            Utils.showNotification('Data exported successfully', 'success');
        } catch (error) {
            Utils.handleError(error, 'Data export');
        }
    }

    // Import app data
    async importAppData(file) {
        try {
            const text = await file.text();
            const importData = JSON.parse(text);
            
            const result = Storage.importData(importData);
            
            if (result.success) {
                Utils.showNotification('Data imported successfully. Please refresh the page.', 'success');
                setTimeout(() => {
                    window.location.reload();
                }, 2000);
            } else {
                throw new Error(result.error);
            }
        } catch (error) {
            Utils.handleError(error, 'Data import');
        }
    }

    // Cleanup on app destroy
    destroy() {
        // Cleanup components
        Object.values(this.components).forEach(component => {
            if (component.destroy && typeof component.destroy === 'function') {
                component.destroy();
            }
        });

        this.isInitialized = false;
    }
}

// Create and initialize global app instance
const app = new App();

// Initialize when DOM is ready
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => {
        app.init();
    });
} else {
    app.init();
}

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = App;
}