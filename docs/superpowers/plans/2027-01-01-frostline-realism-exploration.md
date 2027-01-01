# Rift Run · Frostline Realism & Deep Exploration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix all five live-playtest issues (Real weapon scarcity + field usability, Fast HD muzzle laser, frame-pacing jitter, realistic grounded water/fire hazards, material-matched debris) while expanding Frontier into a `3,840 × 900` four-stratum Terraria-style exploration world with photorealistic painted biome vistas, textured materials, and grounded industrial props.

**Architecture:** Sequential **Wave 0** establishes shared protocol/world constants (`height = 900`, `defaultDistricts = 6`, `surfaceBaseline = 450`, `Blast.Material`, Real/Fast exploration clocks, additive hook slots, and 4 generated photorealistic biome vistas). Six strictly disjoint **Wave 1** work packages (`WP1`–`WP6`) execute in parallel in isolated `Workspace: "share"` worktrees with zero overlapping owned files, followed by **Wave 2** integration, `DESIGN.md` updates, 3,000-world route verification, whole-branch review, and local `rift.exe` rebuild/restart.

**Tech Stack:** Go 1.24 (native server + `GOOS=js GOARCH=wasm` P2P host), TypeScript + Three.js WebGL2 / Canvas 2D compositor, Node unit tests, Playwright E2E, Vite + PWA Service Worker, `image-generator` (4 photorealistic `.webp` biome vistas).

**Spec:** `docs/superpowers/specs/2027-01-01-frostline-realism-exploration-design.md`

## Global Constraints

- File/function AST & ESLint caps (`TestStructure` & `eslint --max-warnings 0`): ≤ 300 lines/file (target ≤ 260), ≤ 160 chars/line, ≤ 60 lines/fn, cyclomatic complexity ≤ 15, nesting ≤ 4, `curly`, one statement per line.
- `TestContentParity` pinned SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) MUST remain unchanged (`tools[:340]`, `armorShop`, original 12 base enemy specs).
- SQLite schema v6 (`Profile` struct comparability) stays unchanged; protocol v2 changes are strictly additive (`Blast.Material` with `json:",omitempty"`).
- WASM build-tag isolation: no `database/sql`, `ledger`, `reservation`, or `outcome` references in shared non-`!js` Go files.
- Every runtime-spawned weapon/armor/gadget `Cache` MUST set `ref: r.newCopy()` for Real custody (`validateHaul`).
- Windows PowerShell 5.1 shell: never use `&&`/`||` or `gofmt -w *.go`; use `gofmt -w .` and check `$LASTEXITCODE`.
- Vault Run stays `360 × 170` / 90s; all 10 Frontier starts remain passable under `traversal.go` and `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$'`.
- Run `npm run check`, `gofmt -w .`, and Prettier after final edits; never modify reference projects.

## Review Focus

1. **Unresearched field weapon custody & resupply leak:** A Real Lv 1 pilot picks up a Rare weapon in the field, fires part of its limited mag, uses a Mining Camp resupply (must NOT refill its reserve), extracts (must bank to `Stash`), and tries to redeploy with it from stash (must be rejected by `deploy` and `checkout`). Pinned in **WP1** (`TestFieldFoundWeaponLifecycle`).
2. **Surface biome floor drop under `height = 900`:** Generating all 5 biomes at `height = 900` must keep surface valleys pinned at `surfaceBaseline = 450` with solid rock from valley floor down to `Y = 899`, never opening a 540-tile air chasm beneath `roadY`. Pinned in **Wave 0** (`TestExpandedWorldBaseline`) and **WP2** (`TestFourStrataIntegrity`).
3. **32×32 terrain chunk border stroke seams & stale dirty hash:** Blasting across a chunk boundary (`x = 31..33`) must invalidate both adjacent chunks and re-render with 2-tile overlap padding so no seam line appears, while pure scrolling hits 100% cache reuse. Pinned in **WP3** (`web/motion_cache.test.mjs`).
4. **Fluid ceiling exhaustion & O(N) snapshot slowdown across 6–8 districts:** Generating an 8-district Depths world must stay well below `maxVolume = 48,000` (leaving `>= 25,000` cells headroom for combat tools/barrels), and `nearbyMatter()` must return exact viewport strips via the `32×32` spatial bucket index within `< 3 ms/tick`. Pinned in **WP2** (`TestFluidSpatialIndexAndHeadroom`).
5. **Blast material misattribution across biomes & enemy wrecks:** Blasting snow must never emit wood splinters or alpine rock; destroying a metal drone/colossus must emit `"metal"` blast + `"scrap"` chunks; blasting concrete masonry (`'b'`) without hitting `'#'` must still emit `"brick"` chunks. Pinned in **WP4** (`TestBlastMaterialClassification`).

---

## Wave 0 — Shared Spine, Clocks, Hooks & Photorealistic Biome Vistas (Sequential)

### Task 0: World Dimensions, Surface Baseline Pin, Clocks, Hooks & Biome Vistas

**Files:**
- Modify: `shots.go:25-35`
- Modify: `world.go:10-20`
- Modify: `world_shapes.go:65-260`
- Modify: `content/frostline.json`
- Modify: `content/caves.json`
- Modify: `formats.go`
- Modify: `raid.go:75-92`
- Modify: `modes.go:55-95`
- Modify: `rc_hooks.go`
- Modify: `web/rc_hooks.ts`
- Modify: `formats_test.go`, `matchmaking_test.go`
- Create: `web/vista_cavern.webp`, `web/vista_canyon.webp`, `web/vista_volcanic.webp`, `web/vista_ruins.webp`

**Interfaces:**
- Produces (Go):
  - `Blast.Material string \`json:",omitempty"\`` (`shots.go`)
  - `const defaultDistricts = 6`, `const height = 900` (`world.go`)
  - `const surfaceBaseline = 450` (`world_shapes.go`)
  - `func formatForRule(compact, real bool) raidFormat` (`formats.go`; Real Frontier = `1500s`/`1200s`, Fast Frontier = `720s`/`540s`, Vault = `90s`/`75s`; respects `RIFT_FRONTIER_SECONDS` override)
  - Hooks in `rc_hooks.go`:
    - `hookRealLootTune = func(*World)`
    - `hookUndergroundExplore = func(*World)`
    - `hookEnemyWreck = func(*Raid, Point, string)`
    - `hookBlastMaterial = func(*Raid, Point, int, string, *Pilot)`
