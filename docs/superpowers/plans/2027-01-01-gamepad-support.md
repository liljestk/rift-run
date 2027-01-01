# Native Browser Gamepad API Support Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add full couch-mode W3C Gamepad API support (DualSense & Xbox/standard controllers) across Rift Run's lobby, Workshop, live raids (Fast & Real), and spectating, with zero Go server changes.

**Architecture:** Split controller logic into four focused client modules (`web/gamepad_map.ts` pure mapping/scoring, `web/gamepad_hud.ts` glyphs/footer/overlay reticle, `web/gamepad_nav.ts` spatial lobby/Workshop/spectate navigation, `web/gamepad.ts` polling/mode-switching/rumble coordinator) plus `web/gamepad.css`, with minimal hooks into `field_input.ts`, `client.ts`, `markers.ts`, `marker_icons.ts`, `stations.ts`, `raid_status.ts`, `element_bar.ts`, and `spectate.ts`. Gamepad state merges non-destructively alongside keyboard/mouse, and activating gamepad mode suspends `body.touch` for consistent 16:9 desktop/TV HUD and `Assist: false`.

**Tech Stack:** TypeScript 6, Vite 8, Canvas 2D (`#overlay`), W3C Gamepad API, CSS, Node `--experimental-strip-types --test`, Playwright, ESLint, Prettier.

