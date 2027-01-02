# Hunter Redesign & Loot Scarcity / Distribution Rebalance

**Date:** 2027-01-02  
**Status:** Ready for Approval

## Intent & Why

Two core gameplay issues weaken Rift Run's tension and exploration loop:

1. **The Hunter is fragile yet infinitely annoying.** Today (`pursuit.go`), a Core-triggered Hunter spawns with only 16 HP (one-shot by the starter Handgun or Pulse), disappears after a single straight-line dive, and respawns on a 2–4s timer forever—even after the pilot destroys it. That turns Core pursuit into tedious whack-a-mole instead of a high-stakes encounter, and makes Real's landmark console jam feel unnecessary.
2. **Loot is over-abundant and poorly distributed.** Real Sectors stack 18–24 multi-item containers (up to 4 stacks each) on top of ~45 legacy world caches and ~75 loose ore nodes. Worse, `populateSectorContainers` fills containers top-down left-to-right (surface POIs → entryways → Stratum 2), hitting the cap before Stratum 3 and Stratum 4 receive normal containers; POI container types are rolled randomly regardless of landmark identity; and container spacing is only 6 tiles. Fast and legacy Frontier similarly scatter ~75–110 caches and ~250 ore nodes across the map.

## Goals, Non-Goals & Anti-Goals

### Goals
- Make the Hunter a genuinely dangerous, persistent mini-boss duel that punishes stationary gunning and rewards skilled movement, cover, weapons, or Real landmark jamming.
- Permanently end pursuit for the pilot's current Core(s) once the Hunter is destroyed (**no timer respawn**); only picking up a *new* Core later in the raid rearms pursuit (**Option B**).
- Make loot noticeably scarcer across both Real and Fast modes so finding weapons, armor, materials, consumables, and amber feels meaningful.
- Distribute Real Sector loot cleanly across all four vertical strata and horizontal zones, spaced apart and matched to POI identity, with higher risk/depth clearly paying off.

### Non-Goals
- Rewriting the Hunter as a physics-colliding `r.Drones` AI unit (it keeps its signature through-rock pursuit identity).
- Rebalancing Hideout upgrade costs, Workshop crafting recipes, XP curves, or the pinned `TestContentParity` weapon/armor/enemy tables.
- Altering Vault Run's central cache structure (`>= 2` central weapons in Real Vault Run).

### Anti-Goals
- Inflating Hunter HP alone without changing the player's combat decision (a stationary sponge is not fun).
- Breaking `validRoutes()`, starter salvage crates, contract/campaign objectives (`Salvage`, `Buried Treasure`, `Something Below` recorder, `High Voltage`, Named Legendaries), or Ch 2+ `vault_safe` / `vault_keycard` solvability.
- Starving native sector materials needed for normal Hideout progression.

## Constraints

- **Engineering limits (`CODING_STANDARDS.md`, `quality_test.go`):** max 300 lines/file (split before 260), max 160 chars/line, max 60 lines/fn, max complexity 15, max nesting 4. All gameplay authority stays in Go.
- **Content parity:** `tools[:inventorySize]`, `armorShop`, `baseEnemies`, and `content/caves.json` validation parity remain intact.
- **Determinism:** All world and container generation remains strictly deterministic per `(Seed, SectorID/Tier)`.
- **Mode rules:** Fast has no console jamming; Real Sectors and legacy Real Frontier retain landmark console jamming and the 4s `firstCoreDelay` grace window on first/rearmed Core pickup.

## Approaches Considered

1. **Approach 1 — Persistent Stalker Hunter + Flanking/Fire + Full Loot Pass (Selected):**
   Hunter persists with remaining HP across dive passes, repositions to alternating flanks, fires a telegraphed suppressive bolt when it has line of sight, and stays dead until a new Core pickup (Option B). Loot pass fixes Real Sector per-stratum container quotas, POI theming, spacing, stack counts, and trims redundant world caches/ore across both Real and Fast.
   - *Trade-off:* Touches Go simulation, light client rendering/HUD, and updates Hunter/container tests.
2. **Approach 2 — Dive-Only Tough Hunter + Real-Only Loot Scarcity:**
   Persistent HP and stronger dives with no ranged threat; Fast loot left untouched.
   - *Trade-off:* Smaller diff, but a dive-only Hunter can still be gunned down while standing still during charge, and Fast remains cluttered.