- Produces (TS):
  - `registerOreDraw(fn: (c: Paint, ore: Point, now: number) => void)` and `runOreDraw(c: Paint, ore: Point, now: number): boolean` in `web/rc_hooks.ts`
  - 4 cohesive photorealistic painted biome vistas (`1280×720` WebP, ≤ 450 KB each) matching `web/frostline.png`

- [ ] **Step 1: Write failing baseline test `TestExpandedWorldBaseline` in `formats_test.go`**
  - Assert Real Frontier defaults to `1500*hz` ticks, Fast Frontier defaults to `720*hz` ticks, Vault stays `90*hz`, Frontier default size is `6*district × 900`, and for all 5 biomes `w.solid(x, 600)` and `w.solid(x, 880)` are true across solid columns (surface valleys pinned to `surfaceBaseline = 450`, not dropped to `775+`).
- [ ] **Step 2: Run test to verify it fails**
  - Run: `go test -run 'TestExpandedWorldBaseline|TestRaidClocks' .`
  - Expected: FAIL (`420*hz != 720*hz`, `4*district != 6*district`, `H=450 != 900`).
- [ ] **Step 3: Implement Wave 0 Go spine**
  - `shots.go`: add `Material string \`json:",omitempty"\`` to `Blast`.
  - `world.go`: set `defaultDistricts = 6`, `height = 900`; call `hookUndergroundExplore(&w)` inside `geology()` and `hookRealLootTune(&w)` inside `tuneDrops()`.
  - `world_shapes.go`: introduce `const surfaceBaseline = 450` and compute all five non-compact biome floor/ridge/mesa/caldera/viaduct baselines from `surfaceBaseline` while filling solid bedrock down to `w.H`.
  - `content/frostline.json` & `formats.go` & `raid.go` & `modes.go`: set Fast Frontier to `720s` (admit `540s`), add `realFrontierSeconds = 1500` / `realFrontierAdmit = 1200` via `formatForRule(compact, real)` (honoring `RIFT_FRONTIER_SECONDS` override when set). Update `estimatedDistricts` (`<= 8 -> 6`, `> 8 -> 8`).
  - `content/caves.json`: raise `worms.count` from `3` → `6`, `minSteps`/`maxSteps` to `180..280`, `pockets` to `6`, `orePerWorm` to `6`.
  - `rc_hooks.go` & `web/rc_hooks.ts`: add the 4 Go hooks and `registerOreDraw`/`runOreDraw`.
  - Update `formats_test.go` and `matchmaking_test.go` to match the new 6-district / 12m Fast / 25m Real defaults.
- [ ] **Step 4: Generate 4 photorealistic biome vistas via `image-generator`**
  - Generate `cavern`, `canyon`, `volcanic`, `ruins` cinematic atmospheric industrial-nature backdrops harmonized with `web/frostline.png` (side-view landscape composition, moody overcast/golden-hour realism, no pixel art, no text/UI), convert/resize to `1280×720` WebP (`web/vista_cavern.webp`, `web/vista_canyon.webp`, `web/vista_volcanic.webp`, `web/vista_ruins.webp`, each ≤ 450 KB).
- [ ] **Step 5: Verify Wave 0 compiles and passes full Go + TS baseline**
  - Run: `gofmt -w . ; go test -run 'TestExpandedWorldBaseline|TestRaidClocks|TestFrontierSpawns|TestAdmissionWindow|TestRoomCapacityAndDisposal|TestOfflineLateArrival|TestContentParity|TestStructure' .`
  - Expected: PASS (all green).
- [ ] **Step 6: Commit Wave 0 spine**
  - Commit message: `feat: expand frontier baseline to 6x640x900, exploration clocks, hooks, and biome vistas`

---

## Wave 1 — Six Disjoint Parallel Work Packages (`Workspace: "share"`)

### Task 1 (WP1): Real Weapon Scarcity, "Found Is Found" Usability & Ammo Research Gate

**Files:**
- Create: `real_loot.go`, `real_loot_test.go`
- Modify: `tiers.go`, `magazine.go`, `station_resupply.go`, `foothills.go`, `inventory.go`
- Modify: `web/discovery.ts`, `web/briefing.ts`
- Modify: `rank_test.go`, `tiers_test.go`

**Interfaces:**
- Consumes: `hookRealLootTune` (`rc_hooks.go`), `career.eligible` (`research.go`), `p.canUse` (`research.go`), `world.Tier` & `world.Caches` (`world.go`).
- Produces:
  - `func tuneRealLoot(w *World)` registered to `hookRealLootTune` in `real_loot.go`: thins 70–80% of ordinary surface/ore/base/landmark weapon caches into Supply/Salvage Crates (`Gear: -1`, bonus Amber + tier parts) while preserving the 1 near-spawn starter weapon cache (`foothills.go`), keeping rare weapon drops concentrated in buried/deep/vault spots and scaled by tier + depth + family level.
  - `func fieldMagazine(p *Pilot, id int) Magazine` (`magazine.go`): researched/eligible weapons get `{Loaded: clip, Reserve: clip*3}`; unresearched weapons get `{Loaded: clip, Reserve: clip}` for Common/Uncommon and `{Loaded: clip, Reserve: 0}` for Rare/Epic/Legendary.
  - `Pilot.pack` & `Pilot.selectSlot` (`magazine.go`): allow equipping & firing **any** weapon in `p.Bag` during the raid; reserve `p.canUse(weaponKey(id))` for stash deployment, Workshop craft/buy, initial field reserve size, and `station_resupply.go` ammo refills.
  - `web/discovery.ts`: show `"FIELD FIND · Limited ammo · Research to craft/deploy/resupply"` on unresearched weapon pickup, keep hotbar slot selectable (never strip `data-slot`), and show a compact salvage toast when looting non-weapon supply crates (`Amber` / `Parts`).

