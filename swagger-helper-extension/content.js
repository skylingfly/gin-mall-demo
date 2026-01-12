// Function to handle copying text to clipboard
function copyToClipboard(text, btn, originalLabel) {
    navigator.clipboard.writeText(text).then(() => {
        btn.innerText = '✓ COPIED';
        btn.classList.add('copied');
        setTimeout(() => {
            btn.innerText = originalLabel;
            btn.classList.remove('copied');
        }, 2000);
    }).catch(err => {
        console.error('Failed to copy: ', err);
        btn.innerText = '❌ ERROR';
        setTimeout(() => {
            btn.innerText = originalLabel;
        }, 2000);
    });
}

function addCopyButtons() {
    // 1. Copy Path (e.g., /api/v1/categories)
    // Target: .opblock-summary-path
    const paths = document.querySelectorAll('.opblock-summary-path');
    paths.forEach(path => {
        // Avoid adding multiple buttons
        if (path.parentNode.querySelector('.swagger-copy-path-btn')) return;

        const btn = document.createElement('button');
        const label = '📋 Path';
        btn.innerText = label;
        btn.className = 'swagger-copy-btn swagger-copy-path-btn';
        btn.title = 'Copy Path';
        
        btn.onclick = (e) => {
            e.stopPropagation(); // Prevent opening the accordion
            // The path text often includes invisible characters or extra whitespace, so we clean it
            const pathText = path.getAttribute('data-path') || path.innerText.trim().split('\n')[0];
            copyToClipboard(pathText, btn, label);
        };
        
        // Insert after the path link
        path.parentNode.insertBefore(btn, path.nextSibling);
    });

    // 2. Copy Full Request URL (After "Try it out" -> "Execute")
    // Target: .request-url pre
    const requestUrls = document.querySelectorAll('.request-url');
    requestUrls.forEach(container => {
        if (container.querySelector('.swagger-copy-url-btn')) return;

        const pre = container.querySelector('pre');
        if (!pre) return;

        const btn = document.createElement('button');
        const label = '🔗 Copy URL';
        btn.innerText = label;
        btn.className = 'swagger-copy-btn swagger-copy-url-btn';

        btn.onclick = (e) => {
            e.stopPropagation();
            copyToClipboard(pre.innerText.trim(), btn, label);
        };

        container.insertBefore(btn, pre);
    });

    // 3. Copy cURL Command
    // Target: .curl-command .copy-to-clipboard (or direct pre)
    const curlBlocks = document.querySelectorAll('.curl-command');
    curlBlocks.forEach(block => {
        if (block.querySelector('.swagger-copy-curl-btn')) return;

        // Typically cURL is inside a pre tag or textarea
        const pre = block.querySelector('pre') || block.querySelector('textarea');
        if (!pre) return;

        const btn = document.createElement('button');
        const label = '🐚 Copy cURL';
        btn.innerText = label;
        btn.className = 'swagger-copy-btn swagger-copy-curl-btn';
        
        btn.onclick = (e) => {
            e.stopPropagation();
            let text = pre.innerText || pre.value; 
            if (text) {
                text = text.trim();
                if (text.startsWith('$ ')) {
                    text = text.substring(2);
                }
                copyToClipboard(text, btn, label);
            }
        };

        // Insert before the cURL block
        block.insertBefore(btn, pre);
    });
}

// Use MutationObserver to watch for DOM changes (Swagger UI is a SPA)
const observer = new MutationObserver((mutations) => {
    addCopyButtons();
});

// Start observing
observer.observe(document.body, {
    childList: true,
    subtree: true
});

// Run once on load
addCopyButtons();
