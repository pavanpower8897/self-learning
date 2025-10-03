// App Router Component - React-ready navigation
class AppRouterComponent {
    constructor() {
        this.routes = {
            '/': '/index.html',
            '/edit': '/edit.html',
            '/dashboard': '/index.html'
        };
        
        this.currentPath = window.location.pathname;
    }

    // Navigate to a route
    navigate(path, params = {}) {
        try {
            // Handle different path formats
            if (path.startsWith('/')) {
                this.navigateToPath(path, params);
            } else if (path === 'back') {
                window.history.back();
            } else if (path === 'forward') {
                window.history.forward();
            } else {
                // Assume it's a relative path
                this.navigateToPath(`/${path}`, params);
            }
        } catch (error) {
            console.error('Navigation error:', error);
            Utils.showNotification('Navigation failed', 'error');
        }
    }

    // Navigate to a specific path
    navigateToPath(path, params = {}) {
        let targetUrl = this.routes[path] || path;
        
        // Add base path if needed
        if (!targetUrl.startsWith('http') && !targetUrl.startsWith('/')) {
            targetUrl = `/${targetUrl}`;
        }

        // Add query parameters
        const queryParams = new URLSearchParams();
        Object.entries(params).forEach(([key, value]) => {
            if (value !== null && value !== undefined) {
                queryParams.set(key, value.toString());
            }
        });

        const queryString = queryParams.toString();
        if (queryString) {
            targetUrl += `?${queryString}`;
        }

        // Navigate
        if (path === window.location.pathname) {
            // Same page, just update params
            window.history.replaceState({}, '', targetUrl);
            this.handleRouteChange();
        } else {
            window.location.href = targetUrl;
        }
    }

    // Open edit page for content
    editContent(contentId = null) {
        const params = {};
        if (contentId) {
            params.id = contentId;
            params.mode = 'edit';
        } else {
            params.mode = 'create';
        }
        
        this.navigate('/edit', params);
    }

    // Create new content
    createContent(contentType = CONTENT_TYPES.NOTE) {
        this.navigate('/edit', { 
            mode: 'create',
            type: contentType
        });
    }

    // View content (modal or separate page)
    viewContent(contentId, inModal = true) {
        if (inModal) {
            // Open in modal (handled by existing code)
            if (window.viewContent) {
                window.viewContent(contentId);
            }
        } else {
            // Navigate to dedicated view page
            this.navigate('/view', { id: contentId });
        }
    }

    // Handle browser back/forward buttons
    handleRouteChange() {
        const currentPath = window.location.pathname;
        const currentParams = new URLSearchParams(window.location.search);
        
        // Update current path
        this.currentPath = currentPath;
        
        // Handle route-specific logic
        if (currentPath.includes('edit')) {
            this.handleEditRoute(currentParams);
        } else if (currentPath === '/' || currentPath.includes('index')) {
            this.handleDashboardRoute(currentParams);
        }
    }

    // Handle edit route
    handleEditRoute(params) {
        const contentId = params.get('id');
        const mode = params.get('mode');
        
        // Initialize editor if not already done
        if (window.ContentEditor && !ContentEditor.isInitialized) {
            ContentEditor.init();
        }
    }

    // Handle dashboard route
    handleDashboardRoute(params) {
        // Refresh dashboard data if needed
        if (window.loadDashboardData) {
            window.loadDashboardData();
        }
    }

    // Confirm navigation if there are unsaved changes
    confirmNavigation(message = 'You have unsaved changes. Are you sure you want to leave?') {
        // Check for unsaved changes
        if (window.ContentEditor && ContentEditor.state.ui.hasChanges) {
            return confirm(message);
        }
        return true;
    }

    // Safe navigation with confirmation
    safeNavigate(path, params = {}) {
        if (this.confirmNavigation()) {
            this.navigate(path, params);
        }
    }

    // Get current route info
    getCurrentRoute() {
        return {
            path: this.currentPath,
            params: Object.fromEntries(new URLSearchParams(window.location.search))
        };
    }

