let selectedFiles = [];
const HISTORY_KEY = 'paste-in-history';
const MAX_HISTORY = 50;

function toast(message, type = 'success') {
    const container = document.getElementById('toast-container');
    if (!container) return;
    
    const toastEl = document.createElement('div');
    toastEl.className = `toast toast-${type}`;

    const icon = type === 'success'
        ? '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.801 10A10 10 0 1 1 17 3.335"/><path d="m9 11 3 3L22 4"/></svg>'
        : '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>';
    toastEl.innerHTML = `
        ${icon}
        <span>${message}</span>
    `;
    
    container.appendChild(toastEl);
    setTimeout(() => toastEl.classList.add('show'), 10);
    
    setTimeout(() => {
        toastEl.classList.remove('show');
        setTimeout(() => toastEl.remove(), 300);
    }, 3000);
}

document.addEventListener('DOMContentLoaded', () => {
    if (document.getElementById('content-input')) {
        initIndexPage();
        initHistory();
    }
    if (document.getElementById('view-content')) {
        initViewPage();
    }
});

async function initViewPage() {
    const slug = window.location.pathname.split('/').filter(p => p).pop();
    const errorPage = document.getElementById('error-page');
    const viewContent = document.getElementById('view-content');

    try {
        const response = await fetch(`/api/snippets/${slug}`);
        const data = await response.json();

        if (response.status === 404) {
            showError('404', 'Not Found', 'The resource requested could not be found on this server!');
            return;
        }

        if (response.status === 410) {
            if (data && data.error === 'burned') {
                showError('410', 'Sudah Diburn', 'Paste ini dihapus otomatis setelah dibaca sekali.');
            } else {
                showError('410', 'Sudah Kedaluwarsa', 'Paste ini sudah melewati waktu kedaluwarsa dan tidak lagi tersedia.');
            }
            return;
        }

        if (!response.ok) {
            showError(String(response.status), 'Kesalahan', data.error || 'Terjadi kesalahan saat memuat paste.');
            return;
        }

        renderView(data);
        viewContent.classList.remove('hidden');
    } catch (err) {
        console.error('Fetch error:', err);
        showError('ERR', 'Kesalahan Jaringan', 'Tidak dapat terhubung ke server.');
    }

    function showError(code, title, message) {
        document.getElementById('error-code').textContent = code;
        document.getElementById('error-title').textContent = title;
        document.getElementById('error-message').textContent = message;
        errorPage.classList.remove('hidden');
        viewContent.classList.add('hidden');
    }

    function renderView(data) {
        const infoCreated = document.getElementById('info-created');
        const contentDisplay = document.getElementById('content-display');
        const contentPre = document.getElementById('content-pre');
        const copyContentBtn = document.getElementById('copy-content-btn');
        const downloadBtn = document.getElementById('download-btn');
        const actionRow = document.getElementById('action-row');
        const expiresLive = document.getElementById('info-expires');
        const countdownEl = document.getElementById('info-countdown');

        const created = new Date(data.created_at);
        infoCreated.textContent = created.toLocaleString('id-ID');

        // Timer kedaluwarsa live — tick tiap detik; permanen = teks statis
        if (data.permanent || !data.expires_at) {
            countdownEl.textContent = 'Permanen';
        } else {
            const expiresAt = new Date(data.expires_at).getTime();
            let timer = null;
            const tick = () => {
                const sisa = expiresAt - Date.now();
                if (sisa <= 0) {
                    countdownEl.textContent = 'Kedaluwarsa';
                    if (timer) clearInterval(timer);
                    return;
                }
                countdownEl.textContent = formatCountdown(sisa);
            };
            tick();
            timer = setInterval(tick, 1000);
        }

        if (data.type === 'text') {
            copyContentBtn.classList.remove('hidden');
            downloadBtn.classList.add('hidden');
            actionRow.classList.add('hidden');

            if (data.language === 'markdown') {
                contentPre.classList.add('hidden');
                const div = document.createElement('div');
                div.className = 'markdown-body';
                div.innerHTML = DOMPurify.sanitize(marked.parse(data.content));
                contentDisplay.appendChild(div);
            } else if (data.language && data.language !== 'plaintext') {
                contentPre.classList.add('hidden');
                const pre = document.createElement('pre');
                const code = document.createElement('code');
                code.className = `language-${data.language}`;
                code.textContent = data.content;
                hljs.highlightElement(code);
                pre.appendChild(code);
                contentDisplay.appendChild(pre);
            } else {
                contentPre.textContent = data.content;
                contentPre.classList.remove('hidden');
            }
        } else {
            copyContentBtn.classList.add('hidden');
            downloadBtn.classList.remove('hidden');
            actionRow.classList.remove('hidden');
            downloadBtn.href = data.url;
            downloadBtn.setAttribute('download', data.filename);

            contentPre.classList.add('hidden');

            if (data.mime_type && data.mime_type.startsWith('image/')) {
                const img = document.createElement('img');
                img.src = data.url;
                img.alt = data.filename;
                img.className = '';
                contentDisplay.appendChild(img);
            } else {
                const div = document.createElement('div');
                div.className = 'file-display';
                div.innerHTML = `
                    <span class="file-icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="width:100%;height:100%;"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg></span>
                    <div class="flex-1">
                        <div class="file-name"></div>
                        <div class="file-size">${formatFileSize(data.file_size)}</div>
                    </div>
                `;
                div.querySelector('.file-name').textContent = data.filename;
                contentDisplay.appendChild(div);
            }
        }

        copyContentBtn.addEventListener('click', () => {
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(data.content).then(() => {
                    toast('Isi disalin!', 'success');
                }).catch(() => {
                    fallbackCopy(data.content);
                });
            } else {
                fallbackCopy(data.content);
            }
        });
    }

    function formatCountdown(ms) {
        const s = Math.floor(ms / 1000);
        const d = Math.floor(s / 86400);
        const h = Math.floor((s % 86400) / 3600);
        const m = Math.floor((s % 3600) / 60);
        const sec = s % 60;
        const pad = (n) => String(n).padStart(2, '0');
        if (d > 0) return d + 'h ' + pad(h) + ':' + pad(m) + ':' + pad(sec);
        return pad(h) + ':' + pad(m) + ':' + pad(sec);
    }

    function formatFileSize(bytes) {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1048576) return (bytes / 1024).toFixed(1) + ' KB';
        return (bytes / 1048576).toFixed(1) + ' MB';
    }

    function fallbackCopy(text) {
        const textarea = document.createElement('textarea');
        textarea.value = text;
        textarea.style.position = 'fixed';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
        toast('✓ Disalin!', 'success');
    }
}