3. **Approach 3 — Full Terrain-Navigating Drone Hunter + Economy Overhaul:**
   Replaces `Pilot.Hunter` with a standard `r.Drones` enemy and retunes Hideout/Workshop costs.
   - *Trade-off:* High blast radius, loses signature through-rock chase, risks destabilizing 4-week progression math.

**Decision:** **Approach 1** with **Option B** (no respawn on kill until a new Core is picked up).

---

## Part 1: Hunter Mechanic Redesign

### 1.1 Lifecycle & No-Respawn Rules (Option B)
- Add `HunterCleared bool \`json:",omitempty"\`` to `pursuit` (separate from `Jammed`, which exclusively tracks landmark console jamming for Real XP and debriefs).
- `p.pursue` returns immediately when `p.Cores == 0 || p.Jammed || p.HunterCleared`.
- **On Hunter destruction (`hitHunter` drops `HP <= 0`):**
  - `target.Hunter = nil`
  - `target.HunterCleared = true`
  - `target.delay = 0`
  - `target.hunterKills++`
  - No timer respawn occurs.
- **On new Core pickup (`p.receiveCores(n, real)` when `n > 0`):**
  - If `p.Hunter != nil` (Hunter already actively chasing): keep it alive, do not reset its position or HP damage taken, and immediately boost both its `MaxHP` and current `HP` by the delta in Core HP scaling (clamped to `hunterMaxHP`) so grabbing another Core mid-fight raises stakes immediately.
  - Otherwise, if `p.Cores == 0 || p.Jammed || p.HunterCleared`: clear `p.Jammed = false` and `p.HunterCleared = false`, and set arrival delay (`firstCoreDelay = 4s` in Real; `pursuitDelay = 2s` in Fast when rearming after a kill, `0` on initial Fast Core pickup to match current immediate pressure).
- **Console Jamming (`stations.go`):**
  - Prompt and action check `r.Real && p.Cores > 0 && !p.Jammed && !p.HunterCleared` so jamming is only offered while a Hunter is active or pending (not after already destroying it).
- **Death / Drop (`inventory.go`):**
  - Reset `p.HunterCleared = false` alongside `p.Hunter = nil; p.Jammed = false`.
- **Reward Cap (`pursuit.go`, `rank.go`):**
  - Keep `maxHunterRewardKills = 3` and `HunterExcess` for edge cases where a pilot collects 4+ Cores in one raid.

### 1.2 Persistent Hunter State Machine & Difficulty
Expand `Hunter` in `pursuit.go`:
```go
type Hunter struct {
	Point
	Target    Point
	Charge    int
	Dive      int
	Flank     int `json:",omitempty"`
	HP        int `json:",omitempty"`
	MaxHP     int `json:",omitempty"`
	velocity  Point
	flankGoal Point
	side      float64
	shotFired bool
}
```

#### Scaling & Durability
- `hunterBaseHP = 80` (up from 16; 5 Handgun hits / 5 Pulse hits / 3 Lance hits)
- `hunterCoreHP = 25` per extra carried Core (`coreThreat = min(2, Cores-1)` → 80 / 105 / 130 HP)
- `hunterStepHP = 15` per prior `hunterKills` in the same raid (if rearmed by a later Core)
- `hunterMaxHP = 160`
- **Hit damage fix (`interceptWith`):** Remove the `max(hunterBaseHP, ...)` floor (which would one-shot the Hunter on any direct hit!). Deal `shotToolDamage(source, source.Gear)` (minimum `12`, fallback `16` when `source == nil`). Splash (`blasts.go`) and collapse debris (`physics.go`) continue calling `hitHunter` with their existing scaled damage.

#### Combat Loop (Three Persistent Phases — Never Resets HP on Miss)
Change `p.pursue(worldWidth)` to a raid method `r.stepPursuit(p *Pilot)` so the Hunter can check line of sight (`r.clearLine`), spawn hostile shots (`r.spawnHostileTyped`), and emit blast flashes (`r.flash`).

1. **Spawn:**
   - Spawns at `p.X + side*28, max(4, p.Y-16)` (choosing `side = +1` or `-1` away from world edge), enters **Charge** with `Charge = max(minChargeTicks, chargeTicks - coreThreat*multiCoreChargeStep)` (`chargeTicks = 26`, `multiCoreChargeStep = 4`, `minChargeTicks = 16` → `26 / 22 / 18` ticks).
