# Frostline Complete Release Candidate (M6–M10) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or parallel isolated worker subagents (one per Wave 1 work package after Wave 0 lands). Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the complete Frostline RC bundle (M6–M10): budgeted encounter director, 3 dynamic events, Shield Carrier & Repair Drone, quick alliance signals, generalized Guardian framework + The Warden, 3 active utilities (`G`), 3 Named Legendaries (`343–345`), gear/duplicate resale + favorites + 3 saved loadouts, 3 Real skill trees (9 nodes), Journal, Settings dialog, M5 recorder/cutter polish, touch/gamepad parity, and full Playwright E2E coverage including reconnect/failed-save UI.

**Architecture:** Sequential **Wave 0** locks shared Go/TS contracts (SQLite schema v6, comparable `Profile` additions, Named Legendary IDs `343–345`, `content/enemies.json` entries, `TestContentParity` base-12 pinning, additive protocol v2 fields, structural-damage/skill/gadget hook seams, and `web/index.html` mounts). **Wave 1** fans out across **6 strictly disjoint parallel work packages** (WP1–WP6) touching zero overlapping files, followed by **Wave 2** integration, documentation (`DESIGN.md`, `README.md`, `PROGRESS.md`), and full verification (`RIFT_MAP_SWEEP=1` + `npm run check`).

**Tech Stack:** Go 1.27 (native server + SQLite via `modernc.org/sqlite` + `sim.wasm` P2P target), TypeScript 6, Vite 8, Three.js + Canvas 2D, Node `--experimental-strip-types --test`, Playwright, ESLint (`--max-warnings 0`), Prettier, `gofmt`.

**Spec:** [docs/superpowers/specs/2027-01-01-frostline-rc-design.md](../specs/2027-01-01-frostline-rc-design.md)

## Global Constraints

- **Coding standards (`CODING_STANDARDS.md`, `TestStructure`, `eslint --max-warnings 0`):** Every root `*.go` and `web/*.ts` / `tests/*.js` file `<= 300` lines (target `<= 260`), `<= 160` chars/line, `<= 60` lines/function, cyclomatic complexity `<= 15`, nesting depth `<= 4`, one statement per line, `curly`, zero ESLint warnings, no silent catches, `gofmt` + Prettier formatted.
- **Authoritative Go simulation & WASM isolation:** All combat, weak points, shields, gadgets, named effects, skills, events, signals, journal updates, and inventory mutations live in Go; SQLite code stays behind `//go:build !js`; `npm run build:wasm` must stay green.
- **Comparable `Profile` & `profileView`:** Zero slices or maps inside `Profile`, `career`, `journalRecord`, `savedKit`, or `profileView`.
- **Parity & save safety:** `tools[:340]`, `armorShop`, and original 12 base `enemySpecs` stay cryptographically pinned by `TestContentParity`. Existing SQLite schema v5 profiles upgrade cleanly to v6 (backfilling `Journal.WeaponsSeen` from owned stash) with zero lost balances, inventory, Fast XP, or campaign progress.
- **Fast/Real & Foothills boundaries:** Real skill trees never apply in Fast or P2P; guardians (`warden` in Frontier, `leviathan` in Vault Run) appear ONLY in Fast and Real Depths (pruned in Foothills/Mines); Foothills `quietRoad` and `TestTierRoutes` stay 100% green; Fast lobby loaners never unlock `Journal.WeaponsSeen`.
- **Anti-arbitrage & custody:** Every sell price is strictly below craft/supply cost; loaners (`0`, `1`, `handgunID`) cannot be sold; saved loadouts never auto-purchase; gadget drops preserve charges and obey `transfer.go` custody; dropped gadget pickup requires `p.Gadget == 0 || p.GadgetCharges == 0`.
- **Touch & Gamepad parity:** All new lobby tabs/dialogs work via keyboard, touch (`>= 44 CSS px`), and W3C Gamepad spatial focus.

## Review Focus

1. **Schema v5 → v6 live upgrade & replay safety:** Opening an existing schema v5 SQLite database with pre-existing `Stash`, `Research` (`[26]bool`), and a pending journaled `expeditions` row must migrate to schema v6, backfill `Journal.WeaponsSeen` for owned stash copies, settle the pending run without losing gear or duplicating journal counts, and keep `Profile` comparable. *(Pinned in Task 0)*
2. **Warden mid-fight depot collapse & multi-pilot HP scaling race:** Collapsing the `machine_depot` floor directly beneath The Warden while 3 live pilots stand within 80 tiles must lock `MaxHP = 1620` exactly once on first hit, keep Warden grounded/hover-recoverable without off-world deletion, and never rescale if a 4th pilot arrives mid-fight. *(Pinned in Task 2 / WP2)*
3. **Gadget custody, locked pickup & touch non-overwrite:** A Lv 1 pilot holding a 2-charge Injector must NOT overwrite it on `F` or touch `Assist` over a dropped Remote Charge; an empty-slot Lv 1 pilot picking up a dropped 1-charge Remote Charge must hold it as locked inert cargo (`G` rejected), preserve 1 charge if killed and dropped again, bank it on extraction, and consume/retire a 0-charge gadget without returning a free refill. *(Pinned in Task 3 / WP3)*
4. **Sell-duplicates & saved-loadout fallback under concurrent/replay orders:** Sending `"sell":"dupes"` with a favorited 3× weapon and an un-favorited 3× weapon must keep all 3 favorited copies, leave 1 copy of the un-favorited weapon, credit exact amber, replay idempotently on duplicate `Request` ID, and restoring a saved loadout missing its weapon/armor/gadget must substitute Handgun/Rope/empty without spending a single amber. *(Pinned in Task 3 / WP3)*
5. **Skill isolation & `Cutting Edge` Rank 3 step + Fast contest fairness:** Allocating 9 points at Real level 10 must fail (max 8); Rank 0→3 `Cutting Edge` must step strictly `8 → 7 → 6 → 5` ticks; deploying in Fast with maxed Real skills must apply zero skill bonuses (`digInterval == 8`, `fallLimit` unboosted, `armor` unboosted). *(Pinned in Task 4 / WP4)*

