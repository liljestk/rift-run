# Tactical Depth Expansion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or parallel isolated worker subagents (one per work package). Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement all five Frostline tactical depth pillars (Real elemental hazards, loud emergency lifts, cave darkness & shootable torches, systemic biome rules, and landmark field resupply + multi-Core press-your-luck) as five clean, independently testable work packages.

**Architecture:** All simulation rules live in five cohesive new Go files (`real_hazards.go`, `stealth.go`, `biome_rules.go`, `station_resupply.go`, plus lift-alert logic in `exits.go`) wired through minimal hooks in existing gameplay files. Client updates stay purely presentational (`web/exits.ts`, `web/survey.ts`, `web/scene.ts`, `web/debrief.ts`) with zero protocol-breaking changes.

**Tech Stack:** Go 1.27 (native server + WASM P2P target), TypeScript 6 / Vite 8 / Three.js / Canvas 2D, Node unit tests, Playwright E2E.

**Spec:** `docs/superpowers/specs/rift-run/20-tactical-depth-expansion.md`

## Global Constraints

- Every root `*.go` file and `web/*.ts` file: `<= 300` lines (target `<= 260`), `<= 160` bytes/chars per line, `<= 60` lines per function, cyclomatic complexity `<= 15`, nesting depth `<= 4`.
- All gameplay outcomes live in Go; never modify `tools[:inventorySize]`, `armorShop`, or `enemySpecs` (`TestContentParity` pins their SHA-256).
- Preserve exact Foothills quiet-road safety (`quietRoad`), `TestStationHolds` (`Action.Label == s.Action`), `tests/exits.spec.js` (`"Lift arriving 10s"`), `tests/survey.spec.js` (`"NEAREST GATE"` and `"◆  <Name>"`), `TestRepeatRoutes` (1-Core XP = 8), and `TestElementPairs` (`lab()` alpine baseline).
- Run `gofmt -w` on Go edits, Prettier on browser edits, and `npm run check` after final integration.

## Review Focus

1. **Real hazard placement vs Foothills traversal & quiet roads**: Real emitters must never block spawns, shafts, bunkers, or sit inside solid terrain (`TestTierRoutes` 3,000-world sweep + `quietRoad` check).
2. **Loud lift alerting approach scouts / neutral drifters**: `alertLiftCall` must exclude `d.Neutral`, `d.zone == "approach"`, and `d.Kind == leviathan` so Foothills safety and boss leashes are never violated.
3. **Underground darkness vs existing surface enemy tests**: Surface fights (`Y < cavernLine` in non-cavern biomes) and `Compact` (Vault) rooms must keep exact `1.0×` sight range (`TestEnemyIntelAndArchetypes`).
4. **Biome rules vs unit test lab (`rig()`)**: `rig()` leaves `Biomes == nil` (defaults to `biomeAlpine`), so Canyon crosswind/fire-spread and Volcanic steam-lift boosts must only fire on `biomeCanyon` / `biomeVolcanic` (`TestElementPairs`).
5. **Resupply and Multi-Core invariants**: Field resupply must never resurrect broken armor plates (`Plates[slot] == 0`) or exceed `Clip * 3` reserve; 1-Core runs must keep `CoreBonus == 0`, `chargeTicks == 24`, `hunterDamage == 25`, and unchanged repeat XP (`TestRepeatRoutes`).

---

## Work Package Partitioning (Parallel Swarm Map)

