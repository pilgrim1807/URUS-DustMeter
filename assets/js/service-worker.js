const CACHE_NAME = "urus-dustmeter-cache-v1";
const OFFLINE_URL = "offline.html";

const FILES_TO_CACHE = [
    "/",
    "/assets/index.html",
    "/assets/css/app.css",
    "/assets/js/app.js",
    "/assets/manifest.json",
    "/assets/icons/icon-192.png",
    "/assets/icons/icon-512.png",
    "/assets/offline.html"
];


//  Установка service worker и кэширование файлов
self.addEventListener("install", (event) => {
    event.waitUntil(
        caches.open(CACHE_NAME).then((cache) => {
            console.log("[ServiceWorker] Кэшируем файлы");
            return cache.addAll(FILES_TO_CACHE);
        })
    );
    self.skipWaiting();
});

//  Активация и очистка старого кэша
self.addEventListener("activate", (event) => {
    event.waitUntil(
        caches.keys().then((keyList) =>
            Promise.all(
                keyList.map((key) => {
                    if (key !== CACHE_NAME) {
                        console.log("[ServiceWorker] Удаляем старый кэш:", key);
                        return caches.delete(key);
                    }
                })
            )
        )
    );
    self.clients.claim();
});

//  Обработка запросов
self.addEventListener("fetch", (event) => {
    if (event.request.method !== "GET") return;

    event.respondWith(
        caches.match(event.request).then((cachedResponse) => {
            if (cachedResponse) {
                return cachedResponse; // отдаём из кэша
            }

            return fetch(event.request)
                .then((response) => {
                    // сохраняем новый ответ в кэш
                    return caches.open(CACHE_NAME).then((cache) => {
                        cache.put(event.request, response.clone());
                        return response;
                    });
                })
                .catch(() => caches.match(OFFLINE_URL)); // офлайн-страница
        })
    );
});
