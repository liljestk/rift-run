# Map Boss ("Leviathan") & Effort-Based Rewards Design

Date: 2026-12-16
Status: Draft (awaiting user approval)

## Intent and Why

Give every raid in both **Frontier** and **Vault Run** a dramatic, map-wide centerpiece encounter: one huge island-destroying boss that demands multiple pilots to bring down, pays out fair effort-based rewards to everyone who contributed, and preserves Rift Run's extraction and betrayal tension afterward so pilots can still turn on each other for the haul before reaching an exit gate.

## Goals

- Spawn exactly **one** massive boss (`leviathan`) per map on world generation (Frontier and Vault Run).
- Make the boss genuinely capable of **destroying islands** (carving large craters, shearing shelves, and triggering terrain collapse/fracture via existing `crater`/`fracture`/`eject`).
- Tune HP, size, and multi-phase attack patterns so taking it down encourages 2–4 pilots cooperating rather than trivial solo farming.
- Track per-pilot damage dealt to the boss and distribute **effort-based rewards** fairly on death directly into each qualifying contributor's un-extracted raid haul (amber cargo, Core(s), and high-tier weapon/armor — with overflow dropping at their feet), plus a contested physical wreck jackpot on the ground.
- Ensure every distributed reward remains un-extracted raid loot that drops on death (`r.drop`) and triggers Core glow/hunter pursuit, keeping post-kill PvP betrayal high-stakes.
- Provide a map-wide boss beacon/edge pointer so pilots can locate and converge on the boss, plus a clear boss health bar when engaged/nearby and an unmistakable multi-part visual silhouette.

## Non-Goals

- Adding new weapon families, shop items, or lobby UI tabs (rewards draw from the existing Rare/Epic/Legendary weapon catalog and top armor shop grades).
- Respawning the boss after it is killed within the same raid.
- Creating a PvP-free "safe zone" around the boss.
- Changing existing extraction, armor durability, or spectating rules.

## Anti-Goals

- Boss getting permanently stuck in craters or falling out of the world after destroying terrain.
- Freeloaders who dealt 0 damage swooping in to claim the entire effort payout.
- Instant-to-bank rewards that remove extraction risk and betrayal tension.
- Violating `CODING_STANDARDS.md` limits (max 300 lines/file, 60 lines/function, complexity 15, nesting 4).

## Constraints

- Gameplay, damage tracking, terrain destruction, and loot distribution are strictly server-authoritative in Go (`30 Hz`).
- Frontier (`12,800 × 450`, 4 min) spawns pilots sequentially from `Starts[0]`, `Starts[1]`, etc. (640 tiles per district); Vault Run (`360 × 170`, 90 s) spawns pilots on opposing edges (`X ≈ 34`, `X ≈ 326`) around the central base (`X = 180`).
- Snapshot payloads remain bounded (`160 × 90` view crop plus lightweight global boss beacon metadata).
- Existing `Drone`, `Shot`, `Blast`, `Cache`, and `Pilot` contracts stay backward-compatible; `DESIGN.md` must be updated on completion.

## Approaches Considered

1. **Approach 1 — Hovering Siege Leviathan + Direct-to-Haul Effort Shares (Chosen)**
   - Massive hovering dreadnought with cratering siege salvos, sweeping excavation laser/beam, and seismic shockwave slams. Hovering prevents terrain-collapse softlocks.
   - Effort-scaled loot is awarded straight into qualifying contributors' un-extracted raid haul (amber, Core, high-tier gear, overflow at feet) plus a contested central wreck jackpot cache.
   - *Why chosen:* Freely destroys entire islands without getting stuck, protects contributors from freeloaders, and keeps 100% of rewards stealable in PvP before extraction.

2. **Approach 2 — Grounded Siege Mech + Timed-Priority Physical Loot Shower**
   - Giant ground walker/leaper anchored to a central island; drops physical caches with temporary per-pilot pickup locks.
   - *Trade-off:* High risk of falling into deep craters or map bottom once islands shatter; timed pickup locks add UI/UX friction.

3. **Approach 3 — Hovering Leviathan + Split Banked/Physical Payout**
   - Same hovering boss, but effort-based amber goes straight to profile bank while only gear/Cores drop physically.
   - *Trade-off:* Reduces extraction and betrayal stakes since the amber cannot be stolen.

## Detailed Design

### 1. Boss Archetype & Spawning (`boss.go`, `enemy_specs.go`, `enemy_spawn.go`)

