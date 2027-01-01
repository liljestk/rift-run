# Native Browser Gamepad API Support ("Full Couch Mode")

Date: 2026-12-31  
Target: Rift Run · Frostline browser client (`web/`)

## Intent & Why

Enable playing Rift Run from the couch on a TV using a PS5 DualSense (or any standard W3C Gamepad API controller — Xbox, Switch Pro, 8BitDo, etc.) connected directly via Bluetooth/USB or streamed via Steam Link / Moonlight, without external key remappers and without touching a mouse or keyboard from launch through lobby, loadout, Workshop, raids (Fast & Real), and spectating.

## Goals

- Full end-to-end controller play across **Lobby / Deploy / Loadout / Workshop / P2P dialog**, **Live Raids (Fast & Real)**, and **Spectating / Kill-Cam**.
- Zero Go server or protocol changes: reuse the existing authoritative `move` / `join` / `workshop` / `watch` protocol v2 commands.
- Native twin-stick movement, 360° directional aiming, rope/grapple, dash/dig, weapon & element switching, map, loot, reload, and extract/use holds.
- Crisp on-canvas aim reticle in gamepad mode (native-DPI `#overlay`), plus dynamic controller glyphs (**PlayStation DualSense** vs **Xbox/Standard**) on world proximity prompts, HUD tracker, element bar, and lobby controls footer.
- Seamless automatic switching between **gamepad**, **keyboard/mouse**, and **touch** without one input source ever clobbering or leaving stuck inputs on another.
- Subtle, non-intrusive haptic rumble (`vibrationActuator`) on hits, falls, blasts, and extraction/completion when supported.
- Full test coverage: deterministic Node unit tests (`tests/gamepad.unit.mjs`) + Playwright browser integration tests (`tests/gamepad.spec.js`) passing under `npm run check`.

## Non-Goals

- Custom user-remappable button bindings UI (may be added later; default ergonomic twin-stick layout ships first).
- Local split-screen / multiple simultaneous gamepads controlling separate pilots in one browser tab (one active controller per browser session).
- Gamepad-triggered browser fullscreen (`requestFullscreen()` requires user activation, which the W3C Gamepad API does not grant in Chromium/Edge/Safari; fullscreen stays on the existing `#expand` button / `F11`).
- On-screen virtual keyboard for typing new callsigns into `<input>` fields (existing profiles can still be switched via gamepad buttons; text inputs keep native focus).

## Anti-Goals

- **No input clobbering**: An idle or connected gamepad must never overwrite or clear held keyboard keys or mouse aim.
- **No stuck movement/fire on disconnect or blur**: Losing window focus, hiding the tab, or unplugging a controller must immediately zero all gamepad intents and send a neutral update.
- **No idle background polling cost**: When zero gamepads are connected or `document.hidden` is true, no `requestAnimationFrame` polling loop runs.
- **No duplicated lobby state**: Do not build a parallel menu state machine that drifts from `briefing.ts`, `workshop.ts`, `armor.ts`, or `loadout.ts`.

## Constraints

- **Engineering standards (`CODING_STANDARDS.md` & `eslint.config.js`)**:
  - Max 300 lines per file (target < 250 lines), max 60 lines per function, cyclomatic complexity <= 15, nesting <= 4, max line length 160, one statement per line, `curly: "error"`, zero ESLint warnings, Prettier formatted.
  - Note existing files near the 300-line cap: `web/client.ts` (296 lines), `web/marker_icons.ts` (295 lines), `web/markers.ts` (280 lines). New gamepad code must live in dedicated modules with minimal hooks into existing files.
