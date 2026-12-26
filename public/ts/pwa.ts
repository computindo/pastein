if ('serviceWorker' in navigator) {
    window.addEventListener('load', () => {
        navigator.serviceWorker
            .register('/sw.js')
            .then((reg) => {
                reg.addEventListener('updatefound', () => {
                    const incoming = reg.installing;
                    if (!incoming) return;
                    incoming.addEventListener('statechange', () => {
                        if (incoming.state === 'installed' && navigator.serviceWorker.controller) {
                            console.log('[sw] pembaruan tersedia — reload untuk terapkan');
                        }
                    });
                });
            })
            .catch((err) => console.warn('[sw] register gagal:', err));
    });
}
