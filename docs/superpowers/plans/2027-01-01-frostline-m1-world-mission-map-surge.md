# Frostline Milestone 1 — World Redesign, Mission Map & Staged Rift Surge Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver Milestone 1 of the approved extended Frostline design — 7 Named Unlockable Sectors (`4,480 × 1,200` non-repeating POI sandboxes), 3–4 natural surface-to-underground entryways per Sector, 4-tier stratified rock hardness & vault seal protection, sparse early surface pacing, 7–8 spread-out extractions, Staged Rift Surge + sealing exits + 90s collapse overtime, and an interactive lobby Mission Map + updated 4-stratum Survey Map & HUD.

**Architecture:** All new Sector metadata lives in versioned embedded JSON (`content/sectors.json`) plus two additive enemy entries (`sweeper`, `stalker`) in `content/enemies.json` outside the pinned 12-enemy `TestContentParity` slice. Go 30Hz simulation adds decoupled files (`sectors.go`, `m1_hooks.go`, `hardness.go`, `sector_world.go`, `sector_pois.go`, `entryways.go`, `surge.go`) wired cleanly through `modes.go`, `rooms.go`, `p2p_hub.go`, `raid.go`, `blasts.go`, `combat.go`, `exits.go`, and `protocol.go` (`protocolVersion = 2` additive fields so existing clients/tests stay unbroken). Fast Frontier (`3,840 × 900`) and Vault Run (`360 × 170`) remain intact; Real Frontier moves to Sector sandboxes (`4,480 × 1,200`).

**Tech Stack:** Go 1.24 (30Hz authoritative server + WASM `!js` build), TypeScript + Vite + Three.js/Canvas2D (1080p HD `renderScale = 2`), Node `--test`, Go `testing`, Playwright E2E.

**Spec:** [docs/superpowers/specs/2027-01-01-frostline-extended-world-loot-design.md](../specs/2027-01-01-frostline-extended-world-loot-design.md)

## Global Constraints

- **30Hz Server Tick Budget:** `raid.go:hz = 30`; `BenchmarkSectorStep` on `4,480 × 1,200` must stay `< 1.5 ms/tick`.
- **Content Parity Guard:** `TestContentParity` SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) over `tools[:inventorySize]`, `armorShop`, and the 12 base `enemySpecs` MUST remain unchanged.
- **Coding Standards (`CODING_STANDARDS.md` & `TestStructure`):** Every `.go` and `.ts` file `≤ 300` lines, line length `≤ 160` chars, function length `≤ 60` lines, cyclomatic complexity `≤ 15`, nesting `≤ 4`, `gofmt -w .`, Prettier, ESLint `--max-warnings 0`, WASM `!js` build isolation (`npm run build:wasm` passes).
- **Backward Compatibility for Fast, Vault Run & Existing Tests:** Fast Frontier (`3,840 × 900`, 6 districts, 12m), Vault Run (`360 × 170`, 90s), and empty `Input.SectorID` defaults (`"outer_ridge"` in Real Frontier) must keep all existing Go, Node, and Playwright tests green.
- **Visual Consistency:** Preserve Full-HD `1920 × 1080` (`renderScale = 2`) rendering, `172 × 98` snapshot overscan, and `32 × 32` 56-chunk terrain LRU with zero chunk leaks down to `Y = 1,200`.

## Review Focus

1. **Locked Sector deploy spoof:** A client submitting a locked `Input.SectorID` (e.g., `"blackout_citadel"` at Rank 1) on the persistent server must be rejected cleanly with a clear error message, never deploying or crashing (pinned in Task 1 & Task 5).
2. **Empty `SectorID` default & P2P unlock bypass:** Existing clients/tests sending empty `Input.SectorID` in Real Frontier must resolve cleanly to `"outer_ridge"` (or the tier-corresponding default in `buildRegion`), while Offline P2P (`p2p_hub.go`) allows picking any of the 7 Sectors in sandbox mode (pinned in Task 1 & Task 5).
3. **Day-1 straight-down core cheese via grenades, rubble, or Pulse:** Starter `Mk I` digging, standard grenades/rockets, falling rubble, and `Pulse` beams in Real mode must never break Hardness 4 basalt (`Y >= 880`) or `'v'` Ancient Vault Alloy seals — while Fast mode destruction stays unchanged (pinned in Task 2).
4. **Surge exit starvation & unsafe border spawns:** Staged Rift Surge Phase 2–3 sealing must NEVER leave fewer than 2 open exits (`1` surface + `1` deep/evac), must never spawn `sweeper`/`stalker` packs within `18` tiles of a live pilot, and must trigger MIA loss at `-90s` overtime without affecting Fast/Vault Run (pinned in Task 4).
5. **1,200-tall Sector vertical scrolling, route validation & tick performance:** `4,480 × 1,200` Sectors must validate cleanly across all 7 Sectors (unbroken natural Surface→Stratum 3 entryway path, 7–8 exits, 10 grounded spawns ≥ 320 tiles apart, sparse Ch 1–2 surface enemies, `< 1.5 ms/tick`), and the client Survey Map + chunk cache must handle `Y = 0..1200` cleanly (pinned in Task 3 & Task 6).

