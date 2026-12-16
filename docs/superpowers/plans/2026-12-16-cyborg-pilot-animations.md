# Cyborg Pilot Animations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the static oval pilot renderer with a procedural, terrain-aware, articulated small human-cyborg animation system that preserves fast server movement physics.

**Architecture:** Split pilot animation into two client-only modules under `web/`: `web/pilot_rig.ts` owns per-pilot velocity estimation, locomotion state, 2-bone analytical leg IK against `f.Rows`, landing compression springs, aim tracking, dash ghosts, and a 3-node trailing scarf; `web/pilot_draw.ts` renders the layered human-cyborg silhouette from `PilotPose`. `web/actors.ts` and `web/scene.ts` wire cursor aim into the rig without modifying `movement.go` or snapshot payloads.

**Tech Stack:** TypeScript (strict), HTML5 Canvas 2D inside Three.js orthographic layer, Node.js v22 built-in test runner (`--experimental-strip-types`), ESLint, Prettier, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-16-cyborg-pilot-animations-design.md`

## Global Constraints

- Split cohesive modules before 260 lines; maximum 300 lines per file, 60 lines per function, cyclomatic complexity 15, nesting depth 4, line length 160 (`CODING_STANDARDS.md`, `eslint.config.js`).
- Zero changes to `movement.go` or server snapshot schema; all animation state is client-only.
- Pilot height stays ~22–24 px at `scale = 6` (`bodyHeight = 1.5` tiles = 9 px half-height) with cyan (`#38f4ff`) local / pink (`#ff4078`) rival identity preserved.
- No Canvas `shadowBlur` or heavy per-frame allocations that regress 60 FPS performance.
- Run Prettier on browser changes and `npm run check` after the last edit with zero warnings.

## Review Focus

- **IK reach degeneracy:** Foot target beyond `thigh + shin` or coincident with hip (`dist === 0`) must clamp smoothly and never yield `NaN` (pinned in Task 1).
- **Teleport / respawn / seed change:** Jumps > 8 tiles or `f.Seed` changes must reset velocity, scarf nodes, and dash ghosts so no scarf stretches across the screen (pinned in Task 1).
- **Non-monotonic or large `dt`:** Duplicate frames (`dt <= 0`) or background-tab pauses (`dt > 1000 ms`) must clamp cleanly and keep all pose values finite (pinned in Task 1).
- **Missing ground / deep drop under one foot:** `probeGroundY` returning `null` or a surface more than 1.5 tiles below the foot must fall back to the nominal stride height instead of hyper-extending (pinned in Task 1).
- **Remote pilot aim fallback:** Pilots without a local cursor `aimWorld` must derive a valid aim angle from `Beam`, velocity, or `Facing` without `NaN` (pinned in Task 1).

---

### Task 1: Procedural Cyborg Kinematics & Terrain IK

**Files:**
- Create: `web/pilot_rig.ts`
- Create: `tests/pilot_rig.unit.mjs`

**Interfaces:**
- Consumes: `Frame`, `Point` (type-only import from `./scene`, so `web/pilot_rig.ts` has zero runtime imports and runs directly under Node type-stripping).
- Produces (exported from `web/pilot_rig.ts`):
  - `export type Vec2 = { x: number; y: number };`
  - `export type PilotAnimState = "idle" | "walk" | "run" | "jump" | "fall" | "grapple" | "dash" | "extract";`
  - `export type LegPose = { hip: Vec2; knee: Vec2; foot: Vec2; footAngle: number };`
  - `export type GhostPose = { x: number; y: number; facing: number; lean: number; alpha: number };`
  - `export type PilotPose = { state: PilotAnimState; facing: number; lean: number; pelvisY: number; aimAngle: number; recoil: number; thruster: number; backLeg: LegPose; frontLeg: LegPose; shoulder: Vec2; frontElbow: Vec2; frontHand: Vec2; backHand: Vec2; head: Vec2; headAngle: number; scarf: Vec2[]; ghosts: GhostPose[] };`
  - `export function solveLegIK(hip: Vec2, target: Vec2, thigh: number, shin: number, bendDir: number): Vec2`
  - `export function probeGroundY(rows: string[], originX: number, originY: number, worldX: number, worldY: number): number | null`
  - `export function createPilotRig(): { prune(f: Frame): void; update(f: Frame, id: string, p: Frame["Players"][string], now: number, aimWorld: Point | null): PilotPose }`

