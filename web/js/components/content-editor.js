// Content Editor Component - React-ready editor with rich functionality
class ContentEditorComponent {
    constructor() {
        this.state = {
            content: {
                id: null,
                title: '',
                body: '',
                category: '',
                tags: [],
                contentType: CONTENT_TYPES.NOTE,
                priority: PRIORITY_LEVELS.NORMAL
            },
            ui: {
                status: UI_STATES.IDLE,
                autoSaving: false,
                hasChanges: false,
                wordCount: 0,
                charCount: 0,
                readingTime: 0
            },
            validation: {
                errors: {},
                isValid: true
            }
        };

        this.autoSaveTimer = null;
        this.contentElements = {};
        this.isInitialized = false;
    }

    // Initialize the editor
    async init() {
        if (this.isInitialized) return;

        try {
            this.bindElements();
            this.bindEvents();
            this.loadFromUrl();
            this.setupAutoSave();
            this.checkForDraft();
            
            this.isInitialized = true;
            console.log('ContentEditor initialized');
        } catch (error) {
            Utils.handleError(error, 'ContentEditor initialization');
        }
    }

    // Bind DOM elements
    bindElements() {
        this.contentElements = {
            form: Utils.getElementById('content-editor-form'),
            title: Utils.getElementById('title'),
            content: Utils.getElementById('content'),
            category: Utils.getElementById('category'),
            tags: Utils.getElementById('tags'),
            priority: Utils.getElementById('priority'),
            tagsDisplay: Utils.getElementById('tags-display'),
            wordCount: Utils.getElementById('word-count'),
            charCount: Utils.getElementById('character-count'),
            readingTime: Utils.getElementById('reading-time'),
            modeIndicator: Utils.getElementById('edit-mode-indicator'),
            contentTypeInputs: Utils.querySelectorAll('input[name="contentType"]'),
            typeSpecificFields: Utils.getElementById('type-specific-fields')
        };
    }