    // Check if we're on a specific route
    isCurrentRoute(path) {
        return this.currentPath === path || 
               this.currentPath.includes(path.replace('/', ''));
    }

    // URL utilities
    getQueryParam(key, defaultValue = null) {
        const params = new URLSearchParams(window.location.search);
        return params.get(key) || defaultValue;
    }

    setQueryParam(key, value) {
        const url = new URL(window.location.href);
        if (value !== null && value !== undefined) {
            url.searchParams.set(key, value);
        } else {
            url.searchParams.delete(key);
        }
        window.history.replaceState({}, '', url.toString());
    }

    removeQueryParam(key) {
        this.setQueryParam(key, null);
    }

    // Initialize router
    init() {
        // Handle browser navigation
        window.addEventListener('popstate', () => {
            this.handleRouteChange();
        });

        // Handle initial page load
        this.handleRouteChange();

        // Intercept form submissions and links for SPA-like behavior
        this.interceptNavigation();
    }

    // Intercept navigation for SPA-like behavior
    interceptNavigation() {
        // Intercept clicks on internal links
        document.addEventListener('click', (e) => {
            const link = e.target.closest('a');
            if (!link) return;
            
            const href = link.getAttribute('href');
            if (!href || href.startsWith('http') || href.startsWith('mailto:')) {
                return; // External link or special protocol
            }
            
            // Check if it's an internal navigation
            if (href.startsWith('/') || href.startsWith('./') || !href.includes('://')) {
                e.preventDefault();
                this.navigate(href);
            }
        });

        // Intercept form submissions if needed
        document.addEventListener('submit', (e) => {
            const form = e.target;
            const action = form.getAttribute('action');
            const method = form.getAttribute('method');
            
            // Only intercept GET forms for navigation
            if (method && method.toLowerCase() !== 'get') {
                return;
            }
            
            if (action && !action.startsWith('http')) {
                e.preventDefault();
                
                const formData = new FormData(form);
                const params = Object.fromEntries(formData.entries());
                this.navigate(action, params);
            }
        });
    }

    // Deep linking support
    generateShareUrl(contentId, options = {}) {
        const baseUrl = window.location.origin;
        const params = new URLSearchParams();
        
        params.set('id', contentId);
        
        if (options.mode) params.set('mode', options.mode);
        if (options.highlight) params.set('highlight', options.highlight);
        if (options.section) params.set('section', options.section);
        
        return `${baseUrl}/edit?${params.toString()}`;
    }

    // Breadcrumb generation
    generateBreadcrumbs() {
        const route = this.getCurrentRoute();
        const breadcrumbs = [];
        
        // Always start with dashboard
        breadcrumbs.push({
            label: 'Dashboard',
            path: '/',
            current: route.path === '/'
        });
        
        // Add current page
        if (route.path.includes('edit')) {
            const contentId = route.params.id;
            breadcrumbs.push({
                label: contentId ? 'Edit Content' : 'New Content',
                path: `/edit${contentId ? `?id=${contentId}` : ''}`,
                current: true
            });
        }
        
        return breadcrumbs;
    }

    // History management
    pushState(path, params = {}) {
        const url = this.buildUrl(path, params);
        window.history.pushState({}, '', url);
        this.handleRouteChange();
    }

    replaceState(path, params = {}) {
        const url = this.buildUrl(path, params);
        window.history.replaceState({}, '', url);
        this.handleRouteChange();
    }

    // Build URL with parameters
    buildUrl(path, params = {}) {
        let url = path;
        
        const queryParams = new URLSearchParams();
        Object.entries(params).forEach(([key, value]) => {
            if (value !== null && value !== undefined) {
                queryParams.set(key, value.toString());
            }
        });
        
        const queryString = queryParams.toString();
        if (queryString) {
            url += `?${queryString}`;
        }
        
        return url;
    }
}

// Create global instance
const AppRouter = new AppRouterComponent();

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = AppRouterComponent;
}