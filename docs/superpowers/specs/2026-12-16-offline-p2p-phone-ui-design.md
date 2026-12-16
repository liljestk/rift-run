# Offline P2P Multiplayer & Phone UI Design

## Intent & Why

Allow players to play **Rift Run · Frostline** together on iPads and phones with **no internet connection or dedicated server** (e.g. local Wi-Fi or a phone hotspot), while keeping the existing Go HTTP/WebSocket server mode intact. At the same time, upgrade the touch interface from tablet-only to a genuine **phone UI** that is comfortable and uncluttered on small screens.

## Goals

- **Offline browser-to-browser P2P multiplayer** between iPads and phones (and desktops) on local Wi-Fi/hotspot, with zero internet or signaling server required.
- **10-player cap** in P2P rooms (1 host + up to 9 peers).
- **Local-only stats, no progression for now** in P2P mode, with clear in-UI info explaining that stats stay local to the device and progression/shop are disabled.
- **Offline app launch** via PWA manifest + Service Worker caching the app shell and simulation binary after first visit.
- **Dedicated phone UI** for both lobby/pairing (portrait & landscape) and live gameplay (landscape-first with usable portrait fallback).
- **Zero simulation duplication**: keep 100% of gameplay logic in Go per `CODING_STANDARDS.md`.

## Non-Goals

- Persistent cross-device progression, shop purchases, or synced profiles in P2P mode.
- Internet NAT traversal (TURN relays) or public matchmaking / room browsers.
- Host migration if the host leaves mid-raid.
- Native iOS/Android app store wrappers (this stays a browser PWA).

## Anti-Goals

- Rewriting or duplicating Go simulation physics/combat/world-gen in TypeScript.
- Breaking or regressing the existing Go HTTP/WebSocket server mode or `npm run check`.
- Leaving users stuck on "Catalog unavailable" when launching offline.
- Crowding phone viewports with oversized iPad touch pads or overlapping HUD bars.

## Constraints

- **Offline LAN/hotspot**: WebRTC ICE uses local host/mDNS candidates (`iceServers: []`); no STUN/TURN or internet signaling server.
- **iOS/iPadOS Safari & Android Chrome**: Must work in Safari 16.4+ and Chrome. Camera QR scanning requires HTTPS (available when hosted as a PWA or on localhost); Copy/Share fallback must work everywhere even without camera permissions.
- **Engineering standards (`CODING_STANDARDS.md`)**: Every Go and TS file ≤ 300 lines, lines ≤ 160 chars, functions ≤ 60 lines, complexity ≤ 15, nesting ≤ 4. Keep generated build artifacts (`sim.wasm`, `wasm_exec.js`, `web/dist`) out of git.
- **Gameplay ownership**: Go remains the single simulation authority. Clients send intent (`Input`) only; host runs Go simulation in WASM and broadcasts cropped `Frame` snapshots.

## Approaches Considered

1. **Go-WASM Host + WebRTC DataChannels + QR & Share-Code Pairing + Offline PWA (Chosen)**
   - Compiles the existing Go simulation to WebAssembly (`sim.wasm`) running in a Web Worker on the host device. Peers connect via WebRTC DataChannels in a star topology (max 10 players). Offline pairing uses compact compressed offer/answer codes via QR code display + camera scan, with Copy/Share fallback. Service Worker caches everything for offline launch.
   - *Why chosen:* Preserves Go as the single gameplay source of truth, works 100% offline on iPads/phones, and makes pairing multiple players fast with QR codes while keeping Copy/Share as a universal fallback.
2. **Go-WASM Host + WebRTC + Copy/Share Only (No QR)**
   - Same architecture without QR generation/scanning.
   - *Trade-off:* Slightly smaller bundle and no camera permission prompt, but tedious when pairing 4–10 players in person.
3. **Pure TypeScript P2P Simulation**
   - Re-implementing the simulation in JS/TS.
   - *Rejected:* Duplicates ~20 Go files, violates `CODING_STANDARDS.md`, and guarantees gameplay divergence.

## Architecture & Design

