# Crisp Icon-First World Markers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace blurry 960×540 canvas text with a native-DPI 2D overlay canvas rendering crisp icon-first markers, edge pointers, pilot callsigns, and proximity-only `[F]` / `[E]` prompts.

**Architecture:** Add a transparent `#overlay` `<canvas>` stacked directly over `#view` in `web/index.html` and `web/style.css`. Implement a pure coordinate/sizing/icon module (`web/markers.ts` and `web/marker_icons.ts`) invoked by `web/scene.ts` after WebGL rendering, and strip blurry world-space text from `web/chase.ts`, `web/gates.ts`, `web/navigation.ts`, and `web/actors.ts`.

**Tech Stack:** TypeScript, HTML5 2D Canvas (high-DPI), Three.js (existing), CSS Grid, Node test runner + Playwright.

**Spec:** `docs/superpowers/specs/2026-12-16-crisp-world-markers-design.md`

## Global Constraints
- `CODING_STANDARDS.md`: max 300 lines/file (split before 260), max 160 chars/line, max 60 lines/function, complexity <= 15, nesting <= 4, one statement per line.
- Keep WebGL canvas (`#view`) at `960 × 540` (with `768 × 432` adaptive fallback) and never let `#overlay` capture pointer events.
- Run Prettier on browser changes and `npm run check` with zero warnings after the last edit.
- Update `DESIGN.md` if client rendering architecture notes change.

## Review Focus
- Camera shake misalignment: overlay must apply the exact same `kick.x` / `kick.y` offset (scaled from 960×540 world space to CSS pixels) so markers stay locked to sprites during explosions.
- Lobby / hidden / spectating transitions: `#overlay` must clear completely when not `visible` (lobby) and skip proximity `[F]` / `[E]` prompts while `spectating`.
- Zero-sized or resized viewport / DPR changes: overlay backing store must resize cleanly when `clientWidth`, `clientHeight`, or `devicePixelRatio` changes without throwing on 0×0 dimensions.
- Buried caches: buried caches (`row[col] === "#"`) must NOT render overlay pips or `[F]` prompts until exposed.
- Touch / pointer pass-through: `#overlay` must have `pointer-events: none` so mouse aiming, grappling, and touch controls on `#view` are unaffected.

---

### Task 1: Add `#overlay` Canvas & Grid Stacking

**Files:**
- Modify: `web/index.html:13-16`
- Modify: `web/style.css:21-29`

**Interfaces:**
- Produces: `<canvas id="overlay" aria-hidden="true"></canvas>` stacked over `#view` via shared CSS grid cell (`grid-area: 1 / 1`) with `pointer-events: none`.

- [ ] **Step 1: Add `<canvas id="overlay" aria-hidden="true"></canvas>` immediately after `<canvas id="view"></canvas>` in `web/index.html`**
- [ ] **Step 2: Update `web/style.css` so `canvas` uses `grid-area: 1 / 1` and `#overlay` sets `pointer-events: none; z-index: 1;`**
- [ ] **Step 3: Verify `npm run build` succeeds**

Run: `npm run build`
Expected: Exit code 0 with no TypeScript or Vite errors.

---

### Task 2: Pure Projection Helper & High-DPI Vector Icon Module

**Files:**
- Create: `web/marker_icons.ts`
- Test: `tests/markers.unit.mjs`

**Interfaces:**
- Produces:
  - `project(worldX: number, worldY: number, eye: Point, kick: { x: number; y: number }, scaleX: number, scaleY: number): { x: number; y: number }`
  - `drawKeyPrompt(c: Paint, x: number, y: number, key: string, text: string, accent: string): void`
  - `drawCachePip(c: Paint, x: number, y: number, kind: "weapon" | "armor" | "amber" | "pack", color: string, rare: boolean): void`
  - `drawCoreMarker(c: Paint, x: number, y: number, now: number): void`
  - `drawGateBeacon(c: Paint, x: number, y: number, color: string, prompt: boolean): void`
  - `drawEdgePointer(c: Paint, me: Point, target: Point, color: string, kind: "exit" | "core" | "target", alpha: number, minDist: number, cssW: number, cssH: number): void`
  - `drawCallsign(c: Paint, x: number, y: number, name: string, self: boolean): void`

- [ ] **Step 1: Write unit test `tests/markers.unit.mjs` covering `project()`**
  Assert:
  - World point at `eye` with zero shake maps to `(0, 0)`.
  - World point `(eye.X + 80, eye.Y + 45)` (viewport center in 160×90 tiles) maps to `(cssW / 2, cssH / 2)` for `scaleX = cssW / 960`, `scaleY = cssH / 540`.
  - Positive camera `kick.x` shifts projected screen `x` left by `kick.x * scaleX`, and positive `kick.y` shifts projected screen `y` down by `kick.y * scaleY` (matching Three.js orthographic camera where +Y is up).

