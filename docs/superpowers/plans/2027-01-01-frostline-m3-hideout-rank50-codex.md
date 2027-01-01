# Frostline Milestone 3 — Month-Long Progression (Rank 1–50), Hideout Stations, Weapon Mods, Anomaly Sectors & Codex Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver Milestone 3 of the approved extended Frostline design — Rank `1–50` month-long progression curve (~60–90 hrs across 4 Chapters), 24 progressive story missions (`content/chapters.json`), 4 upgradable Hideout Stations Lv `1–5` (`content/hideout.json`: Research Lab, Armory `40→180` Stash cap, Fabrication Bench, Survey Command unlocking Sectors + 2 active Contracts), Schematic decoding (50% Core discount), Pack/Cutter/Secure/Consumable/Ammo/Lining crafting, per-copy physical Weapon Mods (`Barrel / Mag / Optic / Masterwork`) & Elemental Armor Linings (`Cold / Toxic / Thermal`) surviving drops & PvP looting, expanded 15-node × 3-rank Skill Trees (`24` pts, free respec `<= Rank 15`, Amber respec thereafter), hourly rotating Mutated Anomaly Sectors (`+40%` yield, zero queue splitting), 4-week balance simulation test, lobby Hideout / Mod Bench / Skill Tree / Anomaly Map / Codex Trophy Room UI, and full `npm run check`.

**Architecture:** Additive versioned registries `content/hideout.json` and `content/chapters.json` embedded into native + WASM builds; fixed-size comparable fields on `career` (`Stations [4]uint8`, `DecodedMask uint32`, `ChapterStage uint8`, `SectorsVisited uint16`, `CodexClaims uint32`) + expanded `Skills [15]uint8` keep `Profile ==`-comparable; decoupled Go files (`career_curve.go`, `hideout_catalog.go`, `hideout.go`, `mods.go`, `anomalies.go`, `chapters.go`, `m3_hooks.go`) and TS modules (`web/hideout_ui.ts`, `web/mod_bench.ts`, `web/codex.ts`, `web/codex.css`) keep every file `<= 300` lines and preserve Fast Frontier, Vault Run, and `TestContentParity` 100% intact.

**Tech Stack:** Go 1.24 (30Hz authoritative server + WASM `!js`), TypeScript + Vite + Canvas2D/Three.js, Node `--test`, Go `testing`, Playwright E2E.

**Spec:** [docs/superpowers/specs/2027-01-01-frostline-extended-world-loot-design.md](../specs/2027-01-01-frostline-extended-world-loot-design.md) (§6)

## Global Constraints
- **30Hz Server Tick Budget:** `raid.go:hz = 30`; `BenchmarkSectorStep` `< 1.5 ms/tick`.
- **Content Parity Guard:** `TestContentParity` SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) MUST remain unchanged.
- **Comparable `Profile` Invariant:** `Profile` and `career` MUST remain Go `==`-comparable (fixed-size arrays, no maps/slices in `Profile`).
- **Coding Standards (`CODING_STANDARDS.md` & `TestStructure` & ESLint `--max-warnings 0`):** Every `.go`, `.ts`, and `.css` file `<= 300` lines, line length `<= 160` chars, function length `<= 60` lines, complexity `<= 15`, nesting `<= 4`, `gofmt`, Prettier, WASM `!js` isolation (`npm run build:wasm` passes).
- **Backward Compatibility:** Fast Frontier (`3,840×900`, instant free borrow, legacy 5-stage campaign), Vault Run (`360×170`), and existing Command Deck / M1 / M2 flows MUST remain green!