2. **Charge Phase (`h.Charge > 0`):**
   - Tracks `p.Point` deeper into the windup: updates `h.Target = p.Point` while `h.Charge > hunterLockTicks` (`hunterLockTicks = 9`, i.e., `0.30s` final locked window instead of `0.40s`), preventing trivial early sidesteps.
   - **Telegraphed Suppressive Bolt:** Once per Charge at `h.Charge == hunterLockTicks + 5` (and a second staggered bolt at `h.Charge == hunterLockTicks + 1` when `coreThreat >= 1`), if `r.clearLine(h.Point, p.Point)` and `h.distance(p.Point) <= 46`:
     - Fire a hostile crimson bolt (`r.spawnHostileTyped(h.Point, aimAngle, 2.0, 14+coreThreat*3, 0, 0, "sniper", "hunter")`) aimed with light velocity lead (`0.45 * dist / 2.0`).
     - Solid rock blocks the bolt (rewarding cover), while the dive itself still phases through rock. Helmet already mitigates `"hunter"` damage by 35%.
   - When `h.Charge == 0`: transition to **Dive** with `h.Dive = diveTicks` (`14`), `h.velocity = Point{(h.Target.X - h.X) / 8, (h.Target.Y - h.Y) / 8}` (12.5% faster dive).
3. **Dive Phase (`h.Dive > 0`):**
   - Sweeps sub-tile steps (`hitRadius = 2.8`).
   - On hit when `p.Evade == 0`: deals `hunterDamage + coreThreat*multiCoreDamageStep` (`32 / 40 / 48` damage, up from `25 / 30 / 35`) via `r.inflict(p, dmg, pushX, pushY, "hunter", "", 0)` (respecting Helmet 35% mitigation, gore events, and Real Sector Downed bleedout consistently with the suppressive bolt), applies knockback along dive velocity (`p.vx += clamp(vx*0.35), p.vy -= 0.35`), and emits `r.flash(h.Point, 3)`.
   - On hit or when `h.Dive == 0`: **do NOT set `p.Hunter = nil`**. Transition to **Flank** with `h.Flank = max(minFlankTicks, flankTicks - coreThreat*multiCoreFlankStep)` (`42 / 36 / 30` ticks = `1.4s / 1.2s / 1.0s`), flip `h.side = -h.side`, and set `h.shotFired = false`.
4. **Flank / Reposition Phase (`h.Flank > 0`):**
   - Each tick, target flank anchor is `Point{clamp(p.X + h.side*25, 12, W-12), clamp(p.Y - 14 - (pass%2)*6, 4, H-12)}`.
   - Hunter moves continuously toward the anchor at `1.65` tiles/tick (`2.6` tiles/tick if distance > 60 tiles so Fast grapples cannot permanently outrun it) and stays shootable the entire time.
   - When `h.Flank == 0`: enter **Charge** again, keeping current `HP` / `MaxHP`.
5. **Downed Pilot Hold *(engineering call)*:**
   - In Real Sectors while `p.pilotM4.downedTicks > 0`, the persistent Hunter holds in passive flank orbit (resets `Charge = 0`, `Dive = 0`, keeps `Flank >= 1`, does not fire or dive) so teammates have a fair 3s window to revive a downed Core carrier instead of instant auto-execution. If revived, pursuit resumes; if the pilot bleeds out, `r.drop` clears the Hunter.

#### Kill Reward & Real XP Tier
- On destroying a Hunter (`hitHunter` fatal hit):
  - Emit a visible crimson blast flash (`r.flash(at, 4)`).
  - Drop 3 loose amber ore (`r.dropOre`) at its destruction point (when within `maxHunterRewardKills`) in addition to dash refresh, kill credit, and weapon kill perks.
  - Record `source.record.HunterKill = true` on `fieldRecord` (carried into `RunReport`).
  - **Real Return XP (`real_rewards.go`):** `rep.HunterKill` qualifies for the **Explore return tier (`+10` exit + `+10` contract = `+20 XP`)** on extraction (plus ordinary 5 combat XP and 3 dropped amber), saving the pilot a landmark console detour. Jamming an active Hunter at a landmark console remains the highest-XP tactical route (**Full tier: `+20` exit + `+40` contract = `+60 XP`**).
  - **Debrief (`web/scene.ts`, `web/debrief.ts`):** Display `Hunter: Destroyed in combat` when `rep.HunterKill` is set.

