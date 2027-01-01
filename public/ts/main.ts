import { createLiveEditor, type LiveEditorHandle } from './editor';
import { hasMarkdownSyntax } from './markdown';

interface SnippetResponse {
    slug?: string;
    url: string;
    expires_at?: string | null;
    type?: string;
    burn?: boolean;
}

let selectedFiles: File[] = [];

function toast(message: string, type: 'success' | 'error' = 'success'): void {
    const container = document.getElementById('toast-container');
    if (!container) return;

    const toastEl = document.createElement('div');
    toastEl.className = `toast toast-${type}`;

    const icon =
        type === 'success'
            ? '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.801 10A10 10 0 1 1 17 3.335"/><path d="m9 11 3 3L22 4"/></svg>'
            : '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>';

    const span = document.createElement('span');
    span.textContent = message;

    toastEl.innerHTML = icon;
    toastEl.appendChild(span);

    container.appendChild(toastEl);
    setTimeout(() => toastEl.classList.add('show'), 10);

    setTimeout(() => {
        toastEl.classList.remove('show');
        setTimeout(() => toastEl.remove(), 300);
    }, 3000);
}

function fallbackCopy(text: string, successMessage: string): void {
    const textarea = document.createElement('textarea');
    textarea.value = text;
    textarea.style.position = 'fixed';
    textarea.style.opacity = '0';
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand('copy');
    document.body.removeChild(textarea);
    toast(successMessage, 'success');
}

function initGreeting(): void {
    const container = document.getElementById('empty-state');
    const el = document.getElementById('greeting');
    if (!container || !el) return;

    function greetingText(h: number): string {
        if (h >= 5 && h < 9) return 'Pagi, siap ketika kamu siap';
        if (h >= 9 && h < 12) return 'Selamat pagi, mau paste apa hari ini?';
        if (h >= 12 && h < 14) return 'Selamat siang, ada yang mau dipaste?';
        if (h >= 14 && h < 18) return 'Selamat sore, tinggal tempel dan bagikan';
        if (h >= 18 && h < 23) return 'Selamat malam, paste terakhir sebelum tidur?';
        return 'Masih melek? Tempel dulu, kirim linknya';
    }

    function fit(): void {
        if (!container || !el) return;
        const probe = document.createElement('span');
        probe.style.cssText =
            'position:absolute;visibility:hidden;white-space:nowrap;font-weight:500;font-size:30px;line-height:1.2;';
        probe.textContent = el.textContent ?? '';
        document.body.appendChild(probe);
        const natural = probe.getBoundingClientRect().width;
        probe.remove();
        const avail = el.getBoundingClientRect().width;
        const size =
            avail <= 0 || natural <= 0 || avail >= natural
                ? 30
                : Math.max(20, Math.min(30, Math.floor(30 * (avail / natural))));
        container.style.setProperty('--greeting-size', `${size}px`);
    }

    function apply(): void {
        if (!el) return;
        el.textContent = greetingText(new Date().getHours());
        fit();
    }

    apply();
    setInterval(apply, 60000);
    window.addEventListener('resize', fit);
}