### 1. Go Simulation & P2P Hub (`p2p_hub.go`, `wasm_js.go`, `profile_types.go`)

- **Build-tag split:**
  - Extract pure data types and helpers (`Profile`, `cleanName`, `callsign`) from `profile.go` into `profile_types.go` (no build tag).
  - Add `//go:build !js` to server-only files (`main.go`, `rooms.go`, `profile.go`, and server-only tests if any import `net/http`/`websocket`).
  - All core simulation files (`raid.go`, `world.go`, `biomes.go`, `enemies*.go`, `movement.go`, `shots.go`, `blasts.go`, `fracture.go`, `gates.go`, `gore.go`, `materials.go`, `physics.go`, `pursuit.go`, `contracts.go`, `arsenal.go`, `armor.go`, `inventory.go`, `magazine.go`, `snapshot.go`, `spectate.go`) remain pure Go with no build tags.
- **Pure-Go P2P Hub (`p2p_hub.go`):**
  - Enforces `p2pCapacity = 10` connected pilots (host + up to 9 peers). Rejects joins beyond 10.
  - Manages Frontier and Vault rooms with the same rules as `rooms.go`, except:
    - Profiles are ephemeral in-memory (`Profile{Name: callsign}`) with no disk I/O and **no progression** (no cross-raid stash/locker/amber carry-over).
    - Shop orders (`Buy`, `BuyArmor`) are rejected as disabled in P2P mode.
    - Extractions record `RunReport` (amber, bonus, cores, kills, finds) and mark status `"banked"` for the debrief UI, without adding items to `Stash`/`Locker` or banking `Bank`/`Earned`.
    - Every P2P raid starts with loaner weapons and free suits only (non-loaner stash & armor slots are locked/hidden in P2P loadout); field loot found during a raid works normally for that raid and reports in debrief.
  - Tested directly under native `go test .` (capacity cap at 10, shop disabled, disconnect drops pack, extraction produces debrief without progression persistence).
- **WASM Bridge (`wasm_js.go`, `//go:build js && wasm`):**
  - Thin `syscall/js` wrapper exposing global functions on `globalThis.__riftWasm`:
    - `init(seed)` — creates a `p2pHub`.
    - `catalog()` — returns JSON of `tools`.
    - `addPeer(id, name)` — adds a pilot (returns `{ ok, error }`).
    - `removePeer(id)` — removes a pilot and drops their pack if live.
    - `input(id, json)` — queues/applies `Input` for a pilot.
    - `step()` — advances active rooms by one 30 Hz tick and returns a map of `{ [peerId]: snapshotJson }` when dirty or active.
- **Build integration:**
  - A small Node build script (e.g. `scripts/build-wasm.mjs`) runs `GOOS=js GOARCH=wasm go build -o web/public/sim.wasm .` and copies `$(go env GOROOT)/lib/wasm/wasm_exec.js` (checking `misc/wasm/wasm_exec.js` fallback) to `web/public/wasm_exec.js`.
  - `web/public/sim.wasm` and `web/public/wasm_exec.js` are gitignored and generated during `npm run build` (Vite copies `web/public/` into `web/dist/`).

### 2. Host Web Worker (`web/sim_worker.ts`)

- Runs `wasm_exec.js` + `sim.wasm` off the main thread so 30 Hz simulation ticks and JSON serialization do not block WebGL rendering or touch input on phones/iPads.
- Accepts messages: `init`, `addPeer`, `removePeer`, `input`, `stop`.
- Runs a `setInterval` at `1000 / 30` ms, posting `{ type: "frames", frames: Record<string, string> }` back to the host main thread, which delivers the host's own frame locally and sends each peer's frame over their WebRTC DataChannel.

### 3. Transport Abstraction (`web/transport.ts`)

- Decouples `web/client.ts` from raw `WebSocket` behind a `GameTransport` interface:
  - `mode: "server" | "p2p-host" | "p2p-peer"`
  - `send(payload: string): void`
  - `onFrame(handler: (raw: string) => void): void`
  - `onClose(handler: (reason: string) => void): void`
  - `close(): void`