function initIndexPage() {
    const expirySelect = document.getElementById('expiry-select');
    const customExpiry = document.getElementById('custom-expiry');
    const attachBtn = document.getElementById('attach-btn');
    const fileInput = document.getElementById('file-input');
    const fileChips = document.getElementById('file-chips');
    const content = document.getElementById('content-input');
    const createBtn = document.getElementById('submit-btn');
    const burnFlag = document.getElementById('burn-flag');

    const updateSendState = () => {
        createBtn.disabled = selectedFiles.length === 0 && !content.value.trim();
    };
    updateSendState();

    expirySelect.addEventListener('change', () => {
        if (expirySelect.value === 'custom') {
            customExpiry.classList.remove('hidden');
        } else {
            customExpiry.classList.add('hidden');
        }
    });

    const dropZone = document.getElementById('paste-form');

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
        const files = e.dataTransfer.files;
        if (files.length > 0) {
            for (const file of files) {
                selectedFiles.push(file);
                addFileChip(file.name);
            }
        }
    });

    fileInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            for (const file of e.target.files) {
                selectedFiles.push(file);
                addFileChip(file.name);
            }
            fileInput.value = '';
        }
    });

    function addFileChip(filename) {
        const chip = document.createElement('div');
        chip.className = 'attach-pill';
        chip.innerHTML = `
            <span class="pill-name">${filename}</span>
            <button class="pill-remove" title="Hapus"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg></button>
        `;
        chip.querySelector('button').addEventListener('click', () => {
            selectedFiles = selectedFiles.filter(f => f.name !== filename);
            chip.remove();
            updateSendState();
        });
        fileChips.appendChild(chip);
        updateSendState();
    }

    content.addEventListener('input', () => {
        content.style.height = 'auto';
        content.style.height = Math.min(content.scrollHeight, 300) + 'px';
        updateSendState();
    });

    // Enter = kirim di desktop (pointer presisi); Shift+Enter = newline; HP/tab tak berubah (pointer coarse)
    content.addEventListener('keydown', (e) => {
        if (e.key !== 'Enter' || e.shiftKey || e.isComposing) return;
        if (!window.matchMedia('(pointer: fine)').matches) return;
        e.preventDefault();
        if (!createBtn.disabled) createBtn.click();
    });

    createBtn.addEventListener('click', async () => {
        const textContent = content.value.trim();
        
        if (selectedFiles.length === 0 && !textContent) {
            alert('Masukkan teks atau pilih file');
            return;
        }

        createBtn.disabled = true;

        try {
            // Burn flag di-capture sekali — reset checkbox tidak memengaruhi item berikutnya dalam loop
            const burn = burnFlag ? burnFlag.checked : false;
            const expires = getExpiresIn();

            if (selectedFiles.length > 0) {
                for (const file of selectedFiles) {
                    const formData = new FormData();
                    formData.append('file', file);
                    formData.append('expires_in', expires.toString());
                    formData.append('burn', burn ? '1' : '');
                    
                    const response = await fetch('/api/files', {
                        method: 'POST',
                        body: formData
                    });
                    
                    const data = await response.json();
                    if (response.ok) {
                        const slug = data.url.split('/').pop();
                        const realUrl = window.location.origin + '/' + slug;
                        showResult(realUrl, 'file', new Date().toISOString(), data.expires_at || '');
                        toast('✓ Link berhasil dibuat!', 'success');
                    } else {
                        toast('✗ Gagal membuat link', 'error');
                    }
                }
            }

            if (textContent) {
                const language = detectLanguage(textContent);
                
                const response = await fetch('/api/snippets', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        content: textContent,
                        language: language,
                        expires_in: expires,
                        burn: burn
                    })
                });

                const data = await response.json();
                if (response.ok) {
                    const slug = data.url.split('/').pop();
                    const realUrl = window.location.origin + '/' + slug;
                    showResult(realUrl, 'text', new Date().toISOString(), data.expires_at || '');
                    content.value = '';
                    content.style.height = 'auto';
                    if (burnFlag) burnFlag.checked = false;
                    toast('✓ Link berhasil dibuat!', 'success');
                } else {
                    toast('✗ Gagal membuat link', 'error');
                }
            }
        } catch (err) {
            toast('✗ Error: ' + err.message, 'error');
        } finally {
            createBtn.disabled = false;
        }
    });

    function showResult(url, type, created_at, expires_at) {
        const result = document.getElementById('result-section');
        const linkEl = document.getElementById('result-url');
        linkEl.href = url;
        linkEl.textContent = url;
        result.classList.remove('hidden');
        
        const slug = url.split('/').pop();
        addToHistory({
            slug: slug,
            url: url,
            type: type,
            created_at: created_at,
            expires_at: expires_at
        });
    }

    document.getElementById('copy-btn').addEventListener('click', () => {
        const linkEl = document.getElementById('result-url');
        const url = linkEl.href || linkEl.textContent.trim();
        
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(url).then(() => {
                toast('✓ Link disalin!', 'success');
            }).catch(() => {
                fallbackCopy(url);
            });
        } else {
            fallbackCopy(url);
        }
    });

    function fallbackCopy(text) {
        const textarea = document.createElement('textarea');
        textarea.value = text;
        textarea.style.position = 'fixed';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
        toast('✓ Link disalin!', 'success');
    }

    function getExpiresIn() {
        // Burn after read: expiry dipaksa 1 jam — dropdown diabaikan
        if (burnFlag && burnFlag.checked) return 3600;
        const expiry = expirySelect.value;
        if (expiry === 'custom') {
            const value = parseInt(document.getElementById('custom-value').value) || 1;
            const unit = parseInt(document.getElementById('custom-unit').value);
            return value * unit;
        }
        return parseInt(expiry);
    }

    function detectLanguage(content) {
        try {
            const result = hljs.highlightAuto(content);
            if (result.language && result.relevance > 5) {
                return result.language;
            }
        } catch (e) {}
        return 'plaintext';
    }
}

