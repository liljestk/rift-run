# Frostline Complete Release Candidate (M6–M10) Design

Date: 2027-01-01
Target: Rift Run · Frostline (`Go 1.27` native server + WASM P2P host, `TypeScript 6` / `Vite 8` / Three.js + Canvas 2D client)
Supersedes/Unifies: Remaining Frostline RC scope across Specs [06-combat.md](rift-run/06-combat.md), [07-itemization.md](rift-run/07-itemization.md), [08-economy.md](rift-run/08-economy.md), [09-progression.md](rift-run/09-progression.md), [10-player-experience.md](rift-run/10-player-experience.md), [12-quality.md](rift-run/12-quality.md), and [19-player-journey.md](rift-run/19-player-journey.md) under the shipped Specs 14–20 architecture.

## Intent & Why

Bring Frostline to a complete, cohesive Release Candidate (M11 playtest gate) before human playtesting and before expanding into post-Frostline regions (M12–M15) or public server hardening (M16). All core traversal, persistence, tiers, hourly Fast cases, elements, tactical depth, and gamepad systems already ship; this release closes the remaining combat, itemization, progression, UI/accessibility, and browser-verification gaps in one cleanly swarmable delivery.

## Goals

- **Combat & world life (M9):** Budgeted encounter director (96-hostile Frontier cap), 3 seeded dynamic events (crashed supply transport, exposed underground vault, escaped elite machine), 2 tactical support enemies (*Shield Carrier* and *Repair Drone*), and 4 informal alliance quick pings (*Friendly*, *Danger*, *Help*, *Extract*).
- **Frostline guardian (M9):** Generalized guardian framework with *The Warden* guarding Frostline Frontier's `machine_depot` (solo 900 HP with +40%/pilot scaling up to 4, Phase 1 leg weak points & bursts/stomps, Phase 2 breaches/barrages/reactor weak point) while preserving *Leviathan* in Vault Run.
- **Equipment, gadgets & economy QoL (M6–M7):** 3 active consumable utilities on `G` (*Medical Injector*, *Survey Pulse*, *Remote Charge*) independent of the Traversal Rope/Grappling Hook slot; 3 source-specific Named Legendary weapons (*Last Avalanche*, *Landlord*, *Dinner Bell*); Workshop/Loadout gear & duplicate resale, favorites, and 3 saved Real loadouts.
- **Real character progression (M8):** 3 Real skill trees (*Excavator*, *Ranger*, *Enforcer* — 9 initial nodes × 3 ranks, 1 point/level from Real level 3–10 → 8 points max, free respec), authoritatively frozen at Real deployment and excluded from Fast contests.
- **Player experience & verification (M10 / Spec 19):** Authoritative *Journal* tab (weapons, enemies, landmarks, dynamic events, records), *Settings* dialog (SFX/ambient volume, camera shake, reduced flashes, gore level, `prefers-reduced-motion`), M5 polish (*Something Below* authored buried recorder + depot collapse cutter credit), full touch & gamepad parity, and Playwright E2E coverage including reconnect and failed-save UI recovery.

## Non-Goals

- Post-Frostline regions (Hollow Reach → The Rift), levels 11–50, regional promotion missions, Deep Frontier Rift Ranks I–V, Relic rarity, 3-stage Operations, and server-wide Community Projects (deferred to M12–M15 after Frostline playtesting).
- Public server hardening: authenticated user accounts, independent room workers, rate limiting, and production backup/migration rules replacing `AGENTS.md` dev-only rules (deferred to M16).
- Spec 10's animated Haven settlement lobby backdrop and 3 separate Fast introductory tutorial missions (explicitly superseded by Spec 19's pale-blue lobby styling and Real Foothills Salvage first-run path).
- Live player-to-player in-raid item trade UI (item transfers remain drop-on-loss custody only).
- Offline P2P writing to SQLite or unlocking persistent Real progression (per Spec 00 invariant).
- Custom gamepad button-remapping UI, local split-screen, or virtual keyboards.

## Anti-Goals

- **No Fast contest pay-to-win:** Real skill trees never apply in Fast mode; Fast hourly prize rooms remain equal-footing.
- **No amber minting or duplication:** Every sell price is strictly lower than Workshop craft and supply-shop prices; loaner/starter items (`0`, `1`, `handgunID`) cannot be sold; saved loadouts never auto-purchase missing items; duplicate Workshop/loadout requests replay idempotently via `work_orders`.
- **No `TestContentParity` or save breakage:** Existing `tools[:340]` (`0..339`), `armorShop`, and the original 12 enemy specs remain numerically identical; existing SQLite schema v5 profiles upgrade seamlessly to schema v6 without losing balances, inventory, Fast XP, or campaign stage.
- **No Foothills beginner regression:** Quiet starting roads (`quietRoad`) and `TestTierRoutes` 30,000-route traversal safety stay 100% intact; *The Warden* never spawns in Foothills or Mines; dynamic events never spawn inside quiet starting roads or break last-exit protection.
- **No monolithic files or silent regressions:** Every Go and TS file strictly obeys `CODING_STANDARDS.md` (<= 300 lines, target <= 260; <= 60 lines/fn; complexity <= 15; nesting <= 4; <= 160 chars/line; zero ESLint warnings).

## Constraints

