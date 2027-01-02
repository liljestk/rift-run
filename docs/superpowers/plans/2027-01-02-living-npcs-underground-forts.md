# Living NPCs, Faction Turf Wars, Underground Ecosystem & Fortified Dwellings — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the full four-pillar living world overhaul: wide-roaming tiered AI with per-unit visual/scale variety, 4-tier compositional dwellings/forts with reinforced H3 shells, `BreachPts`, alarms, and dynamic faction takeovers, plus a subterranean ecosystem of `skitter` packs, Predator-cloak `wraith` ambushers, and colossal vibration-sensing `wyrm` tunneling worms across all 7 Real Sectors and Fast Frontier.

**Architecture:** Modular Go simulation layers (`enemy_faction.go`, `enemy_roam.go`, `enemy_tactics.go`, `enemy_variety.go`, `sector_roam.go`, `fort_blueprints.go`, `forts.go`, `fort_defense.go`, `fort_takeover.go`, `enemy_underground.go`, `enemy_worm.go`) hook cleanly into `enemies.go`, `enemy_ai.go`, `enemy_ground.go`, `enemy_move.go`, `hardness.go`, `fracture.go`, `sector_pois.go`, and `world.go` without altering the 12 hash-pinned base `enemySpec` structs (`TestContentParity`). Client rendering adds `web/enemy_variety.ts`, `web/forts.ts`, and `web/enemy_underground.ts` via existing `web/rc_hooks.ts` registries.

**Tech Stack:** Go 1.24 (native + WASM), TypeScript / Canvas2D / Vite, Playwright E2E (`npm run check`).

