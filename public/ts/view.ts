import { renderMarkdown } from './markdown';

function initViewPage(): void {
    const expiryEl = document.getElementById('expiry');
    if (expiryEl) {
        const rawDeadline = expiryEl.getAttribute('data-deadline');
        const deadline = parseInt(rawDeadline ?? '0', 10) * 1000;
        let timerId: number | undefined;

        const tick = (): void => {
            const remaining = Math.floor((deadline - Date.now()) / 1000);
            if (remaining <= 0) {
                expiryEl.textContent = 'Kedaluwarsa';
                if (timerId !== undefined) window.clearInterval(timerId);
                return;
            }
            const h = Math.floor(remaining / 3600);
            const m = Math.floor((remaining % 3600) / 60);
            const s = remaining % 60;
            expiryEl.textContent =
                (h ? `${h}j ` : '') + (h || m ? `${m}m ` : '') + `${s}s`;
        };

        timerId = window.setInterval(tick, 1000);
        tick();
    }

    const copyBtn = document.getElementById('copy');
    const contentEl = document.getElementById('content');
    const rawView = document.getElementById('raw-view');
    const mdView = document.getElementById('markdown-view');
    const toggleBtn = document.getElementById('toggle-preview') as HTMLButtonElement | null;
    const rawText = contentEl?.textContent ?? '';

    if (mdView && rawView && toggleBtn && contentEl) {
        let showingPreview = false;
        let rendered = false;

        const setPreview = (next: boolean): void => {
            showingPreview = next;
            if (showingPreview) {
                if (!rendered) {
                    renderMarkdown(mdView, rawText);
                    rendered = true;
                }
                rawView.classList.add('hidden');
                mdView.classList.remove('hidden');
                toggleBtn.textContent = 'Raw';
            } else {
                mdView.classList.add('hidden');
                rawView.classList.remove('hidden');
                toggleBtn.textContent = 'Preview';
            }
        };

        toggleBtn.addEventListener('click', () => {
            setPreview(!showingPreview);
        });

        const lang = (contentEl.getAttribute('data-language') ?? '').toLowerCase();
        if (lang === 'markdown') {
            setPreview(true);
        }
    }

    if (copyBtn && contentEl) {
        const markCopied = (): void => {
            copyBtn.textContent = 'Tersalin!';
            window.setTimeout(() => {
                copyBtn.textContent = 'Copy Isi';
            }, 1500);
        };

        const fallbackCopy = (text: string): void => {
            const ta = document.createElement('textarea');
            ta.value = text;
            ta.style.position = 'fixed';
            ta.style.opacity = '0';
            document.body.appendChild(ta);
            ta.select();
            document.execCommand('copy');
            document.body.removeChild(ta);
            markCopied();
        };

        copyBtn.addEventListener('click', () => {
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard
                    .writeText(rawText)
                    .then(markCopied)
                    .catch(() => fallbackCopy(rawText));
            } else {
                fallbackCopy(rawText);
            }
        });
    }
}

document.addEventListener('DOMContentLoaded', initViewPage);
