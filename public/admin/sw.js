// Admin PWA service worker. Scoped to /admin/ by file location.
const CACHE = 'admin-kudu-v1';
const SHELL = [
	'/admin/',
	'/admin/manifest.webmanifest',
	'/admin/icons/icon-192.png',
	'/admin/icons/icon-512.png',
];

self.addEventListener('install', (event) => {
	event.waitUntil(
		caches
			.open(CACHE)
			.then((cache) => cache.addAll(SHELL))
			.then(() => self.skipWaiting())
	);
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		caches
			.keys()
			.then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
			.then(() => self.clients.claim())
	);
});

self.addEventListener('fetch', (event) => {
	const { request } = event;
	if (request.method !== 'GET') return;

	const url = new URL(request.url);
	if (url.origin !== location.origin) return;
	// API is never cached: stale admin data is worse than an error.
	if (url.pathname.startsWith('/api/')) return;

	// Hashed build assets never change: cache first.
	if (url.pathname.startsWith('/_astro/') || url.pathname.startsWith('/admin/icons/')) {
		event.respondWith(
			caches.match(request).then(
				(hit) =>
					hit ||
					fetch(request).then((res) => {
						const copy = res.clone();
						caches.open(CACHE).then((cache) => cache.put(request, copy));
						return res;
					})
			)
		);
		return;
	}

	// Pages: network first, cache as fallback, admin shell as last resort.
	event.respondWith(
		fetch(request)
			.then((res) => {
				const copy = res.clone();
				caches.open(CACHE).then((cache) => cache.put(request, copy));
				return res;
			})
			.catch(() =>
				caches.match(request).then((hit) => hit || caches.match('/admin/'))
			)
	);
});