- **Go authoritative simulation:** All combat, weak points, shield absorption, healing, gadgets, named weapon effects, skill modifiers, events, signals, journal updates, and inventory mutations execute in Go (compiled to both native server and `sim.wasm` with `!js` build tags isolating SQLite).
- **Comparable `Profile` & `profileView`:** `Profile`, `career`, and `profileView` MUST remain Go-comparable (fixed-size arrays and value structs only, zero slices or maps) so `current != expected` in `expedition.go` and `f.profile != view` in `protocol.go` stay exact and allocation-free.
- **Additive Protocol v2:** Keep `protocolVersion = 2`. All new fields on `catalogMessage`, `profileView`, `frame`, `Pilot`, `Drone`, `BossHUD`, and `Input` are additive (`omitempty` where transient) with bounded command byte caps in `commands.go`.
- **Existing tight file caps:** `enemy_ground.go` (298), `world.go` (292), `enemies.go` (290), `raid.go` (283), `gates.go` (282), `enemy_rig.ts` (300), `marker_icons.ts` (297), `gamepad.ts` (297), `gamepad_nav.ts` (294), `client.ts` (294), `gore.ts` (292), `gamepad_map.ts` (290), `markers.ts` (287). New logic MUST live in new cohesive files with 1–3 line hook calls in existing files (extracting tiny helpers where any touched file would exceed 295 lines).
- **Bounded entities & simulation budgets:** Keep 30 Hz fixed tick, max 96 ordinary active hostiles per Frontier room, 360 active shots, 100 blasts, 96 chunks, 1,400 sediment cells/tick, 1,800 matter updates/tick, and existing client particle/gore caps.
- **Touch & Gamepad parity:** All new lobby tabs/controls work via keyboard, mouse, touch (>= 44 CSS px targets), and W3C Gamepad spatial focus (`gamepad_nav.ts`).

## Approaches Considered

1. **Approach 1 — Shared-Contract Spine + 6 Parallel Swarm Work Packages (Chosen)**
   - Run one short sequential **Wave 0** to lock shared Go/TS data types, SQLite schema v6, protocol v2 additive fields, `content/enemies.json` additions, Named Legendary IDs (`343–345`), and `web/index.html` tab/dialog mounts. Then fan out **Wave 1** across 6 parallel swarm workers with strictly disjoint file ownership (WP1 Combat/Director/Events/Support/Signals, WP2 Guardian/Warden, WP3 Utilities/Named Gear/Inventory QoL, WP4 Real Skill Trees, WP5 Journal/Settings/M5 Polish, WP6 Touch/Gamepad Parity & E2E Hardening), followed by **Wave 2** integration, docs, and full verification.
   - **Why chosen:** Eliminates merge collisions on `profile_types.go`, `commands.go`, `protocol.go`, `snapshot.go`, `content/enemies.json`, and `web/index.html`, maximizes safe parallel swarm throughput, and naturally enforces the 300-line file cap.
2. **Approach 2 — Serial Vertical Slices (M6/7 → M8 → M9 → M10)**
   - Build and merge one milestone at a time end-to-end.
   - **Why rejected:** Zero cross-branch coordination overhead, but mostly sequential and leaves swarm capacity idle.
3. **Approach 3 — Two Coarse Parallel Streams (Simulation vs. Meta/UI)**
   - Split into two large branches deferring shared wiring until merge.
   - **Why rejected:** Large PRs increase complexity/line-limit risk and collide heavily on `raid.go`, `protocol.go`, `commands.go`, `client.ts`, and `index.html`.

---

## Architecture & Subsystem Specifications

### Wave 0 — Shared-Contract Spine (Sequential Prerequisite)

Locks all cross-package data structures, IDs, protocol messages, and mount points before Wave 1 branches fork.

#### 1. Catalog & Parity (`arsenal.go`, `inventory.go`, `research.go`, `content.go`, `content/enemies.json`, `content_test.go`)
- **Named Legendary IDs:** Append 3 items immediately after `lanceCopy` (`342`), expanding `storageSize` from `343` to `346`:
  - `lastAvalancheID = 343` (*Last Avalanche*, `Kind: "meteor"`, `Grade: "Legendary"`, `Color: "#ffad42"`, `Effect: "avalanche"`)
  - `landlordID = 344` (*Landlord*, `Kind: "rocket"`, `Grade: "Legendary"`, `Color: "#ffad42"`, `Effect: "demolish"`)
  - `dinnerBellID = 345` (*Dinner Bell*, `Kind: "chicken"`, `Grade: "Legendary"`, `Color: "#ffad42"`, `Effect: "feast"`)
  - `tools[:inventorySize]` (`0..339`) and `armorShop` remain untouched. `fastLoaners()` stays bounded by `< inventorySize`, so Named Legendaries are discovered in-raid in Fast (never free lobby loaners) and storable/deployable from stash in Real.
- **New enemy entries in `content/enemies.json`:** Append `shield_carrier`, `repair_drone`, and `warden` alongside the original 12 entries. Update `validateEnemies` in `content.go` to require all 15 IDs. Update `content.go:validate()` so `c.Guardian` accepts `"warden"` (setting `frostline.json` `guardian: "warden"` while Vault Run explicitly spawns `"leviathan"`).
- **`TestContentParity` (`content_test.go`):** Pin the SHA-256 hash of `tools[:inventorySize]`, `armorShop`, and the original 12 base enemy keys (`mite`, `scout`, `leaper`, `walker`, `digger`, `sentry`, `striker`, `sniper`, `turret`, `colossus`, `drifter`, `leviathan`) in fixed order so legacy tuning stays cryptographically locked while allowing the 3 new enemy entries and 3 appended Named Legendaries.
- **Workshop projects (`research.go`):** Append 3 utility projects after `hookProject` (`projects = hookProject + 4`, i.e., `29` projects total; existing saved `[26]bool` arrays zero-fill cleanly on Go JSON unmarshal):
  - `med_injector` (project 26, Lv 1, 1 Core) → recipe `"g1"` (`Kind: "gadget"`, `Item: 1`, `Amber: 4`, `Scrap: 1`)
  - `survey_pulse` (project 27, Lv 2, 1 Core) → recipe `"g2"` (`Kind: "gadget"`, `Item: 2`, `Amber: 5`, `Scrap: 1`, `Circuits: 1`)
  - `remote_charge` (project 28, Lv 3, 1 Core) → recipe `"g3"` (`Kind: "gadget"`, `Item: 3`, `Amber: 6`, `Scrap: 2`, `Circuits: 1`)
  - Named Legendaries (`343–345`) are **not** Workshop-craftable; in Real, `career.eligible(weaponKey(id))` for `id >= namedStart` checks `c.level() >= maxLevel` (level 10 Legendary floor) with no Core research gate.