// History functions
function getHistory() {
    try {
        const data = localStorage.getItem(HISTORY_KEY);
        return data ? JSON.parse(data) : [];
    } catch (e) {
        return [];
    }
}

function saveHistory(history) {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(history.slice(0, MAX_HISTORY)));
}

function addToHistory(item) {
    const history = getHistory();
    const existing = history.findIndex(h => h.slug === item.slug);
    if (existing >= 0) {
        history.splice(existing, 1);
    }
    history.unshift(item);
    saveHistory(history);
    renderHistory();
}

function removeFromHistory(slug) {
    const history = getHistory().filter(h => h.slug !== slug);
    saveHistory(history);
    renderHistory();
}

function clearHistory() {
    localStorage.removeItem(HISTORY_KEY);
    renderHistory();
}

function timeAgo(dateStr) {
    const date = new Date(dateStr);
    const now = new Date();
    const seconds = Math.floor((now - date) / 1000);
    
    if (seconds < 60) return 'Baru saja';
    if (seconds < 3600) return Math.floor(seconds / 60) + ' menit lalu';
    if (seconds < 86400) return Math.floor(seconds / 3600) + ' jam lalu';
    if (seconds < 2592000) return Math.floor(seconds / 86400) + ' hari lalu';
    return date.toLocaleDateString('id-ID');
}

