# Offline P2P Multiplayer & Phone UI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add 100% offline browser-to-browser P2P multiplayer (Go WASM host + WebRTC DataChannels, max 10 players, local-only stats with no progression, QR + Copy/Share pairing, offline PWA cache) and a dedicated phone UI to Rift Run · Frostline without duplicating simulation logic or breaking server mode.

**Architecture:** Compile the existing pure-Go raid simulation to `sim.wasm` running in a Web Worker on the host device, fronted by a pure-Go `p2pHub` (capped at 10 players, ephemeral in-memory profiles, shop/progression disabled). Abstract `web/client.ts` behind a `GameTransport` interface shared by Server WebSocket, P2P Host, and P2P Peer (WebRTC star topology with offline compressed SDP codes via QR + Copy/Share), cache static assets via a Service Worker, and layer dedicated phone CSS/touch adjustments under coarse-pointer/phone breakpoints.

**Tech Stack:** Go 1.27 (`GOOS=js GOARCH=wasm`), TypeScript, Vite 8, WebRTC DataChannels, `CompressionStream("deflate-raw")`, lightweight QR encoder/decoder (`qrcode` + `jsqr`), Service Worker + Web App Manifest, Playwright.

**Spec:** [docs/superpowers/specs/2026-12-16-offline-p2p-phone-ui-design.md](file:///c:/Users/nikla/OneDrive/Documents/ChatGPT/NotLiero/docs/superpowers/specs/2026-12-16-offline-p2p-phone-ui-design.md)

## Global Constraints

- Go and TypeScript files: max 300 lines/file, 160 chars/line, 60 lines/function, complexity 15, nesting 4 (`quality_test.go`, `eslint.config.js`).
- Keep 100% of gameplay simulation in Go; never accept client position, damage, loot, or progression updates.
- P2P rooms cap at 10 players (`p2pCapacity = 10`), use local-only stats, disable shop/stash/armor progression, and show a clear in-UI notice.
- Offline operation: `iceServers: []`, relative asset paths (`./`), no internet signaling server required.
- Generated artifacts (`web/public/sim.wasm`, `web/public/wasm_exec.js`, `web/dist/`) stay out of git.
- `npm run check` must pass with zero warnings; `gofmt` on Go changes, Prettier on browser changes; update `DESIGN.md` and `README.md`.

## Review Focus

1. **11th player attempting to join a full P2P room** — `p2pHub.addPeer` must reject cleanly with `"room full (10/10)"` and the host UI must disable "Add Player" at 10/10 without crashing or evicting existing pilots.
2. **Corrupted, truncated, or wrong-type (Offer pasted into Answer box) invite code** — `decodeSignal` must reject with a clear user-facing error instead of throwing an unhandled promise rejection.
3. **Slow/stalled peer WebRTC DataChannel during 30 Hz combat** — `p2p_host.ts` must skip sending frames when `stream.bufferedAmount > 65536` so slow phones drop frames instead of accumulating multi-second lag.
4. **Offline startup when `/catalog` fails or times out** — `web/client.ts` must never get stuck on "Catalog unavailable"; it must immediately present the Offline P2P (Host / Join) entry screen.
5. **Phone landscape viewport with safe-area insets and narrow portrait viewport** — touch controls, HUD, pack strip, and P2P QR panel must stay inside the viewport without horizontal overflow or overlapping critical controls.

---

### Task 1: Pure-Go Simulation Split, 10-Player `p2pHub` & Optional TLS

**Files:**
- Create: `profile_types.go`
- Create: `p2p_hub.go`
- Create: `p2p_hub_test.go`
- Modify: `profile.go` (add `//go:build !js`, move `Profile`, `cleanName`, `callsign` to `profile_types.go`)
- Modify: `main.go` (add `//go:build !js`, add optional `RIFT_TLS_CERT`/`RIFT_TLS_KEY` TLS listen)
- Modify: `rooms.go` (add `//go:build !js`)
- Modify: `economy_test.go` (if needed, add `//go:build !js` if it imports server-only symbols)

**Interfaces:**
- Consumes: `Raid`, `Pilot`, `Input`, `Profile`, `room`, `deploy`, `recordExtract`, `tools`, `holdTicks`, `finished` (move `finished` to `raid.go` so both `rooms.go` and `p2p_hub.go` share it).
- Produces:
  - `const p2pCapacity = 10`
  - `type p2pHub struct` with methods:
    - `newP2PHub(seed uint64) *p2pHub`
    - `(h *p2pHub) addPeer(id, name string) error`
    - `(h *p2pHub) removePeer(id string)`
    - `(h *p2pHub) submit(id string, in Input)`
    - `(h *p2pHub) step() map[string][]byte`

- [ ] **Step 1: Write failing Go unit tests in `p2p_hub_test.go`**

Test cases:
- `TestP2PCapacityLimit`: adding 10 peers succeeds; 11th returns error containing `"full"`. Removing 1 peer allows a new peer to join.
- `TestP2PShopDisabled`: submitting `Input{Buy: 2}` or `Input{BuyArmor: 1}` leaves `Stash`/`Locker`/`Bank` unchanged and sets no items.
- `TestP2PNoProgressionOnExtract`: deploy peer with loaner gear, force extraction (`Status = "secured"` then `step()`), verify `Status == "banked"`, `Report != nil`, and `Stash`/`Locker`/`Bank`/`Earned` remain zeroed (no carry-over to next raid).
- `TestP2PDisconnectDropsPack`: deploy live peer with cargo/bag, call `removePeer`, verify pilot is removed and loot drops in world.

- [ ] **Step 2: Run `go test -run TestP2P .`**

Expected: FAIL (`newP2PHub` undefined).

- [ ] **Step 3: Split `profile_types.go`, move `finished` to `raid.go`, add `//go:build !js` to `main.go`, `rooms.go`, `profile.go`, and add optional TLS in `main.go`**

In `main.go`: if both `RIFT_TLS_CERT` and `RIFT_TLS_KEY` env vars are non-empty, log `"https://"` + addr and call `server.ListenAndServeTLS(cert, key)`; otherwise keep `server.ListenAndServe()`.

- [ ] **Step 4: Implement `p2p_hub.go`**

Pure-Go single-writer hub managing `raid` (Frontier) and lazy `vault` (Vault Run), capped at `p2pCapacity = 10`. Ephemeral `Profile{Name: cleanName(name)}` per peer; `Buy`/`BuyArmor` ignored; deployment forces loaner gear (`Gear < 2`) and empty armor (`outfit{}`) with no disk I/O; extraction calls `recordExtract(p)` and marks `p.Status = "banked"` without calling `deposit`. `step()` advances active rooms and returns `map[string][]byte` of JSON snapshots when active or dirty.

- [ ] **Step 5: Run `go vet . && go test .`**

Expected: PASS including `TestP2P*` and `TestStructure` (AST limits).

- [ ] **Step 6: Commit**

```bash
git add profile_types.go profile.go main.go rooms.go raid.go p2p_hub.go p2p_hub_test.go
git commit -m "feat: add pure-Go 10-player p2pHub and build-tag split"
```

---

### Task 2: Go WASM Bridge, Build Script & Host Web Worker

**Files:**
- Create: `wasm_js.go` (`//go:build js && wasm`)
- Create: `scripts/build-wasm.mjs`
- Create: `web/sim_worker.ts`
- Modify: `package.json` (add `build:wasm`, update `build` to run `node scripts/build-wasm.mjs && tsc --noEmit && vite build web --base=./`)
- Modify: `.gitignore` (ignore `web/public/sim.wasm` and `web/public/wasm_exec.js`)

**Interfaces:**
- Consumes: `p2pHub` (`newP2PHub`, `addPeer`, `removePeer`, `submit`, `step`), `tools` from Task 1.
- Produces:
  - `globalThis.__riftWasm` in WASM worker: `{ init(seed: number), catalog(): string, addPeer(id: string, name: string): string, removePeer(id: string), input(id: string, raw: string), step(): string }`
  - `web/sim_worker.ts` Worker protocol:
    - Inbound: `{ type: "init", seed: number }`, `{ type: "addPeer", id: string, name: string }`, `{ type: "removePeer", id: string }`, `{ type: "input", id: string, raw: string }`, `{ type: "stop" }`
    - Outbound: `{ type: "ready", catalog: string }`, `{ type: "peerResult", id: string, ok: boolean, error?: string }`, `{ type: "frames", frames: Record<string, string> }`, `{ type: "error", message: string }`

- [ ] **Step 1: Implement `wasm_js.go` (`//go:build js && wasm`)**

Expose `init`, `catalog`, `addPeer`, `removePeer`, `input`, `step` on `js.Global().Get("__riftWasm")` (returning JSON strings for structured results so JS/WASM boundary is simple and allocation-safe) and block `main()` with `select{}`. Keep every function ≤ 60 lines and file ≤ 300 lines.

- [ ] **Step 2: Create `scripts/build-wasm.mjs` and update `package.json` & `.gitignore`**

`scripts/build-wasm.mjs` creates `web/public/`, runs `GOOS=js GOARCH=wasm go build -o web/public/sim.wasm .`, locates `wasm_exec.js` under `$(go env GOROOT)/lib/wasm/wasm_exec.js` (fallback `misc/wasm/wasm_exec.js`), and copies it to `web/public/wasm_exec.js`.

- [ ] **Step 3: Implement `web/sim_worker.ts`**

Classic/module Worker that loads `./wasm_exec.js` + fetches `./sim.wasm`, instantiates Go WASM, handles `init`/`addPeer`/`removePeer`/`input`/`stop`, and runs a `setInterval` at `1000 / 30` ms calling `__riftWasm.step()` and posting non-empty frames to the main thread.

- [ ] **Step 4: Verify WASM compilation and full build**

Run: `npm run build && go test .`
Expected: `web/public/sim.wasm`, `web/public/wasm_exec.js`, and `web/dist/` build cleanly with zero TypeScript errors; `TestStructure` passes on `wasm_js.go`.

- [ ] **Step 5: Commit**

```bash
git add wasm_js.go scripts/build-wasm.mjs web/sim_worker.ts package.json .gitignore
git commit -m "feat: add Go WASM simulation bridge and host Web Worker"
```

---

### Task 3: Offline Signal Codec, QR Encoder/Scanner & Local Stats

**Files:**
- Install: `qrcode` (`@types/qrcode`) and `jsqr` (lightweight offline QR encode/decode)
- Create: `web/p2p_signal.ts`
- Create: `web/qr.ts`
- Create: `web/p2p_stats.ts`
- Test: `tests/p2p_signal.unit.mjs`
- Modify: `package.json` (include `tests/p2p_signal.unit.mjs` in `npm run check`)

**Interfaces:**
- Produces:
  - `web/p2p_signal.ts`:
    - `type SignalPayload = { v: 1; t: "o" | "a"; s: string; n?: string }`
    - `encodeSignal(payload: SignalPayload): Promise<string>` (strips redundant SDP lines, `deflate-raw` compresses, base64url encodes with `"RIFT1:"` prefix)
    - `decodeSignal(code: string, expectedType?: "o" | "a"): Promise<SignalPayload>` (throws descriptive `Error` on malformed/corrupted/wrong-type code)
    - `compressText(text: string): Promise<Uint8Array>` / `decompressText(data: Uint8Array): Promise<string>`
  - `web/qr.ts`:
    - `renderQR(canvas: HTMLCanvasElement, text: string): Promise<void>`
    - `startScanner(video: HTMLVideoElement, onCode: (code: string) => void, onError: (msg: string) => void): () => void` (uses `getUserMedia({ video: { facingMode: "environment" } })` + `jsQR` frame loop; returns stop/cleanup callback)
  - `web/p2p_stats.ts`:
    - `type LocalStats = { runs: number; extractions: number; kills: number; bestAmber: number; callsign: string }`
    - `loadStats(storage?: Storage): LocalStats`
    - `saveCallsign(name: string, storage?: Storage): LocalStats`
    - `recordRun(extracted: boolean, amber: number, kills: number, storage?: Storage): LocalStats`
    - `resetStats(storage?: Storage): LocalStats`

- [ ] **Step 1: Write failing unit tests in `tests/p2p_signal.unit.mjs`**

Test cases:
- `encodeSignal` -> `decodeSignal` round-trip preserves `"o"` and `"a"` SDP + callsign and produces compact `"RIFT1:..."` output.
- `decodeSignal` rejects garbage strings, truncated base64, invalid prefix, and wrong `expectedType` (`"o"` when `"a"` expected) with descriptive errors.
- `compressText` -> `decompressText` round-trips a realistic snapshot JSON string.
- `loadStats` / `recordRun` / `saveCallsign` / `resetStats` update and persist counts cleanly against a mock `Storage` and recover from corrupted JSON.

- [ ] **Step 2: Run `node --experimental-strip-types --test tests/p2p_signal.unit.mjs`**

Expected: FAIL (modules missing).

- [ ] **Step 3: Install `qrcode`, `@types/qrcode`, `jsqr` and implement `web/p2p_signal.ts`, `web/qr.ts`, `web/p2p_stats.ts`**

Keep each file focused and well under 260 lines.

- [ ] **Step 4: Run unit tests and ESLint**

Run: `node --experimental-strip-types --test tests/p2p_signal.unit.mjs && npx eslint web/p2p_signal.ts web/qr.ts web/p2p_stats.ts --max-warnings 0`
Expected: PASS with zero warnings.

- [ ] **Step 5: Commit**

```bash
git add package.json package-lock.json web/p2p_signal.ts web/qr.ts web/p2p_stats.ts tests/p2p_signal.unit.mjs
git commit -m "feat: add offline signal codec, QR helpers and local P2P stats"
```

---

### Task 4: P2P Host/Peer WebRTC Transport & Client Integration

**Files:**
- Create: `web/transport.ts`
- Create: `web/p2p_host.ts`
- Create: `web/p2p_peer.ts`
- Create: `web/p2p_ui.ts`
- Create: `web/p2p.css`
- Modify: `web/client.ts` (switch from raw `WebSocket` to `GameTransport`, support offline P2P startup & mode switch, show P2P local-stats info banner, disable Shop tab in P2P mode, record local stats on raid end)
- Modify: `web/spectate.ts` (accept `{ send: (raw: string) => void }` instead of concrete `WebSocket`)
- Modify: `web/discovery.ts` (use relative `./catalog` with 2.5s timeout)
- Modify: `web/profile.ts` (use relative `./profiles`, skip fetch in P2P mode)
- Modify: `web/index.html` (add P2P mode button, P2P info banner, P2P pairing modal/drawer container, local stats strip)

**Interfaces:**
- Consumes: `web/sim_worker.ts`, `web/p2p_signal.ts`, `web/qr.ts`, `web/p2p_stats.ts`.
- Produces:
  - `web/transport.ts`:
    - `type TransportMode = "server" | "p2p-host" | "p2p-peer"`
    - `type GameTransport = { mode: TransportMode; send(raw: string): void; onFrame(cb: (raw: string) => void): void; onClose(cb: (reason: string) => void): void; close(): void }`
    - `createServerTransport(): GameTransport`
  - `web/p2p_host.ts`:
    - `startHost(callsign: string): Promise<{ transport: GameTransport; catalog: Frame["Tools"]; createInvite(): Promise<{ slotId: string; code: string; acceptAnswer(code: string): Promise<void>; cancel(): void }>; peers(): { id: string; name: string; state: string }[]; onPeersChange(cb: () => void): void; count(): number }>`
    - Enforces 10-player max (`1 host + 9 peers`), skips `stream` send if `bufferedAmount > 65536`, uses `{ iceServers: [] }`, compresses frames on `stream` DataChannel, removes disconnected peers in worker.
  - `web/p2p_peer.ts`:
    - `startPeer(callsign: string, offerCode: string): Promise<{ answerCode: string; ready: Promise<{ transport: GameTransport; catalog: Frame["Tools"] }>; cancel(): void }>`
    - Uses `{ iceServers: [] }`, receives `catalog` over `control` channel, streams `Input`/`Frame` over `stream` channel.
  - `web/p2p_ui.ts`:
    - `initP2PUI(callbacks: { onConnected: (transport: GameTransport, tools: Frame["Tools"], hostApi?: HostAPI) => void; isOffline: boolean }): { open(tab?: "entry" | "host" | "join"): void; updateStats(): void }`

- [ ] **Step 1: Implement `web/transport.ts`, `web/p2p_host.ts`, and `web/p2p_peer.ts`**

Ensure `p2p_host.ts` waits for `iceGatheringState === "complete"` (or 2.5s timeout after first candidate), handles `control` + `stream` DataChannels, enforces `MAX_PLAYERS = 10`, and drops frames when `stream.bufferedAmount > 65536`.

- [ ] **Step 2: Implement `web/p2p_ui.ts` and `web/p2p.css`**

Include:
- Entry view: Callsign input, **Host Offline Room** button, **Join Offline Room** button, local stats summary + Reset button, and clear notice: *"Offline P2P · Up to 10 players · Stats stay local on this device. Progression and shop are disabled for now."*
- Host view: Connected players list (`X / 10`), **Add Player** button (disabled at 10/10) showing Offer QR + Copy/Share buttons + Answer camera scan / paste input, and **Back to Lobby / Deploy** toggle.
- Join view: Offer camera scan / paste input → Answer QR + Copy/Share buttons → status indicator until connected.

- [ ] **Step 3: Wire `web/client.ts`, `web/spectate.ts`, `web/discovery.ts`, `web/profile.ts`, and `web/index.html`**

- `web/client.ts` probes `./catalog`; if reachable, connects Server transport and shows an **"Offline P2P"** button in the lobby; if unreachable, opens the P2P UI immediately instead of showing "Catalog unavailable".
- When in P2P mode (`body.p2p`): show `P2P · LOCAL` header badge and `X/10 ONLINE`, show the P2P info banner in lobby, disable Shop tab with an unavailable notice, hide non-loaner stash/armor slots, and record run outcomes into `p2p_stats.ts`.
- Keep `web/client.ts` ≤ 300 lines (extract small helpers if needed).

- [ ] **Step 4: Run build, ESLint, and existing server Playwright tests**

Run: `npm run build && npx eslint web/*.ts --max-warnings 0 && npx playwright test tests/raid.spec.js`
Expected: PASS; existing server mode is completely unaffected.

- [ ] **Step 5: Commit**

```bash
git add web/transport.ts web/p2p_host.ts web/p2p_peer.ts web/p2p_ui.ts web/p2p.css web/client.ts web/spectate.ts web/discovery.ts web/profile.ts web/index.html
git commit -m "feat: add offline WebRTC P2P host/peer transport and QR pairing UI"
```

---

### Task 5: Offline PWA Caching & Dedicated Phone UI

**Files:**
- Create: `web/public/manifest.webmanifest`
- Create: `scripts/gen-sw.mjs` (generates `web/dist/sw.js` with exact hashed asset list from `web/dist/` after Vite build)
- Create: `web/phone.css`
- Modify: `web/index.html` (add manifest link, theme-color, apple-mobile-web-app meta tags, rotate-hint element)
- Modify: `web/touch.ts` (guard canvas touch-aim near controls, wire dismissible portrait rotate hint, register `./sw.js` or register in `web/client.ts`)
- Modify: `web/touch.css` (import/coordinate with `web/phone.css`, refine tablet vs phone sizing)
- Modify: `package.json` (run `node scripts/gen-sw.mjs` at end of `build`)

**Interfaces:**
- Produces:
  - `web/dist/manifest.webmanifest` and `web/dist/sw.js` (cache-first for static assets including `sim.wasm` and `wasm_exec.js`; network-first for `./catalog` and `./profiles`).
  - `web/phone.css`:
    - Landscape phone (`@media (pointer: coarse) and (max-height: 520px)`): 96px stick / 38px nub, 46px ergonomic action cluster (`JUMP`/`HOOK` emphasized), compact top header, slim `#meters`, compact horizontal `#pack` strip clear of thumbs, scaled `#tracker`, `#warning`, `#death-banner`, `#spectate-bar`.
    - Portrait phone (`@media (max-width: 600px)`): full-width scrollable lobby & P2P QR panel with ≥ 44px tap targets, dismissible `#rotate-hint` banner during live play, scaled controls so portrait play remains usable.

- [ ] **Step 1: Add `web/public/manifest.webmanifest`, `scripts/gen-sw.mjs`, and Service Worker registration**

`scripts/gen-sw.mjs` walks `web/dist/`, writes `web/dist/sw.js` with a content-hashed `CACHE_NAME` and precache list of every static asset (`./`, `./index.html`, `./sim.wasm`, `./wasm_exec.js`, `./manifest.webmanifest`, `./assets/*`). Static requests serve cache-first; `/catalog` and `/profiles` use network-first without caching failures. Register `./sw.js` on load when `"serviceWorker" in navigator`.

- [ ] **Step 2: Implement `web/phone.css` and refine `web/touch.ts` & `web/touch.css`**

Before editing CSS/HTML, consult the `modern-web-guidance` skill. Ensure desktop mouse/keyboard viewports are unchanged, all phone tap targets are ≥ 44px, and safe-area insets (`env(safe-area-inset-*)`) are respected on notched phones.

- [ ] **Step 3: Run build and ESLint**

Run: `npm run build && npx eslint web/*.ts --max-warnings 0`
Expected: PASS; `web/dist/sw.js` and `web/dist/manifest.webmanifest` exist and list `sim.wasm` and `wasm_exec.js`.

- [ ] **Step 4: Commit**

```bash
git add web/public/manifest.webmanifest scripts/gen-sw.mjs web/phone.css web/touch.ts web/touch.css web/index.html web/client.ts package.json
git commit -m "feat: add offline PWA Service Worker and dedicated phone UI"
```

---

### Task 6: Playwright P2P & Phone UI Tests, Documentation & Full Verification

**Files:**
- Create: `tests/p2p.spec.js`
- Create: `tests/phone.spec.js`
- Modify: `DESIGN.md` (document Go-WASM offline P2P architecture, 10-player cap, local-only stats, QR/Share pairing, PWA cache, and phone UI)
- Modify: `README.md` (document offline P2P setup, HTTPS/PWA notes, optional `RIFT_TLS_CERT`/`RIFT_TLS_KEY`, and phone controls)

**Interfaces:**
- Verifies all end-to-end flows from Tasks 1–5.

- [ ] **Step 1: Write `tests/p2p.spec.js`**

Tests:
1. **Two-page real WebRTC P2P flow:** Page A opens Offline P2P → enters callsign `"Host1"` → clicks Host Offline Room → clicks Add Player → reads Offer code. Page B opens Offline P2P → enters callsign `"Peer2"` → pastes Offer code → gets Answer code. Page A pastes Answer code → verifies both pages show `2/10 ONLINE`, local-stats/no-progression info banner is visible, Shop tab is disabled, and both pilots can deploy and receive live gameplay snapshots.
2. **Offline startup fallback:** Block `/catalog` route with `page.route("**/catalog", (r) => r.abort())` → load page → verify P2P Offline entry UI appears immediately (not stuck on "Catalog unavailable").
3. **Malformed invite code error handling:** Paste invalid code into Join input → verify inline error message appears without uncaught page errors.

- [ ] **Step 2: Write `tests/phone.spec.js`**

Tests:
1. **Landscape phone (`844×390`, `hasTouch: true`):** Host P2P room, deploy into raid, verify `#touch-ui`, `#pad-move`, `#pad-actions` are visible, within viewport bounds, no horizontal overflow (`scrollWidth <= innerWidth`), and `#pad-move` does not overlap `#pad-actions`.
2. **Portrait phone (`390×844`, `hasTouch: true`):** Verify lobby and P2P QR panel fit cleanly within `390px` width without horizontal overflow, and live play displays the dismissible rotate hint.

- [ ] **Step 3: Update `DESIGN.md` and `README.md`**

Document offline P2P mode, 10-player cap, local-only stats (no progression), PWA caching, optional TLS flags, and phone UI.

- [ ] **Step 4: Run `gofmt`, Prettier, and full `npm run check`**

Run: `gofmt -w . ; npx prettier --write web/*.ts web/*.css web/index.html tests/*.js tests/*.mjs scripts/*.mjs ; npm run check`
Expected: PASS with zero errors and zero warnings across TypeScript, Vite/WASM build, ESLint, Node unit tests, `go vet`, `go test` (including `TestStructure`), and all Playwright specs.

- [ ] **Step 5: Commit**

```bash
git add tests/p2p.spec.js tests/phone.spec.js DESIGN.md README.md
git commit -m "test: add P2P WebRTC and phone UI Playwright tests and update docs"
```