- Add `"leviathan"` to `enemySpecs`:
  - `HP`: **1400** on Frontier, **750** on Vault Run (applied at spawn based on `w.Compact`).
  - `Radius`: `6.2` tiles, `Scale`: `3.8`, `Mass`: `24.0` (heavy knockback resistance).
  - `SightRange`: `95`, `AttackRange`: `72`, `MinRange`: `18`.
  - `Speed`: `0.14`, `Accel`: `0.016`, `LeadFactor`: `0.78`, `MemoryTicks`: `240`, `AlertRadius`: `55`.
- **Spawn placement (deterministic from world seed):**
  - **Frontier:** Spawn 1 `leviathan` hovering above district 1's base (`X ≈ spawnX + district + 285 = 985`, `Y = spawnY - 28`, or seeded between district 1 and 2 bases) so 2–4 pilots spawning in districts 0..3 can converge within 15–30 seconds via the map-wide boss beacon.
  - **Vault Run:** Spawn 1 `leviathan` hovering above the central base (`X = 180`, `Y = 54`).
  - Never spawns inside solid rock; clears a small air pocket if needed.

### 2. Multi-Phase Island-Destroying Combat (`boss.go`, `shots.go`, `blasts.go`)

The Leviathan hovers with gentle bobbing, cruises toward active threats (maintaining altitude above open pits and steering around obstacles with multi-point clearance — **no** passive body-contact carving, so pilots cannot kite it into spawn shelters), and cycles through three destructive attacks. On Frontier it is **leashed within 220 tiles** of its home sky-arena (and stays outside `spawnSafeRadius` of pilot spawns), returning to patrol if targets flee past the leash; Vault Run's 360-tile arena is naturally within range. Below **50% HP**, it enters **Enraged Phase 2** (faster cooldowns, larger salvo, glowing crimson core).

1. **Siege Barrage (Island-Breaker Mortars):**
   - Telegraphed windup (`State: "windup"`, `Lock` aimed at target/island).
   - Fires a fan of **3 heavy cratering siege shells** (5 in Phase 2) with gravity (`0.055`), `blast: 7` (Phase 2: `blast: 9`), `damage: 24`, style `"siege"`.
   - On impact, triggers `crater(pos, blast)` + `fracture` + `eject` + `blastGates`, ripping massive chunks out of islands and collapsing floating shelves/bases.
2. **Excavation Beam Sweep:**
   - Telegraphed lock line (`State: "beam"` or `"windup"` -> `"fire"`), then fires a rapid burst of 5–7 piercing high-velocity energy bolts (`blast: 4`, `damage: 16`, style `"beam"`) sweeping across the target's ledge/island to slice supports cleanly in half.
3. **Seismic Shockwave Slam (Close-Range Anti-Grapple):**
   - When pilots get within `16` tiles, winds up and unleashes a radial blast (`radius: 10`, `damage: 22`, strong outward knockback + `crater` on nearby rock below it), punishing reckless point-blank grappling and shattering nearby footholds.

*Hostile shot blast support:* Extend hostile shot impact in `shots.go` so hostile shots with `blast > 0` invoke `crater(s.Point, s.blast)` and radial hostile splash (already partially supported for `"mortar"`; ensure large `blast` radii like 7–9 cleanly fracture islands and emit `Blast` flashes).

### 3. Per-Pilot Damage Tracking & Effort-Based Loot Distribution (`boss_rewards.go`)

