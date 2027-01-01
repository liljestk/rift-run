# Frostline Milestone 4 — PvPvE Persistent Standing, Breakable Field Truce, Downed Revive, Outpost Turrets & Bounty Pings Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver Milestone 4 of the approved extended Frostline design — Persistent Standing (`-100..+100`) across 5 tiers (*Trusted / Neutral / Suspicious / Renegade / Marked Man*) with SQLite persistence, vendor discount/markup (`-15% / 0% / +15% / +35%`), faster Emergency Lifts for Trusted (`-3s`), self-defense `aggressorUntil` (`20s`, Pact-inherited), Renegade/Marked Man free-fire immunity, indirect kill attribution, `+18`/raid Standing gain cap & Real Vault Run exemption; uncertain first contact (neutral steel-white visors until `< 24`-tile 1.5s close scan or gunfire); breakable 3-pilot **Field Truce** (`T` offer within 26 tiles / 12s expiry, mutual accept, shared pings, friendly fire ON with `-35` Betrayal penalty vs `-12` wild ambush, `+25%` Co-op Extract XP + `+10` Standing within 30s at same exit); `20s` **Downed** bleedout state (revivable by Pact partner or neutral stranger for `+8` Standing in `3s` / `1.5s` Medkit, or executable by hostile attacker); automated **Outpost Turrets** near safe surface shelters (attacking Renegades/Marked Men & defending Trusted pilots); **Vanguard Co-op / Reparation** & **Black Market / Raider** contracts; delayed approximate **40-tile Bounty Zone Pings** (every 45s, `>= 8`-tile fuzzy offset) on Survey Map for Marked Men; client HUD/visuals; Playwright E2E suite; and full `npm run check`.

**Architecture:** Comparable `Standing int` on `career` (`research.go`, `==`-comparable, SQLite persisted); `raidM4` and `pilotM4` state + safe default hooks in `m4_hooks.go` embedded via `rc_hooks.go` (0 lines added to `world.go`/`raid.go`); focused Go modules (`standing.go`, `truce.go`, `downed.go`, `outpost_turrets.go`, `bounty_contracts.go`) and TS modules (`web/standing_hud.ts`, `web/standing_hud.css`, `web/standing_lobby.ts`, `web/rc_wp9_m4.ts`) keep every file `<= 300` lines and preserve Fast Frontier, Vault Run, and `TestContentParity` 100% intact.

**Tech Stack:** Go 1.24 (30Hz authoritative server + WASM `!js`), TypeScript + Vite + Canvas2D/Three.js, Node `--test`, Go `testing`, Playwright E2E.

**Spec:** [docs/superpowers/specs/2027-01-01-frostline-extended-world-loot-design.md](../specs/2027-01-01-frostline-extended-world-loot-design.md) (§7 & §8)

## Global Constraints
- **30Hz Server Tick Budget:** `raid.go:hz = 30`; `BenchmarkSectorStep` `< 1.5 ms/tick`.
- **Content Parity Guard:** `TestContentParity` SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) MUST remain unchanged (`outpost_turret` appends AFTER `stalker` in `content/enemies.json`, leaving the 12 pinned base enemies untouched).
- **Comparable `Profile` Invariant:** `Profile` and `career` MUST remain Go `==`-comparable (fixed-size primitives/arrays only).
- **Coding Standards (`CODING_STANDARDS.md` & `TestStructure` & ESLint `--max-warnings 0`):** Every `.go`, `.ts`, and `.css` file `<= 300` lines, line length `<= 160` chars, function length `<= 60` lines, complexity `<= 15`, nesting `<= 4`, `gofmt`, Prettier, WASM `!js` isolation (`npm run build:wasm` passes).
- **Backward Compatibility:** Fast Frontier, Vault Run (`Standing`-exempt, instant death), and existing M1/M2/M3/Command Deck flows & tests MUST remain 100% green!

