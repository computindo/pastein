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
            const text = contentEl.textContent ?? '';
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard
                    .writeText(text)
                    .then(markCopied)
                    .catch(() => fallbackCopy(text));
            } else {
                fallbackCopy(text);
            }
        });
    }
}

document.addEventListener('DOMContentLoaded', initViewPage);
