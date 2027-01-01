# Frostline Milestone 2 — Loot Overhaul, Expedition Pack, Survival Consumables & Paper-Doll Loadout UI Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver Milestone 2 of the approved extended Frostline design — `content/loot.json` with 6 grounded loot categories (8 Sector Materials, Schematics/Intel/Keycards, 4 Caliber Ammo Boxes, Exploration Gear/Tools, 5 Survival Consumables, 14 Sector Relics), permanent Pack Mk I–IV (`10→20` slots) & Cutter Mk I–III, lost-on-death Headlamp (with buried-cache/hatch scan) & Grapple Winch, 1–2 slot Secure Case (`schematics/intel/keycards` only, 1.5s mid-raid stow channel), multi-item world Containers + dead pilot packs, Pack-slotted Caliber Ammo Boxes + `Primary/Backup` combat slots, Armory Stash cap (`40→180`) + Post-Raid Recovery Tray, inline Loot Drawer, and redesigned Paper-Doll + Filterable Stash Loadout UI.

**Architecture:** Additive versioned registry `content/loot.json` embedded into native + WASM builds; comparable fixed-size arrays in `Profile.Career` (`MatBank [8]int`, `BeltStock [5]int`, `AmmoStock [4]int`, `Headlamps`, `PackTier`, `CutterTier`, `SecureTier`, `RelicMask`, `SchematicMask`, `Keycards`, `ModCopies [64]moddedCopy`, `Overflow [24]packItem`) preserve `Profile ==` CAS semantics in `expedition.go` and `ledger.go` with zero schema breakage. Decoupled Go files (`loot_catalog.go`, `m2_hooks.go`, `pack.go`, `containers.go`, `consumables.go`, `ammo_boxes.go`, `overflow.go`) and TS modules (`web/loot_containers.ts`, `web/loot_drawer.ts`, `web/consumables_fx.ts`, `web/loadout_ui.ts`) keep every file `<= 300` lines and preserve Fast/Vault Run + `TestContentParity` 100% intact.

**Tech Stack:** Go 1.24 (30Hz authoritative server + WASM `!js`), TypeScript + Vite + Three.js/Canvas2D (1080p HD `renderScale = 2`), Node `--test`, Go `testing`, Playwright E2E.

**Spec:** [docs/superpowers/specs/2027-01-01-frostline-extended-world-loot-design.md](../specs/2027-01-01-frostline-extended-world-loot-design.md) (§5)

## Global Constraints
- **30Hz Server Tick Budget:** `raid.go:hz = 30`; `BenchmarkSectorStep` `< 1.5 ms/tick`.
- **Content Parity Guard:** `TestContentParity` SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) MUST remain unchanged.
- **Comparable `Profile` Invariant:** `Profile` and `career` MUST remain Go `==`-comparable (fixed-size arrays, no maps/slices in `Profile`) so `expedition.go` CAS (`current != expected`) and existing profile tests work unchanged.
- **Coding Standards (`CODING_STANDARDS.md` & `TestStructure` & ESLint `--max-warnings 0`):** Every `.go`, `.ts`, and `.css` file `<= 300` lines, line length `<= 160` chars, function length `<= 60` lines, complexity `<= 15`, nesting `<= 4`, `gofmt`, Prettier, WASM `!js` isolation (`npm run build:wasm` passes).
- **Backward Compatibility:** Fast Frontier (`3,840×900`, instant free borrow, legacy gadgets), Vault Run (`360×170`), and existing Real starter Salvage Crate extraction flows (`extract.spec.js`, `workshop.spec.js`, `foothills_test.go`) MUST remain green!