### 1.3 Client Rendering, HUD & Audio (`web/chase.ts`, `web/raid_status.ts`, `web/sound.ts`)
- Extend `Challenge` in `web/chase.ts`:
  - `HunterCleared?: boolean`
  - `Hunter`: add optional `HP?: number; MaxHP?: number; Flank?: number`.
- **`web/chase.ts` (`hunter`):**
  - Draw a crisp miniature crimson HP bar above the Hunter when `MaxHP && MaxHP > 0` (dark slate backing + `#ff2d5b` fill + thin white highlight) so damage carried across passes is immediately legible.
  - Intensify the lock-on line/reticle when `Charge > 0 && Charge <= 9` (solid bright `#ff5a7a` lock warning right before dive).
  - Subtle thruster trail/pulse during `Flank` and `Dive`.
- **`web/raid_status.ts` (`coreWarning`):**
  - If `me.HunterCleared`: return `"HUNTER DESTROYED · NEXT CORE REARMS"`.
  - Keep `me.Jammed` → `"JAMMED · NEXT CORE REARMS HUNTER"`.
  - While `me.Hunter` is active: keep `"HUNTER · RELEASE EXIT OR FIRE"` when holding exit, or `"HUNTER  /  DODGE OR FIRE"`.
- **`web/sound.ts`:**
  - Existing `me.Hunter && !old.Hunter` naturally fires only on initial Hunter arrival (not every pass).
  - Add a subtle confirmation chime when `old.Hunter && !me.Hunter && me.HunterCleared` (Hunter destroyed).

---

## Part 2: Scarcer & Better-Distributed Loot

### 2.1 Real Sector Multi-Item Containers (`container_spawn.go`, `container_loot.go`)

#### Stratum-Budgeted, Evenly Spaced Placement
Replace the top-down greedy loop in `populateSectorContainers` with explicit per-stratum quotas totaling **`12–15`** containers (`containerMinCount = 12`, `containerMaxCount = 15`, down from `18–24`):

| Stratum / Location | Quota | Selection & Placement |
|---|---:|---|
| Stratum 4 Locked Vault Safe (Ch 2+) | 1 | Inside Vault Alloy chamber (`zi ∈ {1,3,5}` shuffled), fallback to deep spot; guaranteed `vault_keycard` in an unlocked container |
| Surface POIs (`Y < stratum2Y`) | 3–4 | Shuffled POIs across distinct zones; **POI-themed container kind** |
| Entryway Landings (`Stratum 2/3`) | 2 | Shuffled from `w.Entryways` |
| Stratum 2 Upper Caves (`300..580`) | 2–3 | Shuffled across `sectorZones` |
| Stratum 3 Deep Caverns (`580..880`) | 2–3 | Shuffled across `sectorZones` (biased toward `ore_seam`, `armory_case`, `server_rack`, `medical_pouch`) |
| Stratum 4 Abyssal Core (`880..1200`) | 2 | Shuffled across `sectorZones` (`ore_seam`, `armory_case`, `server_rack`) |

- **POI-to-Container Theme Mapping:**
  - `sunken_armory`, `viaduct_fortress` → `armory_case`
  - `signal_bunker`, `radar_array`, `relay_station`, `research_bunker`, `switching_house` → `server_rack`
  - `mycology_lab`, `timber_lodge`, `ranger_tower` → `medical_pouch`
  - `rail_checkpoint`, `freight_yard`, `freight_bridge`, `machine_depot` → `ammo_tin` / `toolbox` (50/50)
  - `fuel_depot`, `pumping_station`, `mining_camp`, `geothermal_plant`, `smelter_ruins`, `excavation_pit` → `toolbox` / `ore_seam` (50/50)
- **Wider Spacing & Randomized Scanning:**
  - Raise primary `containerSpacing` from `6.0` to **`28.0`** tiles (falling back to `16.0` only if a stratum quota cannot otherwise find a spot).
  - Avoid placing a container within `10.0` tiles of an existing non-starter `Cache` in primary pass so containers and caches don't stack on top of each other.
  - Start `scanContainerSpot` from a randomized X offset (`rng`) wrapping across `[loX, hiX]` instead of always picking the leftmost tile.
  - Ensure native sector materials remain guaranteed across the spawned containers (if random rolls miss a native material, convert one `toolbox`/`ore_seam` entry to a native material).