    // Bind event listeners
    bindEvents() {
        // Form submission
        this.contentElements.form.addEventListener('submit', (e) => {
            e.preventDefault();
            this.saveContent();
        });

        // Content change tracking
        [this.contentElements.title, this.contentElements.content, this.contentElements.category, this.contentElements.tags]
            .forEach(element => {
                element.addEventListener('input', () => {
                    this.handleContentChange();
                    this.updateStats();
                    this.validateForm();
                });
            });

        // Content type change
        this.contentElements.contentTypeInputs.forEach(input => {
            input.addEventListener('change', () => {
                this.handleContentTypeChange(input.value);
            });
        });

        // Tags input special handling
        this.contentElements.tags.addEventListener('blur', () => {
            this.updateTagsDisplay();
        });

        this.contentElements.tags.addEventListener('keydown', (e) => {
            if (e.key === 'Enter') {
                e.preventDefault();
                this.updateTagsDisplay();
            }
        });

        // Auto-save on window beforeunload
        window.addEventListener('beforeunload', (e) => {
            if (this.state.ui.hasChanges) {
                const message = 'You have unsaved changes. Are you sure you want to leave?';
                e.returnValue = message;
                return message;
            }
        });

        // Keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            if (e.ctrlKey || e.metaKey) {
                switch (e.key) {
                    case 's':
                        e.preventDefault();
                        this.saveContent();
                        break;
                    case 'p':
                        e.preventDefault();
                        this.previewContent();
                        break;
                }
            }
        });
    }

    // Load content from URL parameters
    loadFromUrl() {
        const contentId = Utils.getQueryParam('id');
        const mode = Utils.getQueryParam('mode');

        if (contentId && contentId !== 'new') {
            this.loadContent(contentId);
        } else {
            this.setState({
                content: { ...this.state.content },
                ui: { ...this.state.ui, status: UI_STATES.IDLE }
            });
            this.updateModeIndicator('New Content');
        }
    }

    // Load existing content
    async loadContent(contentId) {
        try {
            this.setState({
                ui: { ...this.state.ui, status: UI_STATES.LOADING }
            });

            const result = await API.getContent(contentId);
            
            if (result.success && result.data.content) {
                const content = result.data.content;
                
                this.setState({
                    content: {
                        id: content.id,
                        title: content.title || '',
                        body: content.body || '',
                        category: content.category || '',
                        tags: content.tags || [],
                        contentType: content.content_type || CONTENT_TYPES.NOTE,
                        priority: content.priority || PRIORITY_LEVELS.NORMAL
                    },
                    ui: { ...this.state.ui, status: UI_STATES.IDLE, hasChanges: false }
                });

                this.populateForm();
                this.updateModeIndicator(`Edit: ${content.title}`);
                Storage.addRecentContent(content.id, content.title);
                
            } else {
                throw new Error(result.error || 'Content not found');
            }
        } catch (error) {
            Utils.handleError(error, 'Loading content');
            this.setState({
                ui: { ...this.state.ui, status: UI_STATES.ERROR }
            });
        }
    }

    // Populate form with loaded content
    populateForm() {
        const { content } = this.state;

        this.contentElements.title.value = content.title;
        this.contentElements.content.value = content.body;
        this.contentElements.category.value = content.category;
        this.contentElements.tags.value = Utils.formatTags(content.tags);
        this.contentElements.priority.value = content.priority;

        // Set content type
        const typeInput = Utils.querySelector(`input[name="contentType"][value="${content.contentType}"]`);
        if (typeInput) {
            typeInput.checked = true;
            this.handleContentTypeChange(content.contentType);
        }

        this.updateTagsDisplay();
        this.updateStats();
    }

    // Handle content changes
    handleContentChange() {
        this.setState({
            ui: { ...this.state.ui, hasChanges: true }
        });

        // Trigger auto-save
        if (Storage.getPreference('autoSave', true)) {
            this.scheduleAutoSave();
        }
    }

    // Handle content type change
    handleContentTypeChange(contentType) {
        this.setState({
            content: { ...this.state.content, contentType }
        });

        // Update UI based on content type
        this.updateContentTypeUI(contentType);
        this.handleContentChange();
    }

    // Update UI for content type
    updateContentTypeUI(contentType) {
        const config = CONTENT_TYPE_CONFIG[contentType];
        
        // Update textarea height
        this.contentElements.content.style.minHeight = config.minHeight;
        
        // Add content type class to form
        this.contentElements.form.className = 
            this.contentElements.form.className.replace(/content-type-\w+/g, '') + 
            ` content-type-${contentType}`;

        // Update type-specific fields
        this.renderTypeSpecificFields(contentType);
    }

    // Render content type specific fields
    renderTypeSpecificFields(contentType) {
        const container = this.contentElements.typeSpecificFields;
        container.innerHTML = '';

        const config = CONTENT_TYPE_CONFIG[contentType];
        
        if (contentType === CONTENT_TYPES.SNIPPET) {
            const languageField = Utils.createElement('div', { className: 'form-group' }, [
                Utils.createElement('label', { 
                    className: 'form-label', 
                    textContent: 'Programming Language' 
                }),
                Utils.createElement('select', { 
                    className: 'form-select',
                    id: 'programming-language'
                }, [
                    Utils.createElement('option', { value: '', textContent: 'Auto-detect' }),
                    Utils.createElement('option', { value: 'javascript', textContent: 'JavaScript' }),
                    Utils.createElement('option', { value: 'python', textContent: 'Python' }),
                    Utils.createElement('option', { value: 'go', textContent: 'Go' }),
                    Utils.createElement('option', { value: 'java', textContent: 'Java' }),
                    Utils.createElement('option', { value: 'html', textContent: 'HTML' }),
                    Utils.createElement('option', { value: 'css', textContent: 'CSS' })
                ])
            ]);
            container.appendChild(languageField);
        }

        if (contentType === CONTENT_TYPES.REFERENCE) {
            const difficultyField = Utils.createElement('div', { className: 'form-group' }, [
                Utils.createElement('label', { 
                    className: 'form-label', 
                    textContent: 'Difficulty Level' 
                }),
                Utils.createElement('select', { 
                    className: 'form-select',
                    id: 'difficulty-level'
                }, [
                    Utils.createElement('option', { value: 'beginner', textContent: 'Beginner' }),
                    Utils.createElement('option', { value: 'intermediate', textContent: 'Intermediate' }),
                    Utils.createElement('option', { value: 'advanced', textContent: 'Advanced' })
                ])
            ]);
            container.appendChild(difficultyField);
        }
    }

    // Update statistics
    updateStats() {
        const content = this.contentElements.content.value;
        const wordCount = Utils.countWords(content);
        const charCount = Utils.countCharacters(content);
        const readingTime = Utils.estimateReadingTime(wordCount);

        this.setState({
            ui: {
                ...this.state.ui,
                wordCount,
                charCount,
                readingTime
            }
        });

        // Update UI
        if (this.contentElements.wordCount) {
            this.contentElements.wordCount.textContent = `${wordCount} words`;
        }
        if (this.contentElements.charCount) {
            this.contentElements.charCount.textContent = `${charCount} characters`;
        }
        if (this.contentElements.readingTime) {
            this.contentElements.readingTime.textContent = `${readingTime} min read`;
        }
    }

    // Update tags display
    updateTagsDisplay() {
        const tagString = this.contentElements.tags.value;
        const tags = Utils.parseTags(tagString);
        
        this.setState({
            content: { ...this.state.content, tags }
        });

        const container = this.contentElements.tagsDisplay;
        container.innerHTML = '';

        tags.forEach((tag, index) => {
            const tagElement = Utils.createElement('span', { 
                className: 'tag tag-removable' 
            }, [
                tag,
                Utils.createElement('button', {
                    className: 'tag-remove',
                    textContent: '×',
                    onClick: () => this.removeTag(index)
                })
            ]);
            container.appendChild(tagElement);
        });
    }

    // Remove tag
    removeTag(index) {
        const tags = [...this.state.content.tags];
        tags.splice(index, 1);
        
        this.setState({
            content: { ...this.state.content, tags }
        });

        this.contentElements.tags.value = Utils.formatTags(tags);
        this.updateTagsDisplay();
        this.handleContentChange();
    }

    // Form validation
    validateForm() {
        const errors = {};
        
        // Title validation
        if (!this.contentElements.title.value.trim()) {
            errors.title = 'Title is required';
        }

        // Content validation
        if (!this.contentElements.content.value.trim()) {
            errors.content = 'Content is required';
        }

        const isValid = Object.keys(errors).length === 0;
        
        this.setState({
            validation: { errors, isValid }
        });

        return isValid;
    }

    // Save content
    async saveContent() {
        if (!this.validateForm()) {
            Utils.showNotification('Please fix the validation errors', 'error');
            return;
        }

        try {
            this.setState({
                ui: { ...this.state.ui, status: UI_STATES.SAVING }
            });

            const contentData = {
                title: this.contentElements.title.value.trim(),
                body: Utils.cleanText(this.contentElements.content.value),
                category: this.contentElements.category.value,
                tags: Utils.parseTags(this.contentElements.tags.value),
                content_type: this.state.content.contentType,
                priority: this.contentElements.priority.value
            };

            let result;
            if (this.state.content.id) {
                // Update existing content
                result = await API.updateContent(this.state.content.id, contentData);
            } else {
                // Create new content
                result = await API.createContent(contentData);
            }

            if (result.success) {
                const savedContent = result.data.content;
                
                this.setState({
                    content: { ...this.state.content, id: savedContent.id },
                    ui: { ...this.state.ui, status: UI_STATES.SUCCESS, hasChanges: false }
                });

                // Clear draft
                Storage.clearDraft();
                
                // Update URL
                Utils.updateQueryParam('id', savedContent.id);
                
                // Update mode indicator
                this.updateModeIndicator(`Edit: ${savedContent.title}`);
                
                // Add to recent content
                Storage.addRecentContent(savedContent.id, savedContent.title);
                
                Utils.showNotification('Content saved successfully!', 'success');
                
            } else {
                throw new Error(result.error || 'Failed to save content');
            }
        } catch (error) {
            Utils.handleError(error, 'Saving content');
            this.setState({
                ui: { ...this.state.ui, status: UI_STATES.ERROR }
            });
        }
    }

    // Save as draft
    saveDraft() {
        const draftData = {
            id: this.state.content.id,
            title: this.contentElements.title.value,
            body: this.contentElements.content.value,
            category: this.contentElements.category.value,
            tags: Utils.parseTags(this.contentElements.tags.value),
            contentType: this.state.content.contentType,
            priority: this.contentElements.priority.value
        };

        if (Storage.saveDraft(draftData)) {
            Utils.showNotification('Draft saved', 'info', 2000);
        }
    }

    // Check for existing draft
    checkForDraft() {
        const draft = Storage.getDraft();
        if (!draft) return;

        // Only show draft if we're creating new content
        if (this.state.content.id) return;

        const message = `You have a draft from ${Utils.formatDateTime(draft.timestamp)}. Would you like to restore it?`;
        
        if (confirm(message)) {
            this.restoreDraft(draft);
        } else {
            Storage.clearDraft();
        }
    }

    // Restore draft
    restoreDraft(draft) {
        this.setState({
            content: {
                id: draft.id === 'new' ? null : draft.id,
                title: draft.title || '',
                body: draft.body || '',
                category: draft.category || '',
                tags: draft.tags || [],
                contentType: draft.contentType || CONTENT_TYPES.NOTE,
                priority: draft.priority || PRIORITY_LEVELS.NORMAL
            },
            ui: { ...this.state.ui, hasChanges: true }
        });

        this.populateForm();
        Utils.showNotification('Draft restored', 'info');
    }

    // Auto-save functionality
    setupAutoSave() {
        if (!Storage.getPreference('autoSave', true)) return;

        // Auto-save every 30 seconds
        this.autoSaveTimer = setInterval(() => {
            if (this.state.ui.hasChanges && !this.state.ui.autoSaving) {
                this.performAutoSave();
            }
        }, APP_CONFIG.AUTO_SAVE_INTERVAL);
    }

    scheduleAutoSave() {
        // Debounced auto-save after 5 seconds of inactivity
        clearTimeout(this.debouncedAutoSave);
        this.debouncedAutoSave = setTimeout(() => {
            if (this.state.ui.hasChanges) {
                this.performAutoSave();
            }
        }, 5000);
    }

    async performAutoSave() {
        if (this.state.ui.autoSaving) return;

        this.setState({
            ui: { ...this.state.ui, autoSaving: true }
        });

        this.saveDraft();

        setTimeout(() => {
            this.setState({
                ui: { ...this.state.ui, autoSaving: false }
            });
        }, 1000);
    }

    // Preview functionality
    async previewContent() {
        const title = this.contentElements.title.value || 'Untitled';
        const body = this.contentElements.content.value;

        if (!body.trim()) {
            Utils.showNotification('Nothing to preview', 'info');
            return;
        }

        const previewModal = Utils.getElementById('preview-modal');
        const previewTitle = Utils.getElementById('preview-title');
        const previewContent = Utils.getElementById('preview-content');

        previewTitle.textContent = title;
        
        // Simple markdown-like processing
        const processedContent = this.processContentForPreview(body);
        previewContent.innerHTML = processedContent;

        previewModal.classList.add('active');
    }

    // Process content for preview (basic markdown)
    processContentForPreview(content) {
        return content
            .replace(/\n\n/g, '</p><p>')
            .replace(/\n/g, '<br>')
            .replace(/^(.+)$/gm, '<p>$1</p>')
            .replace(/<p><\/p>/g, '')
            .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
            .replace(/\*(.*?)\*/g, '<em>$1</em>')
            .replace(/`(.*?)`/g, '<code>$1</code>');
    }

    closePreview() {
        const previewModal = Utils.getElementById('preview-modal');
        previewModal.classList.remove('active');
    }

    saveFromPreview() {
        this.closePreview();
        this.saveContent();
    }

    // Update mode indicator
    updateModeIndicator(text) {
        if (this.contentElements.modeIndicator) {
            this.contentElements.modeIndicator.textContent = text;
        }
    }

    // State management (React-like)
    setState(newState) {
        this.state = {
            ...this.state,
            ...newState
        };
    }

    // Cleanup
    destroy() {
        if (this.autoSaveTimer) {
            clearInterval(this.autoSaveTimer);
        }
        if (this.debouncedAutoSave) {
            clearTimeout(this.debouncedAutoSave);
        }
        this.isInitialized = false;
    }
}

// Create global instance
const ContentEditor = new ContentEditorComponent();

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = ContentEditorComponent;
}