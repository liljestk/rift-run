# Spec 20: Tactical Depth Expansion (Frostline)

**Status:** Approved for implementation
**Scope:** Five systemic depth upgrades that deepen existing Rift Run mechanics without adding new controls, UI tabs, or catalog re-indexing.

## Design Goals & Global Constraints

1. **Authoritative Go simulation only**: All placement, detection, physics, alerts, resupply, and reward math live in Go (shared across native server and WASM P2P builds). Client files only render and label server state.
2. **Code quality & structure bounds (`CODING_STANDARDS.md`, `TestStructure`, ESLint)**:
   - Max 300 lines per Go/TS file (split before 260), max 160 bytes/chars per line, max 60 lines per function, max cyclomatic complexity 15, max nesting depth 4.
   - Zero `eslint --max-warnings 0` issues; zero build warnings; `gofmt` + Prettier formatted.
3. **Catalog & persistence parity (`TestContentParity`)**:
   - Do not reorder or alter `tools[:inventorySize]`, `armorShop`, or `enemySpecs` values.
   - Preserve exact 1-Core, starter, and withdrawal payouts tested by `real_rewards_test.go`, `stations_test.go`, `exits_test.go`, `caves_test.go`, `elements_test.go`, `tiers_test.go`, and Playwright specs.
4. **Accessibility & Foothills safety**:
   - Foothills quiet starting roads (`quietRoad`) stay free of lethal traps and patrol lures.
   - Every new rule is readable via existing HUD, map (`M`), or world visuals.

---

## Pillar 1: Real Environmental Elemental Hazards (WP1)

### Player Decision
In Real mode, players lack Fast's manual elemental bar (Z/X/C/B). Placing shootable elemental canisters and vents inside Real bases, landmarks, and underground Mines/Depths galleries creates a tactical trade-off: **bring heavy anti-armor ordnance vs scout and detonate environmental canisters** (even with the free Handgun) to bypass Turret/Colossus armor via burn, flash-freeze shatter, flare bursts, or wet+Static chains.

### Exact Rules
- **Placement (`real_hazards.go`, invoked from `strata.go:geology()` when `w.Real`)**:
  - **Vault Run (Real)**: Install 4 emitters around the central base (`installRealBaseHazards`: water, frost, fire+fuel, wind spaced along open road outside spawns/exits, at `y = 95-2`).
  - **Frontier (Real)**:
    - **Bases**: For each base site (`s.Base == true`) outside `quietRoad`, place 2 complementary emitters (`water` + `frost` on even districts, `fire`+fuel + `gust` on odd districts) flanking the base floor (`s.X - 18`, `s.X + 18`, `s.Y - 2`) where cells are clear air and not inside solid terrain. Fuel strip spans `x-5..x+5` at `s.Y-1` for `fire` emitters.
    - **Landmarks**: At `machine_depot` and `mining_camp` sites (outside `quietRoad`), place 1 `fire` (with fuel strip) or `water` emitter beside the road approach (`s.X - 10, roadY - 2` if clear).
    - **Mines & Depths galleries (`w.Tier >= mines`)**: For each `stratum` layer in `w.layers`, place 1 `frost` emitter beside water pools (`l.Pool - l.Span/2 - 3, l.Floor - 2`) and 1 `gust` or `water` emitter beside lava pools (`l.Pool + l.Span/2 + 3, l.Floor - 2`) when clear, letting pilots freeze bridges, trigger hail, or cool lava into diggable crust with ordinary bullets.
  - All emitters respect `quietRoad`, never sit inside solid rock, and stay bounded (`len(w.emitters)` deterministic per seed).
- **Triggering (`shots.go:touches`)**:
  - Already works for `Handgun` (`strike`), `Pulse` (`strike`), and blast detonation (`detonate -> triggerSourcesBy`).
  - Add direct emitter hit check in `shots.go:touches(s)` (`r.emitterAt(s.Point)`) so single-target non-blast projectiles (lasers, arrows, pistols) detonate canisters cleanly on contact as well.
- **Visuals**: `web/materials.ts` already draws `f.Sources` with element symbols (`≈`, `❄`, `▲`, `»`) and cooldown bars.