#### Tighter Container Item Tables (`container_loot.go`)
- `toolbox`: `1–2` stacks of qty `1–2` (down from `1–3` stacks of `1–3`).
- `medical_pouch`: `1–2` stacks, qty `1` (`25%` chance of qty `2`; down from `1–3` stacks of `1–2`).
- `ammo_tin`: `1` stack of qty `1–2` (down from `1–2` stacks of `1–2`).
- `armory_case`: `1` ammo stack (qty `1`) + `12%` (Ch 1) / `20%` (Ch 2+) schematic or tier-capped weapon (down from `1–2` ammo stacks + `15%/25%`).
- `server_rack`: `1` copper wiring (qty `1–2`), **`55%`** chance of a schematic or encrypted drive (down from 100% guaranteed every rack), plus `30%` Ch 2+ keycard roll (`ensureVaultKeycard` still guarantees ≥ 1 accessible keycard per Ch 2+ sector).
- `ore_seam`: `1–2` stacks of qty `1–2` (down from `2–3` stacks of `1–3`).
- `vault_safe`: `1` native relic + `1` schematic/drive + `1–2` deep ore/alloy/shards (stays high reward for spending a keycard).

### 2.2 Real Sector World `Caches` & Loose `Ore` (`sector_pois.go`, `sector_strata.go`, `sector_world.go`, `real_loot.go`)
- **Starter salvage crates (`sector_world.go`):** Keep all 10 intact (required by `validRoutes()` and `Salvage`).
- **Sector POIs (`sector_pois.go`):**
  - Legacy `machine_depot` and `research_bunker` always keep their site cache (preserves Named Legendary replacement in `named_gear.go`).
  - Other legacy POIs (`relay_station`, `freight_bridge`, `mining_camp`, `excavation_pit`) spawn a world cache on a **50% roll**.
  - Fallout POIs spawn a world cache on a **45% roll** and loose ore on a **40% roll** (previously 100% each).
- **Sector Underground (`sector_strata.go`):**
  - Stratum 2: place spring caches in **3 shuffled zones** (down from 7), reduce tunnel ore from 3+1 per zone (28) to **1–2 per zone** (~10–12).
  - Stratum 3: place subterranean lake air-pocket caches in **4 alternating/shuffled zones** (down from 7) and 1 hall edge ore per hall (down from 2).
  - Stratum 4: place buried mineral caches in **4 zones** (down from 7) with 1–2 adjacent ore (down from 3), and **1 vault cache** per Vault Alloy chamber (down from 2, keeping the primary weapon/high-amber reward).
- **Sector Underground Guard Anchoring *(engineering call)* (`sector_world.go`, `sector_strata.go`):**
  - Run `hookPopulateContainers` before `populateSectorEnemies` (or pass deep container coordinates into `spawnSectorDeepGuards`) so Stratum 2–4 containers placed in cacheless zones still receive underground guards (respecting `spawnSafeRadius`, `nearDrone`, and `validRoutes()` across all 7 Sectors), preserving high risk/reward underground.
- **Sector Surface Veins (`sector_world.go`):** Increase vein stride from `110..155` to `165..225` tiles and place 1 nugget by default (35% chance of 2nd).
- **Real Weapon Scarcity (`real_loot.go`):**
  - Tighten `keepRealWeapon` odds:
    - Surface: `2% / 3% / 4%` (was `2% / 4% / 6%`)
    - Buried / Cave: `6% / 10% / 13%` (was `8% / 12% / 16%`)
    - Deep Vault (Stratum 3): `14% / 18% / 22%` (was `16% / 22% / 26%`)
    - Sealed Vault (Stratum 4): `34%` (was `38%`)

