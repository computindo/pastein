/* PASTEIN service worker — appshell offline.
   Strategi: /static/* & icons = stale-while-revalidate; halaman = network-first
   fallback cache; /api/* passthrough (paste selalu segar). */
const CACHE_VERSION = 'pastein-v3';
const ASSETS = [
    '/?fix1',
    '/recent',
    '/static/style.css?v=fix1',
    '/static/app.js?v=fix1',
    '/static/sw-register.js?v=fix1',
    '/manifest.webmanifest?v=fix1',
    '/static/icons/icon-192.png?v=fix1',
    '/static/icons/icon-512.png?v=fix1'
];

self.addEventListener('install', (event) => {
    event.waitUntil((async () => {
        const cache = await caches.open(CACHE_VERSION);
        await Promise.allSettled(ASSETS.map((u) =>
            cache.add(new Request(u, { cache: 'reload' }))
        ));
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
    if (url.origin !== self.location.origin) return;      // CDN (fonts, hljs, marked) passthrough
    if (url.pathname.startsWith('/api/')) return;         // data paste selalu segar

    const isStatic = url.pathname.startsWith('/static/') || url.pathname.startsWith('/icons/') || url.pathname === '/manifest.webmanifest?v=fix1';

    if (!isStatic) {
        // Halaman: network-first, fallback ke cache saat offline
        event.respondWith((async () => {
            try {
                const fresh = await fetch(req);
                const cache = await caches.open(CACHE_VERSION);
                cache.put(req, fresh.clone());
                return fresh;
            } catch {
                const cache = await caches.open(CACHE_VERSION);
                return (await cache.match(req, { ignoreSearch: true }))
                    || (await cache.match('/?fix1'))
                    || new Response('offline', { status: 503 });
            }
        })());
        return;
    }

    // Static: stale-while-revalidate
    event.respondWith((async () => {
        const cache = await caches.open(CACHE_VERSION);
        const cached = await cache.match(req);
        const update = fetch(req).then((res) => {
            if (res && res.ok) cache.put(req, res.clone());
            return res;
        }).catch(() => null);
        if (cached) {
            event.waitUntil(update);
            return cached;
        }
        return (await update) || new Response('offline', { status: 503 });
    })());
});