function formatExpires(expiresAt) {
    if (!expiresAt || expiresAt === '') return 'Permanen';
    const date = new Date(expiresAt);
    return 'Kedaluwarsa: ' + date.toLocaleString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
}

function renderHistory() {
    const section = document.getElementById('history-section');
    const list = document.getElementById('history-list');
    
    if (!section || !list) return;
    
    // Filter out expired items
    const now = new Date();
    const history = getHistory().filter(item => {
        if (!item.expires_at || item.expires_at === '') return true;
        return new Date(item.expires_at) > now;
    });
    
    if (history.length === 0) {
        section.classList.add('hidden');
        const main = document.getElementById('main-content');
        if (main) {
            main.classList.remove('justify-start', 'pt-8');
            main.classList.add('justify-center');
        }
        return;
    }
    
    section.classList.remove('hidden');
    const main = document.getElementById('main-content');
    if (main) {
        main.classList.remove('justify-center');
        main.classList.add('justify-start', 'pt-8');
    }
    list.innerHTML = '';
    
    history.forEach(item => {
        const div = document.createElement('div');
        div.className = 'history-item';
        div.innerHTML = `
            <span class="history-type">${item.type === 'text' ? 'teks' : 'file'}</span>
            <a class="history-link" href="${item.url}" target="_blank">/${item.slug}</a>
            <div class="history-meta">
                <span>${timeAgo(item.created_at)}</span>
                <span>${formatExpires(item.expires_at)}</span>
            </div>
            <button class="icon-btn history-delete" data-slug="${item.slug}" title="Hapus"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/></svg></button>
        `;
        div.querySelector('.history-delete').addEventListener('click', () => {
            removeFromHistory(item.slug);
        });
        list.appendChild(div);
    });
}

function initHistory() {
    renderHistory();
    
    const clearBtn = document.getElementById('clear-history-btn');
    if (clearBtn) {
        clearBtn.addEventListener('click', () => {
            if (confirm('Hapus semua riwayat?')) {
                clearHistory();
            }
        });
    }
}