- [ ] **Step 1: Write the failing unit tests in `tests/pilot_rig.unit.mjs`**

Cover all 5 Review Focus cases plus core kinematics:
- `solveLegIK` returns a knee at distance `thigh` from hip and `shin` from target for reachable targets, bends toward `+x` when `bendDir > 0`, clamps cleanly when `target` is farther than `thigh + shin`, and returns finite coordinates when `target` equals `hip`.
- `probeGroundY` finds the top surface `#` row on flat ground and on a 1-tile step up/down, and returns `null` when no solid tile is within the vertical probe window (`[-1, +2]` tiles around foot).
- `createPilotRig().update(...)` selects `"idle"`, `"walk"`, `"run"`, `"jump"`, `"fall"`, `"grapple"`, `"dash"`, and `"extract"` accurately from pilot state and motion.
- Touchdown after downward motion (`!Grounded` -> `Grounded`) triggers positive downward landing compression (`pelvisY > 0`) that decays back toward `0` over subsequent frames.
- Teleport (> 8 tiles) or `Seed` change resets scarf nodes near the pilot and clears dash ghosts; duplicate/huge `dt` (`0 ms`, `5000 ms`) produces all-finite pose numbers; remote pilot with `aimWorld = null` uses `Beam` or `Facing` cleanly.

- [ ] **Step 2: Run test to verify it fails**

Run: `node --experimental-strip-types --test tests/pilot_rig.unit.mjs`
Expected: FAIL with module not found for `../web/pilot_rig.ts`.

- [ ] **Step 3: Implement `web/pilot_rig.ts`**

Keep under 260 lines and every function under 60 lines / complexity ≤ 15:
- Constants: `TILE_PX = 6`, `THIGH_LEN = 5.4`, `SHIN_LEN = 5.4`, `FOOT_BASE_Y = 9`, `HIP_BASE_Y = -0.5`.
- `solveLegIK(hip, target, thigh, shin, bendDir)`: law-of-cosines analytical 2-bone IK with distance clamped to `[0.001, (thigh + shin) * 0.995]`, selecting the knee bend direction using `bendDir` (`+1` forward in facing-mirrored local space).
- `probeGroundY(rows, originX, originY, worldX, worldY)`: scans integer rows from `Math.floor(worldY) - 1` down to `Math.floor(worldY) + 2` for `#` whose tile above is not `#`, returning that tile top Y in world tiles (or `null`).
- Per-pilot state map (`Map<string, RigState>`) storing last position, smoothed `(vx, vy)`, stride `phase`, `grounded` flag, landing spring `(comp, compVel)`, `recoil`, `lastFired`, `lastTime`, 3-node world-space `scarf`, and up to 3 `ghosts`.
- `update(...)`:
  - Resets state on seed change or teleport (`Math.hypot(dx, dy) > 8`).
  - Clamps `dt` to `[0.008, 0.05]` seconds when computing smoothed velocity, stride phase, spring integration (`comp` stiffness/damping), and scarf Verlet/constraint relaxation with wind/gravity.
  - Computes grounded stride feet (elliptical arc + `probeGroundY` snap within `[-6, +7]` px of nominal `FOOT_BASE_Y`) vs airborne/grapple/dash/extract leg poses, then solves `backLeg` and `frontLeg` via `solveLegIK`.
  - Computes upper-body `lean`, `head`, `headAngle`, `shoulder`, and 2-joint front/back arm positions tracking `aimAngle` (derived from `aimWorld` for local pilot, or `p.Beam`, velocity, or `Facing` for remote pilots).
  - Records a dash ghost when `p.Evade > 0` and fades existing ghosts over time.

- [ ] **Step 4: Run tests to verify they pass**

Run: `node --experimental-strip-types --test tests/pilot_rig.unit.mjs`
Expected: PASS (all tests green).

---

### Task 2: Layered Small Human-Cyborg Renderer

**Files:**
- Create: `web/pilot_draw.ts`

**Interfaces:**
- Consumes: `scale` from `./art`, `light` from `./effects`, `Frame` from `./scene`, `PilotPose`, `LegPose`, `Vec2` from `./pilot_rig`.
- Produces (exported from `web/pilot_draw.ts`):
  - `export function drawPilot(c: CanvasRenderingContext2D, p: Frame["Players"][string], pose: PilotPose, accent: string, toolColor: string, armorColors: [string, string, string], now: number): void`