---

### Task 1: Sector Registry (`content/sectors.json`), Additive Surge Enemies, Matchmaking Keys & Wire Scaffolding

**Files:**
- Create: `content/sectors.json`
- Create: `sectors.go`
- Create: `m1_hooks.go`
- Create: `sectors_test.go`
- Modify: `content/enemies.json` (append `sweeper` and `stalker` entries)
- Modify: `content.go` (embed & validate `Sectors`)
- Modify: `modes.go` (add `sectorID string` to `roomKey` and route selection)
- Modify: `raid.go` (`Input.SectorID`, `World.SectorID`, `Raid.surge` state placeholder)
- Modify: `protocol.go` (add `Sectors []sectorDef`, `SectorPop map[string]string`, `Surge *surgeView`, `SectorID string`, `DigHint string` to catalog/frame)

**Interfaces:**
- Consumes: `content.go:decodeDefinition`, `career.level()`, `modes.go:roomPool`, `protocol.go:catalogMessage`, `wireMessage`, `frame`
- Produces:
  - `type sectorDef struct { ID, Name string; Chapter, MinLevel, Tier int; Biome, SecondaryBiome string; Threat string; Materials []string; POIs []string; MapX, MapY int; HasMagma, HasGuardian bool; Detail string }`
  - `func sectorByID(id string) (sectorDef, bool)`
  - `func defaultSectorForTier(tier int) string` (`1→"outer_ridge"`, `2→"red_mesa"`, `3→"blackout_citadel"`)
  - `func sectorUnlocked(c career, sectorID string, p2p bool) (bool, string)` (checks `MinLevel` / campaign progression in M1; always `true` in `p2p`)
  - `type surgeView struct { Phase int; Label string; OvertimeSec int; Sealing []int; Final []int }`
  - `type m1Hooks` / package-level hooks in `m1_hooks.go`: `hookBuildSectorWorld`, `hookStepSurge`, `hookCanBreakCell`, `hookDigCell`, `hookSectorPopBand`

- [ ] **Step 1: Write failing tests in `sectors_test.go`**
  - `TestSectorsCatalogValid`: asserts `len(content.Sectors.Entries) == 7`, exact IDs (`outer_ridge`, `frostbite_railworks`, `red_mesa`, `sunken_quarry`, `fungal_abyss`, `cinder_caldera`, `blackout_citadel`), valid biomes, non-empty `POIs` (≥ 6 each) and `Materials`, unique `ID`s, `MapX/MapY` in `0..100`, and `TestContentParity` still passes with `sweeper` and `stalker` present in `enemySpecs`.
  - `TestSectorUnlockAndSpoofGuard`: Level 1 career unlocks `outer_ridge`, rejects `blackout_citadel` with readable reason; Level 10 career unlocks all 7 (M1 maps `MinLevel` `1, 2, 3, 4, 6, 7, 8` onto current `maxLevel = 10` until M3 expands Rank 1–50); `p2p=true` unlocks all 7 at Level 1; `defaultSectorForTier(1/2/3)` maps deterministically; `roomPool.destination` keeps distinct rooms for `outer_ridge` vs `frostbite_railworks`.

- [ ] **Step 2: Run test to verify failure**
  - Run: `go test -run "^(TestSectorsCatalogValid|TestSectorUnlockAndSpoofGuard|TestContentParity)$" .`
  - Expected: FAIL (`sectors.json` / `sectorByID` undefined).