---

## Work Package Partitioning (Zero Overlap in Wave 1)

| Wave / WP | Name | New Files | Exclusive Modified Files | Verification Command |
|---|---|---|---|---|
| **Wave 0 (Task 0)** | Shared-Contract Spine | `rc_hooks.go`, `schema6_test.go` | `arsenal.go`, `inventory.go`, `research.go`, `content.go`, `content/enemies.json`, `content/frostline.json`, `content_test.go`, `profile_types.go`, `ledger.go`, `expedition.go`, `custody.go`, `transfer.go`, `raid.go`, `world.go`, `rooms.go`, `commands.go`, `protocol.go`, `snapshot.go`, `blasts.go`, `fracture.go`, `materials.go`, `gates.go`, `spectate.go`, `web/index.html`, `web/scene.ts`, `web/protocol.ts`, `web/store.ts`, `web/client.ts`, `web/hud.ts`, `web/markers.ts`, `web/enemies.ts` | `go test ./...`, `npm run build`, `npx eslint web/*.ts --max-warnings 0`, Node unit tests |
| **WP1 (Task 1)** | Director, Dynamic Events, Support Enemies & Signals | `director.go`, `dynamic_events.go`, `enemy_support.go`, `signals.go`, `director_test.go`, `enemy_support_test.go`, `signals_test.go`, `web/enemy_support.ts`, `web/signals.ts`, `web/events_world.ts`, `web/signals.css` | `enemy_spawn.go`, `enemies.go`, `enemy_ai.go`, `enemy_shots.go`, `tiers.go` | `go test -v -run "TestDirector\|TestDynamicEvent\|TestShieldCarrier\|TestRepairDrone\|TestSignals\|TestTier\|TestStructure" .` + `eslint` |
| **WP2 (Task 2)** | Guardian Framework & The Warden | `guardian.go`, `warden.go`, `warden_test.go`, `web/warden.ts` | `boss.go`, `boss_rewards.go`, `boss_test.go`, `web/boss.ts` | `go test -v -run "TestWarden\|TestBoss\|TestGuardian\|TestStructure" .` + `eslint` |
| **WP3 (Task 3)** | Active Utilities, Named Gear & Inventory QoL | `gadgets.go`, `named_gear.go`, `inventory_manage.go`, `gadgets_test.go`, `named_gear_test.go`, `inventory_manage_test.go`, `web/gadgets.ts`, `web/saved_loadouts.ts`, `web/inventory_manage.ts`, `web/loadouts.css` | `workshop.go`, `shots.go`, `inventory.go`, `web/loadout.ts`, `web/workshop.ts` | `go test -v -run "TestGadget\|TestNamed\|TestSell\|TestSavedLoadout\|TestWorkshop\|TestTransfer\|TestStructure" .` + `eslint` |
| **WP4 (Task 4)** | Real Skill Trees | `skills.go`, `skills_test.go`, `web/skills.ts`, `web/skills.css` | `movement.go`, `real.go`, `armor.go`, `magazine.go`, `starter.go` | `go test -v -run "TestSkills\|TestRope\|TestStarter\|TestArmor\|TestStructure" .` + `eslint` |
| **WP5 (Task 5)** | Journal, Settings & M5 Polish | `journal.go`, `journal_test.go`, `web/journal.ts`, `web/journal.css`, `web/settings.ts`, `web/settings.css` | `events.go`, `station_terrain.go`, `real_settlement.go`, `rank.go`, `web/sound.ts`, `web/collapse.ts`, `web/gore.ts`, `web/effects.ts` | `go test -v -run "TestJournal\|TestEvents\|TestStation\|TestRank\|TestStructure" .` + `eslint` |
| **WP6 (Task 6)** | Touch/Gamepad Parity & Browser E2E Hardening | `web/gamepad_rc.ts`, `tests/frostline_rc.spec.js`, `tests/reconnect.spec.js` | `web/field_input.ts`, `web/touch.ts`, `web/touch_actions.ts`, `web/gamepad_map.ts`, `web/gamepad_hud.ts`, `web/gamepad_nav.ts`, `web/gamepad.ts`, `tests/gamepad.unit.mjs` | `node --experimental-strip-types --test tests/gamepad.unit.mjs` + `eslint` + Playwright specs |
| **Wave 2 (Task 7)** | Integration, Docs & Full Verification | — | `DESIGN.md`, `README.md`, `PROGRESS.md`, `tests/boss.spec.js` (dynamic Warden/Leviathan title) | `gofmt`, Prettier, `RIFT_MAP_SWEEP=1`, full `npm run check` |