- [ ] **Step 1: Implement `web/pilot_draw.ts`**

Keep under 260 lines and every function under 60 lines / complexity ≤ 15:
- `drawGhosts(c, ghosts, accent)`: renders faded cyan/pink dash silhouettes in world space before the pilot.
- `drawScarf(c, scarf, accent)`: renders the 3-node trailing cyber-scarf/cable in world space with dark under-stroke and subtle `accent` trim.
- `drawLeg(c, leg, dark, accent, greaveColor)`: draws articulated thigh, glowing cybernetic knee joint dot, armored shin (tinted by greave plate if equipped), and angled boot.
- `drawTorsoAndPack(c, pose, accent, vestColor, now)`: draws back thruster housing + velocity/state-scaled jet flame (`pose.thruster`), pelvis, angled cybernetic chest torso, chest plate highlight, and glowing core/spine nodes.
- `drawHead(c, pose, accent, helmetColor)`: draws neck collar, sloped helmet dome (subtle helmet plate accent), dark visor housing, bright `accent` cyborg visor eye slit, and tiny comms antenna.
- `drawWeaponArm(c, pose, accent, toolColor)`: draws upper arm, forearm, and compact sci-fi weapon aligned to `pose.aimAngle` with `pose.recoil` kickback and `toolColor` muzzle glow.
- `drawPilot(...)`: draws ghosts and scarf in world space, then saves/translates to `(p.X * scale, p.Y * scale)`, draws local ambient `light` and HP bar (unflipped above head), scales by `(pose.facing, 1)`, and layers back thruster → back arm → back leg → torso → head → front leg → front arm + weapon.

- [ ] **Step 2: Verify TypeScript compilation and ESLint on the new files**

Run: `npx tsc --noEmit && npx eslint web/pilot_rig.ts web/pilot_draw.ts --max-warnings 0`
Expected: PASS with zero errors and zero warnings.

---

### Task 3: Wire Rig into Actor Layer & Scene, Format, and Verify

**Files:**
- Modify: `web/actors.ts`
- Modify: `web/scene.ts:215,230-247`
- Modify: `package.json:8` (include `node --experimental-strip-types --test tests/pilot_rig.unit.mjs` in `check` script)

**Interfaces:**
- Consumes: `createPilotRig` from `./pilot_rig`, `drawPilot` from `./pilot_draw`.
- Updates `actors` signature in `web/actors.ts` to:
  `export function actors(c: Paint, f: Frame, now: number, eye: Point, aim: Point): void`

- [ ] **Step 1: Update `web/actors.ts`**

- Instantiate a module-scoped `const rig = createPilotRig();`.
- Remove the old static `pilot()` helper.
- In `actors(c, f, now, eye, aim)`:
  - Call `rig.prune(f)` once per frame.
  - For each live pilot, compute `aimWorld` (`id === f.ID ? { X: eye.X + aim.X, Y: eye.Y + aim.Y } : null`), `pose = rig.update(f, id, p, now, aimWorld)`, `accent = id === f.ID ? "#38f4ff" : "#ff4078"`, `toolColor = f.Tools[p.Gear]?.Color ?? accent`, and `armorColors` from `p.Armor` + `f.ArmorShop`.
  - Anchor the `rope(c, p)` start point slightly toward the pilot's shoulder/hand (`p.X * scale + pose.facing * 2`, `p.Y * scale + pose.pelvisY - 3`) so the grapple line visibly attaches to the cyborg's arm/mount.
  - Call `drawPilot(c, p, pose, accent, toolColor, armorColors, now)`.

- [ ] **Step 2: Update `web/scene.ts`**

- Pass `aim` into `draw(...)` and forward `(c, f, now, eye, aim)` to `drawActors(...)`.

- [ ] **Step 3: Update `package.json` `check` script and run Prettier**

- Add `node --experimental-strip-types --test tests/pilot_rig.unit.mjs` to `package.json` `check` script so the unit tests run automatically in CI and `npm run check`.
- Run Prettier on all touched/created web and test files:
  `npx prettier --write web/pilot_rig.ts web/pilot_draw.ts web/actors.ts web/scene.ts tests/pilot_rig.unit.mjs`

- [ ] **Step 4: Run full verification (`npm run check`)**

Run: `npm run check`
Expected: PASS — strict TypeScript, Vite production build, ESLint (zero warnings), Node unit tests, `go vet`, `go test`, and all Playwright browser integration tests pass with zero warnings.
