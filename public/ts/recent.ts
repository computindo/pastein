function timeAgo(iso: string | null): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    const sec = Math.floor((Date.now() - d.getTime()) / 1000);
    if (sec < 60) return 'baru saja';
    if (sec < 3600) return `${Math.floor(sec / 60)} menit lalu`;
    if (sec < 86400) return `${Math.floor(sec / 3600)} jam lalu`;
    return `${Math.floor(sec / 86400)} hari lalu`;
}

function expiresLabel(el: HTMLElement): string {
    const permanent = el.getAttribute('data-permanent');
    const ex = el.getAttribute('data-expires');
    if (permanent === '1' || !ex) return 'Permanen';
    const ms = new Date(ex).getTime() - Date.now();
    if (ms <= 0) return 'Kedaluwarsa';
    const m = Math.floor(ms / 60000);
    if (m < 60) return `Kedaluwarsa dalam ${m} menit`;
    const h = Math.floor(m / 60);
    if (h < 48) return `Kedaluwarsa dalam ${h} jam`;
    return `Kedaluwarsa dalam ${Math.floor(h / 24)} hari`;
}

function initRecentPage(): void {
    document.querySelectorAll<HTMLElement>('.history-item').forEach((card) => {
        const href = card.getAttribute('data-href');
        if (!href) return;

        const timeEl = card.querySelector<HTMLElement>('.r-time');
        if (timeEl) {
            timeEl.textContent = timeAgo(card.getAttribute('data-created'));
        }

        const expEl = card.querySelector<HTMLElement>('.r-exp');
        if (expEl) {
            expEl.textContent = expiresLabel(card);
        }

        card.addEventListener('click', (ev) => {
            const target = ev.target as HTMLElement | null;
            if (target?.closest('button') || target?.closest('a')) return;
            window.location.href = href;
        });

        card.addEventListener('keydown', (ev) => {
            const target = ev.target as HTMLElement | null;
            if (ev.key === 'Enter' && !target?.closest('button') && !target?.closest('a')) {
                window.location.href = href;
            }
        });
    });

    document.querySelectorAll<HTMLButtonElement>('.card-delete').forEach((btn) => {
        btn.addEventListener('click', async (ev) => {
            ev.stopPropagation();
            const slug = btn.getAttribute('data-slug');
            if (!slug) return;
            if (!window.confirm(`Hapus /${slug}?`)) return;
            try {
                const res = await fetch(`/api/snippets/${encodeURIComponent(slug)}`, {
                    method: 'DELETE',
                });
                if (res.ok || res.status === 404) {
                    btn.closest('.history-item')?.remove();
                }
            } catch (err) {
                console.error('Delete failed:', err);
            }
        });
    });
}

document.addEventListener('DOMContentLoaded', initRecentPage);
