// Keep the calendar on the network so a new export takes effect on reload.
self.addEventListener('fetch', event => {
 const request = event.request;
 if (request.mode !== 'navigate' || request.method !== 'GET') return;
 event.respondWith(fetch(request).catch(() => new Response(`<!doctype html>
 <html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
 <title>Orthodox Christianity Calendar</title>
 <style>body{margin:15vh auto;padding:1rem;max-width:30rem;background:#faf8f2;color:#302c26}h1,a{color:#822e31}</style>
 <h1>Orthodox Christianity Calendar</h1>
 <p>You're offline. Reconnect to load the calendar.</p>
 <a href="">Try again</a></html>`, {headers:{'Content-Type':'text/html; charset=utf-8'}})));
});