## Review Focus
1. **Self-defense & Free-Fire Immunity:** Killing an aggressor (`> 8` dmg within `20s`, inherited across Pact partners) or any Renegade (`-79..-50`) / Marked Man (`-100..-80`) MUST incur `0` Standing penalty; unprovoked wild kill (including indirect blast/barrel kill via `owner *Pilot`) incurs `-12`; Pact betrayal (`> 18` dmg in `4s` or lethal hit) immediately shatters the Pact with `-35` Standing (pinned in Task 1 & Task 2).
2. **Standing Gain Throttling & Vault Run Exemption:** Co-op / revive / clean extract Standing gains cap at `+18` per raid and require real active raid participation (`>= 3 min` active time + looting/combat activity); Real Vault Run (`Compact == true`) MUST NEVER mutate Standing (pinned in Task 1 & Task 2).
3. **Downed Bleedout, Revive & Execute:** Reducing a pilot to `0 HP` in a Real Sector raid enters `20s` (`600` ticks) Downed state (revivable at `35 HP` in `3s` / `1.5s` Medkit by Pact partner or neutral/trusted stranger for `+8` Standing, executable by hostile attacker), while Fast & Vault Run keep instant death (pinned in Task 2).
4. **Outpost Turret Friend-or-Foe & Fuzzy Bounty Zone:** Outpost Turrets near surface shelters MUST ignore Trusted/Neutral/Suspicious pilots, fire on Renegades/Marked Men, and defend Trusted pilots against aggressors; Marked Man Survey Map Bounty Zone MUST pulse every `45s` with a 40-tile circle whose center is offset `>= 8` tiles from exact position (never wallhack exact dot!) (pinned in Task 3).
5. **Uncertain First Contact UI:** Unscanned pilots in Real Frontier MUST render with neutral steel-white visor until `< 24`-tile 1.5s close scan reveals their Standing tell or they fire on you (pinned in Task 4).

---

### Task 1: Persistent Standing (`standing.go`), Self-Defense `aggressorUntil`, Vendor Pricing, Trusted Lift Speed & M4 Hooks

**Files:**
- Create: `m4_hooks.go` (`raidM4`, `pilotM4`, wire views `contactView`, `pactView`, `bountyZoneView`, `truceOfferView`, safe default hooks embedded via `rc_hooks.go`)
- Create: `standing.go` (5 Standing tiers `-100..+100`, `standingTier`, `standingPriceScale` `-15% / 0% / +15% / +35%`, `trustedLiftDelay` `-3s`, per-pair `aggressorUntil` `20s` window with Pact inheritance, Renegade/Marked Man free-fire immunity, `-12` wild kill penalty, indirect blast/barrel attribution, `+4` clean non-PvP extract, `+18`/raid positive Standing cap + 3-min active & loot/combat anti-win-trade gate, Marked Man bounty payout + `+12` Standing, Real Vault Run exemption!)
- Create: `standing_test.go`
- Modify: `research.go` (add comparable `Standing int` on `career`)
- Modify: `rc_hooks.go` (embed `raidM4`, `pilotM4` in `raidRC`, `pilotRC`)
- Modify: `gore.go` (call `hookOnPilotDamage(r, victim, attackerID, dmg)` in `inflict`)
- Modify: `spectate.go` (call `hookOnPilotKilled(r, victim, killerID)` in `eliminate`; add `StandingDelta int`, `BountyAmber int`, `CoopXPBonus int` to `RunReport`)
- Modify: `real_settlement.go` (settle clamped `StandingDelta` into `prof.Career.Standing` `-100..+100` for Real non-Vault raids, paying `BountyAmber`)
- Modify: `exits.go` (reduce Emergency Lift wait by `3s` for `Trusted` pilots)
- Modify: `workshop.go` / `hideout.go` (apply `standingPriceScale` `-15% / +15% / +35%` to Real Base supply/shop purchases)
- Modify: `protocol.go`, `snapshot.go` (expose `Contacts []contactView`, `Pact *pactView`, `TruceOffers []truceOfferView`, `BountyZones []bountyZoneView`, `Downed *downedView` on `frame`)