## Review Focus
1. **Month-long Rank 1–50 pacing & anti-farm gating:** Ch 1 farm-and-extract loops MUST NOT unlock Ch 3–4 Hideout Stations or Sectors without Sector-specific Materials and Schematics; 4-week simulation test verifies 60–90 hr curve (pinned in Task 1 & Task 4).
2. **Per-copy Weapon Mod & Armor Lining custody:** Weapon Mods (`Barrel/Mag/Optic/Masterwork`) and Armor Linings (`Cold/Toxic/Thermal`) attach to physical `ModCopies` / `packItem` instances and survive deploy, drop, PvP looting, and extraction without modifying `tools[:inventorySize]` or `armorShop` (pinned in Task 3).
3. **Armory Stash capacity & Hideout authority:** `stashCapFor(stationLevel(armory))` (`40→65→95→130→180`) drives real overflow checks; Survey Command station level + Rank gate Sector deployment (`1-2 / 3-4 / 5-6 / 7 / Anomaly + 2 contracts`); Schematic decoding grants permanent 50% Core research discount (pinned in Task 2).
4. **Expanded 15-node × 3-rank Skill Trees (`24` pts):** Indices `0..8` preserved verbatim; indices `9..14` wired to real gameplay modifiers; free respec `<= Rank 15`, `15` Amber respec `> Rank 15` (pinned in Task 4).
5. **Hourly Mutated Anomaly Sectors (zero queue splitting):** Rotates deterministically by UTC hour onto 1–2 existing Ch 3–4 Sector rooms (`Seismic Overload`, `Deep Whiteout`, `Volatile Spores`) with `+40%` yield and visible environmental/UI cues (pinned in Task 4 & Task 5).

---

### Task 1: Rank 1–50 Curve (`career_curve.go`), `content/hideout.json`, `content/chapters.json`, Sector Rank Remap & M3 Hooks

**Files:**
- Create: `content/hideout.json` (4 stations × 5 levels: `research_lab`, `armory`, `fabrication_bench`, `survey_command`, plus craftable Pack/Cutter/Secure/Consumable/Ammo/Lining/Mod recipes)
- Create: `content/chapters.json` (4 Chapters × 6 = 24 progressive Real story missions)
- Create: `career_curve.go` (50-level `Thresholds`, `remapRank`, `stationLevel`, 8-material recipe cost mapping with legacy `Scrap/Circuits/Alloy` compatibility)
- Create: `hideout_catalog.go` (loaders & validators for `content/hideout.json` and `content/chapters.json`)
- Create: `m3_hooks.go` (`raidM3`, `pilotM3`, safe default hooks embedded via `rc_hooks.go`)
- Create: `career_curve_test.go`
- Modify: `content.go` (embed & validate `Hideout` and `Chapters`)
- Modify: `content/sectors.json` (update `minLevel` to `1, 4, 10, 14, 22, 30, 40` and add `minSurveyLv`: `1, 1, 2, 2, 3, 3, 4`)
- Modify: `research.go` (`maxLevel = 50`, add comparable `Stations [4]uint8`, `DecodedMask uint32`, `ChapterStage uint8`, `SectorsVisited uint16`, `CodexClaims uint32`, `SecondMission int`; wire `career_curve.go` thresholds & remapped ranks)
- Modify: `protocol.go`, `snapshot.go` (expose `Hideout`, `Chapters`, `Anomaly` on catalog/frame)
- Update affected Rank-10 tests (`sectors_test.go`, `rank_test.go`, `workshop_test.go`, `journey_test.go`, `tiers_test.go`) to Rank 1–50!

**Interfaces:**
- Produces:
  - `const (stationResearch = 0; stationArmory = 1; stationFabrication = 2; stationSurvey = 3; stationCount = 4; maxStationLv = 5)`
  - `func buildThresholds() [maxLevel]int` (Rank 1 = `0`, Rank 10 ≈ `1,800`, Rank 25 ≈ `12,000`, Rank 40 ≈ `36,000`, Rank 50 ≈ `62,000` XP matching ~60–90 hrs at ~750–950 XP/hr!)
  - `func remapRank(oldLevel int) int` (`(oldLevel-1)*4 + 1`)
  - `func (c career) stationLv(idx int) int` (`1..5`)
  - `func (c career) sectorUnlockReason(sec sectorDef) string` (checks both `MinLevel` AND `Survey Command` level)