- **Startup flow:**
  - Tries `/catalog` (short timeout, e.g. 2.5s) to detect a reachable Go server.
  - If reachable: connects WebSocket `/raid` as today, and displays a **"Offline P2P"** mode button in the lobby so players can switch into P2P Host/Join at any time.
  - If unreachable (offline): immediately enters the Offline P2P entry screen (Host / Join) without erroring out on catalog load.

### 4. Offline WebRTC Networking & QR/Share Pairing (`web/p2p_signal.ts`, `web/p2p_host.ts`, `web/p2p_peer.ts`, `web/qr.ts`, `web/p2p_ui.ts`)

- **Topology:** Host-authoritative star (`1 host + ≤ 9 peers`).
- **ICE & DataChannels:**
  - `new RTCPeerConnection({ iceServers: [] })`.
  - Wait for `iceGatheringState === "complete"` (or 2.5s timeout after first local candidate) before generating the invite code so all local candidates are bundled into a single non-trickle SDP payload.
  - Two DataChannels per peer:
    - `control` (ordered, reliable): initial `catalog` JSON, peer `callsign`, connection status, room-full rejection.
    - `stream` (unordered, `maxRetransmits: 0`): 30 Hz `Input` (peer → host) and `Frame` snapshots (host → peer), skipping send if `bufferedAmount` exceeds a safe threshold (e.g. 64 KB) so slow phones never build latency queues.
  - Compress `Frame` payloads on `stream` with `CompressionStream("deflate-raw")` / `DecompressionStream("deflate-raw")` when supported, falling back to raw UTF-8 text.
- **Compact Signal Code (`web/p2p_signal.ts`):**
  - Strip unnecessary SDP attributes, serialize `{ v: 1, t: "o" | "a", s: sdp, n?: callsign }`, compress with `deflate-raw`, and encode as base64url prefixed with `RIFT1:`.
- **QR Code + Camera Scan (`web/qr.ts`):**
  - Generate crisp SVG/Canvas QR codes for Offer and Answer codes (using a lightweight dependency such as `qrcode` + `jsqr`, or `BarcodeDetector` when available with `jsqr` fallback for iOS Safari).
  - Always provide **Copy Code**, **Share** (`navigator.share` for AirDrop / Nearby Share), and **Paste Code** alongside QR scan/display so pairing works even without camera permissions or over plain HTTP.
- **Pairing UX (`web/p2p_ui.ts`):**
  - **Host:** Set callsign → "Host Offline Room" → opens a compact P2P drawer/panel showing connected players (`X / 10`), an **"Add Player"** button (disabled at 10/10) that creates a pending peer slot + Offer QR/code, and an **"Accept Answer"** scanner/paste box to complete that peer's handshake. Host can deploy into a raid or stay in lobby while peers are connected.
  - **Join:** Set callsign → "Join Offline Room" → scan/paste Host's Offer → displays Answer QR/code for Host to scan/paste → automatically enters the lobby once `control` + `stream` open and catalog arrives.
  - **Disconnects:** Peer disconnect notifies `sim_worker` (`removePeer`). Host disconnect triggers `onClose("Host disconnected")` on all peers and returns them to the P2P entry screen.

### 5. Local-Only Stats, No Progression & Info Notice (`web/p2p_stats.ts`)

- **Clear player info:**
  - In P2P lobby: visible info banner — *"Offline P2P · Up to 10 players · Stats stay local on this device. Progression and shop are disabled for now."*
  - In header: compact `P2P · LOCAL` pill replacing the server level/amber progression badge (showing `X/10` players online).
  - Shop tab in `#board`: clearly marked unavailable in P2P mode with a short explanation.
- **Local stats (`localStorage` key `rift_p2p_stats_v1`):**
  - Tracks per-device local counts: `runs`, `extractions`, `kills`, `bestAmber`, `lastCallsign`.
  - Updated when a P2P raid ends (extraction or casualty debrief), displayed in the P2P lobby/debrief, with a small "Reset local stats" option.

### 6. Offline PWA & HTTPS Delivery (`web/manifest.webmanifest`, `web/sw.js`, `main.go`)

