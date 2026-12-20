// Replace the previous registration at /sw.js. Leave navigations, identity,
// private API responses and media entirely under the browser's HTTP policy.
self.addEventListener('install', (event) => {
  event.waitUntil(self.skipWaiting());
});
self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});