| WP | Name | New Files | Modified Files | Independent Verification |
|---|---|---|---|---|
| WP1 | Real Environmental Elemental Hazards | `real_hazards.go`, `real_hazards_test.go` | `strata.go`, `shots.go` | `go test -v -run "TestRealHazards\|TestTierRoutes\|TestStructure" .` |
| WP2 | Loud Emergency Lifts & Extraction Tension | `lift_alert_test.go` | `exits.go`, `stations.go`, `web/exits.ts` | `go test -v -run "TestLiftAlert\|TestEmergencyLift\|TestStructure" .` + `eslint` |
| WP3 | Cave Darkness, Light Stealth & Torches | `stealth.go`, `stealth_test.go` | `enemy_status.go`, `raid.go`, `blasts.go`, `reactions.go`, `magazine.go`, `elements.go` | `go test -v -run "TestCaveDarkness\|TestTorch\|TestCaves\|TestEnemyIntel\|TestStructure" .` |
| WP4 | Systemic Biome Rules & Map Cues | `biome_rules.go`, `biome_rules_test.go` | `shots.go`, `reactions.go`, `enemy_env.go`, `enemies.go`, `weather.go`, `blasts.go`, `fracture.go`, `web/survey.ts` | `go test -v -run "TestBiomeRules\|TestElementPairs\|TestStructure" .` + `eslint` |
| WP5 | Field Resupply & Multi-Core Press-Your-Luck | `station_resupply.go`, `resupply_multicore_test.go` | `stations.go`, `pursuit.go`, `real_rewards.go`, `real_settlement.go`, `spectate.go`, `web/scene.ts`, `web/survey.ts`, `web/debrief.ts` | `go test -v -run "TestFieldResupply\|TestMultiCore\|TestRepeatRoutes\|TestStationHolds\|TestStructure" .` + `eslint` |
| WP6 | Integration, Docs & Full Verification | — | `DESIGN.md` (and clean merge of WP1–WP5) | `gofmt`, Prettier, `RIFT_MAP_SWEEP=1`, `npm run check` (Go + WASM + ESLint + Node + 44 Playwright specs) |

---

### Task 1 (WP1): Real Environmental Elemental Hazards

**Files:**
- Create: `real_hazards.go`, `real_hazards_test.go`
- Modify: `strata.go:10-40`, `shots.go:195-232`

**Interfaces:**
- Consumes: `World.matterField`, `World.emitters`, `World.fuel`, `World.Sites`, `World.Chart`, `World.layers`, `World.quietRoad`, `World.solid`, `Raid.hitSourceBy`.
- Produces: `(w *World) realHazards()`, `(r *Raid) emitterAt(at Point) bool`.

- [x] **Step 1: Write failing tests in `real_hazards_test.go`**
  - `TestRealHazardsPlacement`: Verify Real Frontier (Foothills, Mines, Depths) and Real Vault spawn valid open-air emitters outside `quietRoad`, including gallery frost/gust/water canisters beside Mines/Depths pools, deterministic across runs.
  - `TestRealHazardDirectShotAndCombatAdvantage`: Verify direct single-target shots (Handgun + non-blast laser/pistol) detonate emitters (`hitSourceBy` / `touches`), and prove in a matched simulation against an armored Turret/Colossus that detonating water+frost or fire+gust canisters cuts TTK significantly vs raw Handgun fire.