*(Note: WP3 exclusively owns `inventory.go` during Wave 1; Wave 0 puts Named Legendary definitions in `rc_hooks.go` + `inventory.go` startup `physicalCatalog()` BEFORE Wave 1 branches fork.)*

---

### Task 0 (Wave 0): Shared-Contract Spine

**Files:**
- Create: `rc_hooks.go`, `schema6_test.go`
- Modify: `arsenal.go`, `inventory.go`, `research.go`, `content.go`, `content/enemies.json`, `content/frostline.json`, `content_test.go`, `profile_types.go`, `ledger.go`, `expedition.go`, `custody.go`, `transfer.go`, `raid.go`, `world.go`, `rooms.go`, `commands.go`, `protocol.go`, `snapshot.go`, `blasts.go`, `fracture.go`, `materials.go`, `gates.go`, `spectate.go`, `web/index.html`, `web/scene.ts`, `web/protocol.ts`, `web/store.ts`, `web/client.ts`, `web/hud.ts`, `web/markers.ts`, `web/enemies.ts`

**Interfaces Produced (consumed by WP1–WP6):**
- **Constants (`profile_types.go`, `research.go`, `rc_hooks.go`):**
  - `skillCount = 9`, `gadgetSlots = 3`, `loadoutSlots = 3`, `namedStart = 343`, `lastAvalancheID = 343`, `landlordID = 344`, `dinnerBellID = 345`, `storageSize = 346`
  - `gadgetInjector = 1`, `gadgetSurvey = 2`, `gadgetCharge = 3`, `gadgetKey(id int) string` (`"g1".."g3"`), `gadgetProject = hookProject + 1`, `projects = gadgetProject + gadgetSlots` (`29`)
  - `warden = "warden"`, `isGuardian(kind string) bool`
- **Comparable Profile & Ledger Types (`profile_types.go`, `expedition.go`, `spectate.go`):**
  - `type savedKit struct { Name string; Gear int; Armor outfit; Suit int; Grapple bool; Gadget int }`
  - `type journalRecord struct { Enemies, Landmarks, Events uint32; WeaponsSeen [12]uint32; BestAmber, BestKills, BossKills int }`
  - `type journalDelta struct { Enemies, Landmarks, Events uint32; WeaponsSeen [12]uint32 }`
  - `career` gains `Skills [skillCount]uint8`, `Gadgets [gadgetSlots]int`, `Favorites [storageSize]bool`, `ArmorFav [armorSlots*armorGrades]bool`, `Loadouts [loadoutSlots]savedKit`, `Journal journalRecord`
  - `reservation` gains `Gadget int`; `RunReport` gains `Gadget, GadgetCharges int`; `outcome` gains `Journal journalDelta`; `Cache` gains `Gadget, GadgetCharges int`, `Recorder bool`
- **Wire & Snapshot Types (`protocol.go`, `snapshot.go`, `boss.go`, `rc_hooks.go`):**
  - `type skillDef struct { Index int; Tree, ID, Name, Detail string; MaxRank int }`
  - `type gadgetDef struct { ID int; Key, Name, Detail string; Charges int }`
  - `type namedDef struct { ID int; Name, Source, Detail string }`
  - `type SignalPing struct { ID, Name string; Kind int; Point; Ticks int }`
  - `type DynamicEventView struct { ID, Kind, Title string; Point; Radius float64; State string; Timer int }`
  - `type RemoteChargeView struct { ID int; Owner string; Point; Angle float64; Armed bool }`
  - `BossHUD` gains `Kind, Name string`, `WeakPoint *Point`, `WeakKind string`
  - `Pilot` gains `Gadget, GadgetCharges int`, unexported `skills [skillCount]uint8`, `gadgetCool, signalCool, scanUntil, feastCount, feastUntil int`, `runJournal journalDelta`
  - `Drone` gains `ShieldHP, ShieldMax int`, `ShieldAngle float64`, `RepairTarget int`, unexported `shieldDown int`, `scaled bool`
  - `Input` gains `Gadget bool`, `Signal int`, `KitSlot int`, `KitName string`
  - `commands.go` accepts `Type: "loadout"` (`maxJoinBytes`), `Move` accepts `Gadget` & `Signal` (`0..4`), `Join` accepts `Gadget` (`0..3`), `Workshop` accepts `sell` (`core|w*|a*|g*|dupes`), `fav` (`w*|a*`), `skill` (`0..8|reset`)