- [ ] **Step 2: Run unit test to verify it fails**

Run: `node --test tests/markers.unit.mjs`
Expected: FAIL (module not found).

- [ ] **Step 3: Implement `web/marker_icons.ts`**
  Keep under 220 lines, every function <= 60 lines. Use `Math.round` on pixel coordinates for crisp 1px borders and text baselines. Use `"600 11px 'IBM Plex Mono', monospace"` for keycaps/callsigns and `"700 12px 'Space Grotesk', sans-serif"` for proximity item names.

- [ ] **Step 4: Run unit test to verify it passes**

Run: `node --test tests/markers.unit.mjs`
Expected: PASS.

---

### Task 3: High-DPI Overlay Orchestrator (`web/markers.ts`)

**Files:**
- Create: `web/markers.ts`
- Modify: `web/scene.ts:1-25,180-230`

**Interfaces:**
- Consumes: all exports from `web/marker_icons.ts`, `Frame` / `Point` from `web/scene.ts`, `width` / `height` / `scale` from `web/art.ts`.
- Produces: `createMarkers(view: HTMLCanvasElement): (f: Frame, showMap: boolean, eye: Point, kick: { x: number; y: number }, now: number, visible: boolean) => void`

- [ ] **Step 1: Implement `web/markers.ts`**
  - Locate `#overlay` from `view.parentElement?.querySelector<HTMLCanvasElement>("#overlay")` (gracefully no-op if absent).
  - Sync backing dimensions to `Math.round(cssW * dpr)` × `Math.round(cssH * dpr)` only when changed, and bail cleanly when `cssW === 0 || cssH === 0`.
  - When `!visible`, clear the overlay once and return.
  - Otherwise clear, set transform `c.setTransform(dpr, 0, 0, dpr, 0, 0)`, and render:
    1. Visible gates (`drawGateBeacon`, with `prompt = live && (me.Cargo > 0 || Boolean(me.Bag?.length)) && dist <= 8`).
    2. Unburied caches within 14 tiles (`drawCachePip`; plus `drawKeyPrompt(c, x, y - 22 * sy, "F", title, color)` only when `live && dist <= 4.2`).
    3. Cores (`drawCoreMarker`).
    4. Live pilot callsigns (`drawCallsign`).
    5. Edge pointers when `live && !showMap` (exit when carrying cargo/bag, core hint when `me.Cores === 0` and `(me.Mission === 2 || coreDist < 190)`, rival carrier when `f.Carrier`).

- [ ] **Step 2: Wire `createMarkers` in `web/scene.ts`**
  - Initialize `const paintMarkers = createMarkers(canvas);` in `createView`.
  - Invoke `paintMarkers(f, showMap, eye, kick, now, visible);` right after `renderer.render(scene, camera);`.
  - Ensure `web/scene.ts` stays <= 300 lines.

- [ ] **Step 3: Run `npm run build` to verify types and bundle**

Run: `npm run build`
Expected: Exit code 0.

---

### Task 4: Remove Blurry World-Canvas Text & Update Docs

**Files:**
- Modify: `web/chase.ts:22-30,196-250` (remove `tag()` and `drawCacheTag()`, keep props, buried cracks, lights, and core orb)
- Modify: `web/gates.ts:51-55` (remove `EXTRACT` and `▲` text on the 960×540 canvas)
- Modify: `web/navigation.ts:1-115` (remove `chevron()` and edge pointer calls; keep `drawStrip()` minimap)
- Modify: `web/actors.ts:130-143,214-216` (remove `callsign()` from low-res world canvas)
- Modify: `DESIGN.md` (mention native-DPI marker overlay in Client and verification)

- [ ] **Step 1: Clean up `web/chase.ts`, `web/gates.ts`, `web/navigation.ts`, `web/actors.ts`**
  Remove the old blurry text functions and unused imports so ESLint passes with zero warnings.

- [ ] **Step 2: Update `DESIGN.md` client section with one sentence on the native-DPI overlay for crisp icon-first world markers**

- [ ] **Step 3: Add Playwright assertion in `tests/raid.spec.js` verifying `#overlay` is present, non-interactive (`pointer-events: none`), and matches `#view` bounding box during live play**

- [ ] **Step 4: Run Prettier on modified web files and run full `npm run check` + `node --test tests/markers.unit.mjs`**

Run: `npx.cmd prettier --write web/index.html web/style.css web/marker_icons.ts web/markers.ts web/scene.ts web/chase.ts web/gates.ts web/navigation.ts web/actors.ts tests/raid.spec.js tests/markers.unit.mjs`
Run: `node --test tests/markers.unit.mjs`
Run: `npm run check`
Expected: Zero errors, zero warnings, all unit, Go, and Playwright tests pass.