- **Browser `<select>` limitation**: Browsers do not allow JavaScript to open native OS `<select>` popups on synthetic click. Loadout armor/utility/weapon-family menus and Workshop project/blueprint pickers use `<select>`, so gamepad navigation must edit `<select>` values directly via `selectedIndex` + `change` events.
- **DOM rebuilds in Lobby/Workshop**: `prepare()` and `workshop()` call `replaceChildren()` on state updates. Gamepad focus must be preserved across DOM rebuilds rather than dropping to `document.body`.
- **Server `Assist` flag & touch exclusivity (builder call)**: Touch mode (`body.touch`) controls not only `#touch-ui` and `Assist: true`, but also mobile cropped viewport (`viewport.ts`), hidden `#pack`, suppressed `[F]`/`[E]` markers (`markers.ts`), stripped `#tracker` info (`raid_status.ts`), and hidden `#controls`/`kbd` badges. Activating `body.gamepad` therefore **suspends `body.touch`** (removing the `touch` class while `gamepad` is active, so desktop/TV 16:9 layout, full `#pack`, world prompts, and `Assist: false` in both `join` and `move` work uniformly with zero cross-mode CSS hacks). Any real touch event (`pointerType === "touch"`) immediately exits `body.gamepad` and restores `body.touch` via `touch.ts`.
- **Standard-mapped controllers only (builder call)**: Filter strictly to `pad.connected && pad.mapping === "standard"`. Modern PlayStation (DualSense/DualShock), Xbox, Switch Pro, 8BitDo, and Steam Input controllers all expose W3C `"standard"` mapping; ignoring non-standard raw-HID peripherals (flight sticks, throttles, virtual joysticks) prevents resting `-1.0` axes from hijacking focus or sending mis-mapped button indices.

## Approaches Considered

1. **Modular Gamepad Driver + Spatial DOM Focus Nav (Chosen)**
   - Dedicated client modules (`gamepad_map.ts`, `gamepad_nav.ts`, `gamepad_hud.ts`, `gamepad.ts`, `gamepad.css`) poll the Gamepad API, merge live intents independently alongside keyboard/touch into `field_input.ts`, draw a native-DPI overlay aim reticle and adaptive PlayStation/Xbox prompts, and drive lobby/Workshop/dialog controls via spatial 2D focus navigation + inline `<select>` stepping.
   - **Why chosen**: Keeps `client.ts` and `markers.ts` under the 300-line limit, isolates pure mapping/navigation logic for fast Node unit tests, handles native `<select>` cleanly across all browsers, and automatically supports future lobby/Workshop additions.
2. **Gamepad Driver + Virtual Software Cursor for Lobby**
   - Same twin-stick raid driver, but moves a synthetic pointer in menus and dispatches synthetic clicks.
   - **Why rejected**: Browsers block opening native `<select>` menus via synthetic clicks, and dragging a cursor over radio cards on a TV is slower and less accurate than D-pad focus snapping.
3. **Parallel Controller-Only Lobby UI**
   - Build a separate controller menu overlay wired directly to `selection`, `armor`, and `workshop` state.
   - **Why rejected**: Duplicates all lobby/Workshop UI logic and would break whenever lobby tabs or Workshop panels evolve.

## Architecture & Module Breakdown

| File | Responsibility | Target Size |
|---|---|---:|
| `web/gamepad_map.ts` | Pure controller style detection (`ps` vs `xbox`), stick deadzones, sprint threshold, directional aim vector state, button-to-intent mapping (Fast & Real), weapon slot cycling, edge detection, and pure spatial focus scoring. Zero DOM dependency so it unit-tests directly in Node. | ~200 lines |
| `web/gamepad_nav.ts` | Lobby, Workshop, P2P dialog, and Spectate controller navigation: discovers visible focusable elements in the active scope (`#p2p-dialog[open]` or `section`), performs spatial D-pad/stick focus moves with key-repeat cadence, handles `<select>` edit/cycle mode, preserves focus across `replaceChildren()` rebuilds, switches tabs (`L1`/`R1`), scrolls `#board` with Right Stick Y, and dispatches spectate `watch` commands. | ~220 lines |
| `web/gamepad_hud.ts` | Controller glyph tables (`ps` DualSense vs `xbox` ABXY), dynamic prompt helpers (`useKey`, `pickKey`, `dashLabel`, `climbLabel`), lobby `#controls` footer synchronization, element-bar `<kbd>` badge updates, and native-DPI overlay aim reticle (`drawGamepadReticle`). | ~170 lines |
| `web/gamepad.ts` | Polling coordinator (`gamepadconnected`/`gamepaddisconnected`, `visibilitychange`, `blur`), active pad selection (first pad producing input or first standard pad), `body.gamepad` / `data-pad` mode switching (with mouse/keyboard/touch handoff), live raid intent bridging into `client.ts`, and throttled `vibrationActuator` rumble from frame deltas. | ~210 lines |
| `web/gamepad.css` | High-contrast couch focus ring (`body.gamepad :focus-visible` / `.pad-focus`), `<select>` editing highlight (`.pad-editing`), hiding `#touch-ui` when `.gamepad` is active, and hiding OS crosshair cursor on `.gamepad.live canvas`. | ~70 lines |