- [ ] **Step 1: Write failing tests in `real_loot_test.go`**
  - `TestRealWeaponScarcityAndScaling`: assert across 12 Foothills/Mines/Depths seeds that Real Frontier converts `>= 65%` of non-starter non-armor caches into `Gear == -1` supply crates, total world weapons stay rare (`<= 14` per 6-district world), Foothills grades are mostly Common with max Rare (`<= 2`), Mines max Epic (`<= 3`), Depths reaches Legendary (`4`), and armor grades stay under strict tier ceilings (Foothills Grade 1, Mines Grade 2–3).
  - `TestFieldFoundWeaponLifecycle` *(Review Focus #1)*: Real Lv 1 pilot picks up a Rare Laser (`!canUse`), auto-equips or selects slot 2 (`Gear == id`), fires with `Loaded == clip && Reserve == 0`, completes Mining Camp resupply (reserve stays `0`, NOT refilled), extracts cleanly (`Stash[id] == 1` with valid custody), and subsequent `deploy`/`checkout` from stash with that weapon is REJECTED until researched + level met.
- [ ] **Step 2: Run tests to verify failure**
  - Run: `go test -run 'TestRealWeaponScarcityAndScaling|TestFieldFoundWeaponLifecycle' .`
  - Expected: FAIL.
- [ ] **Step 3: Implement WP1 Go changes**
  - `real_loot.go`: implement `init()` registering `hookRealLootTune = tuneRealLoot`, thinning ordinary Real caches into Supply Crates (`Gear: -1`, tier-appropriate `Amber` + `Parts`), preserving starter/named/recorder/armor caches, rolling remaining weapons by tier + depth (`Y > 490` / `Y > 700` bonuses) and family research level weights. Add `pilotLevelBonus` helper for dynamic events/guardian drops if called.
  - `tiers.go`: keep `tuneDrops()` armor grading under strict tier caps (`armorGrade`), delegate weapon thinning/grading to `hookRealLootTune(w)`.
  - `magazine.go`: update `pack()` to use `fieldMagazine(p, id)` when `remaining == nil` and auto-equip newly found weapons (subject to `Assist` check in `inventory.go`); update `selectSlot()` so any slot in `p.Bag` is selectable in-run!
  - `station_resupply.go`: in `resupplyPilot(p)`, skip refilling reserve ammo for weapons where `!p.canUse(weaponKey(id))`.
  - Update `rank_test.go` (`assertLockedLaser` and `TestLockedHaul`) and `tiers_test.go` (`TestTierRoutes` ceiling check reflecting Foothills max Rare / Mines max Epic for weapons while armor remains strict).
- [ ] **Step 4: Implement WP1 client HUD changes (`web/discovery.ts`, `web/briefing.ts`)**
  - `web/discovery.ts`: unresearched weapon in `pack()` remains clickable with `data-slot` and displays `"Field"` tag beside ammo count; `reveal()` shows `"Field find · Research to craft/resupply"` + loaded/reserve ammo; add lightweight salvage crate toast when `me.Cargo` or `me.Parts` rises without a weapon find.
  - `web/briefing.ts`: clarify locked stash weapon subtitle (`"Requires <lock> to deploy, craft & resupply"`).
- [ ] **Step 5: Run WP1 verification**
  - Run: `gofmt -w . ; go test -run 'TestRealWeaponScarcity|TestFieldFoundWeapon|TestLevelAndFamily|TestLockedHaul|TestTierRoutes|TestTierAdmission|TestStructure' . ; npx tsc --noEmit ; npx eslint web/discovery.ts web/briefing.ts --max-warnings 0`
  - Expected: PASS with 0 warnings.
- [ ] **Step 6: Commit WP1**
  - Commit message: `feat(wp1): rare tier-scaled Real weapon drops with field-found usability and ammo research gate`

---

### Task 2 (WP2): Terraria 4-Stratum Underground World, Deep Extraction Lifts, Grounded Natural Hazards & Fluid Spatial Index

**Files:**
- Create: `underground_explore.go`, `underground_explore_test.go`
- Modify: `strata.go`, `caves.go`, `real_hazards.go`, `matter.go`, `elements.go`, `exits.go`
- Modify: `real_hazards_test.go`, `caves_test.go`, `stability_core_test.go`
- Modify: `web/survey.ts`

**Interfaces:**
- Consumes: `height = 900`, `surfaceBaseline = 450`, `hookUndergroundExplore` (`rc_hooks.go`), `content.Caves` (`content/caves.json`).
- Produces:
  - `func generateUndergroundStrata(w *World)` registered to `hookUndergroundExplore` in `underground_explore.go`: carves Stratum 3 Deep Caverns (`490..700`, vaulted halls, stalactites, subterranean lakes, deep lift stations, underground patrols) and Stratum 4 Abyssal/Magma Core (`700..892`, natural rock lava lakes in Fast/Depths or cool dark flooded chambers in Foothills/Mines, buried mineral/Alloy caches + Ore clusters, sealed Ancient Deep Vaults).
  - `func (w *World) naturalBasin(cx, floor, width, depth, kind int)` (`strata.go`): irregular sculpted `#` rock basin (NOT uniform `'b'` brick boxes). Deletes Fast's floating sky tubs at `roadY - 20` and places natural sunken surface ponds / volcanic lava pits with safe bridge crossings.
  - Grounded emitter placement (`real_hazards.go` & `strata.go`): `snapToFloor(x, y)` ensures every `emitter` sits flush on solid terrain (`!solid(x, y) && solid(x, y+1)`).
  - `matter.go`: raises `maxVolume = 48000`, adds `32×32`-tile spatial bucket index `buckets map[cell]map[cell]struct{}` maintained in `change()` / `setFluidCell()`, updates `nearbyMatter()` to O(visible cells), and improves `flow()` horizontal leveling across flat floors.
  - `exits.go`: stratum-aware `nearest(p Point)` (weights `dy * 2.5`, prefers same stratum `Y < 380` vs `Y >= 380`) + `validExits()` supporting Deep Emergency Lifts (IDs `100 + districtIdx`).
  - `web/survey.ts`: 4-stratum vertical depth chart (Surface / Upper Caves / Deep Caverns / Magma Core) with depth in meters and nearest surface/deep exit.

- [ ] **Step 1: Write failing tests in `underground_explore_test.go`**
  - `TestFourStrataIntegrity` *(Review Focus #2)*: verify 6-district Frontier generates carved caves in Stratum 2 (`262..490`), vaulted caverns + Deep Emergency Lifts (`ID >= 100`) in Stratum 3 (`490..700`), magma lakes + Ancient Deep Vaults in Stratum 4 (`700..892`) for Fast & Real Depths, zero lava/Alloy in Real Foothills, zero floating sky tubs above `roadY - 5` in Fast mode, and every `emitter` sits flush on solid floor (`!w.solid(e.X, e.Y) && w.solid(e.X, e.Y+1)`).
  - `TestFluidSpatialIndexAndHeadroom` *(Review Focus #4)*: generate 8-district Depths Frontier, assert `len(w.volume) <= 22000` (leaving `>= 26,000` headroom under `maxVolume = 48000`), verify `nearbyMatter(x, y)` matches brute-force scan bit-for-bit across random viewports, and verify `flow()` levels a 2-tile water column across a flat floor.
  - `TestStratumAwareNearestExit`: verify surface pilot (`Y = 214`) routes to surface bunker/lift even when a Deep Lift is vertically nearby, while a deep cavern pilot (`Y = 580`) routes to the nearby Deep Emergency Lift.
- [ ] **Step 2: Run tests to verify failure**
  - Run: `go test -run 'TestFourStrataIntegrity|TestFluidSpatialIndexAndHeadroom|TestStratumAwareNearestExit' .`
  - Expected: FAIL.
- [ ] **Step 3: Implement WP2 Go changes**
  - `matter.go`: raise `maxVolume = 48000`, add `buckets map[cell]map[cell]struct{}` (`bucketKey(a cell) = cell{a.x >> 5, a.y >> 5}`), add `seedFluid(a cell, k int)` helper so `basin()`/`sunkenRoom()` also index into `buckets`, rewrite `nearbyMatter(x, y)` to iterate only overlapping buckets, and improve `flow()` sideways leveling (check `freeLiquid(side)` when backed by liquid above or 2-tile drop within 3 cells).
  - `strata.go`: replace `arenaSources()` sky tubs (`roadY-20`) with ground-level natural basins (`naturalBasin`) outside `validRoutes` paths + grounded barrel emitters; adjust Real paired gallery floors to `floor = roadY + level*170` (`~388, 558, 728`, spanning all 3 underground strata); use `naturalBasin` for organic cave water/lava pools.
  - `caves.go`: carve Upper Cave worms inside `cavernLine..490` with 2 cabins per district.
  - `underground_explore.go`: implement `generateUndergroundStrata(w *World)` registered to `hookUndergroundExplore` — carve Stratum 3 Deep Caverns (`490..700`, vaulted halls, stalactites, subterranean lakes, 1 Deep Emergency Lift station per 2 districts with ID `100 + idx`, underground patrols) and Stratum 4 Magma Core (`700..892`, natural lava lakes in Fast/Depths or cool dark basalt pools in Foothills/Mines, obsidian bridges, buried Circuits/Alloy caches + wall Ore clusters, sealed Ancient Deep Vaults).
  - `real_hazards.go`: add `snapFloor(x, y int) (int, bool)` so every barrel/canister sits flush on solid ground (`Y = floorY - 0.5`).
  - `exits.go`: make `nearest(p)` stratum-aware (`dy * 2.5`, prefer matching surface/underground stratum); update `validExits()` to accept Deep Emergency Lifts (`ID >= 100`).
  - Update `real_hazards_test.go`, `caves_test.go`, and `stability_core_test.go` as needed for grounded `Y` positions and `maxVolume = 48000`.
- [ ] **Step 4: Implement WP2 Survey Map (`web/survey.ts`)**
  - Update `depthChart` to visualize all 4 strata bands (Surface / Upper Caves / Deep Caverns / Magma Core), show depth in meters, explored hazards, and nearest exit (labeling `"DEEP LIFT"` when nearest exit is underground `Y >= 380`).
- [ ] **Step 5: Run WP2 verification**
  - Run: `gofmt -w . ; go test -run 'TestFourStrata|TestFluidSpatial|TestStratumAware|TestRealHazards|TestCaves|TestTierRoutes|TestStructure' . ; go test -bench 'BenchmarkElements|BenchmarkFrontier' -benchtime=1s . ; npx tsc --noEmit ; npx eslint web/survey.ts --max-warnings 0`
  - Expected: PASS, benchmarks < 3 ms/tick.
- [ ] **Step 6: Commit WP2**
  - Commit message: `feat(wp2): 4-stratum Terraria underground exploration, deep lifts, grounded hazards, and fluid spatial index`

---

### Task 3 (WP3): Zero-Jitter Terrain Chunk Cache, Wide Overscan, WS Pacing & Fast HD Muzzle Laser

**Files:**
- Create: `web/terrain_cache.ts`, `web/beam_fx.ts`, `web/motion_cache.test.mjs`
- Modify: `snapshot.go`, `main.go`, `snapshot_test.go`
- Modify: `web/constants.ts`, `web/art.ts`, `web/compositor.ts`, `web/terrain.ts`, `web/scene.ts`, `web/motion.ts`, `web/actors.ts`, `web/effects.ts`

**Interfaces:**
- Consumes: `registerOreDraw`/`runOreDraw` (`web/rc_hooks.ts`), `materials`/`interiors` (`web/district.ts`), `backdrop`/`strata` (`web/depth.ts`), `contours` (`web/contours.ts`), `PilotPose` (`web/pilot_rig.ts`).
- Produces:
  - `viewWidth = 172, viewHeight = 98` (`snapshot.go`) mirrored in `web/constants.ts` (`viewTilesW = 172, viewTilesH = 98`).
  - `export function createTerrainCache(patternFor: ...)` (`web/terrain_cache.ts`): world-aligned `32×32` chunk cache with **2-tile overlap padding** (`36×36` sample, blitting inner `32×32`), fast FNV-1a chunk hashing, LRU cap `56`, and pure helper `chunkHash` + `dirtyChunks` testable in Node without DOM!
  - `export function createBeamFx()` (`web/beam_fx.ts`): tracks per-pilot decaying laser beams (`120–165ms`), computes world muzzle coordinates from `PilotPose`, draws 3-layer plasma/laser beam + barrel-tip muzzle flash on the HD `#overlay` layer.
  - `web/actors.ts`: calls `runOreDraw(c, ore, now)` with existing `drawOre` fallback; passes muzzle beam drawing into `drawPilotsOverlay`.

- [ ] **Step 1: Write failing tests in `web/motion_cache.test.mjs` and `snapshot_test.go`**
  - `web/motion_cache.test.mjs` *(Review Focus #3)*:
    - Assert chunk coordinate grid alignment and 2-tile overlap border slicing (`chunkBounds(cx, cy)` returns `36×36` padded window).
    - Assert pure 1-tile camera scroll produces **0** chunk invalidations (`dirtyCount === 0` for unchanged chunks).
    - Assert blasting a tile at chunk border `x = 31` or `x = 32` invalidates **both** adjacent chunks `(0, cy)` and `(1, cy)`.
    - Assert `smoothEye` with `172×98` overscan does NOT clamp-snap during a 5-tile/tick Fast dash.
    - Assert `computeMuzzle(p, pose)` returns the barrel tip offset ahead of `pose.frontHand` (never `(p.X, p.Y)` center) for both `facing = 1` and `facing = -1`.
  - `snapshot_test.go`: assert `len(f.Rows) == 98 && len(f.Rows[0]) == 172`.
- [ ] **Step 2: Run tests to verify failure**
  - Run: `node --test web/motion_cache.test.mjs ; go test -run TestWindow .`
  - Expected: FAIL.
- [ ] **Step 3: Implement Go overscan & WS non-dropping delivery**
  - `snapshot.go`: update `viewWidth = 172`, `viewHeight = 98`.
  - `main.go`: in `session.deliver()`, only drop replaceable `"raid"` frames when `len(s.updates) >= 2` (eliminating 1-frame deflate overlap drops).
- [ ] **Step 4: Implement `web/terrain_cache.ts`, `web/compositor.ts`, `web/terrain.ts`, `web/scene.ts`, `web/motion.ts`**
  - `web/constants.ts`: update `viewTilesW = 172`, `viewTilesH = 98`.
  - `web/art.ts` & `web/compositor.ts`: size the terrain canvas/plane to `terrainWidth = viewTilesW * scale` (`1032`) × `terrainHeight = viewTilesH * scale` (`588`), keeping `actors`/`background` and `camWidth`/`camHeight` (`936×526.5`) unchanged.
  - `web/terrain_cache.ts` & `web/terrain.ts`: implement padded `32×32` world chunk rasterization + FNV-1a chunk hashing + 56-chunk LRU cache + 8-tile snapped staging plane (`stageX, stageY`) so scrolling inside the 8-tile buffer triggers **zero** `terrain.ctx` blits and **zero** WebGL `texImage2D` uploads!
  - `web/scene.ts`: remove the old pelvis-origin `p.Beam` loop and 47px orange glow completely; connect `terrainPainter` incremental staging plane translation (`offsetX + (stageX - eye.X) * scale`).
- [ ] **Step 5: Implement Fast HD Muzzle Laser (`web/beam_fx.ts`, `web/actors.ts`, `web/effects.ts`)**
  - `web/beam_fx.ts`: implement `computeMuzzle(p, pose)` and `createBeamFx()` drawing 3-layer crisp white-hot core + tool-colored plasma sheath + compact 16px weapon-colored muzzle flare at the gun barrel tip with `120–165ms` smooth fade-out.
  - `web/actors.ts`: render `beamFx` inside `drawPilotsOverlay` right after `drawPilot` (so beams align pixel-perfectly to the HD gun barrel!); route `drawOre` through `runOreDraw(c, ore, now)`.
  - `web/effects.ts`: scale beam impact flash radius & color to weapon power (crisp ~32px weapon-colored plasma flare for `Pulse`/`Lance` instead of a 108px orange bomb ring) and sample the struck tile's `f.Materials` + biome palette for dig impact particles!
- [ ] **Step 6: Run WP3 verification**
  - Run: `gofmt -w . ; go test -run 'TestWindow|TestSnapshot|TestStructure' . ; node --test web/*.test.mjs ; npx tsc --noEmit ; npx eslint web/terrain_cache.ts web/beam_fx.ts web/terrain.ts web/scene.ts web/motion.ts web/actors.ts web/effects.ts web/compositor.ts web/art.ts web/constants.ts --max-warnings 0`
  - Expected: PASS with 0 warnings.
- [ ] **Step 7: Commit WP3**
  - Commit message: `feat(wp3): 32x32 padded terrain chunk cache, wider overscan, smooth WS pacing, and HD muzzle laser`

---

### Task 4 (WP4): Material-Matched Explosion & Breakage Debris (Go + Client)

**Files:**
- Create: `debris_material.go`, `debris_material_test.go`, `web/debris_styles.ts`
- Modify: `blasts.go`, `fracture.go`, `physics.go`, `enemies.go`, `gates.go`
- Modify: `web/destruction.ts`, `web/collapse.ts`

**Interfaces:**
- Consumes: `Blast.Material` (`shots.go`), `hookEnemyWreck` & `hookBlastMaterial` (`rc_hooks.go`), `biomes` & `biomeAt` (`web/biomes.ts`).
- Produces:
  - `debris_material.go`:
    - `type materialTally struct { rock, snow, sand, brick, ice int }`
    - `func dominantBlastMaterial(t materialTally) string` (returns `"rock"`, `"snow"`, `"sand"`, `"brick"`, `"ice"`)
    - `func emitEnemyWreck(r *Raid, pos Point, kind string)` registered to `hookEnemyWreck`: spawns a `"metal"` `Blast` (radius `2..6` by enemy `Scale`) and `2..6` tumbling `"scrap"` / `"panel"` chunks.
    - `func barrelBlastMaterial(kind int) string` (`"barrel_water"`, `"barrel_frost"`, `"barrel_fire"`, `"barrel_gust"`).
  - `web/debris_styles.ts`:
    - `export function debrisStyle(material: string | undefined, biome: BiomeID): DebrisRecipe` returning biome-tinted shard palette, plume sprite kind (`"smoke" | "dust" | "snow" | "fire" | "frost" | "water"`), shard geometry kind (`"rock" | "clod" | "splinter" | "crystal" | "metal"`), and spark ratio.
  - `web/collapse.ts`: biome-tinted `rockPoly` plus distinct realistic procedural renderers for `"snow"`, `"sand"`, `"brick"`, `"ice"`, and `"scrap"` chunks.

- [ ] **Step 1: Write failing tests in `debris_material_test.go`**
  - `TestBlastMaterialClassification` *(Review Focus #5)*:
    - Blasting pure `'s'` snow sets `Blast.Material == "snow"` and ejects `"snow"` chunks (zero `"rock"`/`"wood"`).
    - Blasting pure `'a'` sand sets `Blast.Material == "sand"` and ejects `"sand"` chunks.
    - Blasting pure `'b'` concrete masonry (zero `'#'` cells) sets `Blast.Material == "brick"` and STILL ejects `"brick"` chunks.
    - Blasting frozen `frost` ice cells sets `Blast.Material == "ice"` and ejects `"ice"` chunks.
    - Felling a pine tree emits `"wood"` chunks + `"wood"` blast.
    - Destroying a `"colossus"` or `"sentry"` emits a `"metal"` blast and `"scrap"`/`"panel"` chunks; destroying a `"mite"` emits a small radius-2 `"metal"` spark burst.
    - Destroying an extraction gate emits `"metal"` blast.
- [ ] **Step 2: Run tests to verify failure**
  - Run: `go test -run TestBlastMaterialClassification .`
  - Expected: FAIL.
- [ ] **Step 3: Implement WP4 Go changes**
  - `debris_material.go`: implement `materialTally`, `dominantBlastMaterial`, `ejectMaterial`, `emitEnemyWreck` (hooked via `hookEnemyWreck`), and `barrelBlastMaterial`.
  - `blasts.go`: tally destroyed cells (`'#'`, `'s'`, `'a'`, `'b'`, and `frost` volume cells) in `craterScaled`, stamp `Material` onto the detonation `Blast`, and call `ejectMaterial` whenever total solid cells removed `>= 6` (including masonry `'b'`).
  - `fracture.go`: tag shelter collapses with `"wood"` / `"brick"` and base collapses with `"brick"` / `"metal"`; emit small `"wood"` burst when trees break; preserve existing chunk crush behavior in `physics.go` for `"rock"`, `"slab"`, `"brick"`, `"scrap"`.
  - `enemies.go`: call `hookEnemyWreck(r, pos, kind)` inside `onEnemyDestroyed`.
  - `gates.go`: tag gate destruction blast with `Material: "metal"`, landing impact blast with `"brick"`.
- [ ] **Step 4: Implement WP4 Client Material Debris (`web/debris_styles.ts`, `web/destruction.ts`, `web/collapse.ts`)**
  - `web/debris_styles.ts`: build cached extra soft radial plume sprites (`snow` white powder, `frost` pale cyan mist, `water` spray droplets, `sand` ochre dust) and map every `Blast.Material` + `BiomeID` to exact colors/shapes (never emitting brown wood on stone/snow/sand/metal!).
  - `web/destruction.ts`: upgrade `spawnBlast` and `spawnImpact` to take `(material, biome)` and render shaped shards (angular stone, soft clod, thin wood splinter, faceted ice crystal, jagged gunmetal plate, welding spark).
  - `web/collapse.ts`: tint `"rock"` chunks from `biomes[biomeAt(f, b.X)].rock`; add procedural draw functions for `"snow"`, `"sand"`, `"brick"`, `"ice"`, and `"scrap"` chunks; pass `b.Material` and `biomeAt(f, b.X)` into `spawnBlast`.
- [ ] **Step 5: Run WP4 verification**
  - Run: `gofmt -w . ; go test -run 'TestBlastMaterial|TestFracture|TestPhysics|TestGates|TestStructure' . ; npx tsc --noEmit ; npx eslint web/debris_styles.ts web/destruction.ts web/collapse.ts --max-warnings 0`
  - Expected: PASS with 0 warnings.
- [ ] **Step 6: Commit WP4**
  - Commit message: `feat(wp4): biome-aware and material-matched explosion and wreckage debris`

---

### Task 5 (WP5): Realistic Painted Biome Backdrops, PBR-Style Terrain Textures & Grounded Barrels/Fluids

**Files:**
- Create: `web/terrain_textures.ts`
- Modify: `web/vista.ts`, `web/district.ts`, `web/materials.ts`, `web/forest.ts`

**Interfaces:**
- Consumes: `web/vista_cavern.webp`, `web/vista_canyon.webp`, `web/vista_volcanic.webp`, `web/vista_ruins.webp` (created in Wave 0), `biomes` / `biomeAt` (`web/biomes.ts`).
- Produces:
  - `web/vista.ts`: loads all 5 photorealistic painted biome backdrops (`frostline.png` + 4 `.webp` vistas) with instant procedural fallback while loading and zero terrain-repaint thrash.
  - `web/terrain_textures.ts`: exports `materialPatterns(c: Paint, style: BiomeStyle)` returning prebaked seamless 256×256 procedural `CanvasPattern`s for `'b'` (weathered masonry/concrete blocks with mortar seams), `'s'` (wind-sculpted snow/moss/ash crust), and `'a'` (stratified sand/gravel grain).
  - `web/district.ts`: preserves exact `materials(c, f)` and `interiors(c, f)` signatures (so WP3's chunk cache calls them seamlessly!) while replacing flat `fillRect` colors with world-aligned textured `CanvasPattern` fills and realistic weathered steel/concrete shelter interiors with caged tungsten lamps and conduit pipes.
  - `web/materials.ts`: renders depth-shaded caustic water lakes, basalt-crusted incandescent lava pools, dark glossy floor oil slicks for fuel, and **grounded realistic industrial hazards** resting flush on terrain (riveted steel Water Cistern with glass sight-tube, frosted Cryo-Nitrogen Tank with pressure gauge, corrugated Red Fuel Drum with hazard stencil, bolted Pneumatic Air Vent with spinning blades — plus visibly breached/venting cooldown state, completely deleting the floating blue Unicode boxes!).
  - `web/forest.ts`: upgrades cavern fungi, canyon cacti, volcanic spires, and ruins antenna masts to realistic multi-layered shaded sprites harmonized with `alpineTree`.

- [ ] **Step 1: Implement `web/terrain_textures.ts` and upgrade `web/vista.ts`**
  - `web/vista.ts`: wire `vista_cavern.webp`, `vista_canyon.webp`, `vista_volcanic.webp`, `vista_ruins.webp` via `new URL("./vista_<id>.webp", import.meta.url).href` alongside `frostline.png`, keeping procedural canvases as instant load-time / error fallbacks.
  - `web/terrain_textures.ts`: prebake seamless 256×256 textured canvases for `brick`, `cap`, and `sand` per `BiomeStyle` (staggered concrete masonry blocks + mortar + micro-noise; granular snow/moss/ash with cool subsurface shadow; stratified sand/pebbles), cached once per biome.
- [ ] **Step 2: Upgrade `web/district.ts` and `web/forest.ts`**
  - `web/district.ts`: apply world-aligned `DOMMatrix(-f.Origin.X * scale, -f.Origin.Y * scale)` to `materialPatterns` inside `materials(c, f)` so chunk borders align seamlessly with zero texture slip; upgrade `interiors(c, f)` with corrugated steel ribbing, concrete stanchions, conduit runs, caged warm lamps, and grounded concrete slabs.
  - `web/forest.ts`: upgrade non-alpine flora/props (`cavernFungus`, `canyonCactus`, `volcanicSpire`, `ruinsMast`) with directional shading, surface ridges/cracks, metallic trusses, and grounded base shadows.
- [ ] **Step 3: Upgrade `web/materials.ts` (realistic water, lava, oil slicks & grounded barrels)**
  - Replace flat water/lava strips with depth-shaded translucent water + caustic shimmer + surface foam, and crusted dark basalt plates over incandescent magma + rising embers.
  - Replace the floating 20×22 blue Unicode box loop (`≈`, `❄`, `▲`, `»`) with dedicated grounded industrial prop drawers (`drawWaterCistern`, `drawCryoTank`, `drawFuelBarrel`, `drawAirManifold`) anchored cleanly to the floor line (`y + 3px`), with breached/dented venting graphics when `source.Wait > 0`.
- [ ] **Step 4: Run WP5 verification**
  - Run: `npx tsc --noEmit ; npx vite build ; npx eslint web/terrain_textures.ts web/vista.ts web/district.ts web/materials.ts web/forest.ts --max-warnings 0`
  - Expected: PASS with 0 warnings; all 4 `.webp` vistas bundled cleanly into `web/dist/assets`.
- [ ] **Step 5: Commit WP5**
  - Commit message: `feat(wp5): photorealistic biome vistas, textured terrain materials, realistic water/lava, and grounded industrial barrels`

---

### Task 6 (WP6): Realistic Grounded Pickups, Weapon Silhouettes, Landmarks, Bunkers & E2E Suite

**Files:**
- Create: `web/weapon_silhouettes.ts`, `web/props_draw.ts`, `web/rc_wp6_props.ts`, `tests/realism_exploration.spec.js`
- Modify: `web/chase.ts`, `web/stations.ts`, `web/gates.ts`, `web/projectiles.ts`

**Interfaces:**
- Consumes: `registerOreDraw` (`web/rc_hooks.ts`), `scale` (`web/art.ts`), `light` (`web/effects.ts`).
- Produces:
  - `web/weapon_silhouettes.ts`: exports `drawWeaponSilhouette(c: Paint, kind: string, accent: string)` rendering crisp, detailed grounded silhouettes for every weapon class (`pistol`, `rocket`, `laser`, `arrow`, `grenade`, `hail`, `meteor`, `borer`, `disc`, `orb`, `spiral`, `prism`, `swarm`, `chicken`, `egg`, `pulse`).
  - `web/props_draw.ts`: exports grounded realistic prop drawers with contact shadows: `drawWeaponCase`, `drawArmorKit`, `drawSupplyFootlocker`, `drawFieldPack`, `drawGadgetCase`, `drawCoreCanister`, `drawOreCluster`, `drawBuriedVein`.
  - `web/rc_wp6_props.ts`: auto-imported by `web/rc_boot.ts` (`import.meta.glob("./rc_wp*.ts")`), registers `drawOreCluster` via `registerOreDraw`.
  - `web/chase.ts`, `web/stations.ts`, `web/gates.ts`, `web/projectiles.ts`: swap flat placeholder boxes/bins/diamonds for realistic grounded weapon cases, armor kits, supply chests, containment Core canisters, steel lattice comms/turbine/drill stations, poured-concrete hydraulic bunkers, and fix `Glass Choir` (`laser`) tick-1 tail clipping in `web/projectiles.ts`.
  - `tests/realism_exploration.spec.js`: comprehensive Playwright E2E test verifying expanded world, Real weapon scarcity & immediate field usability with limited ammo, Workshop lock preservation, grounded barrels/pools, HD Fast laser render, material debris, and smooth frame pacing.

- [ ] **Step 1: Implement `web/weapon_silhouettes.ts`, `web/props_draw.ts`, and `web/rc_wp6_props.ts`**
  - Draw realistic grounded industrial/military silhouettes with dark steel outlines, metallic midtones, specular bevels, and subtle rarity indicator LEDs (zero floating cartoon boxes or trash bins).
  - Register `drawOreCluster` via `registerOreDraw` in `web/rc_wp6_props.ts`.
- [ ] **Step 2: Upgrade `web/chase.ts`, `web/stations.ts`, `web/gates.ts`, and `web/projectiles.ts`**
  - `web/chase.ts`: delegate caches (`Drop`, `Gadget`, `Armor`, `Gear >= 0`, `Gear < 0` salvage crates, buried caches) and `Cores` to `web/props_draw.ts`.
  - `web/stations.ts`: upgrade `antenna`, `cargo`, `turbine`, `excavation_pit`, and `consoleBody` to realistic weathered steel structures with floor bolts, glass CRT screens, cables, and hydraulic rigs.
  - `web/gates.ts`: upgrade `bunker` and `drawGate` with concrete bevels, steel blast doors, caution chevrons, recessed floodlights, and rubble base footings.
  - `web/projectiles.ts`: clip `"laser"` (`Glass Choir`) tail length on `s.Age <= 1` to actual flight distance so bolts never stick behind the pilot's back.
- [ ] **Step 3: Write Playwright E2E suite `tests/realism_exploration.spec.js`**
  - Verify Real Frontier lobby shows 25m exploration clock, spawns into `3,840 × 900` world, verifies rare weapon scarcity + immediate equip/fire of field-found weapon with limited field ammo + preserved Workshop stash lock.
  - Verify Fast Frontier spawns zero floating sky basins (`roadY - 20` open), grounded barrels trigger on shot, Fast `Pulse` laser draws smoothly on `#overlay` without errors, and sustained high-speed movement maintains healthy WebGL render pacing (`>= 45 FPS` headless / zero console errors).
- [ ] **Step 4: Run WP6 verification**
  - Run: `npx tsc --noEmit ; npx eslint web/weapon_silhouettes.ts web/props_draw.ts web/rc_wp6_props.ts web/chase.ts web/stations.ts web/gates.ts web/projectiles.ts tests/realism_exploration.spec.js --max-warnings 0`
  - Expected: PASS with 0 warnings.
- [ ] **Step 5: Commit WP6**
  - Commit message: `feat(wp6): realistic grounded weapon cases, props, stations, bunkers, and realism/exploration E2E suite`

---

## Wave 2 — Integration, Whole-Branch Review, Documentation & Live Server Restart

### Task 7: Merge WP1–WP6, Wire Cross-WP Details, Verify & Restart Local Server

**Files:**
- Modify: `DESIGN.md`, `PROGRESS.md` (if present)
- Verify all merged files across root Go + `web/` + `tests/`

- [ ] **Step 1: Merge WP1–WP6 sequentially into `main`**
  - Integrate each WP branch cleanly; resolve any minor import/hook wiring (e.g., ensure `elements.go` barrel trigger calls `barrelBlastMaterial` for WP4's ruptured barrel debris, and `dynamic_events.go` / `boss_rewards.go` honor WP1's pilot-level bonus helper if exposed).
- [ ] **Step 2: Update `DESIGN.md` with every rule and architecture change**
  - Document `3,840 × 900` 4-stratum Exploration Frontier, 25m Real / 12m Fast Frontier clocks, Deep Emergency Lifts, stratum-aware exit routing, `maxVolume = 48,000` + 32×32 fluid spatial index, Real weapon scarcity & "found is found" field usability + ammo research gate, `Blast.Material` material-matched debris, `172×98` overscan + 32×32 padded terrain chunk cache, HD muzzle beams, and realistic painted vistas/grounded props.
- [ ] **Step 3: Format & run full verification suite**
  - Run: `gofmt -w . ; npx prettier --write web/*.ts web/*.mjs tests/realism_exploration.spec.js`
  - Run: `npm run check`
  - Run: `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$' .` (3,000-world admission sweep!)
  - Run: `go test -bench 'BenchmarkFrontier|BenchmarkElements' -benchtime=1s .`
  - Expected: 100% PASS, 0 warnings, 0 failures, benchmarks < 3 ms/tick.
- [ ] **Step 4: Dispatch fresh Whole-Branch Final Reviewer subagent (or rigorous self-review if quota-limited)**
  - Audit all changes against Global Constraints, Review Focus #1–#5, AST caps, `TestContentParity`, and visual coherence. Fix any Critical/Important findings and re-run `npm run check`.
- [ ] **Step 5: Commit final integration, rebuild & restart detached `rift.exe` on `127.0.0.1:8080`**
  - Stop existing `rift.exe`, rebuild `npm run build` + `go build -o rift.exe .`, launch detached `rift.exe`, verify `http://127.0.0.1:8080/` returns HTTP 200 and `/catalog` serves valid catalog JSON.

---

## Self-Review Checklist
- **Spec coverage:** Every section (4.1 Real scarcity & found-is-found → WP1; 4.2 Terraria 4-stratum `3,840×900` world, 25m/12m clocks, Deep Lifts, grounded natural hazards, fluid spatial index → Wave 0 + WP2; 4.3 32×32 padded chunk cache, `172×98` overscan, WS pacing, HD muzzle laser → WP3; 4.4 `Blast.Material` + biome/material/wreck debris → WP4; 4.5 4 photorealistic `.webp` vistas, PBR-style textures, realistic water/lava, grounded barrels, upgraded flora/shelters → Wave 0 + WP5; 4.6 grounded weapon silhouettes, armor kits, supply crates, ore clusters, Core canisters, stations, bunkers, E2E → WP6) maps cleanly to disjoint tasks.
- **Disjoint ownership check:** Zero files overlap across WP1–WP6.
- **Type & signature consistency:** `Blast.Material`, `formatForRule`, `surfaceBaseline`, `hookRealLootTune`, `hookUndergroundExplore`, `hookEnemyWreck`, `hookBlastMaterial`, `registerOreDraw`/`runOreDraw`, `viewWidth = 172`/`viewHeight = 98` (`viewTilesW`/`viewTilesH`), and `maxVolume = 48000` match identically across Wave 0 and all consumers.
- **Review Focus coverage:** All 5 failure modes are explicitly pinned to named tests in Wave 0, WP1, WP2, WP3, and WP4.