**Interfaces:**
- Produces:
  - `const (standingMin = -100; standingMax = 100; standingTrusted = 40; standingSuspicious = -20; standingRenegade = -50; standingMarked = -80; standingRaidGainCap = 18; standingMinActiveTicks = 180 * hz)`
  - `func standingTier(score int) string` (`"trusted" | "neutral" | "suspicious" | "renegade" | "marked"`)
  - `func standingSupplyPrice(base, standing int) int` (`Trusted: -15%`, `Suspicious: +15%`, `Renegade/Marked: +35%`, min `1`)
  - `func (r *Raid) isAggressorAgainst(attackerID, defenderID string) bool`

- [ ] **Step 1:** Write failing tests in `standing_test.go`: 5 tiers, SQLite persistence of `Standing`, self-defense `0` penalty within `20s`, Renegade/Marked Man free-fire `0` penalty, `-12` unprovoked kill (direct & indirect blast), Marked Man bounty payout + `+12` Standing, `+18`/raid positive cap & 3-min active anti-win-trade gate, Real Vault Run exemption, vendor `-15%/+15%/+35%` pricing, and Trusted `-3s` lift wait.
- [ ] **Step 2:** Run `go test -run "^(TestStanding|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement `m4_hooks.go`, `standing.go`, and wire `research.go`, `rc_hooks.go`, `gore.go`, `spectate.go`, `real_settlement.go`, `exits.go`, `workshop.go`, `protocol.go`, `snapshot.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 1.

---

### Task 2: Breakable 3-Pilot Field Truce (`truce.go`), Close-Scan Contact Reveal & 20s Downed Bleedout / Stabilize (`downed.go`)

**Files:**
- Create: `truce.go` (`T` Truce Offer within `26` tiles / `12s` expiry, mutual accept forming up to **3-pilot Field Pact**, Pact-inherited self-defense immunity, shared `H–L` pings, friendly fire ON with `> 18` dmg in `4s` or lethal hit shattering Pact for `-35` Betrayal Standing, `+25%` Co-op Extract XP + `+10` Standing when extracting within `30s` at same exit, shared Guardian/Elite kill credit, `< 24`-tile 1.5s LOS close-scan contact reveal + instant hostile red flash on incoming fire!)
- Create: `downed.go` (`20s` / `600`-tick Downed bleedout on `0 HP` in Real Sector raids `r.Real && !r.Compact && r.SectorID != ""`, immobilized/slow crawl, `3s` / `1.5s` Medkit stabilize/revive on `E` at `35 HP` with `+8` Standing for reviving neutral/trusted stranger, hostile execute finishes downed pilot immediately to drop `"pilot_pack"`)
- Create: `truce_downed_test.go`
- Modify: `commands.go`, `raid.go` (add `Truce bool` on `Input` — same bool line in `raid.go` so `raid.go` stays `<= 299` lines! — validated in `movementOnly`)
- Modify: `gore.go` (route lethal hit in Real Sector raids through `hookTryEnterDowned(r, p, killerID, cause)` before `eliminate`, and route damage against Downed pilots to execute!)
- Modify: `signals.go` (share Pact partner pings beyond normal range / tag `Pact: true`)
- Modify: `container_state.go` / `consumables_fx.go` (call `hookStepM4Pilot` and `hookStepM4World`)
- Modify: `exits.go` / `real_rewards.go` (record recent Pact extract timestamps per exit ID to award `+25%` Co-op Extract XP + `+10` Standing within `30s`!)

**Interfaces:**
- Produces:
  - `func (r *Raid) handleTrucePress(p *Pilot)`
  - `func (r *Raid) inSamePact(aID, bID string) bool`
  - `func (r *Raid) stepDowned(p *Pilot)`
  - `func (r *Raid) visibleContacts(me *Pilot) []contactView` (returns per-visible-pilot `{ ID, Visor, StandingTier, Pact, Scanned, Hostile, Downed, BleedSec, RevivePct }`)