- [ ] **Step 3: Create `content/sectors.json`, append `sweeper` & `stalker` to `content/enemies.json`, and implement `sectors.go` + `m1_hooks.go` + wiring in `content.go`, `modes.go`, `raid.go`, `protocol.go`**
  - `content/sectors.json`: exact 7 Sectors from Spec §4.1 with Chapter `1..4`, `MinLevel` (`1, 2, 4, 5, 7, 8, 9` in M1 until M3 expands Rank 1–50, OR mapped directly cleanly to current `maxLevel = 10` so players can genuinely progress through Sectors in M1 while M3 expands to Rank 1–50! Document M1 unlock thresholds cleanly in `sectors.json`: `1, 2, 3, 4, 6, 7, 8` and map `Tier` `1, 1, 2, 2, 3, 3, 3` so existing tier loot/hazard rules work seamlessly!).
  - `content/enemies.json`: add `sweeper` (fast armored Surge patrol drone, HP 65, Speed 0.56, Range 44, Damage 14) and `stalker` (agile stealth ambush flanker, HP 48, Speed 0.62, Range 34, Damage 16).
  - `modes.go`: extend `roomKey{real, compact bool; tier int; sectorID string}` so Real Frontier rooms key by `sectorID` (`defaultSectorForTier(tier)` when empty).
  - `protocol.go`: add `Sectors` to `catalogMessage`, `SectorPop` (fuzzy bands `"Quiet" / "Active" / "Contested"`) to `wireMessage`, and `SectorID`, `Surge`, `DigHint` to `frame`.

- [ ] **Step 4: Run Go tests + `TestStructure` + `TestContentParity` + WASM build**
  - Run: `gofmt -w . ; go test -run "^(TestSectorsCatalogValid|TestSectorUnlockAndSpoofGuard|TestContentParity|TestInvalidDefinitions|TestStructure)$" . ; npm run build:wasm`
  - Expected: PASS, `TestContentParity` identical SHA-256, WASM builds cleanly.

- [ ] **Step 5: Commit Task 1**
  - `git add content/sectors.json content/enemies.json content.go sectors.go m1_hooks.go modes.go raid.go protocol.go sectors_test.go`
  - `git commit -m "feat(m1): add 7-sector registry, surge enemies, matchmaking keys and wire hooks"`

---

### Task 2: Stratified Rock Hardness, Vault Alloy Seals (`'v'`) & Blast/Dig/Pulse Filtering

**Files:**
- Create: `hardness.go`
- Create: `hardness_test.go`
- Modify: `world.go` (add `rockDamage map[cell]uint8` field on `World`, initialized lazily; ensure `'v'` counts as solid in `solid()`)
- Modify: `combat.go` (route `Pilot.dig` and `Raid.pulse` through `hookDigCell` / hardness check; set `Pilot.DigHint` on bounce/hard rock)
- Modify: `blasts.go` (filter `craterScaled` cell removal through `hookCanBreakCell` + partial chip damage on Hardness 3)
- Modify: `fracture.go` (prevent `island`/`releaseBy` from detaching `'v'` vault alloy or Hardness 4 rock in Real mode)
- Modify: `snapshot.go` (preserve `'v'` byte in `Materials` and `'#'` in `Rows` so client sees vault seals as solid)

**Interfaces:**
- Consumes: `m1_hooks.go:hookCanBreakCell`, `hookDigCell`, `rc_hooks.go:landlordID`, `lastAvalancheID`, `gadgetCharge`
- Produces:
  - `const (stratum2Y = 300; stratum3Y = 580; stratum4Y = 880)`
  - `func (w World) cellHardness(x, y int) int` (`1..4`; returns `4` for `'v'` anywhere, `1` in Fast/Compact)
  - `func (w *World) hitCell(x, y, power int, canBreachVault bool) (broken bool, bounced bool, hint string)`
  - `func cutterPower(p *Pilot) (power int, canBreachVault bool)` (`Mk I`: power `1`, `false`; M2+ upgrades hook cleanly; Breaching Charge / `landlordID` / `lastAvalancheID`: power `4`, `true`)
  - Registers `hookCanBreakCell` and `hookDigCell` in `hardness.go:init()`.

- [ ] **Step 1: Write failing tests in `hardness_test.go`**
  - `TestRockHardnessTiersAndDay1CheeseBlocked`: verifies `cellHardness` across `Y = 200 (H1), 400 (H2), 700 (H3), 950 (H4)` and `'v'` at any Y (`H4`); verifies starter `Mk I` dig takes `1` pulse on H1, `2` on H2, `4` on H3, and **bounces with non-empty `DigHint`** on H4 basalt and `'v'` vault seals even after 20 pulses.
  - `TestBlastsAndDrillBeamsRespectHardness`: in Real mode, standard grenade/rocket blasts break H1–H2, chip H3 (requiring 2 hits to break), and leave H4 basalt + `'v'` vault seals intact; `landlordID` / `lastAvalancheID` / Breaching Charge (`radius >= 5` with `canBreachVault=true`) cleanly breaks `'v'`; `Pulse` beam respects `Mk I` cap (cannot break H4/`'v'`), `Nova` respects `Mk II` cap (breaks H2–H3, bounces on `'v'`); in Fast mode all tiles still break freely.

- [ ] **Step 2: Run test to verify failure**
  - Run: `go test -run "^(TestRockHardness|TestBlastsAndDrillBeams)" .`
  - Expected: FAIL (`cellHardness` undefined).

