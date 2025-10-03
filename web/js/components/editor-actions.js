// Editor Actions Component - Rich text editor functionality
class EditorActionsComponent {
    constructor() {
        this.activeFormats = new Set();
    }

    // Format text (bold, italic, underline)
    formatText(format) {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        if (selectedText) {
            let formattedText;
            
            switch (format) {
                case 'bold':
                    formattedText = `**${selectedText}**`;
                    break;
                case 'italic':
                    formattedText = `*${selectedText}*`;
                    break;
                case 'underline':
                    formattedText = `__${selectedText}__`;
                    break;
                default:
                    formattedText = selectedText;
            }

            this.insertTextAtCursor(textarea, formattedText, start, end);
        } else {
            // No selection, insert format markers
            let insertText;
            
            switch (format) {
                case 'bold':
                    insertText = '**text**';
                    break;
                case 'italic':
                    insertText = '*text*';
                    break;
                case 'underline':
                    insertText = '__text__';
                    break;
                default:
                    return;
            }

            this.insertTextAtCursor(textarea, insertText, start, start);
            
            // Select the placeholder text
            const newStart = start + insertText.indexOf('text');
            textarea.setSelectionRange(newStart, newStart + 4);
        }

        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert list (bulleted or numbered)
    insertList(listType) {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        let listText;
        if (selectedText) {
            const lines = selectedText.split('\n');
            const listItems = lines.map((line, index) => {
                const trimmed = line.trim();
                if (!trimmed) return '';
                
                if (listType === 'ul') {
                    return `• ${trimmed}`;
                } else {
                    return `${index + 1}. ${trimmed}`;
                }
            });
            listText = listItems.join('\n');
        } else {
            if (listType === 'ul') {
                listText = '• List item';
            } else {
                listText = '1. List item';
            }
        }

        this.insertTextAtCursor(textarea, listText, start, end);
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert heading
    insertHeading(level = 2) {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        const headingMarker = '#'.repeat(level);
        const headingText = selectedText ? 
            `${headingMarker} ${selectedText}` : 
            `${headingMarker} Heading`;

        this.insertTextAtCursor(textarea, headingText, start, end);
        
        if (!selectedText) {
            // Select the placeholder text
            const newStart = start + headingMarker.length + 1;
            textarea.setSelectionRange(newStart, newStart + 7);
        }

        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert link
    insertLink() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        let linkText, url;
        
        if (selectedText) {
            // Check if selected text looks like a URL
            if (Utils.validateUrl(selectedText)) {
                url = selectedText;
                linkText = prompt('Enter link text:', selectedText);
                if (!linkText) return;
            } else {
                linkText = selectedText;
                url = prompt('Enter URL:', 'https://');
                if (!url) return;
            }
        } else {
            linkText = prompt('Enter link text:', 'link text');
            if (!linkText) return;
            
            url = prompt('Enter URL:', 'https://');
            if (!url) return;
        }

        const markdownLink = `[${linkText}](${url})`;
        this.insertTextAtCursor(textarea, markdownLink, start, end);
        
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert code block
    insertCodeBlock(language = '') {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        const codeBlock = selectedText ? 
            `\`\`\`${language}\n${selectedText}\n\`\`\`` :
            `\`\`\`${language}\n// Your code here\n\`\`\``;

        this.insertTextAtCursor(textarea, codeBlock, start, end);
        
        if (!selectedText) {
            // Position cursor inside the code block
            const newPos = start + `\`\`\`${language}\n`.length;
            textarea.setSelectionRange(newPos, newPos + 16); // Select "// Your code here"
        }

        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert blockquote
    insertBlockquote() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const end = textarea.selectionEnd;
        const selectedText = textarea.value.substring(start, end);
        
        let quoteText;
        if (selectedText) {
            const lines = selectedText.split('\n');
            const quotedLines = lines.map(line => `> ${line}`);
            quoteText = quotedLines.join('\n');
        } else {
            quoteText = '> Quote text';
        }

        this.insertTextAtCursor(textarea, quoteText, start, end);
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert horizontal rule
    insertHorizontalRule() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const hrText = '\n---\n';

        this.insertTextAtCursor(textarea, hrText, start, start);
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert table
    insertTable(rows = 3, cols = 3) {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        
        // Generate table
        let tableText = '';
        
        // Header row
        const headers = Array(cols).fill(0).map((_, i) => `Header ${i + 1}`);
        tableText += `| ${headers.join(' | ')} |\n`;
        
        // Separator row
        const separators = Array(cols).fill('---');
        tableText += `| ${separators.join(' | ')} |\n`;
        
        // Data rows
        for (let i = 0; i < rows - 1; i++) {
            const cells = Array(cols).fill(0).map((_, j) => `Cell ${i + 1}-${j + 1}`);
            tableText += `| ${cells.join(' | ')} |\n`;
        }

        this.insertTextAtCursor(textarea, tableText, start, start);
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Insert current date/time
    insertDateTime() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const start = textarea.selectionStart;
        const now = new Date();
        const dateTimeText = now.toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });

        this.insertTextAtCursor(textarea, dateTimeText, start, start);
        textarea.focus();
        this.triggerChange(textarea);
    }

    // Utility: Insert text at cursor position
    insertTextAtCursor(textarea, text, start, end) {
        const before = textarea.value.substring(0, start);
        const after = textarea.value.substring(end);
        
        textarea.value = before + text + after;
        
        // Set cursor position after inserted text
        const newPos = start + text.length;
        textarea.setSelectionRange(newPos, newPos);
    }

    // Utility: Trigger input event
    triggerChange(element) {
        const event = new Event('input', { bubbles: true });
        element.dispatchEvent(event);
    }

    // Auto-complete functionality
    setupAutoComplete() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        textarea.addEventListener('keydown', (e) => {
            if (e.key === 'Tab') {
                e.preventDefault();
                this.handleTabCompletion(textarea);
            }
        });
    }

    // Handle tab completion for common patterns
    handleTabCompletion(textarea) {
        const start = textarea.selectionStart;
        const lineStart = textarea.value.lastIndexOf('\n', start - 1) + 1;
        const currentLine = textarea.value.substring(lineStart, start);
        
        // Auto-complete patterns
        const patterns = {
            '- ': () => this.insertText('- '),
            '* ': () => this.insertText('* '),
            '+ ': () => this.insertText('+ '),
            '1. ': () => this.insertNumberedListItem(currentLine),
            '> ': () => this.insertText('> '),
            '# ': () => this.insertText('# '),
            '## ': () => this.insertText('## '),
            '### ': () => this.insertText('### ')
        };

        // Check if current line matches any pattern
        for (const [pattern, action] of Object.entries(patterns)) {
            if (currentLine.trim() === pattern.trim()) {
                action();
                return;
            }
        }

        // Default tab behavior (insert 2 spaces)
        this.insertTextAtCursor(textarea, '  ', start, start);
    }

    // Insert numbered list item with incremented number
    insertNumberedListItem(currentLine) {
        const textarea = Utils.getElementById('content');
        const match = currentLine.match(/(\d+)\.\s/);
        
        if (match) {
            const nextNumber = parseInt(match[1]) + 1;
            this.insertTextAtCursor(textarea, `${nextNumber}. `, textarea.selectionStart, textarea.selectionStart);
        }
    }

    // Word count and statistics
    updateEditorStats() {
        const textarea = Utils.getElementById('content');
        if (!textarea) return;

        const text = textarea.value;
        const words = Utils.countWords(text);
        const characters = Utils.countCharacters(text);
        const readingTime = Utils.estimateReadingTime(words);

        // Update stats display
        const wordCountEl = Utils.getElementById('word-count');
        const charCountEl = Utils.getElementById('character-count');
        const readingTimeEl = Utils.getElementById('reading-time');

        if (wordCountEl) wordCountEl.textContent = `${words} words`;
        if (charCountEl) charCountEl.textContent = `${characters} characters`;
        if (readingTimeEl) readingTimeEl.textContent = `${readingTime} min read`;
    }

    // Initialize editor actions
    init() {
        this.setupAutoComplete();
        
        // Set up real-time stats updates
        const textarea = Utils.getElementById('content');
        if (textarea) {
            textarea.addEventListener('input', () => {
                this.updateEditorStats();
            });
        }
    }
}

// Create global instance
const EditorActions = new EditorActionsComponent();

// Export for potential React migration
if (typeof module !== 'undefined' && module.exports) {
    module.exports = EditorActionsComponent;
}