- [x] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run TestRealHazard .`
- [x] **Step 3: Implement `real_hazards.go` and hooks in `strata.go` and `shots.go`**
  - `strata.go:geology()`: call `w.realHazards()` at the end of Real setup (both Compact Vault and Frontier).
  - `real_hazards.go`: implement `placeHazard(x, y, kind int)` (bounds/air/non-quietRoad guard, plus fuel strip for `flame`), `realBaseHazards()`, `realLandmarkHazards()`, `realGalleryHazards()`.
  - `shots.go:touches(s)`: return `true` when `r.emitterAt(s.Point)` matches an active (`Wait == 0`) emitter within `1.7` tiles so non-blast shots trigger `detonate -> triggerSourcesBy`.
- [x] **Step 4: Run targeted tests + `TestStructure` + `TestTierRoutes`**
  - Run: `go test -v -run "TestRealHazard|TestTierRoutes|TestElement|TestStructure" .`
- [x] **Step 5: Format and commit WP1**

---

### Task 2 (WP2): Loud Emergency Lifts & Extraction Tension

**Files:**
- Create: `lift_alert_test.go`
- Modify: `exits.go:1-85`, `stations.go:50-105`, `web/exits.ts:40-55`

**Interfaces:**
- Consumes: `Raid.Drones`, `specFor`, `stations.go:operate`, `exits.go:stepExits`.
- Produces: `(r *Raid) alertLiftCall(at Point)`, updated `"Call lift (loud)"` prompt label, `"Arriving Xs · Loud"` status text.

- [x] **Step 1: Write failing tests in `lift_alert_test.go`**
  - `TestLiftCallAlertsNearbyPatrols`: Calling a lift sets `lastSeen = lift.Point` and `memory >= liftAlertMemory` for nearby idle hostiles within `liftAlertRadius` (52 tiles), re-pulses at `lift.Wait == liftDelay/2`, ignores distant enemies (> 52 tiles), ignores `Neutral` drifters, ignores `zone == "approach"` scouts, and ignores `leviathan`.
  - `TestLiftPromptIndicatesLoud`: `r.prompt(p).Label` equals `"Call lift (loud)"` while idle beside lift.
- [x] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run TestLift .`
- [x] **Step 3: Implement `alertLiftCall` in `exits.go`, wire in `stations.go`, update `web/exits.ts`**
  - `exits.go`: add `liftAlertRadius = 52.0`, `liftAlertMemory = 8 * hz`, `(r *Raid) alertLiftCall(at Point)`, and call `r.alertLiftCall(g.Point)` in `stepExits` when `g.Wait == liftDelay/2`.
  - `stations.go`: update `"Call lift"` -> `"Call lift (loud)"` in `prompt`, and invoke `r.alertLiftCall(lift.Point)` right after `lift.Wait = liftDelay` in `operate`.
  - `web/exits.ts`: return `"Arriving " + Math.ceil(wait / Math.max(1, hz)) + "s · Loud"` when `wait > 0` (preserving `"Lift arriving 10s"` in `nearbyExitHint`).
- [x] **Step 4: Run targeted tests + `TestEmergencyLift` + `TestStructure` + `eslint`**
  - Run: `go test -v -run "TestLift|TestEmergencyLift|TestStation|TestStructure" .` and `npx eslint web/exits.ts --max-warnings 0`
- [x] **Step 5: Format and commit WP2**

---

### Task 3 (WP3): Cave Darkness, Light Stealth & Extinguishable Torches

**Files:**
- Create: `stealth.go`, `stealth_test.go`
- Modify: `enemy_status.go:35-52`, `raid.go:45-62,140-190,220-235`, `blasts.go:25-32`, `reactions.go:15-40,145-165`, `magazine.go:75-101`, `elements.go:55-72`

**Interfaces:**
- Consumes: `content.Caves.cavernLine()`, `content.Caves.Lighting.TorchLight`, `World.Torches`, `Pilot.Cores`, `Pilot.Burn`, `Pilot.Heat`.
- Produces: `(r *Raid) inDarkZone(at Point) bool`, `(r *Raid) pilotIlluminated(p *Pilot) bool`, `(r *Raid) darknessSightScale(p *Pilot) float64`, `(r *Raid) extinguishTorches(at Point, radius float64) int`, `Pilot.flashTicks int`.

- [x] **Step 1: Write failing tests in `stealth_test.go`**
  - `TestCaveDarknessSightReduction`: Underground pilot (`Y >= cavernLine`) in dark cave has `0.52×` enemy sight (`0.416×` on Scout); surface pilot (`Y < cavernLine` outside cavern biome) and Vault pilot (`Compact == true`) keep `1.0×`.
  - `TestLightSourcesBreakDarkStealth`: Carrying a Core, burning, firing (`flashTicks` for `hz` ticks), or standing within `TorchLight` of a torch restores full sight range.
  - `TestShootingOrDousingExtinguishesTorch`: Shooting a torch (`strike` / Handgun), detonating nearby (`detonate`), or hitting with water/gust removes it from `r.Torches` and drops the pilot back into dark stealth.
