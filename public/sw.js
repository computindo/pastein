/* PASTEIN service worker — offline app shell and immutable hashed assets. */
const CACHE_VERSION = 'pastein-v5';
const PRECACHE_URLS = [
    '/',
    '/manifest.webmanifest',
    '/icons/icon-192.png',
    '/icons/icon-512.png'
];

self.addEventListener('install', (event) => {
    event.waitUntil((async () => {
        const cache = await caches.open(CACHE_VERSION);
        await Promise.allSettled(
            PRECACHE_URLS.map((u) => cache.add(new Request(u, { cache: 'reload' })))
        );
        await self.skipWaiting();
    })());
});

self.addEventListener('activate', (event) => {
    event.waitUntil((async () => {
        const keys = await caches.keys();
        await Promise.all(keys.filter((k) => k !== CACHE_VERSION).map((k) => caches.delete(k)));
        await self.clients.claim();
    })());
});

self.addEventListener('fetch', (event) => {
    const req = event.request;
    if (req.method !== 'GET') return;

    const url = new URL(req.url);
    if (url.origin !== self.location.origin) return;

    const path = url.pathname;
    if (
        path.startsWith('/api/') ||
        path.startsWith('/files/') ||
        path === '/share' ||
        path.startsWith('/share/') ||
        path === '/recent' ||
        path.startsWith('/recent/')
    ) {
        return;
    }

    // Content-hashed Vite assets: cache-first.
    if (path.startsWith('/assets/')) {
        event.respondWith((async () => {
            const cache = await caches.open(CACHE_VERSION);
            const cached = await cache.match(req);
            if (cached) return cached;
            try {
                const res = await fetch(req);
                if (res && res.ok) {
                    await cache.put(req, res.clone());
                }
                return res;
            } catch {
                return new Response('offline', { status: 503 });
            }
        })());
        return;
    }

    // Icons, manifest, favicon: stale-while-revalidate.
    if (
        path.startsWith('/icons/') ||
        path === '/manifest.webmanifest' ||
        path === '/favicon.ico'
    ) {
        event.respondWith((async () => {
            const cache = await caches.open(CACHE_VERSION);
            const cached = await cache.match(req);
            const update = fetch(req)
                .then((res) => {
                    if (res && res.ok) cache.put(req, res.clone());
                    return res;
                })
                .catch(() => null);
            if (cached) {
                event.waitUntil(update);
                return cached;
            }
            return (await update) || new Response('offline', { status: 503 });
        })());
        return;
    }

    // Home app shell: network-first, fallback to cached '/' only when offline.
    if (path === '/') {
        event.respondWith((async () => {
            try {
                const res = await fetch(req, { cache: 'no-store' });
                if (res && res.ok) {
                    const cache = await caches.open(CACHE_VERSION);
                    await cache.put('/', res.clone());
                }
                return res;
            } catch {
                const cache = await caches.open(CACHE_VERSION);
                return (await cache.match('/')) || new Response('offline', { status: 503 });
            }
        })());
        return;
    }

    // All other routes (/{slug}): strict network passthrough, never cached.
});