- Use relative asset paths (`base: "./"` in Vite, relative `./manifest.webmanifest`, `./sw.js`, `./sim.wasm`, `./wasm_exec.js`, `./catalog`, `./profiles`) so `web/dist` works identically whether hosted at `/` or a subpath (e.g. GitHub Pages / Cloudflare Pages) over HTTPS.
- Add optional `RIFT_TLS_CERT` / `RIFT_TLS_KEY` support in `main.go` (defaulting to plain HTTP as today) so local LAN HTTPS hosting is also supported when desired (documented in `README.md`).
- Add `<link rel="manifest" href="./manifest.webmanifest">` and Apple mobile web app meta tags in `web/index.html`.
- Service Worker caches all built static assets (including `sim.wasm`, `wasm_exec.js`, fonts, `frostline.png`) so iPads and phones can reopen the app completely offline after loading it once.
- Network-first for `./catalog` and `./profiles` (never caching stale server API errors); cache-first for static assets with cache versioning per build.

### 7. Phone UI (`web/phone.css`, `web/touch.ts`, `web/touch.css`)

- **Lobby & Pairing on phones (portrait & landscape):**
  - Single-column stacked layout on narrow screens (`≤ 600px` wide) and compact two-column layout on landscape phones (`max-height: 520px` and `pointer: coarse`).
  - Tap targets ≥ 44×44px, readable typography, no clipped modals, smooth momentum scrolling, and safe-area padding (`env(safe-area-inset-*)`).
  - QR display scales cleanly to fit viewport height without scrolling off-screen.
- **Live Gameplay on phones (landscape-first):**
  - Compact virtual movement stick (`96px` base, `38px` nub) anchored bottom-left with safe-area insets.
  - Ergonomic right-side action cluster (`46px` buttons, `JUMP` and `HOOK` emphasized, `DASH`, `RLD`, `PICK`, `EXT`, `MAP` neatly arranged without blocking the center viewfinder).
  - Touch-on-canvas aim + fire (from `web/touch.ts`), ignoring touches starting inside control zones.
  - Compact live HUD: slim single-line header, condensed vitals (`#meters`), compact horizontal `#pack` bar positioned clear of thumbs, scaled `#tracker`, `#warning`, `#death-banner`, and `#spectate-bar`.
  - **Portrait live play:** Show a small, dismissible *"Rotate phone for best view"* prompt while keeping controls scaled so gameplay remains functional if the user stays in portrait.
- **Desktop unchanged:** All phone/touch rules remain scoped under `.touch` and coarse-pointer/small-viewport media queries so desktop keyboard+mouse UI is unaffected.

## What's Left to the Builder

- Exact npm packages for QR encode/decode (keep bundle small, zero-warning TypeScript/ESLint, offline-friendly).
- Exact Service Worker asset list generation (e.g. a small Vite plugin or post-build manifest injection into `sw.js`).
- Exact button coordinates/grid tuning for the landscape phone action cluster and responsive CSS breakpoints.
- Exact Go build-tag placement on existing test files if any tests reference `main.go`/`rooms.go` symbols.

## Verification Plan

- **Go tests (`go test .`):** Unit tests for `p2pHub` (10-player cap, shop disabled, local-only extraction debrief, disconnect pack drop) + AST structure test (`quality_test.go`) passing on all root Go files.
- **WASM build check:** `npm run build` compiles `sim.wasm` and bundles the web app cleanly with strict TypeScript.
- **Unit tests:** SDP signal encode/decode round-trip, local P2P stats persistence, QR payload round-trip.
- **Browser integration tests (Playwright):**
  - Existing two-browser server test continues to pass.
  - Two-page P2P test: Host creates offline room, exchanges Offer/Answer codes with Peer over real WebRTC in headless Chromium, both deploy and receive live snapshots, and P2P local-stats notice is visible.
  - Phone viewport test (e.g. 844×390 landscape & 390×844 portrait with `hasTouch: true`): verifies lobby, P2P panel, and live touch UI render without overflow or overlapping critical controls.
- **Full gate:** `npm run check` passes with zero warnings, `gofmt` on Go files, Prettier on web files, and `DESIGN.md` updated.