- [x] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run "TestCaveDarkness|TestLightSources|TestShootingOrDousing" .`
- [x] **Step 3: Implement `stealth.go` and hook into `enemy_status.go`, `raid.go`, `magazine.go`, `elements.go`, `blasts.go`, `reactions.go`**
  - Add `flashTicks int` on `Pilot`, decay in `stepPilot`, set to `muzzleFlashTicks` on weapon/element fire.
  - Hook `r.darknessSightScale(p)` in `enemy_status.go:sightReach` (only for `!b.Neutral`).
  - Hook `r.extinguishTorches` in `raid.go:strike` (`torchHitRadius`), `blasts.go:detonate` (`float64(radius)+1`), and `reactions.go` (`water` splash / `gustAt`).
- [x] **Step 4: Run targeted tests + `TestCaves` + `TestEnemyIntelAndArchetypes` + `TestStructure`**
  - Run: `go test -v -run "TestCave|TestLight|TestShooting|TestEnemyIntel|TestStructure" .`
- [x] **Step 5: Format and commit WP3**

---

### Task 4 (WP4): Systemic Biome Rules & Map Cues

**Files:**
- Create: `biome_rules.go`, `biome_rules_test.go`
- Modify: `shots.go:150-190`, `reactions.go:165-245`, `enemy_env.go:1-30`, `enemies.go:165-185`, `weather.go:110-135`, `blasts.go:35-60`, `fracture.go:155-170`, `web/survey.ts:30-60`

**Interfaces:**
- Consumes: `World.biomeAt(x int) string`, `biomeAlpine`, `biomeCavern`, `biomeCanyon`, `biomeVolcanic`, `biomeRuins`, `Raid.ignite`.
- Produces: `(w World) canyonWindDir(x float64) float64`, `(r *Raid) biomeShotDrift(s *Shot, weight float64)`, `(w World) biomeFireReach(at Point, base int) int`, `(w World) biomeEchoScale(at Point) float64`, `(w World) biomeSteamLift(at Point) (float64, float64)`, `(r *Raid) biomeBlastHeat(at Point, radius int)`, `(w World) biomeWakeRadius(at Point, blastRadius int) int`, `(w World) biomeFractureRadius(at Point, radius int) int`.

- [x] **Step 1: Write failing tests in `biome_rules_test.go`**
  - `TestCanyonCrosswindAndFireSpread`: Lobbed/elemental shots drift horizontally in `biomeCanyon` (and NOT in `biomeAlpine`), and gust spreads fire `+4` extra cells in `biomeCanyon`.
  - `TestCavernEchoesExpandAlertRadius`: `alertNearby` and `reactToBlasts` alert enemies at `1.45×` distance in `biomeCavern`.
  - `TestVolcanicThermalLiftAndCraterHeat`: Steam+gust lifts pilots to `-3.35` (vs `-2.7`) in `biomeVolcanic`, and heavy blasts (`radius >= 5`) ignite open floor cells near crater.
  - `TestAlpineAvalancheAndRuinsFracture`: Heavy blasts wake radius `3` in `biomeAlpine`, and blasts in `biomeRuins` use `radius + 2` for `detachBy` support collapse.
- [x] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run "TestCanyon|TestCavernEcho|TestVolcanic|TestAlpineAvalanche" .`
- [x] **Step 3: Implement `biome_rules.go`, wire hooks, and add biome trait tag in `web/survey.ts`**
  - Wire each cohesive helper in `shots.go`, `reactions.go`, `enemy_env.go`, `enemies.go`, `weather.go`, `blasts.go`, `fracture.go`.
  - In `web/survey.ts:header`, show the current district's biome trait (`"ALPINE · AVALANCHE"`, `"CAVERN · ECHOES"`, `"CANYON · CROSSWIND"`, `"VOLCANIC · THERMALS"`, `"RUINS · BRITTLE ARCHES"`) on the `FROSTLINE / 0N` top-left line without altering `"NEAREST GATE"` or `"◆  <Site>"`.
- [x] **Step 4: Run targeted tests + `TestElementPairs` + `TestBiomes` + `TestStructure` + `eslint`**
  - Run: `go test -v -run "TestCanyon|TestCavern|TestVolcanic|TestAlpine|TestBiome|TestElement|TestStructure" .` and `npx eslint web/survey.ts --max-warnings 0`
- [x] **Step 5: Format and commit WP4**

---

### Task 5 (WP5): Landmark Field Resupply & Multi-Core Press-Your-Luck