#### 2. Comparable Profile & SQLite Schema v6 (`profile_types.go`, `ledger.go`, `expedition.go`, `custody.go`, `transfer.go`)
- Bump `schemaVersion` from `5` to `6` in `ledger.go`. Existing v5 JSON rows unmarshal directly into v6 structs (Go zero-fills trailing `[346]int` stash entries, trailing `[29]bool` research entries, and new struct fields).
- Extend `career` (all fixed-size comparable types):
  ```go
  const (
      skillCount   = 9
      gadgetSlots  = 3
      loadoutSlots = 3
      namedStart   = pulseCopy + 2 // 343
      storageSize  = namedStart + 3 // 346
  )

  type savedKit struct {
      Name    string
      Gear    int
      Armor   outfit
      Suit    int
      Grapple bool
      Gadget  int
  }

  type journalRecord struct {
      Enemies     uint32      // bitmask of defeated enemy IDs (0..14)
      Landmarks   uint32      // bitmask of visited/completed landmark IDs (0..5)
      Events      uint32      // bitmask of encountered dynamic events (0..2)
      WeaponsSeen [12]uint32  // 384-bit mask covering weapon IDs 0..345
      BestAmber   int
      BestKills   int
      BossKills   int
  }
  ```
  Added fields on `career`:
  - `Skills [skillCount]uint8`
  - `Gadgets [gadgetSlots]int`
  - `Favorites [storageSize]bool`
  - `ArmorFav [armorSlots * armorGrades]bool`
  - `Loadouts [loadoutSlots]savedKit`
  - `Journal journalRecord`
- **Reservation & Custody (`expedition.go`, `custody.go`, `transfer.go`):**
  - Add `Gadget int` (`0..3`) to `reservation`. Checkout verifies `p.Career.eligible(gadgetKey(id)) && p.Career.Gadgets[id-1] > 0`, decrements `Gadgets[id-1]`, and refunds on interrupted/abandoned checkout.
  - Track single `gadget copyRef` in `copyBook` (token `run + "/gadget"`). Extraction returns surviving gadget copy to `Career.Gadgets[id-1]` ONLY if `GadgetCharges > 0` (replenishing to full charges in stash); if `GadgetCharges == 0` it retires as `"consumed"`.
  - Add `Gadget int` and `GadgetCharges int` to `Cache` and `RunReport` so dropped gadgets preserve remaining charges across pilots after loss commits and pass strict `transfer.go:validateHaul()` verification.
  - *(Builder-check call — gadget pickup & lock rules):* Pickup of a dropped gadget `Cache` is allowed only when `p.Gadget == 0 || p.GadgetCharges == 0` (preventing manual `F` or touch `Assist` from ever silently overwriting a charged gadget). If `!p.canUse(gadgetKey(c.Gadget))`, the dropped gadget still occupies the single gadget slot as locked inert cargo (`G` blocked, drops on death, banks on extraction to `Career.Gadgets` just like locked weapons/armor).
- **Schema v5 → v6 Backfill & Outcome Journal (`ledger.go`, `expedition.go`):**
  - *(Builder-check call):* During the v5 → v6 `openLedger` migration transaction, backfill `Profile.Career.Journal.WeaponsSeen` from every existing owned `Stash[id] > 0` (`physicalWeapon(id)`), and add `Journal journalDelta` to `outcome` (serialized into `expeditions.pending`) so journal discoveries survive crash recovery and never double-count on receipt replay.
- **Structural Damage & Cross-WP Hook Seams (`materials.go`, `blasts.go`, `fracture.go`, `gates.go`, `raid.go`, `world.go`, `snapshot.go`, `rooms.go`):**
  - *(Builder-check call):* Because shelters (`threshold: 5`), bases (`threshold: 9`), cables, and depot supports (`'b'`) have no numeric HP, Wave 0 wires a `structScale float64` parameter (default `1.0`) through `demolishBy`, `craterBy`, and `blastGates`/`hitGate` (using hook calls `p.demolitionScale()`, `namedStructScale(toolID)`, `onNamedImpact(...)`, and `p.blastMitigation()` with no-op Wave 0 stubs overridden by WP3/WP4). Collapse checks compare `float64(radius)*structScale >= threshold`, `'b'` masonry excavation scales to `int(math.Round(float64(radius)*min(1.5, structScale)))` while keeping rock craters bounded, and gate damage multiplies by `structScale` while preserving final-gate 1 HP protection. Wave 0 also adds `isGuardian(kind string) bool` so `tiers.go` and `events.go` stay decoupled from WP2.