### Minimal Hooks in Existing Files

- `web/field_input.ts`: Accept optional `PadState` merged cleanly via logical OR with keyboard `keys` / `firing` / `hooking` (so keyboard and gamepad never clear each other's inputs), and compute `Assist: document.body.classList.contains("touch") && !document.body.classList.contains("gamepad")` (mirroring the same check in `client.ts` `join`). Export a tiny helper or allow `client.ts` to stay under 300 lines.
- `web/client.ts`: Keep under 300 lines (extract small input-merge or pointer-wiring helper into `field_input.ts` if needed). Instantiate `initGamepad(...)`, apply gamepad aim in `send()` and `paint()`, observe frames for rumble/status, and clear gamepad inputs on blur/disconnect.
- `web/markers.ts`, `web/stations.ts`, `web/raid_status.ts`, `web/element_bar.ts`: Query `gamepad_hud.ts` for prompt labels (`○`/`B`, `□`/`X`, `Hold □`, `R1 dash`, `LS climb`, D-Pad element badges) when `body.gamepad` is active, and call `drawGamepadReticle(...)` in `markers.ts` during live gamepad play.
- `web/spectate.ts`: Export a small action helper (or let `gamepad_nav.ts` click/invoke `#watch-prev`, `#watch-next`, `#skip-killcam`, `#watch-exit` cleanly so spectate behavior stays single-sourced).
- `DESIGN.md` & `README.md`: Document gamepad architecture, controls table, and TV couch play setup.

## Controller Mappings (Standard W3C Gamepad)

### Style Detection (`gamepad.id`)

- **PlayStation (`ps`)**: case-insensitive match for `dualsense`, `dualshock`, `054c`, `playstation`, `ps5`, `ps4`, or `wireless controller`.
  - Glyphs: `✕`, `○`, `□`, `△`, `L1`, `R1`, `L2`, `R2`, `Options`, `Create`.
- **Xbox / Generic (`xbox`)**: all other controllers.
  - Glyphs: `A`, `B`, `X`, `Y`, `LB`, `RB`, `LT`, `RT`, `Menu`, `View`.

### Live Raid Controls (Fast & Real)

| Action | Control (PS / Xbox) | Behavior Details |
|---|---|---|
| Move | **Left Stick X** | Active past `0.22` deadzone (`Left` / `Right`). |
| Sprint (`Boost`) | **Left Stick X > `0.72`** or **`L3` (`10`)** | Smooth analog walk-to-sprint transition plus manual click override. |
| Climb / Reel / Swim / Lower Rope | **Left Stick Y** | Active past `0.35` deadzone (`Up` / `Down`). Holding Down at a ledge + `L2` drops Real rope over lip. |
| 360° Aim | **Right Stick** | Radial deadzone `0.22`. Sets pilot-relative unit aim vector (`48` tiles out, matching `aim_stick.ts`). Persists last vector on release; initializes from `me.Facing` before first aim. |
| Fire weapon / element | **`R2` / `RT` (`7`)** | Analog threshold `> 0.25`. |
| Grapple / Throw & hold Rope | **`L2` / `LT` (`6`)** | Analog threshold `> 0.25`. |
| Jump | **`L1` / `LB` (`4`)** or **`✕` / `A` (`0`)** | Bumper-jumper lets thumbs stay on sticks; face button matches platformer instinct. |
| Dash (Fast) / Dig (Real) | **`R1` / `RB` (`5`)** | Aim with Right Stick while dashing or excavating. Sets `Dash` in Fast, `Dig` (suppressing `Fire`) in Real. |
| Loot / Pick up (`F`) | **`○` / `B` (`1`)** | Dedicated edge-safe pickup (press & release pulses `Pick`, matching manual keyboard `F` even when standing on a dropped pack at an exit). |
| Reload (`R`) & Extract/Use (`E`) | **`□` / `X` (`2`)** | Context-clean split: when `f.CanExtract \|\| Boolean(f.Action)`, holding sends `Use: true` immediately; releasing within `< 220ms` pulses `Reload: true`. When NOT at an exit or console, pressing sends `Reload: true` immediately with zero delay. |
| Next Weapon / Stow Element | **`△` / `Y` (`3`)** | On press: if a Fast element is armed, disarms back to current weapon; otherwise cycles to next eligible slot in `[0, 1..Bag.length]` (skipping locked Real items via `needed()`). |
| Quick Backup (`Slot 0`) | **`R3` (`11`)** | Disarms element and selects Slot `0` (unlimited starter/handgun). |
| Fast Elements (Fast only) | **D-Pad** (`14` Left = Water, `13` Down = Ice, `15` Right = Fire, `12` Up = Wind) | Toggles element on/off via existing `elementKey()` logic. |
| Weapon / Map Shortcuts (Real only) | **D-Pad** (`14` Left = Prev Weapon, `15` Right = Next Weapon, `13` Down = Backup Slot 0, `12` Up = Toggle Map) | Uses idle D-Pad cleanly in Real where elements do not exist. |
| Toggle Route Map (`M`) | **`Options` / `Menu` (`9`)** or **Touchpad (`17`)** | Toggles map open/closed on press (auto-clears on death/lobby exit). |
| Toggle Mute (`V`) | **`Create` / `View` (`8`)** | Toggles audio mute (`toggle()`) and updates `#sound`. |

### Spectating / Kill-Cam Controls (`status === "spectating"`)

| Action | Control (PS / Xbox) |
|---|---|
| Previous Pilot (`Watch: -1`) | `L1` / `LB` or `D-Pad Left` |
| Next Pilot (`Watch: 1`) | `R1` / `RB` or `D-Pad Right` |
| Skip Kill-Cam | `✕` / `A` |
| Exit to Debrief (`Leave: true`) | `○` / `B` or `Options` / `Menu` |

### Lobby / Loadout / Workshop / P2P Dialog Controls

| Action | Control (PS / Xbox) | Behavior Details |
|---|---|---|
| Move focus | **D-Pad** or **Left Stick** | Spatial nearest-candidate search in the pressed direction (`380ms` initial delay, `140ms` repeat). Scrolls focused element into view (`block: "nearest"`). |
| Activate / Confirm | **`✕` / `A` (`0`)** | Clicks button / `<summary>` / checks radio + fires `change`. On `<select>`, toggles inline **option-edit mode** (`.pad-editing`), where D-Pad/Stick Up & Down step enabled `<option>`s with repeat and dispatch `change`; pressing `✕` or `○` exits edit mode. |
| Quick-step `<select>` | **`L2` / `R2`** (when `<select>` focused) | Steps previous / next enabled `<option>` immediately without entering edit mode. |
| Back / Cancel | **`○` / `B` (`1`)** | Exits `<select>` edit mode → else closes open `#p2p-dialog` → else returns to `Deploy` tab if on `Loadout` or `Workshop`. |
| Switch Lobby Tabs | **`L1` / `R1`** | Cycles enabled `#tabs button` (`Deploy` ↔ `Loadout` ↔ `Workshop`, skipping disabled tabs) and focuses the first interactive control in the new tab. |
| Quick Drop In | **`Options` / `Menu` (`9`)** | Clicks `#drop` if enabled and `#p2p-dialog` is closed. |
| Scroll Panel | **Right Stick Y** | Smoothly scrolls `#board` (or `#p2p-dialog` when open) vertically. |
| Toggle Mute | **`Create` / `View` (`8`)** | Toggles sound mute consistently in lobby and raids. |

## Aim Reticle & Haptics

- **Aim Reticle (`drawGamepadReticle` in `gamepad_hud.ts`)**:
  - Rendered on `#overlay` during live gamepad play (`live && !showMap && body.gamepad`).
  - Raycasts up to `14` tiles along the pilot's aim ray (stopping early at the first solid tile `#` if within `14` tiles, so aiming at nearby walls/rock shows the exact dig/impact point), then projects to screen coordinates via `project()`.
  - Draws a crisp outlined reticle (`#85ffed` default, `#ffd472` while digging in Real, `#ff5cb8` while firing) plus a short pilot-side directional chevron.
- **Rumble (`vibrationActuator.playEffect("dual-rumble", ...)`)**:
  - Guarded by `!document.hidden && document.hasFocus()` and feature-detected on the active `Gamepad`.
  - Damage taken (`me.HP < prevHP` or `me.Fall > 0`): `140ms`, weak `0.55`, strong `0.45`.
  - Weapon fired (`firing` rising/cooling edge with `>= 90ms` cooldown): `55ms`, weak `0.2`, strong `0.12`.
  - Extraction banked or landmark completed: `110ms`, weak `0.3`, strong `0.1`.
  - Any `playEffect` rejection disables rumble for the current pad after logging once via `console.debug` (no silent catch).

## Mode Switching, Focus Persistence & Safety

- **Activating gamepad mode**: Any button press (`value > 0.25`) or stick deflection (`> 0.35`) on a connected `"standard"` gamepad adds `body.gamepad`, removes `body.touch` (suspending touch layout/Assist while gamepad is active), sets `body.dataset.pad` (`"ps"` or `"xbox"`), and unlocks Web Audio (`enableSound()`).
- **Leaving gamepad mode**: Real keyboard input (`keydown`) or pointer movement (`> 12px` delta for mouse, or any touch tap) removes `body.gamepad` and restores keyboard/touch prompts and OS cursor cleanly without clearing live keyboard keys (touch input re-adds `body.touch` through existing touch handlers).
- **Focus persistence across DOM rebuilds**: Before invoking `click()` or `change` in `gamepad_nav.ts`, capture a lightweight anchor (`containerId`, `elementId`, `radioName`, `radioValue`, `ariaLabel`, `index`). After microtask/next poll, if `document.activeElement` fell back to `document.body`, re-focus the matching control (or fallback to `#drop`).
- **Active pad selection**: Only consider connected pads with `pad.mapping === "standard"`. If multiple standard gamepads are connected, whichever pad produces input claims active control; fallback defaults to the first connected `"standard"` pad.
- **Lifecycle**: Start polling only on `gamepadconnected` or if `navigator.getGamepads?.()` already has a connected `"standard"` pad at boot. Pause polling when `document.hidden` is true; resume on `visibilitychange`. On `gamepaddisconnected` (for active pad) or `window.blur`, zero all gamepad buttons/axes and call `send()`.

## Left to the Builder

- Exact visual tuning of the reticle geometry, `.pad-focus` / `.pad-editing` CSS colors/animations, and spatial focus angle weighting cone.
- Extracting any small helper from `web/client.ts` or `web/markers.ts` if needed to keep every touched file comfortably below the 300-line ESLint limit.
- Structuring test fixtures in `tests/gamepad.unit.mjs` and the mock `navigator.getGamepads()` harness in `tests/gamepad.spec.js`.

## Verification Plan

1. **Unit tests (`tests/gamepad.unit.mjs`)**, added to `npm run check` in `package.json`:
   - PlayStation vs Xbox ID detection (`DualSense`, `054c`, `Wireless Controller`, `Xbox`, unknown) and ignoring non-`"standard"` gamepads.
   - Deadzones, auto-sprint threshold, `L3` sprint, directional aim persistence & facing fallback.
   - Fast & Real button mappings: triggers, `L1`/`✕` jump, `R1` dash vs dig, `○` loot separation, `□` instant reload vs exit/console hold + short-tap reload, `△` element disarm & eligible weapon cycling (skipping locked Real items), `R3` backup, D-Pad elements (Fast) vs weapon/map (Real), Map & Mute toggles.
   - Keyboard/gamepad merge non-interference and disconnect/blur neutral reset.
   - Spatial focus direction scoring and `<select>` option stepping (skipping disabled options).
2. **Playwright integration test (`tests/gamepad.spec.js`)**:
   - Mock `navigator.getGamepads()` + `gamepadconnected` event via `page.addInitScript`.
   - Couch lobby flow: D-pad spatial navigation, `L1`/`R1` tab switching, `<select>` stepping in Loadout/Workshop, `Options` Drop In.
   - Live raid flow: verify `body.gamepad` + `data-pad="ps"`, WebSocket `move` payloads (`Left`/`Right`/`Boost`/`Jump`/`Fire`/`Hook`/`Dash`/`Aim`, `Assist: false`), map toggle, and aim reticle presence.
   - Mode handoff & disconnect safety: mouse/keyboard switches out of `body.gamepad`; `gamepaddisconnected` sends neutral state.
3. **Full repo check**: `npm run check`, `npx prettier --check` on touched web/test files, and updated `DESIGN.md` + `README.md`.