- [ ] **Step 1:** Write failing tests in `truce_downed_test.go`: `T` offer range `26` tiles & `12s` expiry, 3-pilot max Pact cap, Pact-inherited self-defense, accidental graze (`<= 18` dmg) NOT shattering Pact vs `> 18` dmg in `4s` or lethal hit shattering Pact with `-35` Betrayal Standing, `+25%` Co-op Extract XP + `+10` Standing within `30s` at same exit, `< 24`-tile 1.5s LOS close scan & gunfire instant hostile reveal, `20s` Downed bleedout, `3s` / `1.5s` Medkit revive at `35 HP` (`+8` Standing), hostile execute dropping `"pilot_pack"`, and Fast/Vault instant-death isolation!
- [ ] **Step 2:** Run `go test -run "^(TestTruce|TestDowned|TestContactScan)$" .` — confirm RED.
- [ ] **Step 3:** Implement `truce.go`, `downed.go`, and wire `commands.go`, `raid.go`, `gore.go`, `signals.go`, `container_state.go`, `consumables_fx.go`, `exits.go`, `real_rewards.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 2.

---

### Task 3: Automated Outpost Turrets (`outpost_turrets.go`), Vanguard/Black Market/Reparation Contracts & Delayed 40-Tile Bounty Zone Pings (`bounty_contracts.go`)

**Files:**
- Create: `outpost_turrets.go` (place automated `outpost_turret` defenders near safe surface shelters/entry hubs in Real Sector raids; AI targeting ignores Trusted/Neutral/Suspicious pilots, opens fire on Renegades `<= -50` & Marked Men `<= -80`, and defends Trusted pilots against live aggressors!)
- Create: `bounty_contracts.go` (delayed approximate **40-tile Bounty Zone** ping pulsing every `45s` for Marked Men with deterministic-per-pulse fuzzy offset `8..16` tiles from exact position so Survey Map NEVER leaks exact coordinates; plus tier-gated **Vanguard Co-op**, **Vanguard Reparation** `+15` Standing redemption, and **Black Market / Raider** high-Amber/Alloy contracts!)
- Create: `outpost_bounty_test.go`
- Modify: `content/enemies.json` (append `outpost_turret` AFTER `stalker` — leaves the 12 pinned base enemies in `TestContentParity` untouched!)
- Modify: `enemy_ai.go` / `enemy_status.go` (route `d.Kind == "outpost_turret"` targeting through `hookTurretTarget(r, d)` so turrets shoot Renegades/Marked Men/aggressors and ignore peaceful pilots!)
- Modify: `sector_world.go` (spawn surface shelter `outpost_turret`s via `hookSpawnOutpostTurrets`)
- Modify: `contracts.go` / `missions.go` / `real_settlement.go` (add Standing-gated contract availability & `+15` Standing Reparation payout on extraction!)

**Interfaces:**
- Produces:
  - `func (r *Raid) outpostTurretTarget(d *Drone) *Pilot`
  - `func (r *Raid) stepBountyZones()` (`45s` interval, `40`-tile radius, `>= 8`-tile offset from pilot position)
  - `func contractStandingLock(c career, contractIdx int) string`

- [ ] **Step 1:** Write failing tests in `outpost_bounty_test.go`: Outpost Turret ignoring Neutral/Trusted, firing on Renegade/Marked Man, defending Trusted against aggressor; Marked Man `45s` Bounty Zone ping verifying radius `40`, center offset `>= 8` tiles and `<= 18` tiles from actual pilot position (never exact dot!); Vanguard/Reparation (`+15` Standing redemption) & Black Market contract tier gating; and `TestContentParity` SHA-256 unchanged!
- [ ] **Step 2:** Run `go test -run "^(TestOutpostTurret|TestBountyZone|TestStandingContracts|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement `outpost_turrets.go`, `bounty_contracts.go`, update `content/enemies.json`, `enemy_ai.go`, `sector_world.go`, `contracts.go`, `missions.go`, `real_settlement.go`.
- [ ] **Step 4:** Run `gofmt -w`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 3.

---

### Task 4: Client PvPvE Contact Visuals, Truce/Downed HUD, Fuzzy Bounty Zone on Survey Map & Lobby Standing Indicator