#### 3. Additive Protocol v2 & Commands (`raid.go`, `commands.go`, `protocol.go`, `snapshot.go`)
- **`Input` additions:**
  - `Move` (`movementOnly()`): `Gadget bool`, `Signal int` (`0..4`).
  - `Join`: `Gadget int` (`0..3`).
  - `Workshop` (`validWorkshop()`):
    - `Work: "sell"` — `"core"`, `"w<id>"`, `"a<id>"`, `"g<1..3>"`, `"dupes"`.
    - `Work: "fav"` — `"w<id>"`, `"a<id>"`.
    - `Work: "skill"` — `"0".."8"` or `"reset"`.
  - Dedicated `Type: "loadout"` command (`maxJoinBytes` cap): `{V: 2, Type: "loadout", Request, KitSlot: 0..2, KitName: <=18 ASCII, Gear, Armor, Suit, Grapple, Gadget}` validated in `commands.go` and processed atomically via `workOrder` (`action: "loadout"`, `target: "kit0..2"`).
- **`catalogMessage` additions:** `Skills []skillDef`, `Gadgets []gadgetDef`, `Named []namedDef`.
- **`frame` additions (all `omitempty`, spatially cropped):**
  - `BossHUD`: add `Kind string`, `Name string`, `WeakPoint *Point`, `WeakKind string`.
  - `Signals []SignalPing` (within 160 tiles of focus).
  - `Events []DynamicEventView` (active Frontier dynamic events).
  - `Charges []RemoteChargeView` (placed directional charges within view).
  - `ScanUntil int` (ticks remaining of Survey Pulse for local pilot).
  - `Pilot`: add `Gadget int`, `GadgetCharges int` (plus unexported `skills [skillCount]uint8`, `gadgetCool int`, `signalCool int`, `scanUntil int`, `feastCount int`, `feastUntil int`).
  - `Drone`: add `ShieldHP int`, `ShieldMax int`, `ShieldAngle float64`, `RepairTarget int` (plus unexported `shieldDown int`, `scaled bool`).
- **Web shell (`web/index.html`, `web/scene.ts`, `web/protocol.ts`, `web/store.ts`):**
  - Add `<button value="skills">Skills</button>` (`<article id="skills-tab">`) and `<button value="journal">Journal</button>` (`<article id="journal-tab">`) to `#board`.
  - Add `#settings-open` button in `<header>` and `<dialog id="settings-dialog">` mount.
  - Add `#loadout-kits` mount inside `#armory` and `#gadget-hud` / `#signal-hud` mounts for live play.
  - Mirror all new additive Go fields in `web/scene.ts` and `web/protocol.ts`.

---

### Wave 1 — Six Disjoint Parallel Swarm Work Packages

#### File Ownership Matrix (Zero Overlap in Wave 1)

| WP | New Files | Exclusive Modified Files |
|---|---|---|
| **WP1** Combat, Director, Events, Support & Signals | `director.go`, `dynamic_events.go`, `enemy_support.go`, `signals.go`, `director_test.go`, `enemy_support_test.go`, `signals_test.go`, `web/enemy_support.ts`, `web/signals.ts`, `web/events_world.ts`, `web/signals.css` | `enemy_spawn.go`, `enemies.go`, `enemy_ai.go`, `enemy_shots.go`, `tiers.go` |
| **WP2** Guardian Framework & The Warden | `guardian.go`, `warden.go`, `warden_test.go`, `web/warden.ts` | `boss.go`, `boss_rewards.go`, `boss_test.go`, `web/boss.ts` |
| **WP3** Gadgets, Named Gear & Inventory QoL | `gadgets.go`, `named_gear.go`, `inventory_manage.go`, `gadgets_test.go`, `named_gear_test.go`, `inventory_manage_test.go`, `web/gadgets.ts`, `web/saved_loadouts.ts`, `web/inventory_manage.ts`, `web/loadouts.css` | `workshop.go`, `shots.go`, `inventory.go`, `web/loadout.ts`, `web/workshop.ts` |
| **WP4** Real Skill Trees | `skills.go`, `skills_test.go`, `web/skills.ts`, `web/skills.css` | `movement.go`, `real.go`, `armor.go`, `magazine.go`, `starter.go` |
| **WP5** Journal, Settings & M5 Polish | `journal.go`, `journal_test.go`, `web/journal.ts`, `web/journal.css`, `web/settings.ts`, `web/settings.css` | `events.go`, `station_terrain.go`, `real_settlement.go`, `rank.go`, `web/sound.ts`, `web/collapse.ts`, `web/gore.ts`, `web/effects.ts` |
| **WP6** Touch/Gamepad Parity & E2E Hardening | `web/gamepad_rc.ts`, `tests/frostline_rc.spec.js`, `tests/reconnect.spec.js` | `web/field_input.ts`, `web/touch.ts`, `web/touch_actions.ts`, `web/gamepad_map.ts`, `web/gamepad_hud.ts`, `web/gamepad_nav.ts`, `web/gamepad.ts`, `tests/gamepad.unit.mjs` |

*(Wave 0 wires the 1-line hook stubs inside `raid.go`, `snapshot.go`, `world.go`, `rooms.go`, `blasts.go`, `fracture.go`, `materials.go`, `gates.go`, `web/client.ts`, `web/hud.ts`, `web/markers.ts`, and `web/enemies.ts` so no Wave 1 worker has to edit those shared files!)*

---

#### WP1: Encounter Director, Dynamic Events, Support Enemies & Quick Signals