### 2.3 Fast & Legacy Real Frontier Decluttering (`world.go`, `world_shapes.go`, `caves.go`, `underground_explore.go`)
- **`world.go:finish`:** Increase ore-adjacent weapon cache stride from `14` to **`26`** (halves scattered roadside caches).
- **`world.go:base`:** In Frontier (`!w.Compact`), place 1 weapon/amber cache + 1 armor cache + 1 ore per base (drop the duplicate 2nd weapon cache and 2nd ore). Preserve Vault Run (`w.Compact`) central base unchanged (2 weapon caches + 1 armor cache) so `real_loot_test.go` and Vault Run balance remain untouched.
- **`world.go:placeDistrictExtras`:** Place 1 buried cache per district (`i == 1`, down from 2 at `i == 1 || i == 4`) — keeps 6 buried caches per 6-district Frontier for `Buried Treasure` and the authored Recorder while cutting clutter in half.
- **`world_shapes.go:addVein`:** Place 1 ore nugget by default plus a 35% chance for a second nugget (down from 100% pair), cutting surface ore density ~35%.
- **`caves.go`:** Cap cabins at `maxCabinsPerDistrict = 1` (down from 2, halving cabin caches while still producing ~30–40 cabins across 12 seeds, easily satisfying `caves_test.go` `>= 12`) and place tunnel ore on every other qualifying stride (`ores < max(1, wc.OrePerWorm/2)`).
- **`underground_explore.go`:**
  - Keep `carveSubterraneanLake` lake caches on `idx%2 == 0` (3 per 6-district Frontier instead of 6).
  - Place 1 buried mineral cache per district in Abyssal Core (down from 2) with 1–2 adjacent ore (down from 3).
  - Place 1 vault cache in each Ancient Deep Vault (keep the primary weapon/alloy reward; drop the duplicate secondary amber box).
  - Place 1 ore per spring and 1 ore per vaulted hall (down from 2 each).
- **`landmarks.go`:** Keep landmark caches intact (1 per landmark — validated by `TestFrontierSurvey` across 1,000 seeds and used by `named_gear.go`).

---

## Verification & Falsification Plan

1. **Hunter unit & behavioral tests (`pursuit_test.go`, `resupply_multicore_test.go`, `depth_trials_test.go`, `foothills_test.go`, `real_rewards_test.go`, `truce_downed_test.go`):**
   - Verify a single Handgun/Pulse shot does **not** kill the Hunter (HP drops by actual weapon damage, not one-shot).
   - Verify surviving a dive keeps `p.Hunter != nil` with preserved damaged `HP` and enters `Flank` reposition on the opposite side before charging again.
   - Verify the Hunter fires a telegraphed hostile bolt with `cause == "hunter"` when LOS is clear and does **not** fire through solid rock.
   - Verify destroying the Hunter sets `HunterCleared = true`, `record.HunterKill = true`, drops amber, awards Explore-tier Real return XP (`+20 XP`) without unlocking console jam, and **never respawns** over 30+ simulated seconds while holding the same Core(s).
   - Verify picking up a *new* Core clears `HunterCleared` and spawns a fresh Hunter after the grace delay (both Fast and Real).
   - Verify picking up a 2nd Core mid-chase escalates the live Hunter's HP/damage/charge without resetting damage taken.
   - Verify console jamming is disabled once `HunterCleared == true`, still awards Full-tier `+60 XP` when jamming an active Hunter (`TestRedlineConsoleRoute` evades/kites to the console without killing the Hunter first), and preserves `maxHunterRewardKills` across 4+ sequential Core pickups.
   - Verify in Real Sectors that a lethal Hunter dive triggers 20s Downed bleedout (`r.inflict`) and the Hunter holds passive orbit while `downedTicks > 0` so a teammate can revive.
2. **Loot scarcity & distribution tests (`container_spawn_test.go`, `real_loot_test.go`, `sector_world_test.go`, `underground_explore_test.go`, `caves_test.go`, `landmarks_test.go`):**
   - Assert every Sector spawns `12..15` containers with **all four strata populated** (surface POIs, Stratum 2, Stratum 3, Stratum 4).
   - Assert minimum container spacing (`>= 16` tiles, median/typical `>= 28` tiles) and POI theme matching.
   - Assert total caches + ore per Sector and per Fast Frontier dropped meaningfully while keeping `validRoutes()`, `TestFrontierSurvey` (1,000 seeds), `TestRealWeaponScarcityAndScaling`, `TestFourStrataIntegrity`, `TestCabinsAndTorches`, and Ch 2+ `vault_safe`/`vault_keycard` green.
3. **Full verification (`AGENTS.md`):**
   - Run `gofmt` on changed Go files, Prettier on changed TS files, update `DESIGN.md`, and run `npm run check` (strict TS, build, ESLint 0 warnings, Go vet, Go tests + AST limits, Playwright integration test).
   - Rebuild & restart local server and push commits to GitHub once implemented.

## Left to the Builder

- Exact helper splits to stay well below `CODING_STANDARDS.md` 260-line / 60-line / complexity-15 limits (e.g., splitting container placement helpers or hunter phase helpers if a file approaches 260 lines).
- Exact visual polish of the Hunter's HP bar and lock-on/flank effects in `web/chase.ts`.