- **Contribution tracking:**
  - `Raid` tracks `bossDamage map[string]int` (keyed by pilot ID) whenever a live pilot damages a `"leviathan"` via pulse, projectile, or blast splash.
  - Only damage dealt to `"leviathan"` counts (capped per hit to actual HP removed so overkill doesn't skew shares).
  - When a pilot dies or disconnects before the boss dies, their recorded damage stays in the denominator or is pruned? **Decision (builder call):** Prune disconnected/dead pilots from payout eligibility (only `Status == "live"` pilots at boss death receive direct-to-haul shares; dead/disconnected pilots' shares redistribute proportionally among surviving contributors so loot is never wasted).
- **Qualification & Effort Share:**
  - Let `total` be the sum of `bossDamage` across all surviving (`Status == "live"`) contributors.
  - A surviving pilot qualifies if they dealt at least **5% of `total`** (minimum 1 damage; guarantees a solo killer gets 100%, and every real helper in a 2–6 pilot fight qualifies while 0-damage bystanders get nothing).
  - For each qualifying pilot `p`, compute `share = float64(dmg) / float64(qualifyingTotal)`.
- **Payout Pool (scaled by map mode, distributed by `share`):**
  - **Amber Cargo Pool:** Frontier = `36` bonus amber total (Vault Run = `24` bonus amber total), distributed as `max(2, round(pool * share))` added directly to `p.Cargo`.
  - **Cores (consistent with `takeCores`):** Every qualifying contributor receives **1 Core** (`p.Cores++` and `p.Cargo += coreValue` (+5 amber), triggering violet Core glow, hunter pursuit, and rival carrier pings). The top contributor (including a solo killer) or any pilot with `share >= 0.40` receives **+1 bonus Core** (2 total, +10 amber to `p.Cargo`). Because the amber value is in `p.Cargo`, turning on a contributor and killing them drops their full amber haul via `r.drop`.
  - **Gear & Armor Share:** Every qualifying contributor receives a rolled weapon from the world's arsenal (`share >= 0.35` or highest contributor -> **Legendary**; `>= 0.20` -> **Epic**; else -> **Rare**), added to `p.Bag` (incrementing `p.Finds++`) or dropped at their feet as a weapon `Cache` if their 8-slot pack is full. Additionally, if any qualifying contributor has an empty armor slot (`p.Armor[slot] == 0`), a high-grade armor `Cache` (Grade 4–5 for top contributor, Grade 3–4 for others) drops at their feet.
  - **Contested Central Wreck Jackpot (Physical Ground Loot):**
    - At the Leviathan's death position, spawn a dramatic physical wreck burst: **1 guaranteed Legendary weapon cache**, **1 Grade-5 armor cache**, **1 Core**, and **6 loose Amber ore** scattered around the blast site.
    - Even after effort shares are handed out, pilots still have a reason to fight over the wreck — or immediately hunt down the violet-glowing contributors carrying their boss shares before they reach an extraction gate!
  - **Kill Credit & Contracts:** All qualifying contributors receive `Kills++` and dash refresh (`p.dash = 0`).

### 4. Map-Wide Visibility, Snapshot & Client Rendering (`snapshot.go`, `web/boss.ts`, `web/markers.ts`, `web/scene.ts`)

- **Snapshot (`frame`):**
  - Add lightweight `Boss *BossHUD` (nil if boss is dead) to `frame`:
    - `Point` (`X, Y`), `HP`, `MaxHP`, `Phase` (1 or 2), `State`.
  - Keep `visibleDrones` culling slightly wider for `"leviathan"` (`+12` tile margin so the huge sprite never pops in/out at screen edges).
- **Map-Wide Beacon (`web/markers.ts`):**
  - When `frame.Boss` is present and off-screen, render a distinct crimson-gold **Boss Edge Pointer** (skull/diamond emblem + distance in meters/tiles) at the viewport edge so pilots across Frontier or Vault Run can find and converge on it.
- **Boss Health Bar (`web/boss.ts` / overlay):**
  - When `frame.Boss` is within `140` tiles of the camera focus (or visible on screen), render a sleek top-center boss health bar (`LEVIATHAN`, HP fill, Phase 2 crimson pulse, and your current damage share indicator if desired — kept minimal/clean).
- **Visual Silhouette (`web/boss.ts`, dispatched from `web/enemies.ts`):**
  - Draw a towering, multi-part hovering dreadnought (~6× normal enemy size): heavy armored dorsal carapace, twin thruster nacelles with downward plasma plumes, articulated siege mortar pods, a central pulsing violet/crimson energy core (cracks and flares in Phase 2), and telegraphing aim/beam charge rings.
- **Audio & Camera Shake:**
  - Reuse existing explosion/rumble audio and camera shake (amplified for large boss blasts `radius >= 7` and boss death detonation).

### 5. What's Left to the Builder

- Exact polygon/canvas coordinates and animation curves for the Leviathan sprite in `web/boss.ts`.
- Exact tick timings for attack cadence and windup telegraph frames (within the design's Phase 1 / Phase 2 intent).
- Helper decomposition across `boss.go`, `boss_rewards.go`, and `web/boss.ts` to stay well under `CODING_STANDARDS.md` file/function/complexity caps.
- Exact test cases in `boss_test.go` (spawning, island destruction/cratering, multi-pilot effort share math, freeloader exclusion, dead/disconnected contributor handling, bag-overflow drop, wreck jackpot, snapshot `Boss` field).