1. **Encounter Director (`director.go`):**
   - Budget costs (Spec 06 + existing units): `mite:1, scout:2, walker:3, leaper:3, digger:4, sentry:4, sniper:5, repair_drone:5, turret:5, striker:6, shield_carrier:6, colossus:12`; elite multiplier `2×` *(builder-check call: explicit costs for `turret` and `striker`)*.
   - Standard encounter budget: `10`; fortified site budget: `24`.
   - Hard cap: `maxOrdinaryHostiles = 96` (excludes neutral drifters and guardians).
   - *(Builder-check call — director lifecycle):* `director.go` acts as both a **worldgen budgeter + deferred spawn queue** (enforcing the 24/10 site budgets and 96-hostile cap across `enemy_spawn.go`, queuing overflow sites rather than exceeding 96) and a **raid-clock escort/replenishment spawner** (spawning dynamic event escorts and draining queued overflow entries when active ordinary hostiles drop below 96, never inside `quietRoad` or `spawnSafeRadius`).
   - *(Builder-check call — Real tier gating in `tiers.go:tuneGuards()`):*
     - **Foothills (Tier 1):** Excludes `shield_carrier` and `repair_drone`; keeps quiet roads and starter loops intact; dynamic events clamp escorts to Foothills enemies (scouts/walkers/diggers) and clamp drops to Common gear + scrap + amber (no circuits, alloy, or Rare+ drops).
     - **Mines (Tier 2):** Enables `shield_carrier` and `repair_drone` in base/fortified budgets; dynamic events drop up to Rare + circuits (no alloy).
     - **Depths (Tier 3) & Fast:** Full encounter roster and full dynamic event rewards (including alloy in Depths and Rare/Epic/Legendary caches).
2. **Three Dynamic Events (`dynamic_events.go`):**
   - Independent RNG stream (`eventStream = 107`) on Frontier rooms (none in Vault Run; scaled proportionally when `RIFT_FRONTIER_SECONDS` is shortened).
   - At `t = 25%` and `t = 60%` of raid duration (at most 2 events per Frontier, distinct kinds), activates one of three events outside `quietRoad` and `nearSpawn`:
     - **`supply_drop` (Crashed Supply Transport):** Drops a damaged transport pod on open surface road (district `1..N-1`) spawning a 10-budget tier-gated escort + 1 tier-capped weapon/armor cache + tier-appropriate parts (scrap in Foothills, scrap+circuits in Mines+) + 4 loose amber.
     - **`exposed_vault` (Exposed Underground Vault):** Cracks an underground chamber below `cavernLine` (respecting `strata.go` safety and never breaking last-exit reachability), placing a tier-capped cache (Foothills: Common, Mines: Uncommon/Rare, Depths/Fast: Epic+) + 1 Core + tier-gated digger/sentry escort.
     - **`escaped_elite` (Escaped Elite Machine):** Spawns a roaming durable elite (`2×` budget, `3×` HP, named from `content.Elites`, counts for Bounty contract and drops 4 ore + tier-gated part: scrap in Foothills, circuit in Mines, alloy in Depths) moving along a district corridor with a global survey/HUD ping.
   - Encountering/entering within `24` tiles of an active dynamic event marks its bit in the pilot's run discoveries (for Journal).
3. **Shield Carrier & Repair Drone (`enemy_support.go`, `web/enemy_support.ts`):**
   - **Shield Carrier (`shield_carrier`):** Ground unit (`HP: 58`, `ShieldMax: 80`, `Radius: 1.9`, `Speed: 0.16`, `Mass: 1.6`). Faces target; projects a directional front barrier (`±60°` half-angle) shielding itself and allies standing up to `10` tiles behind its shield arc from direct projectiles/beams coming from the front. Absorbed damage reduces `ShieldHP`. At `ShieldHP <= 0`, barrier collapses for `5 * hz` ticks (`shieldDown`), staggering the carrier. Back-arc hits (outside `±60°`, eligible for Enforcer *Targeting* weak-point bonus) and terrain collapse chunks bypass the shield completely.
   - **Repair Drone (`repair_drone`):** Flyer (`HP: 36`, `Radius: 1.3`, `Speed: 0.25`). Seeks the lowest-HP-ratio damaged non-guardian, non-repair-drone, non-neutral ally within `22` tiles with clear line of sight (`clearLine`). Sets `RepairTarget = ally.ID` and heals `1 HP` every `10` ticks (`3 HP/s`). LOS break or target death immediately clears `RepairTarget`.
4. **Quick Alliance Signals (`signals.go`, `web/signals.ts`):**
   - Four signals (`1=Friendly`, `2=Danger`, `3=Help`, `4=Extract`), duration `3 * hz` ticks (3s), visible to pilots within `160` tiles, per-pilot cooldown `2 * hz` ticks (2s).
   - Desktop hotkeys: `H` (Friendly), `J` (Danger), `K` (Help), `L` (Extract). Rendered on `#overlay` with crisp color-independent icons + short labels and off-screen edge arrows.

---

#### WP2: Guardian Framework & The Warden

1. **Guardian Framework (`guardian.go`):**
   - Defines `guardianDef`: `Kind`, `Name`, `HomeLandmark`, `BaseHP`, `ScalePct` (`40`), `MaxPilots` (`4`), `EngageRadius` (`80`), `LeashRadius` (`220`), `WreckWeaponID`.
   - `isGuardian(kind string) bool` returns `kind == leviathan || kind == warden` — used consistently across `durable()`, `chainLightning()`, `alertLiftCall()`, `guardianAlive()`, `bossHUD()`, and `creditBoss()`.
   - Format/tier routing (matching `DESIGN.md` and `tiers.go:tuneGuards()`):
     - **Vault Run** (Fast & Real Depths only; Foothills & Mines prune all `isGuardian` enemies in both formats): spawns `leviathan` (750 HP) at central vault.
     - **Frontier** (Fast & Real Depths only; Foothills & Mines spawn no guardian): spawns `warden` anchored to the first `machine_depot` landmark (fallback: second base if absent).