**Files:**
- Create: `web/standing_calc.ts` (ZERO runtime imports for Node testing: `standingTierInfo(score)`, `contactVisorColor(contact, real, compact)`, `standingSupplyPrice(base, score)`, `formatBountyZone(z)`)
- Create: `web/standing_hud.ts` & `web/standing_hud.css` (live HUD for incoming `T` Truce Offer toast & accept button, active Field Pact member strip, Downed bleedout timer & `[E] Stabilize (3s / 1.5s Medkit)` world prompt, Outpost Turret drawing registration via `registerEnemyDraw("outpost_turret", ...)`, and Lobby Standing badge + tier perks + Standing-locked contract labels!)
- Create: `web/rc_wp9_m4.ts` (auto-loaded by `web/rc_boot.ts`, imports `./standing_hud.css`, registers `outpost_turret` renderer, world overlay prompts, and Lobby Standing badge!)
- Create: `tests/m4_standing_truce.unit.mjs` (TDD unit tests for `standingTierInfo`, `contactVisorColor`, `standingSupplyPrice`, fuzzy Bounty Zone clamping)
- Modify: `web/catalog.ts`, `web/rank.ts`, `web/scene.ts`, `web/field_input.ts` (expose `Standing`, `Contacts`, `Pact`, `TruceOffers`, `BountyZones`, `Downed`; bind `KeyT` → `Truce: true` in `moveState` for Real Frontier!)
- Modify: `web/actors.ts` (in Real Frontier `f.Real && !f.Compact`, use `contactVisorColor` for other pilots: neutral steel-white unscanned `#dce8f2`, cyan Pact `#52e5ff`, scanned Standing tell, or instant hostile red `#ff385c`, plus Downed crouch/bleedout silhouette!)
- Modify: `web/survey.ts` (render delayed 40-tile fuzzy crimson **Bounty Zone** circle on Survey Map `M` when `f.BountyZones?.length > 0`!)
- Modify: `package.json` (include `tests/m4_standing_truce.unit.mjs` in `npm run check`)

- [ ] **Step 1:** Write failing unit tests in `tests/m4_standing_truce.unit.mjs` — confirm RED.
- [ ] **Step 2:** Implement `web/standing_calc.ts`, `web/standing_hud.ts`, `web/standing_hud.css`, `web/rc_wp9_m4.ts`, and wire `web/catalog.ts`, `web/rank.ts`, `web/scene.ts`, `web/field_input.ts`, `web/actors.ts`, `web/survey.ts`, `package.json`.
- [ ] **Step 3:** Format with Prettier, run `npm run build`, `npx eslint web/*.ts tests/*.js *.config.js --max-warnings 0`, and ALL Node unit tests — confirm GREEN.
- [ ] **Step 4:** Commit Task 4.

---

### Task 5: M4 Playwright E2E Suite (`tests/m4_pvpve_standing.spec.js`), `DESIGN.md` Update & Full `npm run check`

**Files:**
- Create: `tests/m4_pvpve_standing.spec.js` (multi-pilot browser test verifying: Lobby Standing badge & tier perk display; two pilots deploying into `Outer Ridge` seeing neutral steel-white unscanned contact until close scan, exchanging `T` Field Truce handshake into cyan Field Pact, and verifying zero console/page errors; Survey Map Bounty Zone rendering on Marked Man frame; Fast Frontier & Vault Run isolation!)
- Modify: `DESIGN.md` (document M4 Persistent Standing `-100..+100`, Uncertain First Contact & Close Scan, Breakable 3-Pilot Field Truce, 20s Downed Bleedout & Revive, Outpost Turrets, Vanguard/Black Market/Reparation Contracts, and 40-tile Delayed Bounty Zone Pings)

- [ ] **Step 1:** Write Playwright E2E tests in `tests/m4_pvpve_standing.spec.js`.
- [ ] **Step 2:** Update `DESIGN.md`.
- [ ] **Step 3:** Run FULL `npm run check` AND `go test -run=^$ -bench=BenchmarkSectorStep -benchtime=1x .` — confirm 0 failures, 0 warnings, `< 1.5 ms/tick`.
- [ ] **Step 4:** Commit Task 5.
