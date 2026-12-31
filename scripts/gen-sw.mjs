import { createHash } from "node:crypto";
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";

// Resolve from this script so the build works from any working directory.
const root = fileURLToPath(new URL("..", import.meta.url));
const distDir = join(root, "web", "dist");
const assets = ["./"];
const hash = createHash("sha256");

// Sorted traversal keeps the cache name identical across platforms.
function walk(dir) {
  const entries = readdirSync(dir, { withFileTypes: true }).sort((a, b) =>
    a.name < b.name ? -1 : a.name > b.name ? 1 : 0,
  );
  for (const entry of entries) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      walk(full);
    } else if (entry.name !== "sw.js") {
      const rel = "./" + relative(distDir, full).replace(/\\/g, "/");
      assets.push(rel);
      hash.update(rel);
      hash.update(readFileSync(full));
    }
  }
}

walk(distDir);
const cacheName = "rift-run-" + hash.digest("hex").slice(0, 12);

const sw = `const CACHE = ${JSON.stringify(cacheName)};
const ASSETS = ${JSON.stringify(assets, null, 2)};

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE).then((cache) => cache.addAll(ASSETS.map(path => new Request(path,{cache:"reload"})))).then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k.startsWith("rift-run-") && k !== CACHE).map((k) => caches.delete(k))),
    ).then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") {
    return;
  }
  const url = new URL(req.url);
  // Leave cross-origin requests to the network.
  if (url.origin !== self.location.origin) {
    return;
  }
  if (req.mode === "navigate" && url.href.startsWith(self.registration.scope)) {
    event.respondWith(
      fetch(req,{cache:"no-store"}).catch(async () => {
        const cache = await caches.open(CACHE);
        const page = await cache.match("./");
        // Go redirects index.html to ./, but navigation requires a direct response.
        if (page?.redirected) {
          return new Response(page.body, { headers: page.headers, status: page.status });
        }
        return page || Response.error();
      }),
    );
    return;
  }
  if (url.pathname.endsWith("/catalog") || url.pathname.endsWith("/profiles")) {
    return;
  }
  event.respondWith(
    caches.open(CACHE).then(cache => cache.match(req)).then((hit) => hit || fetch(req)),
  );
});
`;

writeFileSync(join(distDir, "sw.js"), sw, "utf8");