2. **The Warden (`warden.go`, `web/warden.ts`):**
   - **Participant HP scaling:** Spawns at `900 HP` (`scaled: false`). On its very first damage event, counts distinct live pilots within `80` tiles (`n = clamp(count, 1, 4)`), scales `MaxHP = 900 + (n-1)*360` (`900 / 1260 / 1620 / 1980`) and adds `(n-1)*360` to `HP`, then sets `scaled = true` permanently for the room.
   - **Phase 1 (`HP * 2 >= MaxHP`):**
     - Heavy industrial mech patrolling its depot zone (ground-capable with jump/thruster recovery if the depot floor collapses beneath it — never falls off-world or soft-locks).
     - Alternates **telegraphed 4-round kinetic bursts** (`windup = 24` ticks) and **seismic ground stomps** (when target within `14` tiles; wakes loose snow/sand, knocks back pilots).
     - During burst `windup`/`fire`, exposes **leg-joint weak points** (`WeakPoint` at lower chassis `Y + 2.2`, `WeakKind: "legs"`). Direct hits within `2.4` tiles of `WeakPoint` deal `1.5×` damage (further amplified by Enforcer *Targeting*).
   - **Phase 2 (`HP * 2 < MaxHP`):**
     - Immediately triggers a structural breach pulse on nearby depot supports/masonry (obeying last-exit protection).
     - Launches **lobbed explosive barrages** (5 arcing siege shells) followed by a `2.5s` (`75`-tick) thermal venting recovery window exposing its **central reactor** (`WeakPoint` at chest center, `WeakKind: "reactor"`, `1.75×` damage + *Targeting* bonus).
   - **Contribution & Wreckage (`boss_rewards.go`):**
     - Keeps existing `>= 5%` contribution split, per-deployment credit cleared on drop, zero duplicate payouts, and extraction requirement.
     - Warden wreckage drops **Last Avalanche (`lastAvalancheID = 343`)** (instead of a random Legendary weapon), plus grade 5 armor, 1 Core, and 6 amber.
   - **Visuals (`web/warden.ts`, `web/boss.ts`):** Industrial armored walker mech with articulated legs, yellow/magenta warning cones readable on mobile viewports, pulsing cyan/gold weak-point target ring when legs or reactor are exposed, and dynamic HUD header (`THE WARDEN / I` vs `LEVIATHAN / I`).

---

#### WP3: Active Utilities (`G`), Named Legendaries & Inventory QoL

1. **Active Utilities (`gadgets.go`, `web/gadgets.ts`):**
   - Separate **Active Utility** selector in Loadout (`#armory`) alongside Traversal (`Rope` / `Grappling Hook`). In Fast, all 3 gadgets are free; in Real, players deploy owned researched copies (`Career.Gadgets[0..2]`).
   - Triggered via `Input.Gadget` (`G` key on desktop, dedicated touch button, gamepad chord in WP6):
     - **Medical Injector (`1`, 2 charges):** Restores `+30 HP` up to `maxHP(Suit)`, `45`-tick (`1.5s`) cooldown. Refuses activation at full HP so charges are never wasted.
     - **Survey Pulse (`2`, 3 charges):** Sets `p.scanUntil = r.Ticks - 6*hz` (6s countdown), triggering a visual expanding scan ring and sending nearby buried caches, buried ore, and hidden hatches within `60` tiles in `snapshot.go` even when behind rock.
     - **Remote Charge (`3`, 2 charges):** Pressing `G` with no active charge throws a sticky charge along aim (max `10` tiles, sticks to first solid tile, consumes 1 charge); pressing `G` while your charge is armed detonates it (`blast: 7`, `structScale: 1.5` directional forward excavation + structural collapse/masonry breach + blast impulse; safe against destroying the last exit). Death/extraction cleans up un-detonated charges owned by that pilot.
   - Field drops preserve `GadgetCharges`; extracting with `>= 1` charge returns the copy to stash and replenishes charges.
2. **Named Legendaries (`named_gear.go`):**
   - **Last Avalanche (`343`):** Fires a heavy seismic slug (`Damage: 48`, `Blast: 6`, `Clip: 4`, `Reload: 45`). On impact, wakes loose snow/sand in a `10`-tile wide × `16`-tile upward column above impact and runs a bounded `detachBy` overhang check (capped by existing sediment/chunk queues).
   - **Landlord (`344`):** Source: Frontier `machine_depot` guarded cache (35% seeded roll in Fast and Real Depths; deterministic per seed). Demolition launcher (`Damage: 42`, `Blast: 8`, `Clip: 4`, `Reload: 50`) applying `structScale: 2.0` (so its `Blast: 8` collapses `threshold: 9` bases, widens `'b'` masonry/cable/support cuts up to `1.5×`, and deals `2×` gate HP damage), with extra bounded debris shards.
   - **Dinner Bell (`345`):** Source: Frontier `research_bunker` guarded cache (35% seeded roll in Fast and Real Depths; deterministic per seed). Precision launcher (`Damage: 36`, `Blast: 4`, `Clip: 6`, `Reload: 38`). Tracks `feastCount` / `feastUntil` (6s window): every 2 consecutive hostile/pilot kills spawns 2 homing explosive mechanical chickens (`Mini: true`, 1-generation cap, obeys 360-shot room cap).