- **Hook Stubs (`rc_hooks.go`, overridable/delegated via function vars or method implementations in WP1–WP5 so Wave 0 compiles & passes all tests immediately):**
  - `var hookStepDirector = func(*Raid) {}`
  - `var hookStepEvents = func(*Raid) {}`
  - `var hookStepSignals = func(*Raid) {}`
  - `var hookStepGadgets = func(*Raid, *Pilot) {}`
  - `var hookNamedImpact = func(*Raid, *Shot) {}`
  - `var hookNamedStructScale = func(int) float64 { return 1 }`
  - `var hookNamedKill = func(*Raid, *Pilot, Point) {}`
  - `var hookSkillDigInterval = func(*Pilot) int { return digInterval }`
  - `var hookSkillBlastMitigation = func(*Pilot, int) int { return 0 }` (or returns scaled damage `func(*Pilot, int) int { return dmg }`)
  - `var hookSkillDemolition = func(*Pilot) float64 { return 1 }`
  - `var hookSkillWeakPoint = func(*Pilot) float64 { return 1 }`
  - `var hookApplyWorkExtra = func(*Profile, Input) bool { return false }`
  - `var hookApplyLoadout = func(*Profile, Input) bool { return false }`
  - `var hookApplyJournal = func(*Profile, reservation, outcome) {}`
  - `var hookSpawnGuardian = func(*World) { /* default calls legacy spawnBoss */ }`
  - `var hookStepGuardian = func(*Raid, *Drone) { /* default calls legacy stepBoss */ }`
  - `var hookGuardianHUD = func(*Raid) *BossHUD { /* default calls legacy bossHUD */ }`
  - `var hookGuardianWreckWeapon = func(*Raid, *rand.Rand) int { return 0 }`
  - **CRITICAL:** Using clean `init()` hook registration (or dedicated file-owned methods) means **WP1–WP5 NEVER collide on `raid.go`, `world.go`, `blasts.go`, `fracture.go`, `gates.go`, `workshop.go`, or `rooms.go`!**
  - Same pattern on the TypeScript client (`web/rc_hooks.ts` or direct lazy registry wired once in `web/client.ts`, `web/hud.ts`, `web/markers.ts`, `web/enemies.ts`) so WP1–WP6 register their lobby tabs, overlays, and settings hooks without touching `web/client.ts` or `web/markers.ts`!