## Review Focus
1. **Secure Case whitelist spoof:** A client trying to stow a Weapon, Armor, Ammo Box, Material, Consumable, Relic, or Rift Core into the Secure Case via raw wire command MUST be rejected server-side; only `schematic`, `intel`, and `keycard` items (`SecureAllowed == true`) succeed, and only after the 1.5s (45-tick) uninterrupted channel (pinned in Task 2).
2. **Permanent vs. lost-on-death custody:** Dying in Real Frontier MUST keep `PackTier`, `CutterTier`, `SecureTier`, and items inside `Secure` while losing carried weapons, armor, ammo boxes, consumables, Pack haul, `Headlamp`, and `Grapple Winch` (pinned in Task 1 & Task 3).
3. **Pack-slotted Caliber Ammo & Handgun infinity:** Real starter `Handgun` MUST always remain infinite; deployed/found non-Handgun Real firearms MUST pull reserve reloads from matching Pack Caliber Ammo Boxes (`sidearm/kinetic/energy/ordnance`) without breaking Fast mode or existing `TestFieldFoundWeaponLifecycle` semantics (pinned in Task 3).
4. **Stash Overflow Recovery Tray safety:** Extracting when Armory Stash (`40` base cap) is full MUST route overflow items into `Career.Overflow`, block the next Real deploy until cleared/sold, and NEVER silently delete extracted loot (pinned in Task 3 & Task 5).
5. **Multi-item Container concurrent loot & 20-slot corpse drop:** Two pilots looting the same Container simultaneously MUST resolve atomically without duplicating items, and a dead pilot carrying a 20-slot Pack MUST drop 1 `"pilot_pack"` Container instead of flooding physics caches (pinned in Task 2 & Task 4).

---

### Task 1: Loot Registry (`content/loot.json`), Comparable Profile Extensions, Pack/Secure/Custody Core & M2 Hooks

**Files:**
- Create: `content/loot.json`
- Create: `loot_catalog.go`
- Create: `m2_hooks.go`
- Create: `pack.go`
- Create: `pack_test.go`
- Modify: `content.go` (embed & validate `Loot lootCatalog`)
- Modify: `research.go` (add comparable fixed-size M2 fields on `career`: `MatBank [8]int`, `BeltStock [5]int`, `AmmoStock [4]int`, `Headlamps int`, `PackTier, CutterTier, SecureTier uint8`, `RelicMask, SchematicMask uint32`, `Keycards int`, `ModCopies [64]moddedCopy`, `Overflow [24]packItem`)
- Modify: `protocol.go` (expose `Loot lootCatalog` on `catalogMessage`, `Pack *packView`, `Containers []containerView`, `Flares []flareView`, `Smokes []smokeView` on `frame`)

**Interfaces:**
- Produces:
  - `type lootItemDef struct { ID, Name, Category, Caliber, Detail, Color string; StackMax, StashStack, Value, Power int; SecureAllowed, Apex bool; Sectors []string }`
  - `type packItem struct { DefID, Category string; ToolID, ArmorID, Qty, Strength int; Mods [4]string; Lining string }`
  - `type moddedCopy struct { UID string; Kind string; ItemID int; Mods [4]string; Lining string }`
  - `type packState struct { Capacity int; Items []packItem; SecureCap int; Secure []packItem; Belt [3]packItem; Headlamp bool; CutterTier int; StowTicks, StowIdx int; MedTicks int }`
  - `func packCapacityFor(tier uint8) int` (`0/1 → 10`, `2 → 14`, `3 → 17`, `4 → 20`)
  - `func secureCapacityFor(tier uint8) int` (`0/1 → 1`, `>=2 → 2`)
  - `func stashCapFor(armoryLv int) int` (`<=1 → 40`, `2 → 65`, `3 → 95`, `4 → 130`, `>=5 → 180`)
  - `func lootByID(id string) (lootItemDef, bool)`
  - `func matIndex(id string) int` (`0..7` for the 8 Sector Materials, `-1` otherwise)
  - `func consumableIndex(id string) int` (`0..4` for `medkit, breaching_charge, chem_flare, o2_canister, smoke_dampener`)
  - `func ammoIndex(caliber string) int` (`0..3` for `sidearm, kinetic, energy, ordnance`)
  - `func toolCaliber(toolID int) string`