### Falsifiable Observation
In a matched Real simulation against an armored Turret/Colossus (`enemyArmor` 6/9), a Handgun pilot shooting adjacent water+frost or fire+gust canisters clears the target significantly faster than raw Handgun fire alone, while `TestTierRoutes` remains 100% green across seeds.

---

## Pillar 2: Loud Emergency Lifts & Extraction Tension (WP2)

### Player Decision
Calling an Emergency Lift is closer than hiking to a Bunker, but emitting a mechanical alert forces a real choice: **Bunker** (quiet, farther), **Emergency Lift** (close, 10s holdout while nearby hostiles converge—rewards clearing first or digging cover), or **Maintenance Hatch** (quiet escape if scouted/revealed by Relay Station and drilled open).

### Exact Rules
- **Constants (`exits.go`)**:
  - `liftAlertRadius = 52.0` tiles.
  - `liftAlertMemory = 8 * hz` ticks (240 ticks).
- **Behavior**:
  - When a pilot finishes calling an Emergency Lift (`stations.go:operate` sets `lift.Wait = liftDelay`), invoke `r.alertLiftCall(lift.Point)`.
  - Halfway through arrival (`exits.go:stepExits` when `g.Wait == liftDelay/2`), invoke `r.alertLiftCall(g.Point)` a second time so patrols stay drawn in.
  - `alertLiftCall(at Point)` alerts every non-neutral, non-approach, non-boss hostile (`!d.Neutral && d.zone != "approach" && d.Kind != leviathan`) within `liftAlertRadius * r.biomeEchoScale(at)`: sets `d.lastSeen = at` and `d.memory = max(d.memory, liftAlertMemory)`.
  - Foothills quiet approach scouts (`zone == "approach"`) and neutral drifters are unaffected.
- **Readability**:
  - `stations.go:prompt`: Lift prompt label becomes `"Call lift (loud)"` (leaving all landmark `s.Action` labels untouched).
  - `web/exits.ts:exitStatus`: While `wait > 0`, returns `"Arriving " + Math.ceil(wait / Math.max(1, hz)) + "s · Loud"` (preserves `"Lift arriving 10s"` substring expected by `tests/exits.spec.js`).

### Falsifiable Observation
Calling a lift pulls idle patrols within 52 tiles into `"search"` state moving toward the lift pad, while Foothills starter routes and `TestEmergencyLift` stay green.

---

## Pillar 3: Cave Darkness, Light Stealth & Extinguishable Torches (WP3)

### Player Decision
Underground caves and cavern districts already render darkness and torches. Coupling enemy vision to light creates a cat-and-mouse choice: **shoot out wall torches to slip past Mines/Depths guards in shadow vs keep torches lit for visibility**, while firing or carrying a glowing Core immediately breaks cover.