function initIndexPage(): void {
    const expiryWrap = document.getElementById('expiry-dd');
    const expiryBtn = document.getElementById('expiry-dd-btn') as HTMLButtonElement | null;
    const expiryMenu = document.getElementById('expiry-dd-menu');
    const expiryLabel = document.getElementById('expiry-dd-label');
    const expirySelect = document.getElementById('expiry-select') as HTMLSelectElement | null;
    const customExpiry = document.getElementById('custom-expiry');
    const customValue = document.getElementById('custom-value') as HTMLInputElement | null;
    const customUnit = document.getElementById('custom-unit') as HTMLSelectElement | null;
    const attachBtn = document.getElementById('attach-btn') as HTMLButtonElement | null;
    const fileInput = document.getElementById('file-input') as HTMLInputElement | null;
    const fileChips = document.getElementById('file-chips');
    const contentHost = document.getElementById('content-editor');
    const createBtn = document.getElementById('submit-btn') as HTMLButtonElement | null;
    const burnFlag = document.getElementById('burn-flag') as HTMLInputElement | null;
    const dropZone = document.getElementById('paste-form');
    const copyBtn = document.getElementById('copy-btn');

    if (!expirySelect || !attachBtn || !fileInput || !fileChips || !contentHost || !createBtn || !dropZone) {
        return;
    }

    let editor: LiveEditorHandle;

    const opts = expiryMenu
        ? Array.from(expiryMenu.querySelectorAll<HTMLButtonElement>('.pill-option'))
        : [];

    let savedNonBurnExpiry = expirySelect.value || '3600';

    function closeExpiryMenu(): void {
        if (!expiryMenu || !expiryWrap) return;
        expiryMenu.hidden = true;
        expiryWrap.classList.remove('open');
    }

    function openExpiryMenu(): void {
        if (!expiryMenu || !expiryWrap || expiryBtn?.disabled) return;
        expiryMenu.hidden = false;
        expiryWrap.classList.add('open');
    }

    function applyExpiryUI(value: string): void {
        if (!expirySelect) return;
        expirySelect.value = value;
        const matched = opts.find((o) => o.dataset.value === value);
        opts.forEach((o) => o.classList.toggle('selected', o === matched));
        if (expiryLabel && matched) {
            expiryLabel.textContent = matched.textContent ?? '';
        }
        if (customExpiry) {
            if (value === 'custom') {
                customExpiry.classList.remove('hidden');
            } else {
                customExpiry.classList.add('hidden');
            }
        }
    }

    function syncBurnLock(): void {
        if (!burnFlag || !expiryBtn || !expirySelect) return;
        if (burnFlag.checked) {
            if (!expiryBtn.disabled) {
                savedNonBurnExpiry = expirySelect.value || '3600';
            }
            closeExpiryMenu();
            applyExpiryUI('0');
            expiryBtn.disabled = true;
            expiryBtn.setAttribute('aria-disabled', 'true');
        } else {
            expiryBtn.disabled = false;
            expiryBtn.removeAttribute('aria-disabled');
            applyExpiryUI(savedNonBurnExpiry);
        }
    }

    if (expiryBtn && expiryMenu && expiryWrap) {
        expiryBtn.addEventListener('click', () => {
            if (expiryBtn.disabled) return;
            if (expiryMenu.hidden) {
                openExpiryMenu();
            } else {
                closeExpiryMenu();
            }
        });

        document.addEventListener('click', (e) => {
            if (!expiryWrap.contains(e.target as Node)) {
                closeExpiryMenu();
            }
        });

        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') {
                closeExpiryMenu();
            }
        });

        opts.forEach((o) => {
            o.addEventListener('click', () => {
                const val = o.dataset.value ?? '3600';
                savedNonBurnExpiry = val;
                applyExpiryUI(val);
                expirySelect.dispatchEvent(new Event('change', { bubbles: true }));
                closeExpiryMenu();
            });
        });
    }

    expirySelect.addEventListener('change', () => {
        if (customExpiry) {
            if (expirySelect.value === 'custom') {
                customExpiry.classList.remove('hidden');
            } else {
                customExpiry.classList.add('hidden');
            }
        }
    });

    if (burnFlag) {
        burnFlag.addEventListener('change', syncBurnLock);
        syncBurnLock();
    }

    const updateSendState = (): void => {
        createBtn.disabled = selectedFiles.length === 0 && !editor.getValue().trim();
    };

    editor = createLiveEditor(contentHost, {
        placeholder: 'Tempel teks atau file...',
        onChange: updateSendState,
        onEnterSubmit: () => {
            if (!createBtn.disabled) createBtn.click();
        },
    });
    updateSendState();

    attachBtn.addEventListener('click', () => {
        fileInput.click();
    });

    dropZone.addEventListener('dragover', (e) => {
        e.preventDefault();
        dropZone.classList.add('dragover');
    });

    dropZone.addEventListener('dragleave', (e) => {
        e.preventDefault();
        dropZone.classList.remove('dragover');
    });

    dropZone.addEventListener('drop', (e) => {
        e.preventDefault();
        dropZone.classList.remove('dragover');
        const files = e.dataTransfer?.files;
        if (files && files.length > 0) {
            for (const file of Array.from(files)) {
                selectedFiles.push(file);
                addFileChip(file);
            }
        }
    });

    fileInput.addEventListener('change', () => {
        if (fileInput.files && fileInput.files.length > 0) {
            for (const file of Array.from(fileInput.files)) {
                selectedFiles.push(file);
                addFileChip(file);
            }
            fileInput.value = '';
        }
    });

    function addFileChip(file: File): void {
        if (!fileChips) return;
        const chip = document.createElement('div');
        chip.className = 'attach-pill';

        const nameSpan = document.createElement('span');
        nameSpan.className = 'pill-name';
        nameSpan.textContent = file.name;

        const removeBtn = document.createElement('button');
        removeBtn.type = 'button';
        removeBtn.className = 'pill-remove';
        removeBtn.title = 'Hapus';
        removeBtn.innerHTML =
            '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>';
        removeBtn.addEventListener('click', () => {
            selectedFiles = selectedFiles.filter((f) => f !== file);
            chip.remove();
            updateSendState();
        });

        chip.appendChild(nameSpan);
        chip.appendChild(removeBtn);
        fileChips.appendChild(chip);
        updateSendState();
    }

    function getExpiresIn(): number {
        if (burnFlag && burnFlag.checked) return 0;
        const expiry = expirySelect!.value;
        if (expiry === 'custom') {
            const value = parseInt(customValue?.value || '1', 10) || 1;
            const unit = parseInt(customUnit?.value || '3600', 10) || 3600;
            return value * unit;
        }
        return parseInt(expiry, 10) || 0;
    }

    function showResult(url: string): void {
        const result = document.getElementById('result-section');
        const linkEl = document.getElementById('result-url') as HTMLAnchorElement | null;
        if (!result || !linkEl) return;
        linkEl.href = url;
        linkEl.textContent = url;
        result.classList.remove('hidden');
    }

    createBtn.addEventListener('click', async () => {
        const textContent = editor.getValue().trim();

        if (selectedFiles.length === 0 && !textContent) {
            alert('Masukkan teks atau pilih file');
            return;
        }

        createBtn.disabled = true;

        try {
            const burn = burnFlag ? burnFlag.checked : false;
            const expires = getExpiresIn();
            let anySuccess = false;

            if (selectedFiles.length > 0) {
                let allFilesOk = true;
                for (const file of selectedFiles) {
                    const formData = new FormData();
                    formData.append('file', file);
                    formData.append('expires_in', expires.toString());
                    formData.append('burn', burn ? '1' : '');

                    const response = await fetch('/api/files', {
                        method: 'POST',
                        body: formData,
                    });

                    const data = (await response.json()) as SnippetResponse;
                    if (response.ok) {
                        const slug = data.slug || data.url.split('/').pop() || '';
                        const realUrl = `${window.location.origin}/${slug}`;
                        showResult(realUrl);
                        toast('✓ Link berhasil dibuat!', 'success');
                        anySuccess = true;
                    } else {
                        allFilesOk = false;
                        toast('✗ Gagal membuat link', 'error');
                    }
                }
                if (allFilesOk) {
                    selectedFiles = [];
                    fileChips.innerHTML = '';
                }
            }

            if (textContent) {
                const detectedLang = hasMarkdownSyntax(textContent) ? 'markdown' : 'plaintext';
                const response = await fetch('/api/snippets', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        content: textContent,
                        language: detectedLang,
                        expires_in: expires,
                        burn,
                    }),
                });

                const data = (await response.json()) as SnippetResponse;
                if (response.ok) {
                    const slug = data.slug || data.url.split('/').pop() || '';
                    const realUrl = `${window.location.origin}/${slug}`;
                    showResult(realUrl);
                    editor.setValue('');
                    anySuccess = true;
                    toast('✓ Link berhasil dibuat!', 'success');
                } else {
                    toast('✗ Gagal membuat link', 'error');
                }
            }

            if (anySuccess && burnFlag && burnFlag.checked) {
                burnFlag.checked = false;
                syncBurnLock();
            }
        } catch (err) {
            const msg = err instanceof Error ? err.message : String(err);
            toast(`✗ Error: ${msg}`, 'error');
        } finally {
            updateSendState();
        }
    });

    if (copyBtn) {
        copyBtn.addEventListener('click', () => {
            const linkEl = document.getElementById('result-url') as HTMLAnchorElement | null;
            if (!linkEl) return;
            const url = linkEl.href || linkEl.textContent?.trim() || '';

            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard
                    .writeText(url)
                    .then(() => toast('✓ Link disalin!', 'success'))
                    .catch(() => fallbackCopy(url, '✓ Link disalin!'));
            } else {
                fallbackCopy(url, '✓ Link disalin!');
            }
        });
    }
}

document.addEventListener('DOMContentLoaded', () => {
    initGreeting();
    if (document.getElementById('content-editor')) {
        initIndexPage();
    }
});