- [ ] **Step 1:** Write failing tests in `career_curve_test.go` verifying `content/hideout.json` (4 stations × 5 levels + craft definitions), `content/chapters.json` (24 missions across 4 chapters), monotonic 50-rank curve, `remapRank`, `Profile` comparability, and `TestContentParity` unchanged.
- [ ] **Step 2:** Run `go test -run "^(TestCareerCurve|TestHideoutCatalog|TestChaptersCatalog|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement files and update `content.go`, `content/sectors.json`, `research.go`, `protocol.go`, `snapshot.go`, and affected Rank tests.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 1.

---

### Task 2: Hideout Upgrade & Crafting Engine (`hideout.go`), Schematic Decoding, Armory Stash Cap & 24-Mission Chapter Tracker (`chapters.go`)

**Files:**
- Create: `hideout.go` (`upgradeStation`, `decodeSchematic`, `craftGearItem` for Pack Mk II–IV, Cutter Mk II–III, Secure Case Mk II, 5 Survival Consumables, 4 Caliber Ammo Boxes, Headlamp, and Elemental Armor Linings; Research Lab tier gate + 50% Core discount when matching Schematic decoded)
- Create: `chapters.go` (`stepChapterMission`, `advanceChapterStage` across 24 story missions in `content/chapters.json`, Sector visit tracking, Codex trophy milestone claim `claim_codex`)
- Create: `hideout_test.go`
- Modify: `workshop.go` (wire new `Work` actions: `"upgrade_station"`, `"decode_schematic"`, `"craft_m3"`, `"claim_codex"`)
- Modify: `overflow.go`, `overflow_tray.go` (replace hardcoded `stashCapFor(1)` with `stashCapFor(prof.Career.stationLv(stationArmory))` so Armory Lv 1–5 expands Stash `40→65→95→130→180`!)
- Modify: `sectors.go` (enforce `Survey Command` station level alongside `MinLevel` in `sectorLockReason`)
- Modify: `real_settlement.go`, `expedition.go`, `contracts.go` (settle `SectorsVisited` bitmask, advance `ChapterStage` on extract, support 2nd active contract when `Survey Command Lv 5`, credit `3 Abyssal Alloy` on Fast prize claim)

**Interfaces:**
- Produces:
  - `func (p *Profile) upgradeStation(idx int) bool`
  - `func (p *Profile) decodeSchematic(defID string) bool`
  - `func (p *Profile) craftM3Item(defID string) bool`
  - `func (p *Profile) effectiveResearchCores(projectIdx int) int` (50% off rounded up, min 1, when decoded schematic matches project)

- [ ] **Step 1:** Write failing tests in `hideout_test.go`: upgrading all 4 stations Lv `1→5` consuming exact Sector Materials + Cores/Amber, Armory Lv `1→5` expanding Stash cap `40→180`, Research Lab decoding Schematic for 50% Core discount, Fabrication Bench crafting Pack Mk II–IV / Cutter Mk II–III / Secure Mk II / Consumables / Ammo Boxes, Survey Command unlocking Sectors & 2nd Contract, and 24-mission Chapter progression + Codex claims.
- [ ] **Step 2:** Run `go test -run "^(TestHideout|TestChapters)" .` — confirm RED.
- [ ] **Step 3:** Implement `hideout.go`, `chapters.go`, and wire `workshop.go`, `overflow.go`, `overflow_tray.go`, `sectors.go`, `real_settlement.go`, `expedition.go`, `contracts.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 2.

---

### Task 3: Per-Copy Physical Weapon Mods (`mods.go`) & Elemental Armor Linings (`Cold / Toxic / Thermal`)

**Files:**
- Create: `mods.go` (install Barrel `[silencer, compensator, long_barrel]`, Mag `[extended, fast_draw, overcharge]`, Optic `[thermal, low_light, focusing]`, Masterwork `[masterwork_frame]` onto physical `Career.ModCopies` instances gated by Armory Lv `2/3/4/5`; install Elemental Armor Linings `[cold, toxic, thermal]` onto armor copies gated by Fabrication Bench Lv `2/3/4`; runtime combat/stealth/hazard modifiers!)
- Create: `mods_test.go`
- Modify: `workshop.go` (wire `"install_mod"` and `"install_lining"` workshop commands)
- Modify: `expedition.go`, `starter.go`, `inventory.go`, `container_state.go`, `overflow.go` (propagate `ModCopies` `Mods` & `Lining` onto deployed Pilot weapons/armor, preserve them on death drops into `"pilot_pack"` containers, and settle looted modded copies back into `Career.ModCopies`!)
- Modify: `combat.go` / `magazine.go` / `stealth.go` / `exposure.go` (apply Barrel silencer noise cut / compensator spread cut / long barrel velocity, Mag extended clip / fast-draw reload / overcharge damage, Optic crit/weakpoint bonus, Masterwork +10% all-round, and Cold/Toxic/Thermal lining 40% hazard & elemental damage reduction!)