### Exact Rules
- **Constants (`stealth.go`)**:
  - `darkSightScale = 0.52` (sight multiplier for an unlit pilot in darkness; stacks with Scout's `0.80` -> `0.416`).
  - `muzzleFlashTicks = hz` (1 second illumination window after firing a gun or elemental shot).
  - `torchHitRadius = 1.8` tiles (direct shot/beam radius to extinguish a torch).
- **Darkness & Illumination (`stealth.go`)**:
  - `r.inDarkZone(at Point) bool`: `true` when `!r.Compact` AND (`int(at.Y) >= content.Caves.cavernLine()` OR (`r.biomeAt(int(at.X)) == biomeCavern` AND `int(at.Y) >= roadY-20`)).
  - `r.pilotIlluminated(p *Pilot) bool`: `true` if `p.Cores > 0` OR `p.Burn > 0` OR `p.Heat > 0` OR `p.flashTicks > 0` OR any torch in `r.Torches` is within `content.Caves.Lighting.TorchLight` tiles of `p.Point`.
  - `r.darknessSightScale(p *Pilot) float64`: returns `darkSightScale` when `r.inDarkZone(p.Point) && !r.pilotIlluminated(p)`, otherwise `1.0`.
  - `enemy_status.go:sightReach`: multiplies `reach` by `r.darknessSightScale(p)` for non-neutral enemies.
- **Muzzle Flash (`raid.go`, `magazine.go`, `elements.go`)**:
  - Add unexported `flashTicks int` on `Pilot` (in `raid.go`), decremented each tick in `stepPilot`, set to `muzzleFlashTicks` whenever `p` fires a weapon (`magazine.go:fire` when `p.Fired++`) or elemental shot (`elements.go:elementFire`).
- **Extinguishable Torches (`stealth.go`, `raid.go`, `blasts.go`, `reactions.go`)**:
  - `r.extinguishTorches(at Point, radius float64) int`: removes torches from `r.Torches` within `radius` of `at`.
  - Invoked on: direct `strike` (`torchHitRadius`), `detonate` (`float64(radius)+1`), and `water` or `gust` elemental impacts (`float64(def.Radius)`).
  - Because `snapshot.go` already sends `visible(r.Torches, x, y)`, extinguished torches immediately go dark in `web/cave_lights.ts` with zero protocol changes.

### Falsifiable Observation
A pilot standing in an underground cave beside a lit torch is detected by a patrol at full range; shooting the torch removes it from `r.Torches` and cuts detection range to `0.52×`, until the pilot fires (`flashTicks`) or picks up a Core.

---

## Pillar 4: Systemic Biome Rules & Map Cues (WP4)

### Player Decision
Every district biome now enforces one readable systemic rule so reading the survey map (`M`) informs routing, cover, and kit selection rather than purely cosmetic terrain silhouettes.

### Exact Rules (`biome_rules.go`)
All rules inspect `w.biomeAt(int(at.X))` (safe default: `biomeAlpine`, never alters `lab()` / `rig()` unit test baselines for Canyon/Volcanic):
1. **`canyon` — Crosswind**:
   - Deterministic horizontal wind direction per district (`+1` on even districts, `-1` on odd districts).
   - `r.biomeShotDrift(s *Shot, v family)`: adds `canyonShotDrift = 0.016 * dir` per tick to `s.VX` for lobbed/weighted player projectiles (`v.Weight > 0 && !s.Mini`) and elemental shots (`s.Element > 0`).
   - `r.biomeFireReach(at Point, base int) int`: returns `base + 4` in `biomeCanyon` (faster wind-driven fire spread along fuel).
2. **`cavern` — Echoes & Shadow**:
   - `r.biomeEchoScale(at Point) float64`: returns `1.45` in `biomeCavern`, `1.0` otherwise. Applied to `alertNearby`, `reactToBlasts`, and `alertLiftCall`.
   - Darkness threshold starts higher (`roadY - 20`, coordinated with WP3 `inDarkZone`).
3. **`volcanic` — Thermal Updrafts**:
   - `r.biomeSteamLift(at Point) float64`: returns `-3.35` (vs default `-2.7`) for pilots and `-3.0` (vs `-2.4`) for enemies in `biomeVolcanic` when lifted by steam/gust.
   - `r.biomeBlastHeat(at Point, radius int)`: in `biomeVolcanic`, heavy blasts (`radius >= 5`) ignite 1–2 adjacent open floor cells (`r.ignite`) near the crater floor.
4. **`alpine` — Avalanche Overhangs**:
   - `r.biomeWakeRadius(at Point, blastRadius int) int`: returns `3` (vs `1`) when `blastRadius >= 4` in `biomeAlpine`, waking wider loose snow/sand overhangs on explosions and tremors.
5. **`ruins` — Brittle Masonry**:
   - `r.biomeFractureRadius(at Point, radius int) int`: when `radius >= 3` in `biomeRuins`, returns `radius + 2` for `detachBy` support checks, making bridge/viaduct collapses under squads and Colossi more reliable.
- **Survey Map Cue (`web/survey.ts`)**:
  - Display a short uppercase biome trait tag beside the district index in the survey header (e.g., `FROSTLINE / 01 · ALPINE · AVALANCHE`, `CANYON · CROSSWIND`, `CAVERN · ECHOES`, `VOLCANIC · THERMALS`, `RUINS · BRITTLE ARCHES`), preserving exact `"NEAREST GATE"` and `"◆  <Site>"` strings asserted by `tests/survey.spec.js`.

### Falsifiable Observation
Matched tests in each biome confirm: Canyon drifts lobbed shots & extends fire spread (`12` vs `8`); Cavern alerts enemies at `1.45×` distance; Volcanic boosts steam lift to `-3.35` and sparks heavy craters; Alpine wakes wider snow cells; Ruins releases wider detached viaduct spans.

---

## Pillar 5: Landmark Field Resupply & Multi-Core Press-Your-Luck (WP5)

### Player Decision
1. **Mid-Raid Pit-Stops**: Completing a `mining_camp` or `machine_depot` becomes a tactical mid-raid resupply before tackling the Leviathan or Depths vaults—without allowing infinite healing (one-time room completion, never repairs broken armor).
2. **Multi-Core Press-Your-Luck**: After grabbing a first Core, picking up a 2nd or 3rd Core raises hunter threat (faster lock, heavier strike, shorter cooldown) in exchange for a meaningful Real extraction bounty (`+6 ◆` per extra Core + `exploreXP` upgrade).

### Exact Rules
- **Field Resupply (`station_resupply.go`, invoked from `stations.go:operate`)**:
  - Triggers once when `s.ID == "mining_camp" || s.ID == "machine_depot"` completes.
  - Applies to operator `p` and live allies within `siteShareRadius` (`24` tiles):
    - **Ammo**: For each physical weapon `i` in `pilot.Bag`, adds `tools[id].Clip` to `pilot.Ammo[i].Reserve`, capped at `tools[id].Clip * 3`.
    - **Armor patch**: For each slot `0..2` where `pilot.Armor[slot] > 0 && pilot.Plates[slot] > 0`, adds `max(1, (maxStrength*35+50)/100)` to `pilot.Plates[slot]`, capped at `armorShop[id-1].Strength`. Broken slots (`Plates[slot] == 0`) are never restored.
  - **UI (`web/survey.ts`)**: Prefix uncompleted `mining_camp` and `machine_depot` hint text with `"Resupply · "` (without changing `Action.Label`, preserving `TestStationHolds`).
- **Multi-Core Press-Your-Luck (`pursuit.go`, `real_rewards.go`, `real_settlement.go`, `spectate.go`, `web/scene.ts`, `web/debrief.ts`)**:
  - **Escalating Hunter (`pursuit.go`)**:
    - `extra := max(0, min(3, p.Cores)-1)` (0 for 1 Core, 1 for 2 Cores, 2 for 3+ Cores).
    - Lock time on spawn: `max(14, chargeTicks - 4*extra)` (`24 / 20 / 16` ticks).
    - Dive damage: `hunterDamage + 5*extra` (`25 / 30 / 35`).
    - Recovery delay between dives: `max(hz/2, pursuitDelay - 9*extra)` (`60 / 51 / 42` ticks).
    - 1-Core behavior is 100% unchanged (`extra == 0`).
  - **Multi-Core Bounty (`real_rewards.go`, `real_settlement.go`, `spectate.go`)**:
    - Add `CoreBonus int \`json:",omitempty"\`` to `RunReport` (and `CoreBonus?: number;` to `web/scene.ts`).
    - `multiCoreBounty(cores int) int`: returns `6 * max(0, cores-1)` (`0` for 0–1 Cores, `6` for 2 Cores, `12` for 3 Cores).
    - In `real_rewards.go:returnXP`: carrying `rep.Cores >= 2` qualifies for `exploreXP` (`10 / 10`).
    - In `real_settlement.go:applyReal` (on `rep.Outcome == "extracted"`): sets `rep.CoreBonus = multiCoreBounty(rep.Cores)` and adds `rep.CoreBonus` to `p.Bank` and `p.Earned`.
    - In `web/debrief.ts`: includes `rep.CoreBonus ?? 0` in banked amber total and shows a `"Multi-Core Bounty"` row (`"+" + rep.CoreBonus + " ◆"`) when `rep.CoreBonus > 0`.

### Falsifiable Observation
1-Core runs keep exact existing hunter timings, `XP == 8` repeat payout, and `CoreBonus == 0`; 2-Core runs face faster/harder hunters (`charge=20, dmg=30`) and settle with `+6 ◆` `CoreBonus` and `exploreXP`; completing `mining_camp` or `machine_depot` refills 1 mag and patches intact plates by 35% while leaving broken plates at 0.
