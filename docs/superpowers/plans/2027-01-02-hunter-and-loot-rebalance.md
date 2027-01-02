# Hunter Redesign & Loot Scarcity / Distribution Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Redesign the Core Hunter into a tougher, persistent multi-phase encounter that never respawns on a timer once destroyed (rearming only on a new Core pickup), and rebalance loot across Real Sectors and Fast/Legacy Frontier to be scarcer, themed, evenly spaced, and properly distributed across all four strata.

**Architecture:** All simulation logic stays authoritative in Go (`pursuit.go`, `hunter_combat.go`, `supplies.go`, `stations.go`, `rank.go`, `real_rewards.go`, `container_quota.go`, `container_spawn.go`, `container_loot.go`, `real_loot.go`, and world/sector generators); TypeScript (`web/chase.ts`, `web/raid_status.ts`, `web/debrief.ts`, `web/sound.ts`, `web/scene.ts`) renders server-authoritative Hunter state, HP bar, HUD cues, and debrief rows. Module splits (`hunter_combat.go`, `container_quota.go`) keep every file well under the 300-line AST/ESLint cap.

**Tech Stack:** Go 1.24 (native server + WASM sim), TypeScript / Canvas2D / Vite, Playwright integration test (`npm run check`).

**Spec:** [2027-01-02-hunter-and-loot-rebalance-design.md](file:///c:/Users/nikla/OneDrive/Documents/ChatGPT/NotLiero/docs/superpowers/specs/2027-01-02-hunter-and-loot-rebalance-design.md)

## Global Constraints

- File/AST/ESLint limits (`CODING_STANDARDS.md`, `quality_test.go`, `eslint.config.js`): max 300 lines/file (target <= 260), max 160 chars/line, max 60 lines/fn, max complexity 15, max nesting 4, one statement per line.
- Gameplay authority stays in Go; never accept client damage/loot/position updates.
- Content parity (`TestContentParity`): never alter `tools[:inventorySize]`, `armorShop`, `baseEnemies`, or `content/caves.json` schema validation.
- Determinism: all world, cache, ore, container, and guard generation remains deterministic per `(Seed, SectorID/Tier)`.
- Post-edit gates (`AGENTS.md`): `gofmt` on Go changes, Prettier on TS changes, update `DESIGN.md`, run `npm run check` with zero warnings/failures, rebuild & restart local game, and push commits to GitHub.

## Review Focus

1. **Mid-chase Core pickup (`p.Hunter != nil`):** Picking up a 2nd Core while a damaged Hunter is actively chasing must raise both `MaxHP` and `HP` by the Core delta (clamped to `hunterMaxHP`) without resetting damage taken or spawning a duplicate Hunter (pinned in Task 1).
2. **Third-party Hunter kill (`source != target`):** An ally or rival killing `target`'s Hunter must clear `target`'s pursuit (`target.HunterCleared = true`), credit `source.record.HunterKill = true`, and leave `source`'s own Hunter untouched (pinned in Task 1).
3. **Real Sector Downed bleedout & co-op revive:** A lethal Hunter dive must route through `r.inflict` to enter 20s Downed bleedout, and the Hunter must orbit passively while `downedTicks > 0` without firing or diving so a 3s teammate revive succeeds and pursuit resumes afterward (pinned in Task 1).
4. **Stratum-4 & keycard guarantees across all 7 Sectors:** Tighter `12..15` counts and `28`-tile spacing must still populate all four strata, include native sector materials, guarantee a locked `vault_safe` + unlocked `vault_keycard` for Ch 2+, and keep deep container guards clear of `spawnSafeRadius` and `validRoutes()` (pinned in Task 3).
5. **Fast Frontier, Legacy Real & Vault Run invariants:** Loot thinning must preserve Vault Run's `>= 2` central weapons across all Real tiers, all 10 starter salvage crates, `TestFrontierSurvey` (1,000 seeds), `TestCabinsAndTorches` (`>= 12` cabins), `TestFourStrataIntegrity`, `TestRealWeaponScarcityAndScaling`, and the buried Recorder (pinned in Task 4).

---

### Task 1: Persistent Hunter Combat, Option B No-Respawn, Suppressive Bolt & Downed Hold

**Files:**
- Create: `hunter_combat.go` (flank positioning, suppressive bolt fire, dive impact, downed hold, kill drops)
- Modify: `pursuit.go` (constants, `Hunter` struct with `Flank`/`MaxHP`/`flankGoal`/`side`/`shotFired`, `pursuit.HunterCleared`, `stepPursuit`, `interceptWith`, `hitHunter`)
- Modify: `supplies.go:1-15` (`receiveCores` Option B rearm & mid-chase live Hunter escalation)
- Modify: `stations.go:65-75,112-125` (console jam checks `!p.HunterCleared`)
- Modify: `inventory.go:120-130` (reset `p.HunterCleared = false` on drop)
- Modify: `raid.go:165-175` (call `r.stepPursuit(p)` instead of `p.pursue(r.W)`)
- Test: `pursuit_test.go`, `resupply_multicore_test.go`, `depth_trials_test.go`, `foothills_test.go`, `downed_test.go`, `boss_test.go`, `real_rewards_test.go`

**Interfaces:**
- Consumes: `r.clearLine`, `r.spawnHostileTyped`, `r.inflict`, `r.flash`, `r.dropOre`, `shotToolDamage`
- Produces:
  - `Hunter`: adds `Flank int \`json:",omitempty"\``, `MaxHP int \`json:",omitempty"\`` (alongside `HP`, `Charge`, `Dive`, `Target`, `Point`)
  - `pursuit`: adds `HunterCleared bool \`json:",omitempty"\``
  - `(*Raid).stepPursuit(p *Pilot)` (replaces `(*Pilot).pursue(worldWidth int)`)
  - `fieldRecord.HunterKill bool` (set in `hitHunter` when fatal; wired into `rank.go` in Task 1 or 2 — add field to `rank.go` here so Task 1 compiles cleanly)

- [ ] **Step 1: Write failing Hunter behavioral tests**

Update/add tests in `pursuit_test.go`, `resupply_multicore_test.go`, `depth_trials_test.go`, `foothills_test.go`, and `downed_test.go`:
- `TestHunterDurabilityAndNoRespawn` (`pursuit_test.go`): 1 Core spawns 80 HP Hunter (`MaxHP == 80`). Single Handgun (16 dmg) or Pulse (18 dmg) hit via `r.intercept` drops HP by exact tool damage (`80 - dmg`) and leaves `p.Hunter != nil`. Destroying it sets `p.Hunter == nil`, `p.HunterCleared == true`, `p.record.HunterKill == true`, drops 3 ore (`len(r.Ore)` increases by 3), resets `p.Dash == 0`. Running `r.stepPursuit(&p)` for `30 * hz` ticks spawns **zero** replacement Hunters. Calling `p.receiveCores(1, r.Real)` clears `HunterCleared` and spawns a fresh Hunter after grace delay (`firstCoreDelay` in Real, `pursuitDelay` in Fast) with scaled HP (`80 + 25 + 15 = 120`).
- `TestHunterPersistsAcrossDiveAndFlanks` (`pursuit_test.go`): Damage Hunter by 30 HP (down to 50/80), run through Charge (`26` ticks, tracking until `Charge <= 9`) and Dive (`14` ticks, dodged via `Evade`). Assert `p.Hunter != nil`, `p.Hunter.HP == 50`, `p.Hunter.MaxHP == 80`, `p.Hunter.Flank == 42`, and `side` flipped so it moves toward the opposite flank before entering Charge again.
- `TestHunterSuppressiveBoltLOS` (`pursuit_test.go`): Open air -> during Charge at `Charge == hunterLockTicks + 5`, Hunter spawns 1 hostile shot (`Hostile == true`, `cause == "hunter"`, `damage == 14`, `Style == "sniper"`; 2 staggered bolts at `2+` Cores). Place solid `#` wall between Hunter and pilot -> zero hostile shots spawned during Charge, while Dive still crosses the wall and hits.
- `TestHunterMidChaseCoreEscalationAndThirdPartyKill` (`pursuit_test.go`):
  - Mid-chase Core: damage 1-Core Hunter (`50/80`), call `p.receiveCores(1, false)` -> `p.Hunter != nil`, `HP == 75`, `MaxHP == 105`.
  - Third-party kill: `ally` kills `victim`'s Hunter -> `victim.Hunter == nil && victim.HunterCleared`, `ally.record.HunterKill == true`, `ally`'s own active Hunter stays alive.
- `TestHunterDownedBleedoutAndHold` (`downed_test.go`): In a Real Sector (`r.Real = true`, `r.SectorID = "outer_ridge"`), pilot at `10 HP` takes a Hunter dive -> enters Downed (`pilotM4.downedTicks == downedDurationTicks`, `HP == 1`) instead of instant death. Over `3*hz` ticks while a teammate holds `Use` within `reviveReach`, Hunter stays in passive flank orbit (zero shots fired, zero dives, `downedHP == downedExecuteHP`), revive succeeds (`HP == downedReviveHP`), and Hunter resumes charging afterward.
- Update `TestMultiCoreHunterEscalationAndBounty` (`resupply_multicore_test.go`): expect `1 core: charge=26 dmg=32 flank=42`, `2 cores: 22/40/36`, `3+ cores: 18/48/30`.
- Update `verifyCollapseAndHunterCap` (`depth_trials_test.go`): verify (a) 1 Core never respawns a second Hunter over 30s once killed, and (b) sequential 4+ Core pickups still cap reward kills at `maxHunterRewardKills = 3` (`HunterExcess > 0`).
- Update `TestFirstCoreDelay` (`foothills_test.go`), `boss_test.go:106`, and `TestHunterConsole` / `checkNextCore` (`real_rewards_test.go`) to call `r.stepPursuit(p)` instead of `p.pursue(r.W)`.

- [ ] **Step 2: Run targeted Go tests to verify they fail**

Run: `go test -run "TestCore|TestDive|TestHunter|TestMultiCoreHunter|TestFirstCoreDelay|TestDowned" ./...`
Expected: FAIL (compile error / assertion failures because new constants, fields, and `stepPursuit` do not exist yet).

- [ ] **Step 3: Implement Hunter redesign in `pursuit.go`, `hunter_combat.go`, `supplies.go`, `stations.go`, `inventory.go`, `raid.go`, and add `HunterKill` to `rank.go`**

Key values & signatures:
- Constants (`pursuit.go`):
  - `chargeTicks = 26`, `hunterLockTicks = 9`, `minChargeTicks = 16`, `multiCoreChargeStep = 4`
  - `diveTicks = 14`, `flankTicks = 42`, `minFlankTicks = 30`, `multiCoreFlankStep = 6`
  - `hunterDamage = 32`, `multiCoreDamageStep = 8`
  - `hunterBaseHP = 80`, `hunterCoreHP = 25`, `hunterStepHP = 15`, `hunterMaxHP = 160`
  - `hunterBoltSpeed = 2.0`, `hunterBoltDamage = 14`, `hunterBoltCoreStep = 3`, `hunterBoltReach = 46.0`
  - `hunterFlankSpeed = 1.65`, `hunterCatchupSpeed = 2.6`, `hunterDiveHitRadius = 2.8`
- `pursuit.go`:
  - `(*Raid).stepPursuit(p *Pilot)`: gate on `p.Cores == 0 || p.Jammed || p.HunterCleared`; decrement `p.delay`; spawn if `p.Hunter == nil`; hold passive orbit if `p.pilotM4.downedTicks > 0`; dispatch to `stepHunterFlank`, `stepHunterCharge`, or `stepHunterDive`.
  - `(*Raid).interceptWith(source *Pilot, hit Point, effect string) bool`: compute `dmg := 16`; if `source != nil && source.Gear >= 0 && source.Gear < len(tools)`, `dmg = max(12, shotToolDamage(source, source.Gear))`.
  - `(*Raid).hitHunter(source, target *Pilot, dmg int, at Point, effect string) bool`: subtract `max(1, dmg)`; when `HP <= 0`, set `target.Hunter = nil`, `target.HunterCleared = true`, `target.delay = 0`, `target.hunterKills++`, emit `r.flash(at, 4)`, and if `source` is live: set `source.record.HunterKill = true`, and if `target.hunterKills <= maxHunterRewardKills` call `r.killEffect(source, at, effect)` + drop 3 amber via `r.dropOre`, else `source.reward(); source.record.HunterExcess++`.
- `hunter_combat.go`:
  - `(*Raid).spawnHunter(p *Pilot)`: pick side away from edges, compute `hp := hunterTargetHP(p)`, set `MaxHP: hp`, `HP: hp`, `Charge: hunterChargeFor(p)`, `side: side`.
  - `(*Raid).stepHunterFlank(p *Pilot, h *Hunter)`: steer smoothly toward `Point{clamp(p.X+h.side*25, 12, W-12), clamp(p.Y-14-(p.hunterPasses%2)*6, 4, H-12)}` at `hunterFlankSpeed` (`hunterCatchupSpeed` when distance > 60); when `Flank == 0`, start `Charge`.
  - `(*Raid).stepHunterCharge(p *Pilot, h *Hunter)`: decrement `Charge`; track `p.Point` while `Charge > hunterLockTicks`; fire telegraphed bolt(s) at `Charge == hunterLockTicks + 5` (and `hunterLockTicks + 1` if `coreThreat >= 1`) when `r.clearLine(h.Point, p.Point)` and distance <= `hunterBoltReach`, with velocity lead `0.45 * dist / hunterBoltSpeed`; at `Charge == 0`, launch dive with `velocity = (Target - Pos) / 8`.
  - `(*Raid).stepHunterDive(p *Pilot, h *Hunter)`: sweep sub-tile steps (`hunterDiveHitRadius`); on hit when `p.Evade == 0`, call `r.inflict(p, dmg, pushX, pushY, "hunter", "", 0)` and `r.flash(h.Point, 3)`; on hit or `Dive == 0`, keep `p.Hunter` alive and transition to `Flank` with flipped `h.side`.
  - `(*Raid).holdHunterDowned(p *Pilot, h *Hunter)`: clear `Charge`/`Dive`, keep `Flank = max(1, h.Flank)`, steer passively along flank orbit without shooting.
- `supplies.go`:
  - `(*Pilot).receiveCores(n int, real bool)`: compute `prevThreat := p.coreThreat()` before incrementing `p.Cores += n`; if `p.Hunter != nil`, escalate `delta := (p.coreThreat() - prevThreat) * hunterCoreHP`, raising `MaxHP` and `HP` (clamped to `hunterMaxHP`). Else if `wasIdle` (`oldCores == 0 || p.Jammed || p.HunterCleared`), clear `p.Jammed = false`, `p.HunterCleared = false`, set `p.delay = firstCoreDelay` (if `real`) or `pursuitDelay` (if `!real && wasCleared`).
- `stations.go`: check `!p.HunterCleared` alongside `!p.Jammed` in `prompt` and `operate`.
- `inventory.go`: clear `p.HunterCleared = false` in `drop`.
- `raid.go`: replace `p.pursue(r.W)` with `r.stepPursuit(p)`.
- `rank.go`: add `HunterKill bool \`json:",omitempty"\`` to `fieldRecord`.

- [ ] **Step 4: Run Go tests including AST structure check**

Run: `gofmt -w pursuit.go hunter_combat.go supplies.go stations.go inventory.go raid.go rank.go pursuit_test.go resupply_multicore_test.go depth_trials_test.go foothills_test.go downed_test.go boss_test.go real_rewards_test.go && go test -run "TestCore|TestDive|TestHunter|TestMultiCoreHunter|TestFirstCoreDelay|TestDowned|TestDepthAuditSuite|TestBoss|TestStructure" .`
Expected: PASS (all Hunter, Downed, Depth Audit, and AST structure checks green).

- [ ] **Step 5: Commit Task 1**

```bash
git add pursuit.go hunter_combat.go supplies.go stations.go inventory.go raid.go rank.go pursuit_test.go resupply_multicore_test.go depth_trials_test.go foothills_test.go downed_test.go boss_test.go real_rewards_test.go
git commit -m "feat(hunter): persistent multi-phase hunter with no timer respawn"
```

---

### Task 2: Real Hunter Kill Explore-Tier XP & Client Hunter Visuals / HUD / Debrief

**Files:**
- Modify: `real_rewards.go:24-40` (Explore tier for `rep.HunterKill`, `fieldGain` includes `rep.HunterKill`)
- Modify: `real_rewards_test.go` (update `TestRedlineConsoleRoute` to evade/kite to console without killing Hunter; add `TestHunterKillExploreXP` + `TestConsoleJamDisabledAfterHunterKill`)
- Modify: `web/chase.ts` (extend `Challenge` with `HunterCleared`, `HP`, `MaxHP`, `Flank`; render miniature HP bar, tight lock-on cue, flank/dive pulse)
- Modify: `web/raid_status.ts` (`coreWarning` returns `"HUNTER DESTROYED · NEXT CORE REARMS"` when `me.HunterCleared`)
- Modify: `web/scene.ts` (`RunReport.HunterKill?: boolean`)
- Modify: `web/debrief.ts` (`haulRows`: add `("Hunter", "Destroyed in combat")` when `rep.HunterKill`, keeping file <= 300 lines)
- Modify: `web/sound.ts` (confirmation tone when `old.Hunter && !me.Hunter && me.HunterCleared`, keeping file <= 300 lines)

**Interfaces:**
- Consumes: `fieldRecord.HunterKill`, `pursuit.HunterCleared`, `Hunter.HP`, `Hunter.MaxHP`, `Hunter.Flank` (Task 1)
- Produces: Real Explore-tier return XP on `rep.HunterKill`, complete client rendering/HUD/debrief support for persistent Hunter & cleared state

- [ ] **Step 1: Write failing Real XP & console-jam-lockout tests in `real_rewards_test.go`**

- Add `TestHunterKillExploreXP`:
  - Profile with 2 prior `redline` clears (past intro rate), extracts with `Cores: 1, Bonus: 9, Kills: 1, HunterKill: true` -> asserts `rep.Breakdown.Extraction == 10 && rep.Breakdown.Contract == 10 && rep.Breakdown.Field == 5` (total `+25 XP`, vs `8 + 5` without `HunterKill` and `60` for `Jammed`).
  - Verify `Jammed: true` still takes precedence (`20 + 40 = 60`).
- Add `TestConsoleJamDisabledAfterHunterKill`:
  - Pilot with `Cores: 1` destroys Hunter (`HunterCleared = true`), moves to unused `relay_station` console -> `r.prompt(p)` does NOT contain `"jam hunter"` and completing console does NOT set `p.Jammed`.
- Update `TestRedlineConsoleRoute`:
  - Pilot avoids firing while walking to the roadside console (evading/tanking with Vanguard or dodging until reaching the console), holds `Use` to jam the active Hunter, then extracts -> asserts `p.Status == "banked" && p.Report.Jammed && p.Report.Breakdown.Contract == 40`.

- [ ] **Step 2: Run `real_rewards_test.go` to verify it fails**

Run: `go test -run "TestHunterKillExploreXP|TestConsoleJamDisabledAfterHunterKill|TestRedlineConsoleRoute|TestHunterConsole" .`
Expected: FAIL on `TestHunterKillExploreXP` (returns `4+4` instead of `10+10`) and `TestRedlineConsoleRoute`.

- [ ] **Step 3: Implement Real XP tier + client visuals, HUD, debrief, and sound**

- `real_rewards.go`: add `rep.HunterKill` to the `exploreXP, exploreXP` case in `returnXP` and to `fieldGain()`.
- `web/chase.ts`:
  - Update `Challenge`: `HunterCleared?: boolean;` and `Hunter: (Point & { Charge: number; Dive: number; Flank?: number; HP?: number; MaxHP?: number; Target: Point }) | null;`.
  - Add helper `hunterBar(c, x, y, hp, maxHp)` drawing a compact 34×4px dark-backed `#ff2d5b` bar at `y - 26`.
  - In `hunter(...)`: draw brighter solid lock-on line/ring when `h.Charge > 0 && h.Charge <= 9`, faint crimson trail aura when `h.Flank || h.Dive`, and call `hunterBar` when `h.MaxHP && h.MaxHP > 0`.
- `web/raid_status.ts`: in `coreWarning`, return `"HUNTER DESTROYED · NEXT CORE REARMS"` if `me.HunterCleared` (before `me.Jammed` / `me.Hunter` check, or right after `me.Jammed` since they are mutually exclusive).
- `web/scene.ts`: add `HunterKill?: boolean;` to `RunReport`.
- `web/debrief.ts`: in `haulRows`, if `rep.HunterKill`, `addRow(list, "Hunter", "Destroyed in combat");` (keep total lines <= 300).
- `web/sound.ts`: play a short confirmation chime (`tone(620, 980, 0.16)`) when `old.Hunter && !me.Hunter && me.HunterCleared` (keep total lines <= 300).

- [ ] **Step 4: Run Go tests, TypeScript check, Prettier, and ESLint**

Run: `gofmt -w real_rewards.go real_rewards_test.go && npx prettier --write web/chase.ts web/raid_status.ts web/scene.ts web/debrief.ts web/sound.ts && go test -run "TestHunter|TestRedline|TestJammed|TestRepeat|TestStructure" . && npm run typecheck && npm run lint`
Expected: PASS with zero ESLint warnings and zero TS/Go errors.

- [ ] **Step 5: Commit Task 2**

```bash
git add real_rewards.go real_rewards_test.go web/chase.ts web/raid_status.ts web/scene.ts web/debrief.ts web/sound.ts
git commit -m "feat(hunter): add Real explore-tier kill XP and client HP bar/HUD cues"
```

---

### Task 3: Stratified, Themed & Scarcer Real Sector Containers + Deep Guard Anchoring

**Files:**
- Create: `container_quota.go` (POI theme mapper, per-stratum container quotas, shuffled zone scans, primary/fallback spacing & cache clearance, native material guarantee)
- Modify: `container_spawn.go` (trim to core placement/keycard/validation helpers, update `containerMinCount = 12`, `containerMaxCount = 15`, `containerSpacing = 28.0`, `containerFallbackSpacing = 16.0`, `containerCacheClear = 10.0`, randomized `scanContainerSpot`)
- Modify: `container_loot.go` (tighter stack counts & quantities; `55%` server-rack schematic roll; `12%/20%` armory rare roll)
- Modify: `sector_world.go:50-65,235-251` (call `hookPopulateContainers` before `populateSectorEnemies` so deep containers are present when spawning underground guards)
- Modify: `sector_strata.go:165-196` (`spawnSectorDeepGuards` guards deep `w.containers` as well as deep `w.Caches`, respecting `spawnSafeRadius` and `nearDrone`)
- Test: `container_spawn_test.go`, `sector_world_test.go`

**Interfaces:**
- Consumes: `sectorDef`, `World.Chart`, `World.Entryways`, `World.Caches`, `rollContainerItems`, `sectorNativeLootIDs`, `makeLootPackItem`
- Produces:
  - `populateSectorContainers(w *World, rng *rand.Rand, sec sectorDef)` producing `12..15` containers spanning Surface POIs, Entryways, Stratum 2, Stratum 3, and Stratum 4
  - `poiContainerKind(siteID string, rng *rand.Rand) string`
  - `(*World).spawnSectorDeepGuards(rng *rand.Rand, sec sectorDef)` anchoring guards on both deep caches and deep containers

- [ ] **Step 1: Write failing Sector container scarcity, stratification, spacing, theming & deep-guard tests**

Update `container_spawn_test.go`:
- Update `TestSectorContainersPopulate`: assert `12 <= len(w.containers) <= 15` across all 7 sectors (and across seeds `1..5`).
- Add `checkStrataDistribution`: assert each Sector has `>= 2` surface containers (`Y < stratum2Y`), `>= 2` Stratum 2 containers (`stratum2Y <= Y < stratum3Y`), `>= 2` Stratum 3 containers (`stratum3Y <= Y < stratum4Y`), and `>= 1` Stratum 4 container (`Y >= stratum4Y`, `>= 2` in Ch 2+).
- Add `checkContainerSpacingAndThemes`: assert pairwise distance between all world containers is `>= 16.0` (and at least 75% of nearest-neighbor distances are `>= 24.0`), and verify `poiContainerKind` maps themed POIs (`sunken_armory` → `armory_case`, `signal_bunker`/`radar_array` → `server_rack`, `mycology_lab`/`timber_lodge` → `medical_pouch`, etc.).
- Add `TestDeepContainersHaveGuards`: verify that across all 7 Sectors, deep containers (`Y >= stratum2Y`) outside `spawnSafeRadius` have nearby underground guards (even when caches are scarce), while zero drones spawn within `spawnSafeRadius` of any start.

- [ ] **Step 2: Run Sector container tests to verify they fail**

Run: `go test -run "TestSectorContainersPopulate|TestDeepContainersHaveGuards|TestAllSevenSectorsGenerateAndValidate" .`
Expected: FAIL (`containers=18..24`, Stratum 3/4 containers == 0, spacing < 16).

- [ ] **Step 3: Implement `container_quota.go`, update `container_spawn.go`, `container_loot.go`, `sector_world.go`, and `sector_strata.go`**

- `container_quota.go`:
  - `poiContainerKind(siteID string, rng *rand.Rand) string`: exact theme mapping from spec Section 2.1.
  - `populateSectorContainers(w *World, rng *rand.Rand, sec sectorDef)`:
    - Roll `target := containerMinCount + rng.IntN(containerMaxCount-containerMinCount+1)` (`12..15`).
    - Allocate quotas:
      1. Ch 2+ locked `vault_safe` (`1`).
      2. Surface themed POIs: `3` (or `4` when `target >= 14`), iterating shuffled POIs across distinct zones first.
      3. Entryways: `2` from shuffled `w.Entryways`.
      4. Stratum 2 (`stratum2Y+25..stratum3Y-12`): `2` (or `3` when `target >= 13`) across shuffled zones.
      5. Stratum 3 (`stratum3Y+25..stratum4Y-12`): `2` (or `3` when `target == 15`) across shuffled zones (`ore_seam`, `armory_case`, `server_rack`, `medical_pouch`, `toolbox`).
      6. Stratum 4 (`stratum4Y+25..w.H-12`): `2` across shuffled zones (`ore_seam`, `armory_case`, `server_rack`).
    - Top-up helper if any band fell short of `containerMinCount` using fallback spacing `16.0`, cycling through deep/surface bands so `12 <= len(w.containers) <= target`.
    - Run `ensureNativeSectorMaterial(w, rng, sec)` (if no unlocked container holds a native sector material, inject one into a `toolbox`/`ore_seam`).
    - Keep Ch 2+ `forceFallbackVaultSafe` + `ensureVaultKeycard` guarantees.
- `container_spawn.go`:
  - Update `scanContainerSpot(rng *rand.Rand, minX, maxX, minY, maxY, stepX int, spacing, cacheClear float64) (Point, bool)` to start at a random X offset inside `[loX, hiX]` and wrap around once, enforcing `validContainerSpot(pt, spacing, cacheClear)` (checks solid floor, open air, `!wet`, `!quietRoad`, `>= containerStartClear` from starts, `>= spacing` from containers, `>= cacheClear` from non-starter caches).
- `container_loot.go`:
  - Update `rollToolboxItems` (`1..2` stacks, qty `1..2`), `rollMedicalItems` (`1..2` stacks, qty `1` + `25%` chance of `2`), `rollAmmoItems` (`1` stack of `1..2`), `rollArmoryItems` (`1` ammo stack qty `1` + `12%/20%` rare schematic/weapon), `rollServerRackItems` (`1` copper qty `1..2`, `55%` schematic/drive, `30%` Ch 2+ keycard), `rollOreSeamItems` (`1..2` stacks of `1..2`), `rollVaultSafeItems` (relic + schematic/drive + `1..2` deep material).
- `sector_world.go`:
  - Move `hookPopulateContainers(&w, rand.New(rand.NewPCG(seed, containerStream)), sec)` into `finishSectorWorld` right before `w.populateSectorEnemies(rng, sec)` (after `w.sediment()`, `w.realHazards()`, and `w.placeSectorCores()`, so `w.wet` and `w.Caches` are ready!).
- `sector_strata.go`:
  - In `spawnSectorDeepGuards`, loop over both deep `w.Caches` (`c.Y >= stratum2Y`) and deep `w.containers` (`c.Y >= stratum2Y`), skipping points inside `w.nearSpawn` or `w.nearDrone(pt, 54)`.

- [ ] **Step 4: Run Sector container, validation & AST tests**

Run: `gofmt -w container_quota.go container_spawn.go container_loot.go sector_world.go sector_strata.go container_spawn_test.go && go test -run "TestSectorContainers|TestDeepContainers|TestAllSevenSectors|TestContainers|TestStructure" .`
Expected: PASS across all 7 Sectors, container interaction tests, and AST limits.

- [ ] **Step 5: Commit Task 3**

```bash
git add container_quota.go container_spawn.go container_loot.go sector_world.go sector_strata.go container_spawn_test.go
git commit -m "feat(loot): stratified themed scarce containers and deep guard anchoring"
```

---

### Task 4: World Cache & Ore Scarcity Across Sectors & Fast/Legacy Frontier + Docs & Full Verification

**Files:**
- Modify: `real_loot.go` (tighten `keepRealWeapon`: surface `2/3/4%`, buried/cave `6/10/13%`, deep vault `14/18/22%`, sealed vault `34%`)
- Modify: `sector_pois.go` (legacy `machine_depot`/`research_bunker` always keep site cache; other legacy POIs 50% cache roll; Fallout POIs 45% cache roll, 40% ore roll)
- Modify: `sector_strata.go` (Stratum 2 caches in 3 shuffled zones + 1–2 tunnel ores/zone; Stratum 3 lake caches in 4 zones + 1 hall ore; Stratum 4 mineral caches in 4 zones with 1–2 ore + 1 cache per Vault Alloy chamber)
- Modify: `sector_world.go` (surface vein stride `165..225` instead of `110..155`)
- Modify: `world.go` (`finish` ore-to-cache stride `14 → 26`; `base` in `!w.Compact` drops duplicate 2nd weapon cache and 2nd ore while keeping `w.Compact` Vault Run unchanged; `placeDistrictExtras` places 1 buried cache per district at `i == 1`)
- Modify: `world_shapes.go` (`addVein`: 1 nugget default + 35% chance of 2nd nugget)
- Modify: `caves.go` (`maxCabinsPerDistrict = 1`; halve `OrePerWorm` cap `max(1, wc.OrePerWorm/2)`)
- Modify: `underground_explore.go` (lake caches on `idx%2 == 0`; 1 buried mineral cache per district with 1–2 ore; 1 vault cache per Ancient Deep Vault; 1 ore per spring & 1 per vaulted hall; add `placeSectorLakeCache` boolean param or clean helper so Sector Stratum 3 and Legacy Frontier stay cohesive and <= 295 lines)
- Modify: `real_loot_test.go`, `sector_world_test.go` (add scarcity ceiling assertions for Sector caches/ore and Fast Frontier caches/ore)
- Modify: `DESIGN.md` (document new Hunter rules, Option B no-respawn, Explore-tier kill XP, and new container/cache scarcity & stratum distribution)

**Interfaces:**
- Consumes: `populateSectorContainers` (Task 3), `world.go`/`sector_world.go` generation pipelines
- Produces: Scarcer, evenly distributed world caches & ore across Real Sectors, Legacy Real Frontier, and Fast Frontier; updated `DESIGN.md`

- [ ] **Step 1: Write failing scarcity & distribution invariant tests**

Add assertions in `sector_world_test.go` and `real_loot_test.go`:
- `TestSectorWorldLootScarcity` (`sector_world_test.go`): across all 7 Sectors (seeds `1..5`), assert non-starter `w.Caches <= 26` (down from ~36–40), `len(w.Ore) <= 52` (down from ~75+), `w.Caches` includes at least 1 buried Recorder, at least 1 Stratum 4 deep cache, and all 10 starter salvage crates intact.
- `TestFastFrontierLootScarcity` (`real_loot_test.go`): across seeds `1..6` of 6-district Fast Frontier (`generate(seed)`), assert `len(w.Caches) <= 55` (down from ~75–90), `len(w.Ore) <= 175` (down from ~250+), buried caches `>= 4`, and Vault Run (`landscape(seed, true)`) still retains `>= 2` central weapons.

- [ ] **Step 2: Run scarcity tests to verify they fail**

Run: `go test -run "TestSectorWorldLootScarcity|TestFastFrontierLootScarcity" .`
Expected: FAIL (current counts exceed new scarcity ceilings).

- [ ] **Step 3: Implement cache & ore scarcity across `real_loot.go`, `sector_pois.go`, `sector_strata.go`, `sector_world.go`, `world.go`, `world_shapes.go`, `caves.go`, and `underground_explore.go`**

Apply the exact spec values from Sections 2.2 & 2.3:
- `real_loot.go`: update `keepRealWeapon` odds (`2/3/4`, `6/10/13`, `14/18/22`, `34`).
- `sector_pois.go`: in `placeLegacySectorPOI`, always call `w.landmarkSupply` for `machine_depot`/`research_bunker`, otherwise 50% (`rng.IntN(2) == 0`); in `placeFalloutSectorPOI`, append cache on `rng.IntN(100) < 45` and ore on `rng.IntN(100) < 40`.
- `sector_strata.go`: shuffle zone indices for Stratum 2 caches (pick first 3), place 1–2 tunnel ores per zone, pass `withCache` flag for Stratum 3 lakes (4 shuffled zones) and Stratum 4 mineral caches (4 shuffled zones), and emit 1 primary vault cache per Vault Alloy chamber.
- `sector_world.go`: update `placeSectorSurfaceDetails` stride to `165 + rng.IntN(60)`.
- `world.go`: `finish` stride `26`; `base` drops duplicate `i == 2` cache & `i == 1` ore when `!w.Compact`; `placeDistrictExtras` buries cache on `i == 1` only.
- `world_shapes.go`: `addVein` adds 2nd nugget only on `rng.IntN(100) < 35`.
- `caves.go`: `maxCabinsPerDistrict = 1`; cap worm ores at `max(1, wc.OrePerWorm/2)`.
- `underground_explore.go`:
  - `carveVaultedHall`: 1 edge ore (`cx-rx-1`).
  - `exploreUpperSprings`: 1 spring ore (`cx-13`).
  - `carveSubterraneanLake(st, cx, floor, withCache bool)`: only append lake cache when `withCache` (`idx%2 == 0` in Legacy/Fast, 4 shuffled zones in Sectors).
  - `exploreAbyssalCore`: place 1 buried mineral cache (`c1x-30, c1y+2`) with 2 adjacent ores (`{-2,0}`, `{2,0}`) instead of 2 caches with 3 ores each.
  - `placeAncientDeepVault`: append only the primary vault cache (keep weapon/legendary + parts + amber; drop duplicate second amber cache).

- [ ] **Step 4: Update `DESIGN.md`, format, and run full `npm run check`**

- Update `DESIGN.md` sections covering:
  - Hunter pursuit (80–160 HP, persistent HP & flank reposition, telegraphed LOS bolt, Downed hold, Option B no-respawn until new Core, Explore-tier Real kill XP vs Full-tier console jam).
  - Real Sector container counts (`12–15`), stratum quotas, POI theming, spacing, and cache/ore scarcity across Real and Fast.
- Run formatting and full verification:
  - `gofmt -w real_loot.go sector_pois.go sector_strata.go sector_world.go world.go world_shapes.go caves.go underground_explore.go real_loot_test.go sector_world_test.go`
  - `npm run check` (strict TypeScript, Vite build, ESLint 0 warnings, Go vet, all Go tests including `TestFrontierSurvey`, `TestContentParity`, `TestStructure`, and Playwright two-browser integration test).
- Expected: PASS with 0 errors and 0 warnings.

- [ ] **Step 5: Commit Task 4, rebuild & restart local game, and push to GitHub**

```bash
git add real_loot.go sector_pois.go sector_strata.go sector_world.go world.go world_shapes.go caves.go underground_explore.go real_loot_test.go sector_world_test.go DESIGN.md docs/superpowers/specs/2027-01-02-hunter-and-loot-rebalance-design.md docs/superpowers/plans/2027-01-02-hunter-and-loot-rebalance.md
git commit -m "feat(loot): tighten cache and ore scarcity across sectors and frontier"
```
Then rebuild `rift.exe` (and `web/dist/sim.wasm` via build scripts), restart any running local game process cleanly, and push commits to GitHub per `AGENTS.md`.