- [ ] **Step 1: Write failing schema v5 → v6 migration & parity tests in `schema6_test.go`**
  - `TestSchema5To6MigrationAndBackfill` (pins Review Focus #1): create a real SQLite DB seeded at `user_version = 5` with a legacy 343-element `Stash` (`Stash[20] = 2`), 26-element `Research`, and an active pending `expeditions` row; open via `openLedger`, assert `user_version == 6`, assert `Profile.Stash[20] == 2`, assert `Journal.WeaponsSeen` has bit `20` set, assert pending expedition settled once, assert `Profile` comparability (`p1 == p2`), and assert re-opening does not double-count.
  - `TestWave0CatalogAndCommands`: verify `storageSize == 346`, `len(tools) == 346`, `tools[343..345]` names (`Last Avalanche`, `Landlord`, `Dinner Bell`), `len(content.Enemies.Entries) == 15`, `decodeCommand` accepts `move` (`Gadget`, `Signal`), `join` (`Gadget`), `loadout` (`KitSlot`, `KitName`), and rejects out-of-range `Signal: 5`, `Gadget: 4`, or `KitSlot: 3`.
- [ ] **Step 2: Run tests to verify failure**
  - Run: `go test -v -run "TestSchema5To6|TestWave0Catalog" .`
- [ ] **Step 3: Implement Wave 0 Go & Web spine**
  - Update `content/enemies.json` (append `shield_carrier`, `repair_drone`, `warden` with Spec 06 tuning), `content/frostline.json` (keep `guardian: "leviathan"` until WP2 switches Frontier to `"warden"` OR set `guardian: "warden"` and have `content.go` accept `"leviathan" || "warden"` — keep `guardian: "leviathan"` in Wave 0 so `boss_test.go` stays 100% green at Wave 0 commit, and let WP2 flip it via `guardian.go`!), `content.go`, `content_test.go` (base-12 enemy parity pin + `tools[:inventorySize]` + `armorShop`).
  - Update `arsenal.go`, `inventory.go`, `research.go`, `profile_types.go`, `ledger.go` (v5→v6 backfill of `WeaponsSeen`), `expedition.go`, `custody.go`, `transfer.go`, `spectate.go`, `commands.go`, `protocol.go`, `snapshot.go`, `raid.go`, `world.go`, `rooms.go`, `blasts.go`, `fracture.go`, `materials.go`, `gates.go`, and create `rc_hooks.go`.
  - Update `web/index.html` (`Skills`, `Journal` tabs, `#settings-open`, `#settings-dialog`, `#loadout-kits`, `#gadget-hud`, `#signal-hud`), `web/scene.ts`, `web/protocol.ts`, `web/store.ts`, `web/rc_hooks.ts` (client hook registry), and wire 1–2 line registry hooks into `web/client.ts`, `web/hud.ts`, `web/markers.ts`, `web/enemies.ts` (keeping all four strictly `<= 295` lines!).
- [ ] **Step 4: Verify Wave 0 builds & passes every existing test**
  - Run: `gofmt -w *.go; npx prettier --write web/*.ts web/index.html; go vet .; go test .; npm run build; npx eslint web/*.ts --max-warnings 0; node --experimental-strip-types --test tests/*.unit.mjs`
  - Expected: 100% PASS, 0 warnings, `TestStructure` PASS, `TestContentParity` PASS, `sim.wasm` built cleanly.
- [ ] **Step 5: Commit Wave 0**
  - `git add ... && git commit -m "feat(rc): establish Wave 0 Frostline RC schema v6, protocol v2, and hook spine"`

---

### Task 1 (WP1): Encounter Director, Dynamic Events, Support Enemies & Quick Signals

**Files:**
- Create: `director.go`, `dynamic_events.go`, `enemy_support.go`, `signals.go`, `director_test.go`, `enemy_support_test.go`, `signals_test.go`, `web/enemy_support.ts`, `web/signals.ts`, `web/events_world.ts`, `web/signals.css`
- Modify: `enemy_spawn.go`, `enemies.go`, `enemy_ai.go`, `enemy_shots.go`, `tiers.go`

**Interfaces:**
- Consumes: Wave 0 `hookStepDirector`, `hookStepEvents`, `hookStepSignals`, `isGuardian`, `SignalPing`, `DynamicEventView`, `Drone.ShieldHP/ShieldMax/ShieldAngle/RepairTarget`, `web/rc_hooks.ts`.
- Produces: Budgeted worldgen + deferred queue (`96`-hostile cap, costs `mite:1..colossus:12`, `turret:5`, `striker:6`), 3 seeded dynamic events (`supply_drop`, `exposed_vault`, `escaped_elite`) with Foothills/Mines/Depths tier clamping, Shield Carrier directional barrier & stun, Repair Drone LOS healing beam, and 4 quick signals (`1..4`, 3s duration, 160-tile range, 2s cooldown).

- [ ] **Step 1: Write failing Go tests (`director_test.go`, `enemy_support_test.go`, `signals_test.go`)**
  - `TestDirectorBudgetAnd96Cap`: Verify 8-district Frontier ordinary hostiles never exceed `96`, overflow queues drain when hostiles die, and Foothills excludes `shield_carrier`/`repair_drone` while Mines+ includes them.
  - `TestDynamicEventsSeededAndTierGated`: Verify Frontier triggers 2 distinct seeded events at 25%/60% clock outside `quietRoad`/`nearSpawn`, Foothills clamps loot to Common+scrap, Mines clamps to Rare+circuits, Depths spawns Epic+/alloy, Vault Run spawns 0 events, and entering within 24 tiles sets pilot's `runJournal.Events` bit.
  - `TestShieldCarrierFrontArcAndFlank`: Front projectile within `±60°` hits `ShieldHP` (including shielding an ally within 10 tiles behind it); draining `ShieldHP` to 0 stuns barrier for `5*hz` ticks; back-arc hit and collapse chunk bypass shield completely (and apply `hookSkillWeakPoint`).
  - `TestRepairDroneBeamAndLOS`: Repair Drone heals damaged ally within 22 tiles at `1 HP / 10 ticks`, ignores guardians & other repair drones, and immediately clears `RepairTarget` when rock blocks LOS.
  - `TestQuickSignalsRangeDurationCooldown`: Signal visible to pilot at 150 tiles, hidden at 170 tiles, expires after `3*hz` ticks, rejects repeat within `2*hz` ticks.
- [ ] **Step 2: Run tests to verify failure**
- [ ] **Step 3: Implement Go & Web modules for WP1**
  - `director.go`, `dynamic_events.go`, `enemy_support.go`, `signals.go`; wire into `enemy_spawn.go`, `enemies.go`, `enemy_ai.go`, `enemy_shots.go`, `tiers.go`, and register Wave 0 hooks in `init()`.
  - `web/enemy_support.ts` (shield arc + repair beam rendering), `web/signals.ts` + `web/signals.css` (overlay pings + edge arrows), `web/events_world.ts` (world event beacons & survey markers), registered via `web/rc_hooks.ts`.
- [ ] **Step 4: Format and verify WP1**
  - Run: `gofmt -w *.go; npx prettier --write web/enemy_support.ts web/signals.ts web/events_world.ts web/signals.css; go vet .; go test -v -run "TestDirector|TestDynamicEvent|TestShieldCarrier|TestRepairDrone|TestSignals|TestTier|TestEnemy|TestStructure" .; npx tsc --noEmit; npx eslint web/enemy_support.ts web/signals.ts web/events_world.ts --max-warnings 0`
- [ ] **Step 5: Commit WP1**

---

### Task 2 (WP2): Guardian Framework & The Warden

**Files:**
- Create: `guardian.go`, `warden.go`, `warden_test.go`, `web/warden.ts`
- Modify: `boss.go`, `boss_rewards.go`, `boss_test.go`, `web/boss.ts`

**Interfaces:**
- Consumes: Wave 0 `warden`, `isGuardian`, `lastAvalancheID`, `BossHUD.Kind/Name/WeakPoint/WeakKind`, `hookSpawnGuardian`, `hookStepGuardian`, `hookGuardianHUD`, `hookGuardianWreckWeapon`, `hookSkillWeakPoint`, `web/rc_hooks.ts`.
- Produces: `guardianDef` registry, Frontier *The Warden* at `machine_depot` (Fast & Real Depths only; Vault Run retains *Leviathan* 750 HP), solo 900 HP + 40%/extra pilot scaling up to 4 (`900/1260/1620/1980`), Phase 1 bursts/stomps/exposed legs (`1.5×`), Phase 2 depot breach/barrages/exposed reactor (`1.75×`), guaranteed `lastAvalancheID` wreck drop, and `web/warden.ts` + dynamic `web/boss.ts` HUD title.

- [ ] **Step 1: Write failing tests in `warden_test.go` (and update `boss_test.go` for Frontier=Warden, Vault=Leviathan)**
  - `TestGuardianFormatAndTierRouting`: Frontier Fast/Depths spawns `warden` near `machine_depot` (`MaxHP == 900`); Vault Run Fast/Depths spawns `leviathan` (`MaxHP == 750`); Foothills & Mines prune guardians in both formats.
  - `TestWardenParticipantScalingAndCollapseResilience` (pins Review Focus #2): 3 live pilots within 80 tiles → first hit locks `MaxHP = 1620` (`900 + 2*360`), 4th pilot arriving later does NOT rescale; destroying depot floor tiles beneath Warden triggers safe recovery without off-world deletion or instant chain-kill.
  - `TestWardenPhasesWeakPointsAndLastAvalancheDrop`: Phase 1 firing exposes `WeakKind == "legs"` (`1.5×` damage); crossing `<50%` HP enters Phase 2, breaches nearby masonry, launches 5-shell barrage, and exposes `WeakKind == "reactor"` (`1.75×` damage); killing Warden awards contribution shares and drops `lastAvalancheID (343)` in wreckage with zero duplicate payouts.
- [ ] **Step 2: Run tests to verify failure**
- [ ] **Step 3: Implement `guardian.go`, `warden.go`, `web/warden.ts` and update `boss.go`, `boss_rewards.go`, `boss_test.go`, `web/boss.ts`**
- [ ] **Step 4: Format and verify WP2**
  - Run: `gofmt -w *.go; npx prettier --write web/warden.ts web/boss.ts; go vet .; go test -v -run "TestWarden|TestGuardian|TestBoss|TestTier|TestStructure" .; npx tsc --noEmit; npx eslint web/warden.ts web/boss.ts --max-warnings 0`
- [ ] **Step 5: Commit WP2**

---

### Task 3 (WP3): Active Utilities (`G`), Named Legendaries & Inventory QoL

**Files:**
- Create: `gadgets.go`, `named_gear.go`, `inventory_manage.go`, `gadgets_test.go`, `named_gear_test.go`, `inventory_manage_test.go`, `web/gadgets.ts`, `web/saved_loadouts.ts`, `web/inventory_manage.ts`, `web/loadouts.css`
- Modify: `workshop.go`, `shots.go`, `inventory.go`, `web/loadout.ts`, `web/workshop.ts`

**Interfaces:**
- Consumes: Wave 0 `gadgetInjector/Survey/Charge`, `lastAvalancheID/landlordID/dinnerBellID`, `savedKit`, `Cache.Gadget/GadgetCharges`, `hookStepGadgets`, `hookNamedImpact`, `hookNamedStructScale`, `hookNamedKill`, `hookApplyWorkExtra`, `hookApplyLoadout`, `web/rc_hooks.ts`.
- Produces: Authoritative `G` execution for Injector/Survey Pulse/Remote Charge, field gadget drop/pickup/custody/lock rules, all 3 Named Legendary mechanics + seeded depot/bunker drops, Workshop/Loadout single & bulk duplicate resale, favorites, and 3 saved Real loadouts with starter fallback.

- [ ] **Step 1: Write failing tests (`gadgets_test.go`, `named_gear_test.go`, `inventory_manage_test.go`)**
  - `TestGadgetInjectorSurveyAndRemoteCharge`: Injector heals `+30 HP` (refuses at full HP, 45-tick cooldown, 2 charges); Survey Pulse sets `ScanUntil` for `6*hz` ticks and reveals buried caches in snapshot; Remote Charge sticks on 1st `G` (1 charge) and detonates with `blast: 7`, `structScale: 1.5` on 2nd `G` (respecting final-gate 1 HP).
  - `TestGadgetCustodyLockedPickupAndTouchSafety` (pins Review Focus #3): Lv 1 pilot holding 2-charge Injector does NOT overwrite on `Pick` or `Assist`; empty-slot Lv 1 pilot picking up dropped 1-charge Remote Charge holds it inert (`G` blocked), preserves 1 charge on death drop, banks on extraction (replenished to stash), and a 0-charge gadget retires `"consumed"` without banking.
  - `TestNamedLegendariesBehaviorAndSources`: *Last Avalanche* wakes overhead snow/overhangs up to 16 tiles above impact; *Landlord* (`structScale: 2.0`) collapses `threshold: 9` bases and deals `2×` gate damage and rolls in `machine_depot` caches; *Dinner Bell* spawns 2 homing chickens every 2 kills within 6s (bounded by 360-shot cap) and rolls in `research_bunker` caches; Real Lv 9 carries Named Legendaries locked while Lv 10 fires them with no Core research.
  - `TestResaleDuplicatesFavoritesAndSavedLoadouts` (pins Review Focus #4): Sell prices strictly < craft cost; loaners/handgun rejected; `"sell":"dupes"` leaves all favorited copies untouched, leaves 1 copy of every un-favorited item, replays idempotently on repeat `Request`; saving & restoring a kit missing its weapon/armor/gadget substitutes Handgun/Rope/empty with zero amber spent.
- [ ] **Step 2: Run tests to verify failure**
- [ ] **Step 3: Implement Go & Web modules for WP3**
- [ ] **Step 4: Format and verify WP3**
  - Run: `gofmt -w *.go; npx prettier --write web/gadgets.ts web/saved_loadouts.ts web/inventory_manage.ts web/loadouts.css web/loadout.ts web/workshop.ts; go vet .; go test -v -run "TestGadget|TestNamed|TestResale|TestWorkshop|TestTransfer|TestCustody|TestStructure" .; npx tsc --noEmit; npx eslint web/gadgets.ts web/saved_loadouts.ts web/inventory_manage.ts web/loadout.ts web/workshop.ts --max-warnings 0`
- [ ] **Step 5: Commit WP3**

---

### Task 4 (WP4): Real Skill Trees (`skills.go`, `web/skills.ts`)

**Files:**
- Create: `skills.go`, `skills_test.go`, `web/skills.ts`, `web/skills.css`
- Modify: `movement.go`, `real.go`, `armor.go`, `magazine.go`, `starter.go`

**Interfaces:**
- Consumes: Wave 0 `skillCount`, `career.Skills`, `Pilot.skills`, `hookSkillDigInterval`, `hookSkillBlastMitigation`, `hookSkillDemolition`, `hookSkillWeakPoint`, `hookApplyWorkExtra`, `web/rc_hooks.ts`.
- Produces: Authoritative point cap (`max(0, level-2)`), rank cap (`3`), free respec (`"reset"`), all 9 Real-only skill effects (`cutting_edge`, `reinforced_suit`, `demolition`, `rope_handling`, `sure_footing`, `ascender`, `quick_hands`, `reinforcement`, `targeting`), and `Skills` tab UI (`web/skills.ts`).

- [ ] **Step 1: Write failing tests in `skills_test.go`**
  - `TestSkillAllocationCapRespecAndIdempotency` (pins Review Focus #5): Lv 1–2 has 0 points; Lv 10 allows 8 points and rejects 9th; rank > 3 rejected; `"reset"` zeroes all 9 ranks for free; duplicate `Request` replays idempotently.
  - `TestAllNineSkillEffectsAndFastIsolation` (pins Review Focus #5): Verify exact numeric effects for all 9 nodes — notably `Cutting Edge` stepping `8 → 7 → 6 → 5` ticks via `floor`, `Reinforced Suit` reducing blast dmg `-5%/rank`, `Demolition` scaling `structScale` `+10%/rank`, `Rope Handling`/`Sure Footing`/`Ascender` scaling throw/fall/climb, `Quick Hands`/`Reinforcement`/`Targeting` scaling reload/plate HP/weak-point damage — AND verify deploying in Fast zeroes `Pilot.skills` (zero bonuses).
- [ ] **Step 2: Run tests to verify failure**
- [ ] **Step 3: Implement `skills.go`, hook into `movement.go`, `real.go`, `armor.go`, `magazine.go`, `starter.go`, and implement `web/skills.ts` + `web/skills.css`**
- [ ] **Step 4: Format and verify WP4**
  - Run: `gofmt -w *.go; npx prettier --write web/skills.ts web/skills.css; go vet .; go test -v -run "TestSkill|TestRope|TestStarter|TestArmor|TestStructure" .; npx tsc --noEmit; npx eslint web/skills.ts --max-warnings 0`
- [ ] **Step 5: Commit WP4**

---

### Task 5 (WP5): Journal, Accessibility Settings & M5 Polish

**Files:**
- Create: `journal.go`, `journal_test.go`, `web/journal.ts`, `web/journal.css`, `web/settings.ts`, `web/settings.css`
- Modify: `events.go`, `station_terrain.go`, `real_settlement.go`, `rank.go`, `web/sound.ts`, `web/collapse.ts`, `web/gore.ts`, `web/effects.ts`

**Interfaces:**
- Consumes: Wave 0 `journalRecord`, `journalDelta`, `Cache.Recorder`, `hookApplyJournal`, `web/rc_hooks.ts`.
- Produces: Authoritative Journal discovery/record tracking (discoveries across Fast & Real excluding Fast loaners and disconnects; Real-only personal records), `Journal` tab UI, `Settings` dialog (`localStorage` `rift.settings.v1` driving SFX/ambient volume, camera shake, reduced flashes, gore level, and `prefers-reduced-motion`), authored `"recorder"` buried cache for *Something Below* (with fallback), and cutting-pilot attribution on depot collapse.

- [ ] **Step 1: Write failing tests in `journal_test.go`**
  - `TestJournalFastRealBoundariesAndReplaySafety`: In-raid weapon pickup, enemy kill, 16-tile landmark visit, and dynamic event encounter commit on extraction and death/timeout across Fast & Real, never on voluntary disconnect; Fast lobby loaners do NOT mark `WeaponsSeen`; `BestAmber`/`BestKills`/`BossKills` ignore Fast runs and never double-increment `BossKills` on receipt replay.
  - `TestAuthoredRecorderAndDepotCutterCredit`: Frontier places 1 buried `Recorder` cache; digging it credits `exposed` (and any other buried cache still works as fallback if recorder already exposed); pilot shooting final depot support from `> 48` tiles away still receives `collapse` credit.
- [ ] **Step 2: Run tests to verify failure**
- [ ] **Step 3: Implement `journal.go`, M5 polish in `events.go`/`station_terrain.go`/`real_settlement.go`/`rank.go`, and `web/journal.ts` + `web/settings.ts` + audio/shake/gore/flash wiring**
- [ ] **Step 4: Format and verify WP5**
  - Run: `gofmt -w *.go; npx prettier --write web/journal.ts web/journal.css web/settings.ts web/settings.css web/sound.ts web/collapse.ts web/gore.ts web/effects.ts; go vet .; go test -v -run "TestJournal|TestAuthoredRecorder|TestEvents|TestStation|TestRank|TestCampaign|TestStructure" .; npx tsc --noEmit; npx eslint web/journal.ts web/settings.ts web/sound.ts web/collapse.ts web/gore.ts web/effects.ts --max-warnings 0`
- [ ] **Step 5: Commit WP5**

---

### Task 6 (WP6): Touch/Gamepad Parity & Full Browser E2E Hardening

**Files:**
- Create: `web/gamepad_rc.ts`, `tests/frostline_rc.spec.js`, `tests/reconnect.spec.js`
- Modify: `web/field_input.ts`, `web/touch.ts`, `web/touch_actions.ts`, `web/gamepad_map.ts`, `web/gamepad_hud.ts`, `web/gamepad_nav.ts`, `web/gamepad.ts`, `tests/gamepad.unit.mjs`

**Interfaces:**
- Consumes: Wave 0 `Input.Gadget`, `Input.Signal`, `#skills-tab`, `#journal-tab`, `#settings-dialog`, `#gadget-hud`, `#signal-hud`.
- Produces: Keyboard `G` & `H/J/K/L`, touch Gadget + Ping controls (`>= 44 CSS px`), Gamepad `L3` = Gadget & `Hold Create/View + D-Pad` = Quick Signals (tap `< 240ms` = Mute), `#settings-dialog` gamepad nav, updated `tests/gamepad.unit.mjs`, and Playwright specs `tests/frostline_rc.spec.js` + `tests/reconnect.spec.js`.

- [ ] **Step 1: Add failing unit tests in `tests/gamepad.unit.mjs`**
  - Verify `L3 (10)` emits `Gadget: true` without blocking `L1 + R1` simultaneous Jump+Dig in Real; auto-sprint still triggers at `|lx| > 0.72`.
  - Verify holding `Create/View (8)` + D-Pad `14/12/13/15` emits `Signal: 1/2/3/4` without toggling mute; tapping & releasing `Create/View (8)` within `< 240ms` with no D-Pad emits `toggleMute: true`.
  - Verify `moveState` merges `KeyG` / `pad.Gadget` and `KeyH/J/K/L` / `pad.Signal`.
- [ ] **Step 2: Run unit tests to verify failure**
- [ ] **Step 3: Implement `web/gamepad_rc.ts`, update `field_input.ts`, `touch*.ts`, `gamepad*.ts`, and author `tests/frostline_rc.spec.js` + `tests/reconnect.spec.js`**
  - Keep every modified file `<= 300` lines (`gamepad.ts`, `gamepad_map.ts`, `gamepad_nav.ts` delegate new logic to `gamepad_rc.ts`!).
  - `tests/reconnect.spec.js` uses `page.routeWebSocket` to verify: mid-raid socket drop + reconnect UI, `"save failed"` banner + blocked duplicate Workshop/Drop clicks + retry recovery, recovery debrief notice rendering, and narrow-landscape touch/a11y targets (`>= 44px`, visible focus, `prefers-reduced-motion`).
  - `tests/frostline_rc.spec.js` verifies Skills tab allocation/respec, Saved Loadouts (save/restore fallback, zero auto-buy), gear/duplicate sell + favorites, Journal tab, Settings dialog persistence, Warden phase HUD, `G` gadget activation, and `H/J/K/L` signals.
- [ ] **Step 4: Format and verify WP6**
  - Run: `npx prettier --write web/gamepad*.ts web/field_input.ts web/touch*.ts tests/gamepad.unit.mjs tests/frostline_rc.spec.js tests/reconnect.spec.js; npx tsc --noEmit; npx eslint web/gamepad*.ts web/field_input.ts web/touch*.ts tests/frostline_rc.spec.js tests/reconnect.spec.js --max-warnings 0; node --experimental-strip-types --test tests/gamepad.unit.mjs`
- [ ] **Step 5: Commit WP6**

---

### Task 7 (Wave 2): Integration, Documentation & Full Verification

**Files:**
- Modify: `DESIGN.md`, `README.md`, `PROGRESS.md`, `tests/boss.spec.js` (assert dynamic `THE WARDEN` in Frontier + `LEVIATHAN` in Vault Run)

- [ ] **Step 1: Merge WP1–WP6 cleanly onto the integration branch and resolve any minor glue**
- [ ] **Step 2: Update `DESIGN.md`, `README.md`, and `PROGRESS.md`**
  - Document schema v6, Encounter Director & 3 dynamic events, Shield Carrier & Repair Drone, quick signals (`H/J/K/L` & controller hold), The Warden (Frontier) vs Leviathan (Vault Run), Active Utilities (`G` / `L3`), Named Legendaries (`343–345`), resale/favorites/3 saved loadouts, 3 Real skill trees (9 nodes), Journal, and Settings dialog.
- [ ] **Step 3: Format entire diff (`gofmt -w`, Prettier)**
- [ ] **Step 4: Run full verification gates**
  - `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$' -timeout 8m .`
  - `go test -run '^$' -bench 'BenchmarkFrontier|BenchmarkElements' -benchtime=50x .`
  - `npm run check` (`build:wasm`, `tsc --noEmit`, `vite build`, `gen-sw.mjs`, `eslint --max-warnings 0`, all Node unit tests, `go vet .`, `go test .` including `TestStructure` & `TestContentParity`, and ALL Playwright specs including `frostline_rc.spec.js` & `reconnect.spec.js`).
- [ ] **Step 5: Run whole-branch final review, fix any findings, re-verify `npm run check`, and commit**