3. **Resale, Favorites & 3 Saved Loadouts (`inventory_manage.go`, `web/saved_loadouts.ts`, `web/inventory_manage.ts`):**
   - **Resale (`Work: "sell"`):**
     - Weapons by grade: Common `1`, Uncommon `2`, Rare `5`, Epic `10`, Legendary/Named `20` amber.
     - Armor by grade: Common `1`, Uncommon `2`, Rare `4`, Epic `8`, Legendary `14` amber.
     - Gadgets: `2` amber.
     - Never allows selling loaners (`0`, `1`, `handgunID`) or unowned items (`Stash[id] <= 0`).
   - **Sell Duplicates (`Work: "sell", Target: "dupes"`):** In one atomic transaction, sells `count - 1` of every non-favorited weapon (`id >= loanerWeapons && id != handgunID`) and armor piece (`Locker[i] > 1`), leaving all favorited items untouched and keeping at least 1 copy of every non-favorited item.
   - **Favorites (`Work: "fav"`):** Star toggle on weapon/armor rows in Loadout & Workshop.
   - **3 Saved Loadouts (`Type: "loadout"`):** Save current Real kit (weapon, armor outfit, suit, grapple toggle, active gadget, optional name) into slots `0..2`. One-click Restore selects every owned & eligible item and automatically falls back to free starter (`Handgun`, `Rope`, empty armor/gadget slot) for anything missing or locked — never triggers a purchase.

---

#### WP4: Real Skill Trees (`skills.go`, `web/skills.ts`)

- **Point budget:** `skillPoints(level) = max(0, level - 2)` → `0` at levels 1–2, up to `8` at level 10. Server rejects any allocation where `rank >= 3` or `spent >= skillPoints(level)`.
- **Nine initial nodes (exact Spec 09 effects, Real only):**

| Index | Tree | ID | Name | Effect per rank (max 3) | Hook site |
|---:|---|---|---|---|---|
| 0 | Excavator | `cutting_edge` | Cutting Edge | `-1` tick dig interval per rank (`max(4, floor(8 * (1 - 0.10*r)))` → `8 / 7 / 6 / 5` ticks; *builder-check call: floor avoids Rank 2/3 tie*) | `starter.go:excavate` |
| 1 | Excavator | `reinforced_suit` | Reinforced Suit | `-5%` blast damage taken per rank (`1 - 0.05*r`, pre-armor) | `armor.go` (via Wave 0 `blasts.go` hook) |
| 2 | Excavator | `demolition` | Demolition | `+10%` structural scale per rank (`structScale *= 1 + 0.10*r` for `demolishBy`, `'b'` masonry cuts, and gate HP damage) | `skills.go` (via Wave 0 `blasts.go` hook) |
| 3 | Ranger | `rope_handling` | Rope Handling | `+8%` rope throw & payout speed (`1 + 0.08*r`) | `real.go:advanceThrow,payOut` |
| 4 | Ranger | `sure_footing` | Sure Footing | `+5%` safe fall speed limit (`1 + 0.05*r`) | `armor.go:fallLimit` |
| 5 | Ranger | `ascender` | Ascender | `+8%` rope climb speed (`1 + 0.08*r`) | `real.go:descend` |
| 6 | Enforcer | `quick_hands` | Quick Hands | `-5%` weapon reload ticks (`max(1, round(reload*(1-0.05*r)))`) | `magazine.go:charge` |
| 7 | Enforcer | `reinforcement` | Reinforcement | `+5%` deployed armor plate strength (`ceil(str*(1+0.05*r))`) | `armor.go:fit` |
| 8 | Enforcer | `targeting` | Targeting | `+5%` weak-point damage (Warden legs/reactor, flanked Shield Carrier) | `warden.go` / `enemy_support.go` |

- **Free respec:** `Work: "skill", Target: "reset"` resets all 9 ranks to 0 (free through level 10, idempotent via `work_orders`).
- **Raid isolation:** `deploy()` copies `stock.Career.Skills` into `pilot.skills` when `in.Real` is true, and leaves `pilot.skills` zeroed in Fast and offline P2P.
- **UI (`web/skills.ts`):** New `Skills` tab in `#board` showing available points, 3 clear columns (*Excavator*, *Ranger*, *Enforcer*), rank pips (`● ● ○`), current vs next-rank effect, upgrade button, and `Reset (Free)` button (disabled in Fast / P2P with explanatory note).

---

#### WP5: Journal, Accessibility Settings & M5 Polish

1. **Journal (`journal.go`, `web/journal.ts`):**
   - *(Builder-check call — persistence & Fast/Real boundaries):*
     - **Discoveries (`WeaponsSeen`, `Enemies`, `Landmarks`, `Events`):** Tracked during both Fast and Real online raids (16-tile landmark observation in `rank.go` runs in Fast for Journal without granting Real XP) and committed on **extraction, death, and timeout** via `outcome.Journal` inside `finishRun` (idempotent on replay; **never** committed on voluntary `disconnect`). `WeaponsSeen` marks in-raid pickups (`takeWeapon`) and persistent Real stash acquisitions (Workshop build/buy, prize claim, plus v5→v6 backfill) — **never** free Fast lobby loaners.
     - **Personal records (`BestAmber`, `BestKills`, `BossKills`):** **Real-only** so Fast's temporary Core conversion and loaners never skew Real milestones (`BestAmber` and `BossKills` update on Real extraction; `BestKills` updates on Real extraction/death/timeout, never disconnect).
   - UI (`web/journal.ts`): New `Journal` tab in `#board` displaying progress bars (`X / Y discovered`) for Weapons (highlighting the 3 Named Legendaries & their sources), Bestiary, Landmarks, Dynamic Events, Achievements, and Personal Records.
2. **Settings Dialog (`web/settings.ts`, `web/settings.css`):**
   - Triggered from `<header>` Settings button (accessible via mouse, keyboard, touch, and gamepad).
   - Stored in `localStorage` (`rift.settings.v1`) with live preview and instant application:
     - **SFX Volume** (`0..100%`, default `100%`) + **Ambient/Music Volume** (`0..100%`, default `40%`) — `web/sound.ts` adds a subtle low-CPU procedural alpine wind / underground cavern drone respecting ambient volume and `V` mute.
     - **Camera Shake** (`0..100%`, default `100%`, defaults to `25%` if `prefers-reduced-motion: reduce`) — wired into `web/collapse.ts`.
     - **Reduced Flashes** (boolean, defaults `true` if `prefers-reduced-motion: reduce`) — suppresses full-screen hit/blast flash overlays in `web/effects.ts` & `web/gore.ts`.
     - **Gore Level** (`off` / `reduced` / `full`, default `full`) — scales or suppresses arterial blood/gibs/splatter in `web/gore.ts` while keeping damage cues visible.