- [ ] **Step 3: Implement `hardness.go` and wire `world.go`, `combat.go`, `blasts.go`, `fracture.go`, `snapshot.go`**
  - Keep `World.rockDamage` lazily allocated on first partial hit (zero memory cost until rock is chipped).
  - Hardness durability thresholds: H1 = `1`, H2 = `2`, H3 = `4`, H4 basalt = `8` (requires `power >= 2`), `'v'` vault alloy = `8` (requires `canBreachVault == true`).
  - Digging H3 rock with `Mk I` alerts nearby patrols within `28` tiles (`r.alertNoise` / `lastSeen`), making under-geared deep digging loud and tense.
  - Ensure `blasts.go:craterScaled` passes `canBreach := owner != nil && (sGear == landlordID || sGear == lastAvalancheID)` (via `craterWithBreak` helper) and `gadgets.go` Remote Charge (`detonateCharge`) passes `canBreach = true`.

- [ ] **Step 4: Run Go tests + `TestStructure`**
  - Run: `gofmt -w . ; go test -run "^(TestRockHardness|TestBlastsAndDrillBeams|TestStructure|TestBreakTrees|TestRealMovement|TestLoop2CoreHardening)$" .`
  - Expected: PASS.

- [ ] **Step 5: Commit Task 2**
  - `git add hardness.go hardness_test.go world.go combat.go blasts.go fracture.go snapshot.go`
  - `git commit -m "feat(m1): add 4-stratum rock hardness, vault alloy seals, and blast/drill filtering"`

---

### Task 3: Non-Repeating Sector Sandbox Generator (`4,480 × 1,200`), Fallout POIs, Natural Entryways & Sparse Pacing