**Interfaces:**
- Produces:
  - `func (p *Profile) installWeaponMod(toolID int, slot int, modID string) bool`
  - `func (p *Profile) installArmorLining(armorID int, lining string) bool`
  - `func (p *Pilot) activeWeaponMods() [4]string`
  - `func (p *Pilot) elementalResist(kind string) float64` (`0.40` reduction when matching lining equipped)

- [ ] **Step 1:** Write failing tests in `mods_test.go`: Armory Lv 2–5 gating for Barrel/Mag/Optic/Masterwork mods, Fabrication Lv gating for Cold/Toxic/Thermal linings, combat/reload/stealth/hazard modifier effects, and full PvP drop → rival loot → extract preservation of physical `Mods` & `Lining` while keeping `TestContentParity` untouched!
- [ ] **Step 2:** Run `go test -run "^(TestWeaponMods|TestArmorLinings|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement `mods.go` and wire `workshop.go`, `expedition.go`, `starter.go`, `inventory.go`, `container_state.go`, `overflow.go`, `combat.go`, `magazine.go`, `stealth.go`, `exposure.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 3.

---

### Task 4: Expanded 15-Node × 3-Rank Skill Trees (`24` pts), Hourly Mutated Anomaly Sectors (`anomalies.go`) & 4-Week Progression Simulation

**Files:**
- Create: `anomalies.go` (deterministic hourly rotation of `seismic_overload`, `deep_whiteout`, `volatile_spores` onto 1–2 high-tier Ch 3–4 Sector rooms — zero queue splitting! — applying environmental modifiers + `+40%` Rare/Alloy/Shard container/ore yield + snapshot `Anomaly` view!)
- Create: `progression_sim_test.go` (Spec §8 Counterexample Attack: simulate 4-week multi-sector progression vs repetitive Ch 1 farm-and-extract loop confirming Ch 1 farming cannot unlock Ch 3–4 Stations/Sectors and Rank 1–50 curve hits Week 1/2/3/4 milestones!)
- Modify: `rc_hooks.go` (`skillCount = 15`, add 6 new `skillDef` entries for indices `9..14`)
- Modify: `skills.go` (`skillPoints(level) = min(24, max(0, (level-1)/2))`; free respec `<= Rank 15`, `15` Amber respec `> Rank 15`; wire `deep_auger`, `ore_vein`, `silent_tread`, `rebreather`, `recoil_damp`, `field_medic` gameplay hooks!)
- Modify: `workshop.go` (`validSkillTarget` supports `0..14`)
- Modify: `sector_world.go`, `rooms.go`, `protocol.go`, `snapshot.go` (stamp active `Anomaly` onto rotating Sector rooms & expose `Anomalies map[string]anomalyView` in lobby/catalog + `Anomaly *anomalyView` in live `frame`!)
- Update `skills_test.go` for 15 nodes, 24 points, and Rank 15 free / Rank >15 Amber respec!

**Interfaces:**
- Produces:
  - `type anomalyView struct { ID, Name, Detail string; YieldPct int; EndsUnix int64 }`
  - `func activeAnomalies(now time.Time) map[string]anomalyView`
  - `func sectorAnomaly(sectorID string, now time.Time) *anomalyView`