**Files:**
- Create: `station_resupply.go`, `resupply_multicore_test.go`
- Modify: `stations.go:100-130`, `pursuit.go:80-125`, `real_rewards.go:15-30`, `real_settlement.go:1-37`, `spectate.go:1-60`, `web/scene.ts:45-70`, `web/survey.ts:125-145`, `web/debrief.ts:210-245`

**Interfaces:**
- Consumes: `Pilot.Bag`, `Pilot.Ammo`, `Pilot.Armor`, `Pilot.Plates`, `armorShop`, `tools`, `RunReport`, `siteShareRadius`.
- Produces: `(r *Raid) applyFieldResupply(operator *Pilot, s *landmark, at Point)`, `multiCoreBounty(cores int) int`, `RunReport.CoreBonus int`.

- [x] **Step 1: Write failing tests in `resupply_multicore_test.go`**
  - `TestFieldResupplyRefillsAmmoAndPatchesIntactPlates`: Completing `mining_camp` or `machine_depot` restores `+1` clip to reserve (capped at `Clip*3`) and patches intact worn plates by `+35%` (capped at max strength) for operator and teammate within 24 tiles, while leaving broken plates (`Plates[slot] == 0`) at 0 and non-resupply sites (e.g. `relay_station`) unchanged.
  - `TestMultiCoreHunterEscalationAndBounty`: 1-Core hunter keeps exact `Charge=24, dmg=25, delay=60` and `CoreBonus=0` / `XP=8` repeat; 2-Core and 3-Core hunters lock faster (`20`/`16`), deal `30`/`35` damage, recover faster (`51`/`42`), and Real extraction awards `CoreBonus=6`/`12` banked amber plus `exploreXP` (`20` with contract).
- [x] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run "TestFieldResupply|TestMultiCore" .`
- [x] **Step 3: Implement `station_resupply.go`, multi-Core escalation/bounty, and UI cues**
  - `station_resupply.go`: `applyFieldResupply` and `resupplyPilot` helpers; hook from `stations.go:operate`.
  - `pursuit.go`: add `extra := max(0, min(3, p.Cores)-1)` scaling to `pursue`.
  - `spectate.go`: add `CoreBonus int \`json:",omitempty"\`` to `RunReport`.
  - `real_rewards.go`: add `multiCoreBounty(cores int) int` and include `rep.Cores >= 2` in `exploreXP` case of `returnXP`.
  - `real_settlement.go`: set `rep.CoreBonus = multiCoreBounty(rep.Cores)` and add to `p.Bank` and `p.Earned`.
  - `web/scene.ts`, `web/survey.ts`, `web/debrief.ts`: add `CoreBonus?: number`, `"Resupply · "` survey hint for `mining_camp`/`machine_depot`, and `"Multi-Core Bounty"` debrief row.
- [x] **Step 4: Run targeted tests + `TestRepeatRoutes` + `TestStationHolds` + `TestStructure` + `eslint`**
  - Run: `go test -v -run "TestFieldResupply|TestMultiCore|TestRepeatRoutes|TestStation|TestPursuit|TestStructure" .` and `npx eslint web/scene.ts web/survey.ts web/debrief.ts --max-warnings 0`
- [x] **Step 5: Format and commit WP5**

---

### Task 6 (WP6): Integration, `DESIGN.md` Update, and Full Verification

- [x] Merge WP1–WP5 branches into the integration workspace and resolve any adjacent hook edits cleanly (plus wire WP2 `alertLiftCall` with WP4 `biomeEchoScale`!).
- [x] Update `DESIGN.md` documenting all five systemic additions.
- [x] Run `gofmt -w` on all modified/created `.go` files and Prettier on all modified `.ts` files.
- [x] Run `RIFT_MAP_SWEEP=1 go test -v -run TestTierRoutes .` (3,000 worlds) and full `npm run check` (`build:wasm`, `tsc --noEmit`, `vite build`, `gen-sw.mjs`, `eslint --max-warnings 0`, Node unit tests, `go vet .`, `go test .`, and 44 Playwright browser specs).