- [ ] **Step 1:** Write failing tests in `pack_test.go` verifying `content/loot.json` validates (8 materials, 7 schematics/intel/keycards, 4 ammo boxes, 8 tools/upgrades, 5 consumables, 14 relics), `Profile` stays `==`-comparable, `packCapacityFor`/`secureCapacityFor`/`stashCapFor`, stack-merge/overflow Pack operations, permanent vs lost-on-death custody helpers, and `TestContentParity` unchanged.
- [ ] **Step 2:** Run `go test -run "^(TestLootCatalog|TestPackOperations|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement `content/loot.json`, `loot_catalog.go`, `m2_hooks.go`, `pack.go`, and wire `content.go`, `research.go`, `protocol.go`.
- [ ] **Step 4:** Run `gofmt -w` on modified Go files; run `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 1.

---

### Task 2: Multi-Item World Containers, Dead Pilot Packs, Atomic Loot Commands & 1.5s Secure Case Stow

**Files:**
- Create: `containers.go`
- Create: `containers_test.go`
- Modify: `sector_world.go` / `sector_pois.go` (populate 16–24 grounded multi-item Containers across Sector POIs & caves — toolboxes, armory cases, server racks, medical pouches, ammo tins, vault safes — keyed to each Sector's native Materials & Relics!)
- Modify: `raid.go` / `commands.go` (add `LootAction string`, `LootContainer, LootSlot, PackSlot int` on `Input` for `"loot"` command: `take`, `swap`, `drop`, `stow`, `equip_pack`; tick `StowTicks` in `stepPilot`, canceling on fire/dash/sprint/hit!)
- Modify: `inventory.go` / `supplies.go` (on Real Frontier death, drop carried Pack/Belt/Headlamp/Weapons into a single `"pilot_pack"` Container while preserving `Secure` items!)
- Modify: `snapshot.go` (send nearby `Containers` within view + `Pack` view on `frame`)

**Interfaces:**
- Produces:
  - `type lootContainer struct { ID int; Kind string; Point; Locked bool; KeyID string; Items []packItem; Corpse bool }`
  - `func (r *Raid) populateSectorContainers(rng *rand.Rand, sec sectorDef)`
  - `func (r *Raid) handleLootAction(p *Pilot, in Input) bool` (`take`, `swap`, `drop`, `stow`, `equip_pack` — atomic lock-free mutation on container slice; unlocks `Locked` vault safe when pilot holds `vault_keycard` in Pack or Secure!)
  - `func (r *Raid) stepStow(p *Pilot, movedFast, fired, hurt bool)` (`45` ticks = `1.5s` channel moving `SecureAllowed` item into `p.pack.Secure`)

- [ ] **Step 1:** Write failing tests in `containers_test.go`: Sector container population across all 7 Sectors, concurrent two-pilot take atomicity (no item duplication!), full-pack swap, Secure Case whitelist spoof rejection (weapon/armor/ammo/material/Core all rejected), 1.5s stow success & damage/fire cancellation, locked vault safe unlock via keycard, and 20-slot dead pilot dropping 1 `"pilot_pack"` Container while keeping `Secure` items intact.
- [ ] **Step 2:** Run `go test -run "^TestContainer" .` — confirm RED.
- [ ] **Step 3:** Implement `containers.go` and wire `sector_world.go`/`sector_pois.go`, `raid.go`, `commands.go`, `inventory.go`, `snapshot.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 2.

---

### Task 3: Pack-Slotted Caliber Ammo Boxes, Cutter Tier Wiring, 5 Survival Consumables, Headlamp Scan & Stash Overflow Tray

**Files:**
- Create: `ammo_boxes.go`
- Create: `consumables.go`
- Create: `overflow.go`
- Create: `consumables_test.go`
- Modify: `hardness.go` (`cutterPower(p)` reads `p.pack.CutterTier`: `1→(1,false)`, `2→(2,false)`, `3→(3,true)`)
- Modify: `magazine.go` (in Real mode for non-Handgun weapons, reload pulls from matching Pack Caliber Ammo Box when reserve is `0`; `selectSlot` enforces `Primary + Backup` active combat slots when `p.pack.Capacity > 0` while extra weapons sit in Pack!)
- Modify: `gadgets.go` (in Real mode, `UseGadget` / `UseBeltSlot` triggers active `Belt` Survival Consumable instead of legacy 3 gadgets; Fast mode keeps legacy 3 gadgets unchanged!)
- Modify: `stealth.go` & `exposure.go` (`Chem Flare` illuminates 14-tile radius for 30s; `Smoke Dampener` cuts enemy sight `0.35×` for 6s; `O₂ Canister` restores 100% underwater breath; `Headlamp` widens cave vision cone + triggers buried-cache/hatch pulse scan!)
- Modify: `expedition.go`, `real_settlement.go`, `workshop.go`, `rooms.go` (checkout Headlamp/Belt/Ammo Boxes + permanent Pack/Cutter/Secure tiers; settle extracted Materials/Schematics/Relics/Consumables/Ammo + `Overflow` Recovery Tray when Armory Stash cap `40` is full; block next Real deploy until `Overflow` is cleared/sold via `Work: "clear_overflow"` / `"sell_overflow"`!)

**Interfaces:**
- Produces:
  - `func (p *Pilot) consumePackAmmo(caliber string, needed int) int`
  - `func (r *Raid) useBeltConsumable(p *Pilot, slot int) bool` (`0..2`, handles all 5 Survival Consumables)
  - `func (r *Raid) stepConsumables(p *Pilot)` (medkit 75-tick channel, timed 90-tick breaching charges breaching `'v'` seals, 900-tick chem flares, 180-tick smoke clouds, headlamp scan pulse)
  - `func (p *Profile) settlePackLoot(rep *RunReport, cap int) (overflowed int)`

- [ ] **Step 1:** Write failing tests in `consumables_test.go`: Pack Caliber Ammo Box reloading in Real (Handgun remains infinite), Cutter Mk I/II/III hardness progression (`Mk III` breaches `'v'`!), all 5 Survival Consumables (`Medkit` 2.5s heal & cancel on hit, `Breaching Charge` 3s blast cracking `'v'`, `Chem Flare` 30s light, `O₂ Canister` full breath, `Smoke Dampener` 0.35× sight cut), `Headlamp` lost-on-death + scan pulse + independent of `Grapple Winch`, and Armory Stash full → `Overflow` Recovery Tray blocking next Real deploy until cleared.
- [ ] **Step 2:** Run `go test -run "^(TestConsumables|TestPackAmmo|TestStashOverflow)" .` — confirm RED.
- [ ] **Step 3:** Implement `ammo_boxes.go`, `consumables.go`, `overflow.go` and wire `hardness.go`, `magazine.go`, `gadgets.go`, `stealth.go`, `expedition.go`, `real_settlement.go`, `workshop.go`, `rooms.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 3.

---

### Task 4: Grounded World Container Props, Consumable FX (`Flare / Smoke / Charge`) & Live-Raid Inline Loot Drawer UI

**Files:**
- Create: `web/loot_containers.ts` (1080p HD grounded container props: `toolbox`, `armory_case`, `ore_seam`, `server_rack`, `medical_pouch`, `ammo_tin`, `vault_safe`, `pilot_pack`)
- Create: `web/consumables_fx.ts` (live Chem Flares, Smoke Dampener clouds, Breaching Charge countdown LEDs, quick Belt HUD `5/6/7` + Medkit/Stow channel bar)
- Create: `web/loot_drawer.ts` & `web/loot_drawer.css` (fast inline live-raid Loot & Pack Drawer on `F` / `I`: Take, Swap, Drop, 1.5s Stow into Secure Case, Swap packed weapon into Primary/Backup)
- Modify: `web/catalog.ts`, `web/protocol.ts`, `web/scene.ts`, `web/client.ts` (wire `Loot`, `Pack`, `Containers`, `Flares`, `Smokes`, `loot` command)
- Modify: `web/cave_lights.ts` (Chem Flare 14-tile cave light holes + Headlamp 1.45× wider `PilotLight` radius!)
- Modify: `web/hud.ts`, `web/input.ts`, `web/index.html` (bind `5/6/7` Belt consumables, `I` Pack drawer, `F` container drawer, Headlamp scan toggle)

**Interfaces:**
- Produces:
  - `export function drawContainers(c: Paint, f: Frame, now: number)`
  - `export function drawConsumableFX(c: Paint, f: Frame, now: number)`
  - `export function updateLootDrawer(f: Frame, send: (cmd: unknown) => void)`

- [ ] **Step 1:** Write failing unit tests in `tests/pack_ui.unit.mjs` for container sorting, Pack slot formatting, Secure Case whitelist UI guard, and Belt slot labels.
- [ ] **Step 2:** Run `node --experimental-strip-types --test tests/pack_ui.unit.mjs` — confirm RED.
- [ ] **Step 3:** Implement `web/loot_containers.ts`, `web/consumables_fx.ts`, `web/loot_drawer.ts`, `web/loot_drawer.css`, and wire client rendering/input/protocol.
- [ ] **Step 4:** Format with Prettier, run `npm run build`, ESLint `--max-warnings 0`, and all Node unit tests — confirm GREEN.
- [ ] **Step 5:** Commit Task 4.

---

### Task 5: Redesigned Paper-Doll + Filterable Armory Stash Loadout Hub & Post-Raid Recovery Tray UI

**Files:**
- Create: `web/loadout_ui.ts` & `web/loadout_ui.css`
- Modify: `web/briefing.ts`, `web/loadout.ts`, `web/index.html`, `web/hud.ts` (render two-column Paper-Doll Pilot Rig + Filterable Armory Stash in Real `LOADOUT` tab, preserving Fast mode's instant-borrow selector cleanly; show **Post-Raid Recovery Tray** banner with one-click Sell/Move controls when `Overflow` is non-empty and block `#drop` with `"CLEAR RECOVERY TRAY"`!)
- Modify: `package.json` (include `tests/pack_ui.unit.mjs` in `npm run check`)

- [ ] **Step 1:** Add Paper-Doll stat calculation (`HP / Armor / Pack Slots / Max Dig Tier / Cave Light`) and Stash category filtering tests to `tests/pack_ui.unit.mjs`.
- [ ] **Step 2:** Run `node --experimental-strip-types --test tests/pack_ui.unit.mjs` — confirm RED.
- [ ] **Step 3:** Implement `web/loadout_ui.ts`, `web/loadout_ui.css`, and integrate cleanly into `web/briefing.ts` / `web/index.html` / `web/hud.ts` (preserving existing `#Gear`, `#slots`, `#Suit` IDs/selectors so existing Playwright tests `extract.spec.js`, `workshop.spec.js`, `real.spec.js`, `gamepad.spec.js` remain 100% green!).
- [ ] **Step 4:** Format with Prettier, run `npm run build`, ESLint `--max-warnings 0`, and Node unit tests — confirm GREEN.
- [ ] **Step 5:** Commit Task 5.

---

### Task 6: M2 Playwright E2E Suite (`tests/m2_loot_pack.spec.js`), `DESIGN.md` Update & Full Verification

**Files:**
- Create: `tests/m2_loot_pack.spec.js`
- Modify: `DESIGN.md` (document M2 Loot Catalog, Pack/Secure/Tool custody, Multi-Item Containers, Caliber Ammo, 5 Survival Consumables, Stash Overflow Tray, and Paper-Doll Loadout UI)

- [ ] **Step 1:** Write Playwright E2E tests in `tests/m2_loot_pack.spec.js`:
  1. Real `LOADOUT` tab displays Paper-Doll Rig (`Pack Mk I · 10 slots`, `Cutter Mk I`, `Secure Case · 1 slot`, `Belt ×3`) and Filterable Armory Stash with category tabs (`All / Weapons / Armor / Tools / Consumables / Materials / Schematics / Relics`) while Fast mode keeps free instant borrow.
  2. Deploying into `Outer Ridge` renders live Belt HUD, grounded world Containers, opens the inline Loot Drawer (`I` / `F`), lets the pilot loot an item into Pack slots, and enforces Secure Case whitelist cleanly.
  3. Fast Frontier and Vault Run regression check intact.
- [ ] **Step 2:** Update `DESIGN.md`.
- [ ] **Step 3:** Run FULL `npm run check` (WASM, `tsc`, Vite, ESLint `--max-warnings 0`, ALL Node unit tests, `go vet`, FULL `go test .`, AND ALL Playwright E2E tests!).
- [ ] **Step 4:** Commit Task 6.