**Spec:** [docs/superpowers/specs/2026-12-31-gamepad-support-design.md](file:///c:/Users/nikla/OneDrive/Documents/ChatGPT/NotLiero/docs/superpowers/specs/2026-12-31-gamepad-support-design.md)

## Global Constraints

- Zero Go server or protocol v2 changes (`web/` and `tests/` and docs only).
- `CODING_STANDARDS.md` & `eslint.config.js`: max 300 lines per file (target < 250), max 60 lines per function, cyclomatic complexity <= 15, nesting <= 4, max line length 160, one statement per line, `curly: "error"`, zero ESLint warnings, no silent catches, Prettier formatted.
- Existing files near the 300-line limit (`web/client.ts` at 296, `web/marker_icons.ts` at 295, `web/markers.ts` at 280) must stay <= 300 lines after edits.
- Standard-mapped controllers only (`pad.connected && pad.mapping === "standard"`).
- Touch exclusivity: activating `body.gamepad` removes `body.touch` so both `join` and `move` send `Assist: false` and show desktop/TV HUD; any real touch event (`pointerType === "touch"`) exits `body.gamepad` and restores `body.touch`.
- Zero background polling when no standard gamepad is connected or `document.hidden` is true.
- Run `npm run check` and Prettier after the final edit; update `DESIGN.md` and `README.md`.

## Review Focus

1. **Non-standard USB peripheral with resting `-1.0` axes alongside a real controller** (index `0` has `mapping: ""` and `axes: [-1, -1, 0, 0]`, index `1` is a `"standard"` DualSense): must ignore index `0` completely and never activate `body.gamepad` or hijack index `1`. *(Pinned in Task 1)*
2. **Knocked out of extraction range while holding `□`/`X`**: holding `□` at an exit (`canExtract: true`) then losing range (`canExtract: false`) after `> 220ms` must immediately drop `Use` and must NOT fire a phantom `Reload` upon release. *(Pinned in Task 1)*
3. **Idle connected gamepad alongside active keyboard/mouse**: holding `KeyD` on keyboard while a standard gamepad sits neutral at center must keep `Right: true` intact and never clear keyboard inputs. *(Pinned in Task 4 & Task 5)*
4. **Focus survival across Lobby/Workshop `replaceChildren()` rebuilds**: toggling `Fast` ↔ `Real` (rebuilding `#Rules`/`#Gear`) or changing Workshop project (rebuilding `#bench`) via gamepad must restore focus to the matching rebuilt control instead of dropping focus to `document.body`. *(Pinned in Task 5)*
5. **Controller disconnect or window blur mid-sprint/fire**: firing `gamepaddisconnected` or `window.blur` while Left Stick + `R2` + `L2` are held must immediately emit a neutral `move` command (`Left`/`Right`/`Fire`/`Hook: false`) so the pilot never keeps running or firing into hazards. *(Pinned in Task 4 & Task 5)*

---

## File Map

| Action | File | Responsibility |
|---|---|---|
| Create | `web/gamepad_map.ts` | Pure controller detection, deadzones, live Fast/Real intent mapping, weapon slot cycling, `<select>` stepping, reticle raycast helper, and 2D spatial focus scoring. Zero DOM access. |
| Create | `web/gamepad_hud.ts` | DualSense/Xbox glyph tables, `body.gamepad` & `data-pad` chrome sync (`#controls` footer, `#element-bar kbd`), and `#overlay` aim reticle rendering. |
| Create | `web/gamepad.css` | Couch focus rings, `.pad-editing` highlight on `<select>`, hidden OS crosshair cursor in `.gamepad.live`. |
| Create | `web/gamepad_nav.ts` | Spatial D-pad/stick lobby/Workshop/P2P dialog focus nav, inline `<select>` edit/step mode, `L1`/`R1` tab switching, focus-anchor preservation across DOM rebuilds, `RS` scrolling, and spectate shortcuts. |
| Create | `web/gamepad.ts` | Polling coordinator (`gamepadconnected`/`gamepaddisconnected`/`visibilitychange`/`blur`), mode handoff with keyboard/mouse/touch, live intent bridge, and throttled `vibrationActuator` rumble. |
| Modify | `web/field_input.ts` | Merge optional `PadIntent` non-destructively in `moveState()`, export `isTouchAssist()`, and host pointer-binding helper if needed to keep `web/client.ts` under 300 lines. |
| Modify | `web/client.ts` | Wire `initGamepad(...)`, apply gamepad aim in `send()` and `paint()`, observe frames for rumble, clear gamepad state on blur/close, keep <= 295 lines. |
| Modify | `web/markers.ts`, `web/marker_icons.ts`, `web/stations.ts`, `web/raid_status.ts`, `web/element_bar.ts` | Dynamic controller glyphs on world prompts/HUD/element bar, dynamic keycap width in `drawKeyPrompt`, and `drawGamepadReticle` call in `markers.ts`. |
| Modify | `web/spectate.ts` | Export `watchStep(delta: -1 | 1)` and `leaveRaid()` so `gamepad_nav.ts` shares the exact same spectate commands. |
| Modify | `package.json` | Add `tests/gamepad.unit.mjs` to `npm run check`. |
| Create | `tests/gamepad.unit.mjs` | Node unit tests for `gamepad_map.ts`, `gamepad_hud.ts` helpers, and `field_input.ts` merge behavior. |
| Create | `tests/gamepad.spec.js` | Playwright E2E tests covering couch lobby/Workshop, live raid WebSocket payloads, touch handoff, keyboard/mouse handoff, and disconnect safety. |
| Modify | `DESIGN.md`, `README.md` | Document gamepad architecture, controls table, and TV couch play setup. |

---

### Task 1: Pure Gamepad Mapping, Style Detection & Spatial Focus Scoring

**Files:**
- Create: `web/gamepad_map.ts`
- Modify: `package.json:10` (add `tests/gamepad.unit.mjs` to `check`)
- Test: `tests/gamepad.unit.mjs`

**Interfaces:**
- Consumes: `Point` from `./scene` (type-only import)
- Produces (`web/gamepad_map.ts`):
  - `export type PadStyle = "ps" | "xbox"`
  - `export type Dir = "up" | "down" | "left" | "right"`
  - `export type Rect = { left: number; top: number; right: number; bottom: number }`
  - `export type PadButtonLike = { pressed: boolean; value: number }`
  - `export type PadLike = { index: number; id: string; connected: boolean; mapping: string; axes: readonly number[]; buttons: readonly PadButtonLike[] }`
  - `export type PadIntent = { Left: boolean; Right: boolean; Up: boolean; Down: boolean; Boost: boolean; Jump: boolean; Fire: boolean; Hook: boolean; Dash: boolean; Dig: boolean; Pick: boolean; Reload: boolean; Use: boolean; Select: number }`
  - `export type PadFrameInfo = { real: boolean; canExtract: boolean; hasAction: boolean; facing: number; slot: number; eligibleSlots: readonly number[]; elementArmed: boolean }`
  - `export type LiveActions = { toggleMap: boolean; toggleMute: boolean; disarmElement: boolean; elementCode: string }`
  - `export type PadTracker = { prevButtons: boolean[]; aimDir: Point | undefined; squareDownAt: number; squareUsed: boolean }`
  - `export const stickDeadzone = 0.22`, `export const sprintThreshold = 0.72`, `export const verticalDeadzone = 0.35`, `export const triggerThreshold = 0.25`, `export const activeStickThreshold = 0.35`, `export const tapReloadMaxMs = 220`, `export const padAimDistance = 48`
  - `export function isStandardPad(pad: PadLike | null | undefined): pad is PadLike`
  - `export function detectPadStyle(id: string): PadStyle`
  - `export function hasPadActivity(pad: PadLike): boolean`
  - `export function pickActivePad(pads: readonly (PadLike | null | undefined)[], currentIndex: number): PadLike | undefined`
  - `export function emptyPadIntent(): PadIntent`
  - `export function createPadTracker(): PadTracker`
  - `export function resetPadTracker(tracker: PadTracker): void`
  - `export function eligibleWeaponSlots(backup: number, bag: readonly number[] | null | undefined, isLocked: (weaponId: number) => boolean): number[]`
  - `export function pollLivePad(pad: PadLike, tracker: PadTracker, info: PadFrameInfo, now: number): { intent: PadIntent; actions: LiveActions }`
  - `export function reticlePoint(origin: Point, rows: readonly string[], me: Point, dir: Point, maxTiles?: number): Point`
  - `export function stepSelectIndex(options: readonly { disabled: boolean }[], current: number, delta: -1 | 1): number`
  - `export function pickSpatialTarget(origin: Rect, candidates: readonly Rect[], dir: Dir): number`

- [ ] **Step 1: Write failing unit tests in `tests/gamepad.unit.mjs`**

Create `tests/gamepad.unit.mjs` testing:
1. `detectPadStyle`: `"DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)"`, `"Sony Interactive Entertainment Wireless Controller"`, `"PS4 DualShock"`, `"054c:0ce6"` all return `"ps"`; `"Xbox Wireless Controller (STANDARD GAMEPAD Vendor: 045e)"` and `"8BitDo Ultimate"` return `"xbox"`.
2. `isStandardPad` & `pickActivePad` (Review Focus #1): given `[nonStandardWithRestingMinusOneAxis, idleStandardDualSense]`, `pickActivePad` ignores index `0` (`mapping: ""`, `axes: [-1, -1, 0, 0]`) and picks index `1`; given two standard pads `[pad0Idle, pad1Active]`, `pickActivePad` switches to `pad1Active`; if `currentIndex` is active, keeps `currentIndex`.
3. `pollLivePad` movement & aim: Left stick `X = -0.18` stays neutral, `X = 0.45` sets `Right: true, Boost: false`, `X = 0.8` sets `Right: true, Boost: true`, `L3 (10)` sets `Boost: true` even at `X = 0.4`; Left stick `Y = -0.5` sets `Up: true`; Right stick `(0.6, -0.8)` normalizes `aimDir` and persists after stick returns to `(0, 0)`; before first right-stick input, `aimDir` falls back to `{ X: facing < 0 ? -1 : 1, Y: 0 }`.
4. `pollLivePad` combat Fast vs Real: `R2 (7) > 0.25` fires, `L2 (6) > 0.25` hooks, `L1 (4)` and `✕ (0)` both jump; `R1 (5)` sets `Dash: true, Dig: false` in Fast and `Dash: false, Dig: true, Fire: false` (even while holding `R2`) in Real; `○ (1)` sets `Pick: true`.
5. `pollLivePad` `□/X (2)` context split & Review Focus #2:
   - Not at exit/console (`canExtract: false, hasAction: false`): pressing `□` sets `Reload: true, Use: false` immediately.
   - At exit (`canExtract: true`): holding `□` sends `Use: true, Reload: false`; releasing after `100ms` (`< 220ms`) pulses `Reload: true`; holding `300ms` and releasing does NOT pulse `Reload`.
   - Knocked out of exit range while holding `□`: press at `t=0` with `canExtract: true`, poll at `t=250` with `canExtract: false` (still held) -> `Use: false, Reload: false`; release at `t=300` -> `Reload: false` (no phantom reload).
6. `pollLivePad` weapon cycling, `R3`, D-Pad elements (Fast) vs shortcuts (Real), Map & Mute:
   - `eligibleWeaponSlots(340, [20, 21, 22], (id) => id === 21)` returns `[0, 1, 3]`.
   - Pressing `△ (3)` when `elementArmed: true` sets `disarmElement: true` and `intent.Select === 0` without advancing slot; pressing again when `elementArmed: false` advances `slot` through `eligibleSlots` (wrapping to `0`, emitting `intent.Select = nextSlot + 1`).
   - Pressing `R3 (11)` selects slot `0` (`Select = 1`, `disarmElement: true`).
   - In Fast, D-Pad `14/13/15/12` emit `elementCode` `"KeyZ"`, `"KeyX"`, `"KeyC"`, `"KeyB"` on rising edge only.
   - In Real, D-Pad `14`/`15` step prev/next eligible slot, `13` selects slot `0`, `12` sets `toggleMap: true`.
   - `Options (9)` and `Touchpad (17)` set `toggleMap: true` on rising edge; `Create (8)` sets `toggleMute: true` on rising edge.
7. `reticlePoint`: stops at first `#` tile within `14` tiles along aim ray, or returns `me + dir * 14` when path is open.
8. `stepSelectIndex`: wraps forward/backward skipping disabled options; returns current index when all other options are disabled.
9. `pickSpatialTarget`: picks closest card in requested direction cone, breaks ties by perpendicular distance, returns `-1` when no candidate lies in that half-plane.

- [ ] **Step 2: Run unit test to verify it fails**

Run: `node --experimental-strip-types --test tests/gamepad.unit.mjs`
Expected: FAIL (`Cannot find module '../web/gamepad_map.ts'`).

- [ ] **Step 3: Implement `web/gamepad_map.ts` and wire `tests/gamepad.unit.mjs` in `package.json`**

Implement every exported type and function in `web/gamepad_map.ts` following `CODING_STANDARDS.md` (keep file < 250 lines, every function <= 60 lines, complexity <= 15, nesting <= 4).
For `pickSpatialTarget(origin, candidates, dir)`:
- Compute centers `(ox, oy)` and `(cx, cy)`.
- Keep candidates strictly in the requested direction (`primary > 4`), penalizing cross-axis offset by `2.5 * Math.abs(perp)` (`score = primary + 2.5 * Math.abs(perp)`) while rejecting candidates with `Math.abs(perp) > primary * 2.5 + 48` so wide cards in the next row still connect cleanly without jumping across unrelated columns.
Add `tests/gamepad.unit.mjs` to the `node --experimental-strip-types --test` list in `package.json`.

- [ ] **Step 4: Run unit tests and ESLint**

Run: `node --experimental-strip-types --test tests/gamepad.unit.mjs; npx eslint web/gamepad_map.ts --max-warnings 0`
Expected: PASS, 0 errors, 0 warnings.

- [ ] **Step 5: Commit**

```powershell
git add web/gamepad_map.ts tests/gamepad.unit.mjs package.json
git commit -m "feat: add pure gamepad mapping and spatial focus helpers"
```

---

### Task 2: Gamepad HUD Glyphs, Footer Chrome, Reticle & Styles

**Files:**
- Create: `web/gamepad_hud.ts`
- Create: `web/gamepad.css`
- Modify: `web/marker_icons.ts:124-199`
- Modify: `web/markers.ts:68-120,192-215`
- Modify: `web/stations.ts:171-201`
- Modify: `web/raid_status.ts:48-100`
- Modify: `web/element_bar.ts:1-77`
- Test: `tests/gamepad.unit.mjs` (extend with glyph & reticle unit assertions)

**Interfaces:**
- Consumes: `PadStyle`, `reticlePoint` from `./gamepad_map`; `project`, `type Paint` from `./marker_icons`; `scale` from `./art`; `type Frame`, `type Point` from `./scene`.
- Produces (`web/gamepad_hud.ts`):
  - `export type PadGlyphs = { confirm: string; back: string; use: string; weapon: string; jump: string; action: string; rope: string; fire: string; map: string; mute: string; pick: string; reload: string }`
  - `export function isGamepadMode(): boolean`
  - `export function padStyle(): PadStyle`
  - `export function padGlyphs(style?: PadStyle): PadGlyphs`
  - `export function syncPadChrome(active: boolean, style: PadStyle): void`
  - `export function syncElementKeys(bar: HTMLElement): void`
  - `export function setPadLiveVisual(digging: boolean, firing: boolean): void`
  - `export function padLiveVisual(): { digging: boolean; firing: boolean }`
  - `export function drawGamepadReticle(c: Paint, f: Frame, eye: Point, kick: { x: number; y: number }, sx: number, sy: number, aim: Point, digging: boolean, firing: boolean): void`

- [ ] **Step 1: Write failing tests for `padGlyphs` in `tests/gamepad.unit.mjs`**

Add unit tests verifying:
- `padGlyphs("ps")` returns `{ confirm: "✕", back: "○", pick: "○", use: "□", reload: "□", weapon: "△", jump: "L1", action: "R1", rope: "L2", fire: "R2", map: "Options", mute: "Create" }`.
- `padGlyphs("xbox")` returns `{ confirm: "A", back: "B", pick: "B", use: "X", reload: "X", weapon: "Y", jump: "LB", action: "RB", rope: "LT", fire: "RT", map: "Menu", mute: "View" }`.
- Note: Keep `padGlyphs(style)` pure when `style` is explicitly passed so it runs in Node without DOM (`document` only accessed if `style` is omitted!).

- [ ] **Step 2: Run unit test to verify it fails**

Run: `node --experimental-strip-types --test tests/gamepad.unit.mjs`
Expected: FAIL (`Cannot find module '../web/gamepad_hud.ts'`).

- [ ] **Step 3: Create `web/gamepad_hud.ts` and `web/gamepad.css`**

In `web/gamepad_hud.ts`:
- Import `"./gamepad.css"` ONLY from `web/gamepad.ts` (NOT from `gamepad_hud.ts`) so `gamepad_hud.ts` can be imported directly in Node unit tests without CSS loader errors!
- Implement `padGlyphs(style?: PadStyle)` with the exact PS / Xbox tables above.
- Implement `syncPadChrome(active: boolean, style: PadStyle)`:
  - Toggles `document.body.classList.toggle("gamepad", active)` and sets/removes `document.body.dataset.pad`.
  - Caches the original keyboard `footer#controls` child nodes on first switch to gamepad mode, swaps in gamepad control hints (`LS Move/Sprint`, `RS Aim`, `R2 Fire`, `L2 Grapple/Rope`, `✕/L1 Jump`, `R1 Dash/Dig`, `○ Loot`, `□ Reload/Use`, `△ Weapon`, `Options Map/Drop`, `L1/R1 Tabs` using current `padGlyphs(style)`), and restores the original keyboard nodes when `active` becomes `false`.
  - Calls `syncElementKeys(bar)` on `#element-bar` if mounted.
- Implement `syncElementKeys(bar: HTMLElement)`: updates each `<kbd>` inside `#element-bar button` to `["←", "↓", "→", "↑"]` when `isGamepadMode()` else `["Z", "X", "C", "B"]`.
- Implement `drawGamepadReticle(...)`:
  - Computes pilot-to-aim unit vector (`dx = eye.X + aim.X - me.X`, `dy = eye.Y + aim.Y - me.Y`), calls `reticlePoint(f.Origin, f.Rows, me, dir, 14)`, projects to screen via `project(...)`.
  - Draws a dark-outlined crisp crosshair ring (`r = 7`, 4 ticks, center dot) colored `#ffd472` when `digging`, `#ff5cb8` when `firing`, else `#85ffed`, plus a small directional chevron 22px from pilot along aim.

In `web/gamepad.css`:
- High-contrast couch focus ring for `.gamepad :focus-visible`, `.gamepad label:has(input:focus-visible)`, `.gamepad .pad-focus` (`outline: 3px solid #ffd263; outline-offset: 2px; box-shadow: 0 0 0 6px #07192fcc;`).
- Inline `<select>` editing highlight `.gamepad select.pad-editing` (`outline: 3px solid #83edff; background: #087da0; color: #ffffff;`).
- Hide OS cursor during live gamepad play: `.gamepad.live canvas { cursor: none; }`.

- [ ] **Step 4: Wire prompt & reticle hooks into existing HUD/marker modules**

1. `web/marker_icons.ts`:
   - In `drawKeyPrompt`, compute `keyW = Math.max(18, Math.ceil(c.measureText(key).width) + 8)` using the key font before sizing `totalW` so multi-char glyphs never clip.
   - In `drawGateBeacon`, add optional parameter `key = "E"` (default `"E"`) and pass `key` to `drawKeyPrompt`.
   - Verify `web/marker_icons.ts` stays <= 300 lines (currently 295).
2. `web/markers.ts`:
   - Import `drawGamepadReticle`, `isGamepadMode`, `padGlyphs` from `./gamepad_hud`.
   - In `drawGatesOverlay`, pass `isGamepadMode() ? padGlyphs().use : "E"` to `drawGateBeacon`.
   - In `drawCachesOverlay`, pass `isGamepadMode() ? padGlyphs().pick : "F"` to `drawKeyPrompt`.
   - In `drawWorldLayers`, if `live && isGamepadMode()`, call `drawGamepadReticle(ctx, f, v.eye, v.kick, v.sx, v.sy, aim, padFlags.digging, padFlags.firing)` (pass a compact `{ digging: boolean; firing: boolean }` state via `padLiveVisual()` exported from `gamepad_hud.ts` so `createMarkers` signature stays clean and `markers.ts` stays <= 290 lines!).
3. `web/stations.ts`:
   - In `stationPrompt`, use `touch ? "Hold use" : isGamepadMode() ? "Hold " + padGlyphs().use : "Hold E"`.
4. `web/raid_status.ts`:
   - In `tracker`, when `isGamepadMode()`, render `LS reel` / `LS climb` / `<action> dash` (`R1`/`RB`) instead of `W S reel` / `W S climb` / `Q dash`.
   - In `objective`, when `isGamepadMode()`, render `"Hold " + padGlyphs().use + "  "` instead of `"Hold E  "`.
5. `web/element_bar.ts`:
   - Call `syncElementKeys(bar)` inside `updateElements()` when `show` is true so D-Pad arrows (`←/↓/→/↑`) stay synced dynamically.

- [ ] **Step 5: Run typecheck, unit tests, and ESLint**

Run: `npx tsc --noEmit; node --experimental-strip-types --test tests/gamepad.unit.mjs tests/markers.unit.mjs; npx eslint web/gamepad_map.ts web/gamepad_hud.ts web/markers.ts web/marker_icons.ts web/stations.ts web/raid_status.ts web/element_bar.ts --max-warnings 0`
Expected: PASS, 0 errors, 0 warnings.

- [ ] **Step 6: Commit**

```powershell
git add web/gamepad_hud.ts web/gamepad.css web/markers.ts web/marker_icons.ts web/stations.ts web/raid_status.ts web/element_bar.ts tests/gamepad.unit.mjs
git commit -m "feat: add gamepad glyphs, footer prompts, and overlay aim reticle"
```

---

### Task 3: Lobby, Workshop, P2P Dialog & Spectate Spatial Navigation

**Files:**
- Create: `web/gamepad_nav.ts`
- Modify: `web/spectate.ts:34-46` (export `watchStep` and `leaveRaid`)

**Interfaces:**
- Consumes: `PadLike`, `Dir`, `pickSpatialTarget`, `stepSelectIndex`, `triggerThreshold`, `activeStickThreshold` from `./gamepad_map`; `skipKillcam`, `watchStep`, `leaveRaid` from `./spectate`.
- Produces (`web/gamepad_nav.ts`):
  - `export type NavDeps = { onDrop: () => void; onMute: () => void }`
  - `export type PadNav = { pollLobby: (pad: PadLike, now: number) => void; pollSpectate: (pad: PadLike) => void; reset: () => void }`
  - `export function createPadNav(deps: NavDeps): PadNav`

- [ ] **Step 1: Export `watchStep` and `leaveRaid` from `web/spectate.ts`**

Add two tiny exports in `web/spectate.ts`:
- `export function watchStep(delta: -1 | 1)` calling `sendCommand({ Watch: delta })`
- `export function leaveRaid()` calling `skipKillcam(); sendCommand({ Leave: true })`
Reuse them in `init()` and `onKey()` so spectate logic stays single-sourced and well within line limits.

- [ ] **Step 2: Implement `web/gamepad_nav.ts`**

Implement `createPadNav(deps: NavDeps)` (< 240 lines, every function <= 60 lines, complexity <= 15):
- Track previous button states (`prev: boolean[]`), directional repeat timer (`lastDir`, `nextRepeatAt`), active `<select>` edit element (`editing: HTMLSelectElement | null`), and focus restoration anchor (`anchor`).
- **`pollSpectate(pad)`**:
  - Rising edges: `L1 (4)` or `D-Pad Left (14)` -> `watchStep(-1)`; `R1 (5)` or `D-Pad Right (15)` -> `watchStep(1)`; `✕/A (0)` -> `skipKillcam()`; `○/B (1)` or `Options (9)` -> `leaveRaid()`; `Create (8)` -> `deps.onMute()`.
- **`pollLobby(pad, now)`**:
  - Active scope: `document.querySelector<HTMLDialogElement>("#p2p-dialog[open]")` if open, else `document.querySelector<HTMLElement>("section")`.
  - Discover focusable elements inside scope: visible, non-disabled, non-inert `button, input[type="radio"], select, summary, input:not([type="hidden"]), textarea, a[href]` whose `getBoundingClientRect()` has `width > 0 && height > 0` and whose ancestor `#board` tab article matches active `board.dataset.tab` (hidden CSS articles naturally have `0 × 0` rect).
  - Restore focus if `anchor` is set and `document.activeElement` is `document.body` or detached from scope (matching by `#id`, `name + value` for radios, `aria-label`, or same-container index fallback, else `#drop` or first focusable).
  - Directional repeat (`380ms` initial delay, `140ms` repeat) from D-Pad `12..15` or Left Stick `axes[0..1]` (`> 0.5`):
    - If `editing` `<select>` is active: Up/Left steps `-1`, Down/Right steps `+1` via `stepSelectIndex()`, sets `editing.selectedIndex`, dispatches `new Event("change", { bubbles: true })`, and captures anchor.
    - Else: ensures an element is focused (defaulting to `#drop` or first focusable), runs `pickSpatialTarget()` over candidate rects, focuses best target and calls `scrollIntoView({ block: "nearest", inline: "nearest" })`.
  - Quick `<select>` stepping: when `document.activeElement instanceof HTMLSelectElement`, rising edges on `L2 (6)` / `R2 (7)` step `-1` / `+1` via `stepSelectIndex()` and dispatch `change` with focus anchor preservation.
  - **`✕/A (0)`** rising edge:
    - If `editing`: clear `.pad-editing` and exit edit mode.
    - Else if focused element is `HTMLSelectElement`: set `editing`, add `.pad-editing`.
    - Else if focused element is `HTMLInputElement` with `type === "radio"`: capture anchor, set `checked = true`, dispatch `new Event("change", { bubbles: true })`, schedule microtask `restoreFocus()`.
    - Else if focused element is `HTMLElement`: capture anchor, call `el.click()`, schedule microtask `restoreFocus()`.
  - **`○/B (1)`** rising edge:
    - If `editing`: clear `.pad-editing` and exit edit mode.
    - Else if `#p2p-dialog[open]`: click `#p2p-close`.
    - Else if `#board` `dataset.tab !== "raid"`: click `#tabs button[value="raid"]` and focus first focusable control.
  - **`L1 (4)` / `R1 (5)`** rising edge (when `#p2p-dialog` is not open):
    - Exit `editing`, find enabled `#tabs button`s, cycle `-1` / `+1` (wrapping), click next tab, focus first focusable control inside the active tab article.
  - **`Options (9)`** rising edge (when `#p2p-dialog` is not open):
    - Exit `editing`, call `deps.onDrop()` if `#drop` is enabled.
  - **`Create (8)`** rising edge: call `deps.onMute()`.
  - **Right Stick Y (`axes[3]`)**: if `Math.abs(ry) > 0.25`, scroll `#p2p-dialog[open]` or `#board` by `ry * 14` px per frame.
- **`reset()`**: clears `.pad-editing`, resets repeat timers, prev button snapshot, and focus anchor.

- [ ] **Step 3: Run typecheck and ESLint**

Run: `npx tsc --noEmit; npx eslint web/gamepad_nav.ts web/spectate.ts --max-warnings 0`
Expected: PASS, 0 errors, 0 warnings.

- [ ] **Step 4: Commit**

```powershell
git add web/gamepad_nav.ts web/spectate.ts
git commit -m "feat: add gamepad lobby, workshop, and spectate navigation"
```

---

### Task 4: Gamepad Polling Coordinator, Rumble & Client Integration

**Files:**
- Create: `web/gamepad.ts`
- Modify: `web/field_input.ts:1-47`
- Modify: `web/client.ts:1-296`
- Test: `tests/gamepad.unit.mjs` (add non-clobbering merge & disconnect neutral reset tests)

**Interfaces:**
- Consumes: `web/gamepad_map.ts`, `web/gamepad_hud.ts`, `web/gamepad_nav.ts`, `web/gamepad.css`, `elementKey`/`disarm`/`armed` from `./element_bar`, `needed` from `./rank`, `toggle` from `./sound`.
- Produces (`web/field_input.ts`):
  - `export function isTouchAssist(): boolean`
  - `export function moveState(keys: ReadonlySet<string>, real: boolean, firing: boolean, hooking: boolean, pad?: PadIntent): MoveCommand`
  - `export function wirePointerAim(canvas: HTMLCanvasElement, aim: Point, setButtons: (fire: boolean, hook: boolean) => void, onMove: () => void, onSend: () => void): void` (extracts 18 lines from `client.ts` so `client.ts` stays well under 290 lines!)
- Produces (`web/gamepad.ts`):
  - `export type GamepadAPI = { keys: Set<string>; getFrame: () => Frame | undefined; send: (join?: boolean) => void; enableSound: () => void; onMute: () => void; onDrop: () => void }`
  - `export type GamepadController = { intent: () => PadIntent; applyAim: (aim: Point, f: Frame, eye: Point) => void; observeFrame: (f: Frame, prior?: Frame) => void; clear: () => void }`
  - `export function initGamepad(api: GamepadAPI): GamepadController`

- [ ] **Step 1: Add failing unit tests for keyboard+gamepad merge & `Assist` safety in `tests/gamepad.unit.mjs`**

Test `moveState(keys, real, firing, hooking, pad)` directly (guarding `document` fallback in `isTouchAssist` when `typeof document === "undefined"`):
1. Review Focus #3: `keys = new Set(["KeyD"])`, `pad = emptyPadIntent()` -> `Right: true`, all other directions `false`.
2. Keyboard `KeyA` + Pad `Jump: true, Fire: true` -> `Left: true, Jump: true, Fire: true`.
3. Real mode Dig suppression: `pad.Dig = true, pad.Fire = true` -> `Dig: true, Fire: false`; `keys` `KeyQ` still sets `Dig: true`.
4. `Select` priority: keyboard `Digit2` returns `Select: 3`; when no keyboard `Digit` is held, `pad.Select = 2` returns `Select: 2`.
5. Review Focus #5: `resetPadTracker` + `emptyPadIntent()` returns all-false / `Select: 0` neutral state.

- [ ] **Step 2: Run unit test to verify it fails**

Run: `node --experimental-strip-types --test tests/gamepad.unit.mjs`
Expected: FAIL (`moveState` does not accept `pad` parameter yet).

- [ ] **Step 3: Update `web/field_input.ts`**

- Export `isTouchAssist()`: returns `typeof document !== "undefined" && document.body.classList.contains("touch") && !document.body.classList.contains("gamepad")`.
- Update `moveState(keys, real, firing, hooking, pad?: PadIntent)`:
  - `const dig = real && (keys.has("KeyQ") || (keys.has("Dig") && firing) || Boolean(pad?.Dig))`
  - Logical OR every movement/action flag with `Boolean(pad?.X)` (`Dash`, `Pick`, `Reload`, `Left`, `Right`, `Up`, `Down`, `Fire: (firing || Boolean(pad?.Fire)) && !dig`, `Hook`, `Jump`, `Use`, `Boost`).
  - `Assist: isTouchAssist()`.
  - `Select`: keyboard `Digit0..8` index `+ 1`, or `pad?.Select ?? 0` if `0`.
- Export `wirePointerAim(...)` to keep `web/client.ts` lean and well below 300 lines.

- [ ] **Step 4: Implement `web/gamepad.ts`**

Implement `initGamepad(api: GamepadAPI)` (< 220 lines, every function <= 60 lines, complexity <= 15):
- Import `"./gamepad.css"`.
- Maintain `activeIndex = -1`, `padActive = false`, `liveIntent = emptyPadIntent()`, `padMap = false`, `rumbleDisabled = false`, `lastFireRumble = 0`, `raf = 0`, `tracker = createPadTracker()`, `nav = createPadNav({ onDrop: api.onDrop, onMute: api.onMute })`.
- Polling lifecycle:
  - `startLoop()` schedules `requestAnimationFrame(step)` only when `!document.hidden` and at least one `"standard"` pad exists in `navigator.getGamepads?.()`.
  - `stopLoop()` cancels `raf`.
  - Listen to `gamepadconnected`, `gamepaddisconnected`, `visibilitychange`, `blur`.
  - On `gamepaddisconnected` when `e.gamepad.index === activeIndex` (or no standard pads remain): call `clear()` (zeros `liveIntent`, deletes `"KeyM"` only if `padMap` was set, clears `padMap`, resets `tracker` & `nav`, sets `setPadLiveVisual(false, false)`, calls `api.send()`), and if no standard pads remain call `stopLoop()`.
  - On `blur` or `document.hidden`: call `clear()` and `stopLoop()`.
  - On `visibilitychange` when visible: call `startLoop()` if a standard pad is connected.
- Mode handoff listeners:
  - `window` `keydown` (when `!e.repeat` and focus not in text input): deactivate `body.gamepad` (`syncPadChrome(false, ...)`), leave keyboard keys untouched!
  - `window` `pointermove` (`pointerType === "mouse"`): track anchor `(lastX, lastY)`; when `Math.hypot(dx, dy) > 12`, deactivate `body.gamepad`.
  - `window` `pointerdown` (`pointerType === "touch"`): deactivate `body.gamepad` (`touch.ts` re-adds `body.touch`).
- On `step(now)`:
  - Read `navigator.getGamepads?.() ?? []`, choose `pad = pickActivePad(pads, activeIndex)`.
  - If `!pad`: stop loop if none connected, return.
  - `activeIndex = pad.index`.
  - If `hasPadActivity(pad)` and `!padActive`:
    - `padActive = true`, `document.body.classList.remove("touch")`, `syncPadChrome(true, detectPadStyle(pad.id))`, `api.enableSound()`.
  - If `!padActive`: schedule next `rAF` (waiting for user's first button/stick press) and return.
  - Read `f = api.getFrame()` and `status = f?.Players[f.ID]?.Status`:
    - If `status === "live"` and `f`:
      - Reset `nav` if entering live from lobby/spectate.
      - Build `PadFrameInfo` using `eligibleWeaponSlots(me.Backup, me.Bag, (id) => Boolean(f.Real && needed(f, "w" + id)))` and `armed()`.
      - Call `pollLivePad(pad, tracker, info, now)`.
      - Update `liveIntent = intent`, `setPadLiveVisual(intent.Dig, intent.Fire)`.
      - Handle `actions.toggleMap` (toggle `padMap` and add/delete `"KeyM"` in `api.keys`), `actions.toggleMute` (`api.onMute()`), `actions.disarmElement` (`disarm()`), `actions.elementCode` (`elementKey(code, f)`).
      - Call `api.send()` whenever `liveIntent` or `aimDir` changed or `Fire`/`Hook`/`Dig`/`Use` is held.
    - Else if `status === "spectating"`:
      - If `liveIntent` had any active input or `padMap`, zero it cleanly (`clearLiveOnly()`).
      - Call `nav.pollSpectate(pad)`.
    - Else (lobby / debrief / connecting):
      - If `liveIntent` had any active input or `padMap`, zero it cleanly (`clearLiveOnly()`).
      - Call `nav.pollLobby(pad, now)`.
- `applyAim(aim, f, eye)`: if `padActive && tracker.aimDir`, set `aim.X = me.X - eye.X + tracker.aimDir.X * padAimDistance` and `aim.Y = me.Y - eye.Y + tracker.aimDir.Y * padAimDistance`.
- `observeFrame(f, prior)`: when `padActive && !rumbleDisabled && !document.hidden && document.hasFocus()`:
  - Extract `actuator = activePad?.vibrationActuator` (typed safely via feature-detection interface, no `any`).
  - Fire `dual-rumble`: HP drop or `me.Fall > 0` (`140ms`, 0.55 / 0.45); extraction banked or `CompletedSites` bit increased (`110ms`, 0.3 / 0.1); firing with `now - lastFireRumble >= 90` (`55ms`, 0.2 / 0.12).
  - On rejected promise: `rumbleDisabled = true; console.debug("Gamepad rumble unavailable", err);` (no silent catch).

- [ ] **Step 5: Wire `initGamepad` into `web/client.ts`**

- Keep `web/client.ts` comfortably under 300 lines (replace inline `canvas.onpointermove`/`onmousedown`/`onmouseup`/`oncontextmenu` with `wirePointerAim` from `field_input.ts`).
- Instantiate `const pad = initGamepad(...)`.
- In `send(Join)`:
  - Use `Assist: isTouchAssist()` in the `join` command!
  - Call `pad.applyAim(aim, latest, origin)` right after `followAim(...)`.
  - Pass `pad.intent()` as the 5th argument to `moveState(...)`.
- In `paint(now)`: call `pad.applyAim(aim, frame, eye)` before `render(...)` so the aim reticle & rope preview stay locked to interpolated pilot motion every frame.
- In `onFrameData(frame)`: call `pad.observeFrame(frame, prior)` and also trigger `send()` when `pad.intent().Fire || pad.intent().Dig || pad.intent().Hook`.
- In `clearInput()`: call `pad.clear()`.

- [ ] **Step 6: Run build, typecheck, unit tests, and ESLint**

Run: `npm run build; node --experimental-strip-types --test tests/gamepad.unit.mjs tests/markers.unit.mjs tests/motion.unit.mjs tests/protocol.unit.mjs tests/p2p_signal.unit.mjs tests/pilot_rig.unit.mjs; npx eslint web/*.ts --max-warnings 0`
Expected: PASS, 0 errors, 0 warnings, `web/client.ts` <= 300 lines.

- [ ] **Step 7: Commit**

```powershell
git add web/gamepad.ts web/field_input.ts web/client.ts tests/gamepad.unit.mjs
git commit -m "feat: integrate native Gamepad API polling, rumble, and client input bridge"
```

---

### Task 5: Playwright End-to-End Tests, Documentation & Full Verification

**Files:**
- Create: `tests/gamepad.spec.js`
- Modify: `DESIGN.md`
- Modify: `README.md`

**Interfaces:**
- Consumes: Full built client served by `playwright.config.js` (`go run .` on `127.0.0.1:18317`).
- Produces: End-to-end Playwright test suite (`tests/gamepad.spec.js`) + updated `DESIGN.md` and `README.md`.

- [ ] **Step 1: Write Playwright E2E tests in `tests/gamepad.spec.js`**

Keep `tests/gamepad.spec.js` under 300 lines and each helper/test function <= 60 lines (since `npm run check` runs `eslint tests/*.js --max-warnings 0`). Create a clean `installMockPad(page)` helper (`page.addInitScript` overriding `navigator.getGamepads` + exposing `window.__pad` mutator & `connect`/`disconnect` event dispatchers) testing 4 end-to-end flows:
1. **Couch Lobby & Workshop flow (Review Focus #4)**:
   - Connect DualSense mock (`id: "DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)"`, `mapping: "standard"`).
   - Press D-Pad Down -> `body` gains `gamepad` class and `data-pad="ps"`, focus moves inside lobby, `#controls` switches to PS glyphs (`R2`, `L2`, `Options`).
   - Toggle `Fast` ↔ `Real` with `✕` -> verify focus is restored to an element inside `#Rules` / `section` (NOT `document.body`).
   - Press `R1` -> switches to `Loadout` tab (`#board[data-tab="gear"]`); focus moves to a Loadout control; navigate to `<select>` (e.g. armor/weapon family), press `✕` to enter `.pad-editing`, press D-Pad Down to step option value, verify `value` changed and `✕` exits `.pad-editing`.
   - Press `Options` (`9`) -> triggers Drop In and transitions `body` to `.live`.
2. **Live Raid Twin-Stick & Prompts flow**:
   - Record outbound WebSocket JSON `join` and `move` frames.
   - Verify `join` sent `Assist: false`.
   - Hold Left Stick right (`0.85`) + Right Stick up-right (`0.7, -0.7`) + `R2 (1.0)` + `L2 (1.0)` + `L1 (1.0)` -> verify WebSocket `move` frame carries `Right: true, Boost: true, Fire: true, Hook: true, Jump: true, Assist: false` and `Aim` points right & up from pilot.
   - Hold `R1` in Fast -> `Dash: true`; press `Options` -> map toggles on; press D-Pad Left -> `#element-bar` shows `←` `<kbd>` badge and arms Water (`Element: 1`); press `△` -> disarms element (`Element: 0/undefined`).
3. **Touch-device DualSense handoff**:
   - Launch mobile touch context (`hasTouch: true, isMobile: true, viewport: { width: 844, height: 390 }`), drop in, verify `body.touch` & `#touch-ui` visible.
   - Connect DualSense and press `L1` -> verify `body.gamepad` added, `body.touch` removed, `#touch-ui` hidden, `#pack` visible, outbound `move` sends `Assist: false`.
   - Tap `#view` with touch -> verify `body.gamepad` removed and `body.touch` restored.
4. **Keyboard/mouse handoff & disconnect safety (Review Focus #3 & #5)**:
   - Hold keyboard `KeyD` while DualSense sits neutral -> verify `Right: true` stays active and `body.gamepad` clears cleanly on keyboard press.
   - Re-activate DualSense, hold Left Stick right + `R2` + `L2`, verify active `Fire: true, Right: true, Hook: true`, then trigger `gamepaddisconnected` -> verify client immediately transmits neutral `move` (`Right: false, Fire: false, Hook: false`).

- [ ] **Step 2: Run Playwright gamepad spec**

Run: `npx playwright test tests/gamepad.spec.js`
Expected: All 4 tests PASS.

- [ ] **Step 3: Update `DESIGN.md` and `README.md`**

- `DESIGN.md`: Under `## Offline P2P and phone UI` / `### Shared controls and touch assistance`, add a concise paragraph documenting native W3C Gamepad API support (`gamepad_map.ts`, `gamepad_nav.ts`, `gamepad_hud.ts`, `gamepad.ts`), standard-mapped controller filtering, PlayStation/Xbox glyphs, overlay aim reticle, touch suspension (`Assist: false`), spatial lobby/Workshop navigation with inline `<select>` editing, and disconnect/blur safety.
- `README.md`: Add a short **Controller & TV couch play** section with the DualSense / Xbox controls table and a note on plugging into a TV via HDMI or streaming (Steam Link / Moonlight).

- [ ] **Step 4: Format with Prettier and run full `npm run check`**

Run: `npx prettier --write web/gamepad*.ts web/gamepad.css web/field_input.ts web/client.ts web/markers.ts web/marker_icons.ts web/stations.ts web/raid_status.ts web/element_bar.ts web/spectate.ts tests/gamepad.unit.mjs tests/gamepad.spec.js; npm run check`
Expected: All builds, ESLint (0 warnings), all Node unit tests, `go vet`, `go test`, and all Playwright specs PASS.

- [ ] **Step 5: Commit**

```powershell
git add tests/gamepad.spec.js DESIGN.md README.md
git commit -m "test: add gamepad E2E tests and document controller controls"
```