**Spec:** [2027-01-02-living-npcs-underground-forts-design.md](file:///c:/Users/nikla/OneDrive/Documents/ChatGPT/NotLiero/docs/superpowers/specs/2027-01-02-living-npcs-underground-forts-design.md)

## Global Constraints

- File/AST/ESLint limits (`CODING_STANDARDS.md`, `quality_test.go`, `eslint.config.js`): max 300 lines/file (target <= 260), max 160 chars/line, max 60 lines/fn, max complexity 15, max nesting 4, one statement per line.
- Content parity (`TestContentParity`): original 12 base entries in `content/enemies.json` keep identical hashed `enemySpec` JSON fields. New entries (`skitter`, `wraith`, `wyrm`) append after `outpost_turret`.
- World/loot/route caps preserved: `maxOrdinaryHostiles = 96`, `validRoutes()`, `TestFrontierSurvey` (1,000 seeds), `TestAllSevenSectorsGenerateAndValidate`, `checkCh1SurfaceDensity` (`<= 14`), `12..15` containers, `nonStarter <= 26` caches, `Ore <= 52`, `TestFoothillsRoutes`, and legacy non-Sector Real Frontier (`SectorID == ""`) `tuneGuards()` rules unchanged.
- Active-bubble gating: NPC-vs-NPC combat, vibrations, and takeovers run within `<= 220` tiles of a live pilot; far roamers advance at 5 Hz (`r.Ticks%6 == 0`).
- Post-edit gates (`AGENTS.md`): `gofmt`, Prettier, `DESIGN.md` update, `npm run check` (0 failures, 0 warnings), rebuild & restart `rift.exe` daemon, push to `main` (triggering GitHub Pages deploy).

## Review Focus

1. **Off-screen stability & objective protection:** Guardians (`warden`, `leviathan`), Named Elites (`Elite != ""`), Surge waves (`zone == "surge"`), `factionNone (0)`, and `factionHub (6)` (`outpost_turret`) must never enter NPC-vs-NPC combat, and NPC-vs-NPC kills (`source == nil`) must drop zero wreck loot (`Circuits`/`Ore`/wyrm cache) so passive battlefield farming is impossible (pinned in Tasks 1 & 3).
2. **Spawn pad & Foothills quiet-road boundary safety:** Wide-roaming patrols (`75–150` tiles) and rival faction raiders must never pick waypoints or chase into `quietRoad` or `spawnSafeRadius` (`46` tiles), and colossal `wyrm` carving must strictly curve away from `'v'` Vault Alloy, `quietRoad`, spawns, exits, and station/fort anchors (pinned in Tasks 1 & 5).
3. **Multi-segment `wyrm` splash deduplication & H4 basalt exception:** An explosive blast overlapping multiple `wyrm` segments must damage the worm at most once per detonation, `wyrm` may carve Stratum 4 H4 basalt (`#` at `Y >= stratum4Y`) while strictly refusing `'v'` Vault Alloy, and players/normal enemies must retain their existing H4 basalt block (pinned in Task 5).
4. **Tier 3–4 reinforced H3 fort walls vs `BreachPts`:** Non-breach Tier 3–4 fort perimeter/vault `'b'` tiles must evaluate as Hardness 3 (resisting Mk I starter digging with a `DigHint`), while soft `BreachPts` break cleanly to any weapon and permanently disable fort turrets or crack the vault roof; shooting the Alarm Relay before alert prevents reinforcement summons (pinned in Task 3).
5. **Scale-varied collision safety & Predator cloak reveal consistency:** Deterministic per-unit `Scale` variation must re-check `fitsEnemy` so oversized units never wedge into walls/ceilings, and `wraith` optical cloak must drop on attack windup, hit, wet/burn/chill, nearby `ChemFlare`/torchlight, and reveal visually on `HeadlampScan`/`SurveyPulse`/`thermal_optic` (pinned in Tasks 1 & 4).

---

### Task 1 (Milestone A1): Factions, Active-Bubble Ecosystem, Wide Territory Roaming & Visual Variety (Go)

**Files:**
- Create: `enemy_faction.go` (factions `0..6`, `factionsHostile`, NPC-vs-NPC `0.65×` damage scaling, objective exclusions, anti-passive-farm `source == nil` loot guard, active-bubble check)
- Create: `enemy_roam.go` (territory waypoint selection within `60–180` tiles respecting `quietRoad`/`spawnSafeRadius`, natural idle pause/scan rhythm, squad leader/flanker/suppressor/anchor cohesion, migrating drifter flocks)
- Create: `enemy_variety.go` (deterministic `Scale` multiplier with `fitsEnemy` fallback, `Variant 0..7`, `intelTier` lookup, biome-matched roster picker)
- Create: `sector_roam.go` (Real Sector roaming squads, drifter flocks, and budget reallocation keeping Ch 1 surface hostiles `<= 14`)
- Modify: `enemies.go` (add `Faction`, `Variant`, `Alert`, `Cloak`, `Segments` + server-only roam/squad/intel fields on `Drone`; active-bubble + 5 Hz far-roam dispatch; NPC-vs-NPC acquisition via `forEachDroneX`; suppress `onEnemyDestroyed` wreck drops when `source == nil` in NPC-vs-NPC kills)
- Modify: `enemy_spawn.go` (assign faction, squadID, role, roam radius, scale/variant to Frontier wanderers & garrisons; respect Fast vs legacy Real)
- Modify: `sector_strata.go` (call `spawnSectorRoamers` in `populateSectorEnemies`, reallocating Ch 1 surface static guards so total Ch 1 surface hostiles stay `<= 14`)
- Test: `enemy_living_test.go`

**Interfaces:**
- Consumes: `r.forEachDroneX`, `r.quietRoad`, `w.nearSpawn`, `w.fitsEnemy`, `hullFor`
- Produces:
  - `Drone` exported fields: `Faction uint8`, `Variant uint8`, `Alert uint8`, `Cloak uint8`, `Segments []Point` (`json:",omitempty"`)
  - `factionsHostile(a, b uint8) bool`, `isFactionProtected(d *Drone) bool`, `(*Raid).inActiveBubble(at Point) bool`, `(*Raid).pickRoamWaypoint(b *Drone) Point`, `applyEnemyVariety(w *World, d *Drone, seed uint64, role uint8)`

- [ ] **Step 1: Write failing tests in `enemy_living_test.go`**
  - `TestFactionHostilityAndExclusions`: verifies factions `1/2/3` mutually hostile, `factionFauna (4)` hostile to `1..3` and pilots, `factionNeutral (5)` passive, and `factionNone`/`factionHub`/Guardians/Named Elites/Surge waves strictly excluded from NPC-vs-NPC hostility; verifies NPC-vs-NPC kill (`source == nil`) drops zero `Circuits`/`Ore` while pilot kill drops normally.
  - `TestWideTerritoryRoamingAndSafety`: spawns roaming walker/scout/drifter in an open Sector; verifies over simulated ticks they travel `>= 45` tiles away from spawn, pause to scan, pick fresh waypoints, and never enter `quietRoad` or `spawnSafeRadius`.
  - `TestActiveBubbleAndVariety`: verifies NPC-vs-NPC fights engage inside `<= 220` tiles of a live pilot and stay dormant beyond `> 260` tiles (while far roamers still step at 5 Hz); verifies deterministic per-unit `Scale` & `Variant` diversity with all units passing `fitsEnemy`.
  - `TestSectorRoamersAndCh1Cap`: verifies all 7 Real Sectors spawn roaming patrols + neutral drifter flocks while `checkCh1SurfaceDensity` (`<= 14` Ch 1 surface hostiles) and `validRoutes()` stay green.

- [ ] **Step 2: Run targeted tests to verify RED**
  Run: `go test -run "TestFactionHostilityAndExclusions|TestWideTerritoryRoamingAndSafety|TestActiveBubbleAndVariety|TestSectorRoamersAndCh1Cap" .`
  Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `enemy_faction.go`, `enemy_roam.go`, `enemy_variety.go`, `sector_roam.go`, and wire `enemies.go`, `enemy_spawn.go`, `sector_strata.go`**
  Keep every file <= 250 lines and every function <= 55 lines / complexity <= 14.

- [ ] **Step 4: Run Go tests + `TestContentParity` + `TestAllSevenSectorsGenerateAndValidate` + `TestStructure`**
  Run: `gofmt -w enemy_faction.go enemy_roam.go enemy_variety.go sector_roam.go enemies.go enemy_spawn.go sector_strata.go enemy_living_test.go; go test -v -run "TestFaction|TestWideTerritory|TestActiveBubble|TestSectorRoamers|TestAllSevenSectors|TestContentParity|TestDirector|TestStructure" .`
  Expected: PASS.

- [ ] **Step 5: Commit Task 1**

---

### Task 2 (Milestone A2): Tiered Tactical AI, Smarter Movement & Client Variety Renderer

**Files:**
- Create: `enemy_tactics.go` (hazard avoidance for lava/fire/water, safe ledge drop-down up to 10 tiles, 8-ray aerial steering + stuck recovery, Tier 1 cover-peek & shield positioning, Tier 2 sniper high-ground perch & post-shot relocate, crossfire flanking opposite engaged ally, velocity-extrapolated active search, NPC-vs-NPC combat firing/melee at `0.65×` damage)
- Modify: `enemy_move.go` (integrate `walkSmart` ledge drop-down + hazard check, 8-ray `avoidWhisker` + stuck detour)
- Modify: `enemy_ai.go` (integrate roaming waypoint patrol, Tier 1/2 flanking, active search, drifter flock migration & fauna fleeing)
- Modify: `enemy_ground.go` (integrate roaming patrol, sniper elevated patrol + post-shot relocate, walker cover peek, colossus cover-breach mortar, NPC-vs-NPC target support)
- Modify: `enemy_support.go` (`shield_carrier` tracks nearest ranged ally & positions shield in front; `repair_drone` hugs cover behind ally)
- Create: `web/enemy_variety.ts` (faction color palettes, `Variant 0..7` hardware accessories/crests/wings, subtle `Alert` `?`/`!` world indicators, leader pips)
- Modify: `web/enemies.ts` (export `Faction`, `Variant`, `Alert`, `Cloak`, `Segments` on `Drone`; wire `drawDroneVariety` + faction-tinted glow/status cues)
- Test: `enemy_tactics_test.go`

**Interfaces:**
- Consumes: `Drone.Faction`, `Drone.Variant`, `Drone.Alert`, `intelTier`, `waypoint`, `factionsHostile` (Task 1)
- Produces:
  - `(*Raid).hazardAhead(b *Drone, dir float64) bool`, `(*Raid).canDropLedge(b *Drone, dir float64) bool`, `(*Raid).flankSideFor(b *Drone, target Point) float64`, `(*Raid).sniperPickPerch(b *Drone, target Point)`
  - `web/enemy_variety.ts`: `factionColor(f?: number)`, `drawDroneVariety(c, bot, pose, now)`

- [ ] **Step 1: Write failing tests in `enemy_tactics_test.go`**
  - `TestHazardAvoidanceAndLedgeDrop`: walker facing a lava pit reverses/jumps around instead of walking into lava; walker chasing a pilot 6 tiles below drops off a safe ledge (and refuses to drop when lava sits below the ledge).
  - `TestSniperPatrolHighGroundAndRelocate`: idle sniper moves along its patrol/perch instead of freezing (`VX == 0`); after firing a shot, sets `relocateCool > 0` and repositions along terrain.
  - `TestCrossfireFlankingAndActiveSearch`: two allies engaging a target split to opposite sides via `flankSideFor`; when target breaks LOS with non-zero velocity, searching Tier 1–2 unit sweeps past `lastSeen` along `lastVel` instead of freezing at `lastSeen`.
  - `TestNPCvsNPCCombatDamageScale`: rival Syndicate walker and Reclaimer walker within active bubble fire on each other, dealing `0.65×` scaled damage.

- [ ] **Step 2: Run targeted tests to verify RED**
  Run: `go test -run "TestHazardAvoidanceAndLedgeDrop|TestSniperPatrolHighGroundAndRelocate|TestCrossfireFlankingAndActiveSearch|TestNPCvsNPCCombatDamageScale" .`
  Expected: FAIL.

- [ ] **Step 3: Implement `enemy_tactics.go`, update `enemy_move.go`, `enemy_ai.go`, `enemy_ground.go`, `enemy_support.go`, create `web/enemy_variety.ts`, and wire `web/enemies.ts`**

- [ ] **Step 4: Run Go tests, `tsc --noEmit`, `eslint --max-warnings 0`, and `TestStructure`**
  Run: `gofmt -w enemy_tactics.go enemy_move.go enemy_ai.go enemy_ground.go enemy_support.go enemy_tactics_test.go; npx prettier --write web/enemy_variety.ts web/enemies.ts; go test -v -run "TestHazardAvoidance|TestSniperPatrol|TestCrossfire|TestNPCvsNPC|TestEnemies|TestEnemySupport|TestEnemyRetaliation|TestDepthAuditSuite|TestStructure" .; npx tsc --noEmit; npx eslint web/*.ts tests/*.js *.config.js --max-warnings 0`
  Expected: PASS.

- [ ] **Step 5: Commit Task 2**

---

### Task 3 (Milestone B): 4-Tier Compositional Dwellings & Forts, H3 Reinforced Shells, BreachPts, Alarms, Faction Takeovers & Client Fort Renderer

**Files:**
- Create: `fort_blueprints.go` (4-tier compositional blueprint builder: Shack `16-24×10-14`, Outpost `26-36×16-24`, Compound `38-50×22-30`, Fortress `54-72×28-38`, seeded asymmetric wings, roofs, pillboxes, optional cellars, `AlarmPos`, `BreachPts`, inner vault)
- Create: `fort_defense.go` (reinforced H3 fort wall hardness check `fortWallHardness`, soft `BreachPts` hit/destruction triggering permanent turret power kill or vault roof crack, `AlarmRelay` destruction & 90-tile patrol summon)
- Create: `fort_takeover.go` (rival dwelling raid attraction, 5s uncontested capture counter, `Site.Faction` flip, turret reprogramming, conquering squad adoption, cleared-fort abandonment/reclaim)
- Modify: `world.go` (extend `Site` with `ID, Span, Height, Threshold int`, `Tier, Style, Faction uint8`, `Alarm int`, `Contested bool`, `AlarmPos Point`, `BreachPts []Point`; use compositional forts on Fast Frontier `base()` and varied Tier 1 Shacks on shelters while keeping legacy Real `SectorID == ""` & Vault Run intact)
- Modify: `sector_pois.go` (upgrade non-station Fallout POIs into compositional faction-owned `Site`s across Tiers 1–4 by Sector Chapter, keeping legacy stations and scarcity caps intact)
- Modify: `hardness.go` (wire `fortWallHardness` inside `cellHardness` for Tier 3–4 fort `'b'` tiles; exclude soft `BreachPts`)
- Modify: `fracture.go` (`demolishScaled` uses `s.Span`, `s.Height`, `s.Threshold`; check `r.hitFortFeatures` on blasts/digs)
- Modify: `blasts.go` & `raid.go` (call `r.stepForts()` in `Raid.step()`; trigger `r.hitFortFeatures(at, radius, owner)` on shots/blasts/digs)
- Modify: `director.go` (`tierAllowsKind` allows `sniper`/`turret` in Sector Ch 2+ while preserving legacy `SectorID == ""` Foothills/Mines gating)
- Create: `web/forts.ts` (registers `registerWorldDraw` hook rendering faction banners fluttering in wind, alarm beacons, glowing `BreachPts`, contested fort badges, and fort silhouettes)
- Modify: `web/district.ts` (extend `District["Sites"]` type + use `site.Span`/`site.Height` & faction-tinted lamps in `interiors()`)
- Modify: `web/survey.ts` & `web/main.ts` (import `./forts` side-effect registration; draw faction-colored fort diamonds + `"CONTESTED"` pulse on Survey Map)
- Test: `forts_test.go`

**Interfaces:**
- Consumes: `Drone.Faction`, `factionsHostile`, `inActiveBubble`, `stepPursuit` / `blasts` / `fracture` (Tasks 1–2)
- Produces:
  - `Site` extended fields (`ID`, `Span`, `Height`, `Threshold`, `Tier`, `Style`, `Faction`, `Alarm`, `Contested`, `AlarmPos`, `BreachPts`)
  - `(*World).buildFort(rng *rand.Rand, x, y int, tier, faction uint8, onCorridor bool) Site`
  - `(*Raid).stepForts()`, `(*Raid).hitFortFeatures(at Point, radius float64, owner *Pilot)`

- [ ] **Step 1: Write failing tests in `forts_test.go`**
  - `TestCompositionalFortVarietyAndBounds`: builds Tiers 1–4 across multiple seeds; verifies distinct footprints/wings/styles, `AlarmPos` & `BreachPts` on Tier 3–4, Ch 1 Real Outposts omit armored `turret`s, Ch 2+ Compounds/Fortresses spawn turrets, and all 7 Real Sectors still pass `validRoutes()`, `checkCh1SurfaceDensity`, `TestSectorContainersPopulate`, and `TestSectorWorldLootScarcity`.
  - `TestFortReinforcedH3WallsAndBreachPts`: verifies Tier 3–4 perimeter `'b'` tiles evaluate as Hardness 3 (resisting single Mk I dig pulse with `DigHint`), while hitting a soft `BreachPt` with a starter weapon succeeds—disabling fort turrets permanently on power junction breach or cracking the vault roof on structural breach; shooting the `AlarmPos` beforehand prevents alarm summons.
  - `TestFactionDwellingRaidAndTakeover`: places a Tier 3 Compound owned by `factionSyndicate` with 2 defenders + 1 turret and a live pilot nearby; sends a `factionReclaimers` raiding squad; verifies alarm triggers, defenders fight, and once defenders fall and raiders hold for `5 * hz` ticks, `Site.Faction` flips to `factionReclaimers`, surviving turret reprograms to `factionReclaimers`, and raiders adopt the dwelling.

- [ ] **Step 2: Run targeted tests to verify RED**
  Run: `go test -run "TestCompositionalFortVarietyAndBounds|TestFortReinforcedH3WallsAndBreachPts|TestFactionDwellingRaidAndTakeover" .`
  Expected: FAIL.

- [ ] **Step 3: Implement `fort_blueprints.go`, `fort_defense.go`, `fort_takeover.go`, wire Go & TS fort rendering (`web/forts.ts`, `web/district.ts`, `web/survey.ts`, `web/main.ts`)**

- [ ] **Step 4: Run Go tests (`forts_test.go`, `TestFrontierSurvey`, `TestAllSevenSectors`, `TestSectorContainers`, `TestSectorWorldLootScarcity`, `TestDirector`, `TestStructure`) + `tsc` + `eslint`**
  Expected: PASS.

- [ ] **Step 5: Commit Task 3**

---

### Task 4 (Milestone C1): Underground `skitter` Swarmers & Predator-Cloak `wraith` Ambushers (Go + Client)

**Files:**
- Modify: `content/enemies.json` (append `skitter`, `wraith`, and `wyrm` entries after `outpost_turret`—zero changes to original 12 base entries so `TestContentParity` stays identical!)
- Create: `enemy_underground.go` (`skitterStep` agile pack scurry/split/flee, `wraithStep` stalk/ambush/pounce/plasma-dart & server-authoritative `Cloak` disruption from attack, fast movement, hits, wet/burn/chill, nearby `ChemFlare`/torchlight)
- Modify: `enemies.go` (dispatch `skitter`, `wraith`, `wyrm` in `stepEnemy`; drop `wraith.Cloak = 0` on damage in `damageDroneAt`; allow `wyrm` in `isDurable` / elite XP)
- Modify: `enemy_collision.go` (`hullFor` & `placeEnemy` entries for `skitter`, `wraith`, `wyrm`)
- Modify: `director.go` (`enemyCosts` + `tierAllowsKind` entries for `skitter` Ch 1+, `wraith` Ch 2+, `wyrm` Ch 3+ & Fast)
- Modify: `sector_roam.go` & `enemy_spawn.go` (spawn `skitter` packs in Stratum 2–4 across Ch 1+ & Fast, and `wraith` ambushers in Stratum 2–4 across Ch 2+ & Fast)
- Create: `web/enemy_underground.ts` (registers `registerEnemyDraw("skitter", ...)`, `registerEnemyDraw("wraith", ...)` with refractive Predator shimmer + 3-dot visor glint + `ScanUntil`/`thermal_optic` thermal reveal outline, and `registerEnemyDraw("wyrm", ...)` multi-segment Dune worm renderer)
- Modify: `web/enemies.ts`, `web/actors.ts`, `web/main.ts` (suppress enemy glow & status bar on cloaked `wraith` unless disrupted/scanned/thermal-optic; import `./enemy_underground`)
- Modify: `web/journal_data.ts` (optional/non-breaking codex descriptions if journal iterates enemy IDs — verify `journal_test.go` parity first!)
- Test: `enemy_underground_test.go`

**Interfaces:**
- Consumes: `Drone.Cloak`, `r.flares`, `r.Torches`, `d.Wet`/`d.Burn`/`d.Chill`, `f.ScanUntil`, `hasModID(p, "thermal_optic")`
- Produces:
  - `content/enemies.json` entries `skitter`, `wraith`, `wyrm`
  - `(*Raid).skitterStep`, `(*Raid).wraithStep`, `(*Raid).updateWraithCloak`
  - `web/enemy_underground.ts` renderers for `skitter`, `wraith`, `wyrm`

- [ ] **Step 1: Write failing tests in `enemy_underground_test.go`**
  - `TestSkitterPackBehaviorAndParity`: verifies `TestContentParity` stays identical; `skitter` pack moves agilely in caves, splits left/right on rush, and flees when wounded and isolated.
  - `TestWraithPredatorCloakAndCounterplay`: verifies stalking `wraith` in dark cave holds `Cloak >= 80`; drops `Cloak == 0` during attack windup and on damage; drops `Cloak <= 15` when `Wet > 0` or `Burn > 0`; degrades to `<= 35` inside a `ChemFlare` radius (`14` tiles) or torchlight (`<= 8` tiles); recloaks after 3s once unbroken.

- [ ] **Step 2: Run targeted tests to verify RED**
  Run: `go test -run "TestSkitterPackBehaviorAndParity|TestWraithPredatorCloakAndCounterplay|TestContentParity" .`
  Expected: FAIL.

- [ ] **Step 3: Add `skitter`, `wraith`, `wyrm` to `content/enemies.json`, implement `enemy_underground.go`, update `enemies.go`, `enemy_collision.go`, `director.go`, `sector_roam.go`, `enemy_spawn.go`, create `web/enemy_underground.ts`, and wire `web/enemies.ts` + `web/main.ts`**

- [ ] **Step 4: Run Go tests + `TestContentParity` + `tsc` + `eslint` + `TestStructure`**
  Expected: PASS.

- [ ] **Step 5: Commit Task 4**

---

### Task 5 (Milestone C2 + D): Colossal Vibration-Sensing Dune `wyrm`, Permanent Tunnel Carving, E2E Tests, `DESIGN.md` & Full Deploy

**Files:**
- Create: `enemy_worm.go` (vibration ring buffer `r.vibrations` cap 16, `emitVibration(at, strength)`, `wyrmStep`, 12-segment follow-the-leader body maintenance, multi-segment hit & once-per-blast splash deduplication, 1.5× open-jaw head weak point, 36-tick seismic breach telegraph, permanent 3-tile tunnel carving through Stratum 2–4 including H4 basalt while strictly blocking `'v'` Vault Alloy, `quietRoad`, spawns, exits, and fort/station anchors, plus kill drop & +30 apex XP)
- Modify: `raid.go` / `blasts.go` / `shots.go` / `hardness.go` / `movement.go` (emit vibration impulses on explosions, digging, gunfire, and sprinting on rock; quiet walking/masonry/silencer emits zero vibration; multi-segment `wyrm` hit detection in `shots.go`/`raid.go`/`blasts.go` with single splash credit)
- Modify: `sector_roam.go` & `enemy_spawn.go` (spawn 1 `wyrm` in Real Ch 3 & Fast Frontier, 1–2 in Real Ch 4 deep strata)
- Modify: `rank.go` (`wyrm` kill awards `+30` Real XP & counts toward Explore/Elite return tier)
- Modify: `web/enemy_underground.ts` (polish `wyrm` 12-segment articulated armored jaws, breach dust/tremor telegraph ring, and weak-point mouth glow)
- Create: `tests/living_world.spec.js` (Playwright E2E covering fortified dwelling rendering, faction banners/takeover, cloaked `wraith` shimmer + reveal, and segmented `wyrm` rendering without console/page errors)
- Modify: `DESIGN.md` (document all 4 pillars: factions, wide roaming, tiered intelligence, visual variety, 4-tier compositional forts with H3 shells/BreachPts/alarms/takeovers, `skitter`, Predator-cloak `wraith`, and vibration-sensing Dune `wyrm`)
- Test: `enemy_worm_test.go`

**Interfaces:**
- Consumes: `Drone.Segments`, `content/enemies.json` `wyrm`, `factionsHostile`, `r.inActiveBubble` (Tasks 1–4)
- Produces:
  - `(*Raid).emitVibration(at Point, strength int)`, `(*Raid).wyrmStep(b *Drone, target *Pilot, dist float64)`, `(*Raid).hitWyrmSegment(at Point, rad float64) (int, bool)`

- [ ] **Step 1: Write failing tests in `enemy_worm_test.go`**
  - `TestWyrmVibrationSensingAndQuietCounterplay`: explosion / sprinting on rock emits vibrations that steer `wyrm` toward the source; quiet walking (no sprint) and standing on `'b'` masonry emit zero vibration so `wyrm` cruises past undisturbed.
  - `TestWyrmTunnelCarvingAndProtections`: verifies `wyrm` carves permanent traversable 3-tile tunnels through Stratum 2–3 rock AND Stratum 4 H4 basalt (`Y >= 880`), while strictly curving away from and NEVER modifying `'v'` Vault Alloy, `quietRoad`, spawn pads (`< 20` tiles), extraction gates/exits, or `Site` foundations; verifies players/normal diggers still remain blocked by H4 basalt (`TestHardness*` unchanged).
  - `TestWyrmMultiSegmentHitBlastDedupAndRewards`: verifies shooting a body segment damages the `wyrm` (`1.0×` armored), hitting the open-jaw head during breach deals `1.5×`, a single explosion overlapping multiple segments damages the `wyrm` exactly ONCE, and killing it (by a pilot) drops 6 amber + deep alloy/parts cache and credits apex XP (while NPC-vs-NPC death drops zero loot).

- [ ] **Step 2: Run targeted tests to verify RED**
  Run: `go test -run "TestWyrmVibration|TestWyrmTunnel|TestWyrmMultiSegment" .`
  Expected: FAIL.

- [ ] **Step 3: Implement `enemy_worm.go`, wire vibrations & multi-segment hits in `raid.go`/`blasts.go`/`shots.go`/`hardness.go`/`movement.go`/`rank.go`, spawn wyrms in `sector_roam.go`/`enemy_spawn.go`, add `tests/living_world.spec.js`, and update `DESIGN.md`**

- [ ] **Step 4: Format (`gofmt`, Prettier), run targeted Go + Playwright tests + `TestStructure`, then commit Task 5**

---

### Task 6: Whole-Branch Code Review, Fix Pass, Final `npm run check`, Rebuild/Restart & GitHub Deploy

- [ ] **Step 1:** Run `npm run check` and dispatch a fresh Whole-Branch Code Reviewer (`code-reviewer.md`) across `eb3a5e4..HEAD` with the spec, plan, Review Focus, and ledger rulings.
- [ ] **Step 2:** Re-grade every review finding & Declined-to-judge line; fix all Critical/Important findings in ONE TDD pass (RED→GREEN per fix), ledger rulings and deferred minors.
- [ ] **Step 3:** Run fresh `npm run check` (confirm 0 failures, 0 warnings across WASM, TS, Vite, ESLint, Node unit tests, `go vet`, all Go tests, and all Playwright E2E specs).
- [ ] **Step 4:** Remove this plan's SDD workspace directory, rebuild `rift.exe`, restart the persistent `rift.exe` daemon (`IsDaemon: true`), verify live HTTP 200 on `http://127.0.0.1:8080/`, push `main` to GitHub, and verify GitHub Actions **Check** + **Deploy GitHub Pages** succeed.