3. **M5 Minor Polish (`events.go`, `station_terrain.go`):**
   - *Something Below* campaign stage: Seed one buried cache per Frontier as an authored `"recorder"` cache (`Cache.Recorder = true`) with a distinct survey/discovery label; digging it free guarantees campaign stage 3 credit (while keeping a safe fallback to any buried cache if the recorder was already exposed by another pilot so no one can block the stage).
   - *Demolition* / *Structural Problems*: Credit the pilot whose shot/excavation severed the final machine-depot support (`creditCutter`) even if they stood beyond the 48-tile proximity radius, alongside existing proximity credit.

---

#### WP6: Touch/Gamepad Parity & Full Browser E2E Suite

1. **Input & HUD Parity (`web/field_input.ts`, `web/touch_actions.ts`, `web/touch.ts`, `web/gamepad_rc.ts`, `web/gamepad_*.ts`):**
   - **Keyboard:** `G` = Active Utility (`Gadget: true`), `H / J / K / L` = Friendly / Danger / Help / Extract quick signals; `#controls` footer updated cleanly.
   - **Touch:** Contextual Gadget button (`>= 44 CSS px`, displays icon + remaining charges, hidden if no gadget equipped) and a compact Ping button cycling/expanding the 4 quick signals without cluttering the center playfield.
   - **Gamepad (`web/gamepad_rc.ts` keeping `gamepad_map.ts <= 290` lines; *builder-check call — zero Jump/Dash latency*):**
     - Reassign **`L3` (button `10`)** on press to activate **`Gadget: true`** (zero latency on Jump `L1`/`✕` and Dash/Dig `R1`, preserves simultaneous `L1 + R1` jump-digging in Real, works identically in Fast & Real; auto-sprint stays on Left Stick `> 72%`).
     - **Hold `Create/View` (button `8`) + D-Pad** (`Left=Friendly, Up=Danger, Down=Help, Right=Extract`) sends quick signals; releasing `Create/View` within `< 240ms` without pressing D-Pad toggles Mute (`V`).
     - Update the corresponding `L3` and `Create/View` assertions in `tests/gamepad.unit.mjs` and document the updated binding in `README.md` / `DESIGN.md`.
     - `gamepad_nav.ts` automatically navigates the new `Skills` and `Journal` tabs and `#settings-dialog[open]` (with `○/B` closing `#settings-dialog`).
2. **Playwright E2E Coverage (`tests/frostline_rc.spec.js`, `tests/reconnect.spec.js`):**
   - **`tests/frostline_rc.spec.js`:** End-to-end verification of Skills allocation/respec, Saved Loadouts (save/restore with missing-item starter fallback, zero auto-buy), gear & duplicate resale respecting favorites, Journal discoveries, Settings dialog (shake/gore/flashes/volumes persisting across reload), Warden HUD & weak-point phase visuals, Active Utility (`G`) usage, and Quick Signals (`H/J/K/L`) across desktop and touch/gamepad.
   - **`tests/reconnect.spec.js` *(builder-check call — pure browser `routeWebSocket` harness)*:** Closes Spec 19's unchecked browser UI coverage without adding test-only server/SQLite fault-injection backdoors (real SQLite rollback/retry/crash recovery remains tested in `recovery_test.go` & `ledger_test.go`). Uses Playwright `routeWebSocket` interception to verify: mid-raid socket drop & reconnect UI handoff, server `"save failed"` / pending-save banner locking out duplicate Workshop/Drop clicks until retry succeeds, recovery debrief notice rendering on reconnect, and narrow-landscape touch/accessibility checks (focus visibility, `>= 44px` touch targets, `prefers-reduced-motion`).

---

### Wave 2 — Integration, Docs & Full Verification

- Merge WP1–WP6 into integration branch, verify every Go/TS file passes `TestStructure` and `eslint --max-warnings 0` (<= 300 lines, <= 60 lines/fn, complexity <= 15, nesting <= 4).
- Update [DESIGN.md](../../../DESIGN.md), [README.md](../../../README.md), and [PROGRESS.md](../../../PROGRESS.md) to reflect all shipped M6–M10 rules, controls, and schema v6.
- Format with `gofmt -w` and Prettier.
- Run `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$' -timeout 8m .`, Go benchmarks (`BenchmarkFrontier`, `BenchmarkElements`), and full `npm run check` (`build:wasm`, `tsc --noEmit`, `vite build`, `gen-sw.mjs`, ESLint, Node unit tests, `go vet`, `go test`, and all Playwright specs).

## What Is Left to the Builder

- Exact visual geometry and color accents for *The Warden*, *Shield Carrier*, *Repair Drone*, quick signal icons, and Survey Pulse ring animations (within the existing alpine palette: cyan player, pink danger, gold amber/interact, mint exit).
- Exact procedural Web Audio synthesis parameters for the subtle ambient alpine wind / underground cavern drone in `web/sound.ts`.
- Extracting small helper files where any touched file near 290 lines (`raid.go`, `world.go`, `enemies.go`, `client.ts`, `markers.ts`, `gamepad*.ts`) needs headroom to stay comfortably under 300 lines.
- Test fixture construction and deterministic seed selection for Go unit tests and Playwright specs.