**Files:**
- Create: `sector_world.go`
- Create: `sector_pois.go`
- Create: `entryways.go`
- Create: `sector_world_test.go`
- Modify: `world.go` (route Real Frontier `regionLayout` through `hookBuildSectorWorld` when `!compact && real`, keeping Fast `3,840 × 900` & Vault `360 × 170` untouched)
- Modify: `traversal.go` (support `4,480 × 1,200` Sector route checks: 10 grounded spawns ≥ 320 tiles apart, natural entryway check, valid exits)
- Modify: `exits.go` (support Sector's 7–8 spread-out exits including Deep Lifts at `Y ~ 660..760`, dynamic `deepStratumY` for 1,200-tall Sectors)
- Modify: `enemy_spawn.go` & `tiers.go` (sparse surface enemy budget in Ch 1–2 Sectors; map *The Warden* and 3 Named Legendaries to Ch 3–4 Sectors)

**Interfaces:**
- Consumes: `sectors.go:sectorDef`, `sectorByID`, `defaultSectorForTier`, `m1_hooks.go:hookBuildSectorWorld`, `hardness.go:stratum2Y/3Y/4Y`
- Produces:
  - `const (sectorWidth = 4480; sectorHeight = 1200; sectorZones = 7; sectorSpawnMinSpacing = 320)`
  - `type entryway struct { Kind string; SurfaceX, SurfaceY, BottomX, BottomY int }`
  - `World.Entryways []entryway` (exposed in `wireMessage` / `frame` for Survey Map rendering in Task 6)
  - `func buildSectorWorld(seed uint64, sectorID string) World` (registered on `hookBuildSectorWorld`)
  - `func (w World) hasNaturalEntrywayPath(e entryway) bool` (BFS walkability/climbability verifier from `(SurfaceX, SurfaceY)` down to `Y >= stratum3Y` without digging)

- [ ] **Step 1: Write failing tests in `sector_world_test.go`**
  - `TestAllSevenSectorsGenerateAndValidate`: generates all 7 Sectors across 5 seeds each (`35` worlds):
    - Asserts `w.W == 4480 && w.H == 1200`, `w.SectorID == s.ID`.
    - Asserts `len(w.Starts) == 10`, pairwise spawn spacing `>= 320`, grounded earth & overhead grapple handhold at every start, zero enemies within `spawnSafeRadius`.
    - Asserts 8–10 unique surface POIs with **zero duplicate POI names** in a Sector.
    - Asserts `3 <= len(w.Entryways) <= 4` and every Sector has at least `2` verified unbroken non-diggable natural paths from surface to Stratum 3 (`hasNaturalEntrywayPath`).
    - Asserts `7 <= len(w.Gates)+len(w.exits) <= 9` including ≥ 1 Deep Lift at `Y >= 640`.
    - Asserts Ch 1 Sectors (`outer_ridge`, `frostbite_railworks`) keep surface non-approach enemy density sparse (`<= 14` surface rovers across 4,480 tiles) and Ch 4 `blackout_citadel` contains `'v'` sealed Ancient Vaults in Stratum 4 (`Y >= 880`) and *The Warden*.
    - Asserts `w.validRoutes()` passes for every single world.
  - `BenchmarkSectorStep`: runs `r.step()` on a populated `4,480 × 1,200` `blackout_citadel` room and verifies `< 1.5 ms/tick`.

- [ ] **Step 2: Run test to verify failure**
  - Run: `go test -run "^TestAllSevenSectorsGenerateAndValidate$" .`
  - Expected: FAIL (`buildSectorWorld` undefined).

- [ ] **Step 3: Implement `sector_world.go`, `sector_pois.go`, `entryways.go` and wire `world.go`, `traversal.go`, `exits.go`, `enemy_spawn.go`, `tiers.go`**
  - `sector_world.go`: divides `4,480` tiles into 7 distinct terrain archetypes per Sector (varied ridge heights `Y = 185..275` — never flat repeating shelves!), continuous bedrock to `1,200`, 4 subterranean strata (`Stratum 2` upper worm caverns + natural springs `300..580`; `Stratum 3` vaulted halls + subterranean lakes + Deep Lifts `580..880`; `Stratum 4` abyssal/magma core + `'v'`-sealed Ancient Deep Vaults `880..1192`), 7–8 spread-out exits (`2` outer bunkers, `2` mid loud lifts, `2` hidden hatches, `1–2` Deep Lifts), 10 grounded insertion points (`>= 320` apart) with starter Salvage Crates.
  - `sector_pois.go`: 14 distinct Fallout-style POI builders (`rail_checkpoint`, `ranger_tower`, `timber_lodge`, `freight_yard`, `switching_house`, `signal_bunker`, `radar_array`, `fuel_depot`, `pumping_station`, `sunken_armory`, `mycology_lab`, `geothermal_plant`, `smelter_ruins`, `viaduct_fortress`) selected uniquely from `sectorDef.POIs` and wired into `w.Chart` so existing `stations.go` console holds, relay reveals, and field resupply continue working cleanly.
  - `entryways.go`: carves 3–4 organic surface-to-underground entryways (`mine_adit`, `highway_sinkhole`, `canyon_fissure`, `bunker_stairwell`) with sloped passages, timber bracing/ledge handholds (`<= 12` tiles vertical step so Real rope climbing works both down and back up!), and warm lanterns leading into Stratum 2–3 chambers.
  - `enemy_spawn.go` / `tiers.go`: sparse surface density in Ch 1–2 Sectors (keeping eerie quiet opening); spawn *The Warden* in Sectors where `HasGuardian == true` and place the 3 Named Legendaries in Ch 3–4 Sector POIs/Vaults.

- [ ] **Step 4: Run Sector tests + benchmark + existing Go tests**
  - Run: `gofmt -w . ; go test -v -run "^(TestAllSevenSectorsGenerateAndValidate|TestFoothillsRoutes|TestRealWeaponScarcityAndScaling|TestStructure)$" . ; go test -bench "^BenchmarkSectorStep$" -benchtime 2s .`
  - Expected: All PASS; `BenchmarkSectorStep < 1,500,000 ns/op`.

- [ ] **Step 5: Commit Task 3**
  - `git add sector_world.go sector_pois.go entryways.go sector_world_test.go world.go traversal.go exits.go enemy_spawn.go tiers.go`
  - `git commit -m "feat(m1): build 4480x1200 non-repeating Sector sandboxes, Fallout POIs, and natural entryways"`

---

### Task 4: Staged Rift Surge, Sealing Exits & 90s Collapse Overtime (`surge.go`)

**Files:**
- Create: `surge.go`
- Create: `surge_test.go`
- Modify: `raid.go` (invoke `hookStepSurge(r)` in `step()`; allow Real Frontier `r.Ticks` to enter `-90*hz` overtime instead of instant timeout at `0`)
- Modify: `exits.go` (add `Sealed bool` and `SealTick int` on `Gate`; prevent extraction at `Sealed` exits and exclude sealed exits from `nearest()`)
- Modify: `snapshot.go` (include `Surge *surgeView` and per-gate `Sealed` / `SealSec` fields in `frame`)

**Interfaces:**
- Consumes: `m1_hooks.go:hookStepSurge`, `sectors.go:surgeView`, `director.go:trySpawnBudgeted`, `directorPilotSafeRadius` (`18.0`)
- Produces:
  - `const (surgeWarningTicks = 7 * 60 * hz; surgeFinalTicks = 2 * 60 * hz; surgeOvertimeTicks = 90 * hz)`
  - `type surgeState struct { phase int; nextWave int; nextChip int; sealingIDs []int; finalIDs []int; initialized bool }`
  - `func stepSurge(r *Raid)` (registered on `hookStepSurge`)
  - `func (r *Raid) surgeSnapshot() *surgeView`

- [ ] **Step 1: Write failing tests in `surge_test.go`**
  - `TestSurgePhasesAndExitSealingInvariant`: simulates a Real Frontier Sector raid across `25:00 → 7:00 → 5:30 → 3:30 → 2:00 → 0:00 → -0:45 → -1:30`:
    - Phase 1 (`> 7:00`): `Phase == 1`, all exits unsealed.
    - Phase 2 (`7:00..2:00`): `Phase == 2`, outer bunker 1 seals at `5:30`, outer bunker 2 seals at `3:30`; sealed bunker rejects extraction; **always ≥ 2 open exits** (`1` surface + `1` deep/auxiliary); `sweeper` and `stalker` border patrols spawn `>= 18` tiles from live pilots.
    - Phase 3 (`2:00..-1:30`): `Phase == 3`, exactly `2` final exits remain open (`1` surface Emergency Lift + `1` Deep Lift); after `0:00` exposed surface pilot takes `4 HP / 3s` chip damage; after `-0:45` underground pilot takes `6 HP / 3s`; at `-1:30` remaining live pilot transitions to `Status == "lost"` with cause `"collapse"`.
  - `TestSurgeDisabledInFastAndVault`: verifies Fast Frontier and Vault Run keep original `0:00` timeout with `Surge == nil` and zero exit sealing.

- [ ] **Step 2: Run test to verify failure**
  - Run: `go test -run "^TestSurge" .`
  - Expected: FAIL (`stepSurge` undefined).

- [ ] **Step 3: Implement `surge.go` and wire `raid.go`, `exits.go`, `snapshot.go`**
  - Initialize `sealingIDs` (the 2 outer surface bunkers) and `finalIDs` (`1` mid-map surface Emergency Lift + `1` Stratum 3 Deep Lift, auto-fallback to any 2 remaining gates if a map has fewer) deterministically when Phase 2 starts.
  - At `7:00`: set `SealTick` countdown on the 2 outer bunkers (`5:30` and `3:30`), ramp weather to storm/tremor, spawn border `sweeper`/`stalker` squads every `45s` (`>= 18` tiles from any live pilot, respecting `maxOrdinaryHostiles`).
  - At `2:00`: seal all exits outside `finalIDs`; force final lifts active/ready (0 wait or fast call-in) so late evac is intense but fair.
  - During Overtime (`0:00 → -1:30`): apply storm chip damage every `3 * hz` ticks (`4 HP` surface after `0:00`, `6 HP` underground after `-45s`), intensify hunter pressure, and mark remaining live pilots lost (`"collapse"`) at `-90 * hz`.

- [ ] **Step 4: Run Go tests + `TestStructure`**
  - Run: `gofmt -w . ; go test -run "^(TestSurge|TestExits|TestStructure|TestFoothillsRoutes)$" .`
  - Expected: PASS.

- [ ] **Step 5: Commit Task 4**
  - `git add surge.go surge_test.go raid.go exits.go snapshot.go`
  - `git commit -m "feat(m1): add Staged Rift Surge, sealing exits, border sweepers, and 90s collapse overtime"`

---

### Task 5: Interactive Lobby Mission Map & Server/P2P Sector Selection Wiring

**Files:**
- Create: `web/mission_map.ts`
- Create: `web/mission_map.css`
- Create: `tests/mission_map.unit.mjs`
- Modify: `rooms.go` (validate `sectorUnlocked` on Real Frontier `deploy`, attach fuzzy `SectorPop` bands on lobby feed)
- Modify: `p2p_hub.go` (honor `in.SectorID` with `p2p=true` unlock bypass)
- Modify: `web/index.html` (add `#sector-map` container inside `#raid` panel below Mode/World selector)
- Modify: `web/catalog.ts` & `web/protocol.ts` (type `SectorDef`, `SurgeView`, `Entryway`, `SectorID`, `SectorPop`, `DigHint`)
- Modify: `package.json` (include `tests/mission_map.unit.mjs` in `npm run check`)
- Modify: `web/briefing.ts`, `web/mission_brief.ts`, `web/main.ts` (sync `selection.SectorID`, show `#sector-map` when Real + Frontier selected, pass `SectorID` in join payload, handle lock error cleanly)

**Interfaces:**
- Consumes: `catalogMessage.Sectors`, `wireMessage.SectorPop`, `Input.SectorID`, `web/briefing.ts:selection`
- Produces:
  - `export function renderMissionMap(f: Frame, isP2P: boolean, selected: string, onSelect: (id: string) => void): string` (returns validated active `SectorID`)
  - `export function sectorLockedReason(s: SectorDef, rank: number, isP2P: boolean): string`
  - `export function formatPopBand(band?: string): string` (`"Quiet" | "Active" | "Contested"`)

- [ ] **Step 1: Write failing unit tests in `tests/mission_map.unit.mjs` + server guard test in `sectors_test.go`**
  - `tests/mission_map.unit.mjs`: verifies `sectorLockedReason` locks Rank 4+ sectors for a Rank 1 server pilot, unlocks all 7 in P2P mode, falls back cleanly from a locked selection to `"outer_ridge"`, and maps fuzzy population bands without leaking raw counts.
  - `sectors_test.go:TestHubRejectsLockedSectorDeploy`: sends `Input{Join: true, Real: true, SectorID: "blackout_citadel"}` for a fresh Rank 1 profile and verifies `hub.command` rejects deployment with a clear error message and leaves the pilot in `"ready"`.

- [ ] **Step 2: Run tests to verify failure**
  - Run: `node --experimental-strip-types --test tests/mission_map.unit.mjs ; go test -run "^TestHubRejectsLockedSectorDeploy$" .`
  - Expected: FAIL.

- [ ] **Step 3: Implement `web/mission_map.ts`, `web/mission_map.css`, and wire `rooms.go`, `p2p_hub.go`, `web/index.html`, `web/catalog.ts`, `web/protocol.ts`, `web/briefing.ts`, `web/mission_brief.ts`, `web/main.ts`**
  - `web/mission_map.ts`: renders a stylized dark tactical SVG/DOM Frostline regional map inside `#sector-map` with supply trails connecting the 7 pinned Sector nodes, visual unlocked/locked/selected states, and a compact Sector Intel card (Name, Chapter, Biome, Threat badge, Native Materials preview chips, Fuzzy Activity band, Unlock status / Pin button).
  - Keyboard/Gamepad focusable buttons (`type="button"`, `aria-pressed`) so controller & touch users can pick Sectors effortlessly.
  - Hide `#sector-map` in Fast mode or Vault Run so existing Fast & Vault Run lobby UX stays clean and fast.

- [ ] **Step 4: Run Node tests, Go tests, TypeScript check & ESLint**
  - Run: `gofmt -w . ; npx prettier --write web/mission_map.ts web/mission_map.css web/briefing.ts web/mission_brief.ts web/main.ts web/catalog.ts web/protocol.ts web/index.html tests/mission_map.unit.mjs ; npm run build ; npx eslint web/*.ts tests/*.js *.config.js --max-warnings 0 ; node --experimental-strip-types --test tests/mission_map.unit.mjs ; go test -run "^TestHubRejectsLockedSectorDeploy$" .`
  - Expected: 0 errors, 0 warnings, all PASS.

- [ ] **Step 5: Commit Task 5**
  - `git add web/mission_map.ts web/mission_map.css tests/mission_map.unit.mjs rooms.go p2p_hub.go web/index.html web/catalog.ts web/protocol.ts web/briefing.ts web/mission_brief.ts web/main.ts sectors_test.go`
  - `git commit -m "feat(m1): add interactive lobby Mission Map and authoritative Sector unlock enforcement"`

---

### Task 6: Client 4-Stratum Visuals, Vault Alloy Texture, Surge HUD, Updated Survey Map & E2E Suite

**Files:**
- Modify: `web/terrain_textures.ts` & `web/district.ts` (render `'v'` Ancient Vault Alloy reinforced steel plates with rivets/hazard trim)
- Modify: `web/terrain.ts` & `web/depth.ts` (subtle Stratum 1–4 rock depth tinting up to `Y = 1200`, ensure `decodeChunkRows` maps `'v'` to solid `'#'`)
- Modify: `web/survey.ts` (render Sector title, `0 / 300 / 580 / 880 / 1200` 4-stratum cross-section, natural entryway vertical shafts, exit seal countdown rings, and pulsing Final Evac beacons)
- Modify: `web/hud.ts` & `web/raid_status.ts` (display Sector Name in header, Surge Warning / Collapse Overtime countdown banner, and `DigHint` cutter-tier toast/spark indicator)
- Modify: `web/gates.ts` (render sealed bunker blast-door shutters + countdown timer & pulsing evac beacon on final exits)
- Create: `tests/m1_sectors_surge.spec.js`
- Modify: `DESIGN.md` (document M1 Sectors, 4,480×1,200 sandboxes, natural entryways, stratified hardness, Surge Collapse, and Mission Map)

**Interfaces:**
- Consumes: `Frame.SectorID`, `Frame.Surge`, `Frame.Entryways`, `Frame.DigHint`, `Gate.Sealed`, `Gate.SealSec`, `catalogMessage.Sectors`
- Produces: Complete playable M1 browser visuals + Playwright E2E verification (`tests/m1_sectors_surge.spec.js`).

- [ ] **Step 1: Write failing Playwright E2E spec in `tests/m1_sectors_surge.spec.js`**
  - Test 1 (`Mission Map displays 7 Sectors, enforces Rank locks, and deploys into 4480x1200 Outer Ridge`): opens lobby, clicks Real, verifies 7 Sector nodes on `#sector-map`, confirms `Blackout Citadel` shows locked state, deploys into `Outer Ridge`, inspects snapshot `Size` (`4480 × 1200`), `SectorID === "outer_ridge"`, `Entryways.length >= 3`, and opens Survey Map (`M`) verifying clean render.
  - Test 2 (`Offline P2P Real unlocks all 7 Sectors on the Mission Map`): opens Offline P2P, switches to Real, selects `Cinder Caldera`, drops in, verifies `SectorID === "cinder_caldera"` and `Size` (`4480 × 1200`).
  - Test 3 (`Surge HUD & Exit Seal states render cleanly without breaking Fast or Vault Run`): verifies Surge Warning/Overtime UI helpers and Fast Frontier (`3840 × 900`, 12m) regression intact.

- [ ] **Step 2: Run new E2E test to verify failure**
  - Run: `npx playwright test tests/m1_sectors_surge.spec.js`
  - Expected: FAIL (UI & Survey updates not yet wired).

- [ ] **Step 3: Implement `'v'` Vault Alloy tile rendering, 4-stratum Survey Map, Surge HUD/Overtime clock, Sealed Gate visuals, and `DESIGN.md` update**
  - Keep every modified `.ts` file `≤ 300` lines and cyclomatic complexity `≤ 15` (split helper module `web/surge_hud.ts` if `web/hud.ts` approaches 290 lines!).
  - `web/terrain.ts`: update `decodeChunkRows` regex `m.replace(/[asbv]/g, "#")` so `'v'` Vault Alloy tiles generate solid terrain contours and receive reinforced steel texture in `web/district.ts`.
  - `web/raid_status.ts`: format negative `f.Ticks` cleanly during Collapse Overtime as `"OVERTIME 01:30"` with red pulse class rather than `"-00:30"`.

- [ ] **Step 4: Run full verification suite (`npm run check` + 1,000-world route sweep)**
  - Run: `gofmt -w . ; npx prettier --write web/*.ts tests/m1_sectors_surge.spec.js ; npm run check`
  - Expected: **0 failures, 0 warnings** across WASM, TypeScript, Vite, ESLint, all Node unit tests, `go vet`, full `go test .`, and ALL Playwright E2E specs (including `tests/m1_sectors_surge.spec.js`).

- [ ] **Step 5: Commit Task 6**
  - `git add web/terrain_textures.ts web/district.ts web/terrain.ts web/depth.ts web/survey.ts web/hud.ts web/raid_status.ts web/gates.ts tests/m1_sectors_surge.spec.js DESIGN.md` (plus `web/surge_hud.ts` if split)
  - `git commit -m "feat(m1): add 4-stratum Survey Map, vault alloy visuals, Surge HUD, and M1 E2E coverage"`

---

## Roadmap Note (Milestones 2–4)
Once Milestone 1 is verified, reviewed, merged, and live for playtesting, subsequent plans implement the remaining spec sections cleanly on top of M1:
- **Milestone 2 Plan:** Expedition Pack (`10 → 20` slots), Secure Case (`1 → 2` slots), 8 Sector Materials + 6 loot categories (`content/loot.json`), Multi-Item Containers & Loot Drawer, Pack-slotted Caliber Ammo Boxes, 5 Survival Consumables, Headlamp scan, Paper-Doll + Stash UI.
- **Milestone 3 Plan:** Rank `1–50` 4-Chapter progression (`content/chapters.json`), 4 upgradable Hideout Stations (`content/hideout.json`), per-copy Weapon Mods & Armor Linings, 15-node Skill Trees, Mutated Anomaly hourly rotation, Codex Trophy Room.
- **Milestone 4 Plan:** Neutral unknown contacts, breakable 3-pilot Field Truce + 20s Downed revive + Co-op Extract bonus, Persistent Standing (`-100..+100`), hostile Outpost Turrets, Black Market/Raider contracts, delayed approximate Survey Map Bounty Pings, and redemption path.
