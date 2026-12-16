import { createHash } from "node:crypto";
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, relative } from "node:path";

const distDir = join("web", "dist");
const assets = ["./"];
const hash = createHash("sha256");

function walk(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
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
    caches.open(CACHE).then((cache) => cache.addAll(ASSETS)).then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))),
    ).then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") {
    return;
  }
  const url = new URL(req.url);
  if (url.pathname.endsWith("/catalog") || url.pathname.endsWith("/profiles")) {
    event.respondWith(fetch(req));
    return;
  }
  event.respondWith(
    caches.match(req).then((hit) => hit || fetch(req)),
  );
});
`;

writeFileSync(join(distDir, "sw.js"), sw, "utf8");