- [ ] **Step 1:** Write failing tests in `progression_sim_test.go` and update `skills_test.go` for 15 nodes, 24 pts, Rank 15 vs 16 respec cost, hourly Anomaly rotation determinism & `+40%` yield, and 4-week Ch 1 anti-farm gate.
- [ ] **Step 2:** Run `go test -run "^(TestSkill|TestAnomaly|TestFourWeekProgression)$" .` — confirm RED.
- [ ] **Step 3:** Implement `anomalies.go`, update `rc_hooks.go`, `skills.go`, `workshop.go`, `sector_world.go`, `rooms.go`, `protocol.go`, `snapshot.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 4.

---

### Task 5: Lobby Hideout Stations Hub, Mod Bench, 15-Node Skill Tree, Anomaly Map Badges & Codex Trophy Room UI

**Files:**
- Create: `web/hideout_ui.ts`, `web/hideout_ui.css` (4 Hideout Station upgrade cards Lv 1–5 in Workshop tab, Schematic Decoder, Fabrication Craft drawer for Packs/Cutters/Secure/Consumables/Ammo/Linings, and Weapon Mod Bench for Barrel/Mag/Optic/Masterwork!)
- Create: `web/codex.ts`, `web/codex.css` (Upgrades `#journal-panel` into visual **Codex Trophy Room**: Sector discovery matrix, 14 Sector Relics trophy gallery with silhouette/lit states, 24-mission Chapter Story Tracker, Schematics decoded, Named Legendaries, Bestiary, Recorders, and claimable milestone badges!)
- Create: `tests/m3_hideout_codex.unit.mjs` (TDD unit tests for Hideout upgrade gating, Schematic 50% Core discount calc, 15-node Skill Tree 24-pt & Rank 15 respec calc, Anomaly badge formatting, and Codex completion/trophy counts!)
- Modify: `web/catalog.ts`, `web/rank.ts`, `web/protocol.ts`, `web/scene.ts` (expose `Hideout`, `Chapters`, `Anomalies`, `Anomaly`, new `Career` M3 fields, Rank `1–50` helpers)
- Modify: `web/skills.ts` (render all 15 nodes across 3 branches, `24` max pts, dynamic `"Reset Skills (Free)"` vs `"Reset Skills (15 ◆)"` past Rank 15)
- Modify: `web/mission_map.ts`, `web/mission_map.css` (render Survey Command lock reason alongside Rank lock, glowing **Mutated Anomaly** badge + `+40% Yield` on active anomaly Sectors, and 2nd Contract selector when Survey Command Lv 5!)
- Modify: `web/workshop.ts`, `web/journal.ts`, `web/rc_wp7_m2.ts` (or new `web/rc_wp8_m3.ts`) to cleanly mount Hideout Stations, Mod Bench, and Codex Trophy Room inside existing Command Deck tabs without breaking any existing selectors!
- Modify: `package.json` (include `tests/m3_hideout_codex.unit.mjs` in `npm run check`)

- [ ] **Step 1:** Write failing unit tests in `tests/m3_hideout_codex.unit.mjs` — confirm RED.
- [ ] **Step 2:** Implement `web/hideout_ui.ts`, `web/hideout_ui.css`, `web/codex.ts`, `web/codex.css`, `web/rc_wp8_m3.ts`, and update `web/catalog.ts`, `web/rank.ts`, `web/protocol.ts`, `web/scene.ts`, `web/skills.ts`, `web/mission_map.ts`, `web/workshop.ts`, `web/journal.ts`, `package.json`.
- [ ] **Step 3:** Format with Prettier, run `npm run build`, `npx eslint web/*.ts tests/*.js *.config.js --max-warnings 0`, and ALL Node unit tests — confirm GREEN.
- [ ] **Step 4:** Commit Task 5.

---

### Task 6: M3 Playwright E2E Suite (`tests/m3_hideout_codex.spec.js`), `DESIGN.md` Update & Full `npm run check`

**Files:**
- Create: `tests/m3_hideout_codex.spec.js`
- Modify: `DESIGN.md` (document M3 Rank 1–50 curve, 24 Story Chapters, 4 Hideout Stations Lv 1–5, Schematic Decoding, Per-Copy Weapon Mods & Armor Linings, 15-Node Skill Trees, Hourly Anomaly Sectors, and Codex Trophy Room)
- Update `tests/m1_sectors_surge.spec.js` (`Requires Real Level 40` for Blackout Citadel) & any updated Rank/Skill assertions in `tests/frostline_rc.spec.js`

- [ ] **Step 1:** Write Playwright E2E tests in `tests/m3_hideout_codex.spec.js`:
  1. Workshop tab shows all 4 Hideout Stations (`Research Lab`, `Armory`, `Fabrication Bench`, `Survey Command`) at Lv 1, Fabrication Craft list, Schematic Decoder, and Weapon Mod Bench.
  2. Skills tab shows all 15 skill nodes across Excavator / Ranger / Enforcer (5 per branch) with `24` max points and Rank 15 free respec copy.
  3. Journal/Codex tab renders the Relic Trophy Gallery (`14` trophies), Sector Discovery tracker, and 24-Mission Chapter Tracker; Mission Map displays Rank 1–50 / Survey Command locks and Anomaly badge.
  4. Fast Frontier and Vault Run regression check intact.
- [ ] **Step 2:** Update `DESIGN.md`.
- [ ] **Step 3:** Run FULL `npm run check` AND `go test -bench=BenchmarkSectorStep -benchtime=1x .` — confirm 0 failures, 0 warnings, `< 1.5 ms/tick`.
- [ ] **Step 4:** Commit Task 6.
