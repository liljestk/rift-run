# Endgame & Living World (M13–M14) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver Deep Frontier (Rift Ranks I–V), 3-Stage Operations, and SQLite-persisted Server-Wide Community Projects integrated cleanly onto Frostline's M1–M4 Real Frontier architecture, with full lobby/HUD UI, unit tests, and Playwright E2E coverage.

**Architecture:** Versioned embedded `content/endgame.json` registry; scalar comparable `career` fields (`RiftRank`, `OpID`, `OpStage`, `OpClears`, `OpDoneMask`) in `research.go`; `m5_hooks.go` state & hooks embedded in `rc_hooks.go` (zero new lines in `raid.go`/`world.go`); SQLite Schema v7 (`!js` in `community_ledger.go`) for frozen 7-day-active targets and exact-once run contributions; modular client UI auto-registered via `web/rc_wp10_endgame.ts`.

**Tech Stack:** Go 1.24 (30Hz authoritative server + WASM `!js`), SQLite (`modernc.org/sqlite`), TypeScript + Vite + Canvas2D, Node `--test`, Go `testing`, Playwright E2E.

**Spec:** [docs/superpowers/specs/2027-01-02-endgame-living-world-design.md](../specs/2027-01-02-endgame-living-world-design.md) & [docs/superpowers/specs/rift-run/11-endgame.md](../specs/rift-run/11-endgame.md)

## Global Constraints

- **30Hz Server & Content Parity:** `TestContentParity` SHA-256 (`572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9`) MUST remain unchanged; all new definitions live in `content/endgame.json`.
- **Comparable `Profile`:** `Profile` and `career` MUST remain Go `==`-comparable (scalar integers / fixed arrays only).
- **Coding Standards (`TestStructure` & ESLint `--max-warnings 0`):** Every `.go`, `.ts`, `.css` file `<= 300` lines (target `<= 260`), line length `<= 160` bytes, function `<= 60` lines, complexity `<= 15`, nesting `<= 4`, `gofmt`, Prettier, `npm run build:wasm` clean (`!js` isolation for SQLite).
- **Backward Compatibility:** Fast Frontier, Vault Run, Offline P2P, and all existing M1–M4 Go/Node/Playwright tests MUST remain 100% green.

## Review Focus

1. **Deep Frontier Rank Replay & Queue Isolation:** Replaying a settled receipt MUST NOT double-advance `Career.RiftRank`; deploying with `RiftRank == 0` stays in standard rooms while `RiftRank 1..5` isolates rooms per rank and rejects locked ranks server-side (pinned in Task 1).
2. **Rift IV Exit Safety & Solo Completableness:** Pre-sealing outer bunkers at Rift Rank IV MUST always preserve `>= 2` open viable exits and never trap a solo pilot; Warden HP scaling stays 1× solo (pinned in Task 1).
3. **Operation Stage Independence & Failure Retry:** Failing Stage 2 or Stage 3 MUST preserve prior settled stages without resetting to Stage 0; replayed Stage 3 receipt MUST NOT double-pay `OpClears`/rewards (pinned in Task 2).
4. **Community Exact-Once, Restart Persistence & Zero Equipment Loss:** Replaying settlement for the same `run` ID MUST NOT increment project progress twice; progress and frozen 7-day target MUST survive closing and reopening SQLite; expiring a failed project MUST NEVER remove any stashed gear, tools, or unlocks (pinned in Task 3).
5. **Fast / Vault / P2P Isolation:** Fast mode, Vault Run, and Offline P2P MUST never send invalid `RiftRank` or crash when `Community` is absent, and Lobby UI hides Community Projects in P2P and hides Endgame panel in Fast/Vault (pinned in Task 4 & Task 5).

---

### Task 1: Endgame Catalog, Career Fields, Hooks & Deep Frontier (Rift Ranks I–V)

**Files:**
- Create: `content/endgame.json`
- Create: `m5_hooks.go`
- Create: `deep_frontier.go`
- Create: `deep_frontier_world.go`
- Create: `deep_frontier_test.go`
- Modify: `content.go` (embed & validate `Endgame`)
- Modify: `research.go` (add `RiftRank`, `OpID`, `OpStage`, `OpClears`, `OpDoneMask` to `career`)
- Modify: `rc_hooks.go` (embed `worldM5`, `raidM5`, `pilotM5`)
- Modify: `modes.go` (add `riftRank int` to `roomKey` and match/clock handling)
- Modify: `raid.go` (add `RiftRank` to existing `Input` int line — 0 new lines)
- Modify: `commands.go` (validate `RiftRank` in `validJoin`)
- Modify: `rooms.go` (validate Rift Rank unlock & Guardian Sector on deploy; pass `RiftRank` into `roomKey`)
- Modify: `warden.go`, `guardian.go`, `boss_rewards.go` (apply Rift Rank II/V HP, cooldown, leash, Apex Phase 3, guaranteed Apex Relic drop)
- Modify: `anomalies.go`, `surge.go`, `surge_waves.go` (apply Rift III dual anomalies, Rift IV wave cadence + restricted exits preserving `>= 2` open, 8-min Deep Surge thresholds, and early-surge community consequence hook)
- Modify: `spectate.go`, `real_settlement.go`, `protocol.go`, `snapshot.go` (wire `Endgame` catalog, `Deep *deepView`, `RunReport` Rift fields, replay-safe `RiftRank` unlock)

- [ ] **Step 1:** Write failing tests in `deep_frontier_test.go` covering `content/endgame.json` validation, `TestContentParity`, Rift Rank eligibility/unlocks (1→5), room separation by `riftRank`, 8-min clock & compressed Surge, Rank I elites, Rank II Warden aggression, Rank III dual simultaneous anomalies, Rank IV pre-sealed exits preserving `>= 2` open + faster waves, Rank V Apex Phase 3 (< 25% HP) + bonus Relic vaults + Warden Apex Relic drop, and receipt replay safety.
- [ ] **Step 2:** Run `go test -run "^(TestDeepFrontier|TestContentParity)$" .` — confirm RED.
- [ ] **Step 3:** Implement `content/endgame.json`, `m5_hooks.go`, `deep_frontier.go`, `deep_frontier_world.go`, and wire all hooks cleanly within 300-line limits.
- [ ] **Step 4:** Run `gofmt -w .`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 1.

---

### Task 2: Three-Stage Operations (`operations.go`, `operations_world.go`)

**Files:**
- Create: `operations.go`
- Create: `operations_world.go`
- Create: `operations_test.go`
- Modify: `workshop.go` (allow `Work: "operation"` in `validWorkshop` and route via `hookApplyM5Work`)
- Modify: `container_state.go` / `consumables_fx.go` (invoke `hookStepM5Pilot` / `hookStepM5World`)
- Modify: `exits.go` / `missions.go` (allow extraction when `p.pilotM5.opDone` is true)
- Modify: `real_settlement.go` (invoke `hookSettleM5(p, rep)`)

- [ ] **Step 1:** Write failing tests in `operations_test.go` covering lobby Operation select/switch/clear, Stage 1 hidden subterranean facility placement & locate via proximity/LOS or scan, Stage 2 Defense Console 2s `E` hold + guards + interruption, Stage 3 Guardian kill + cargo extraction payout (`OpClears++`, `OpDoneMask`, stage reset), failure retrying current stage without losing prior stages, extraction eligibility with `OpDone` alone, and receipt replay idempotency.
- [ ] **Step 2:** Run `go test -run "^TestOperations" .` — confirm RED.
- [ ] **Step 3:** Implement `operations.go` and `operations_world.go` and wire hooks.
- [ ] **Step 4:** Run `gofmt -w .`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 2.

---

### Task 3: Server-Wide Community Projects & SQLite Schema v7 (`community.go`, `community_ledger.go`)

**Files:**
- Create: `community.go` (pure shared types, contribution scoring, cycle helpers, consequence hooks — WASM-safe)
- Create: `community_ledger.go` (`//go:build !js` — SQLite tables, 7-day active Real count, frozen target, exact-once contribution inside `finishRun`, idempotent `claim_project`, restart persistence)
- Create: `community_test.go` (`//go:build !js`)
- Modify: `ledger.go` (bump `schemaVersion = 7`, add `profile_activity`, `community_projects`, `community_contributions`, `community_claims` tables, expose community query on `repository`/`ledger`)
- Modify: `expedition.go` (call `recordCommunityRun(tx, key, id, items.Real, &rep)` inside `finishRun` transaction)
- Modify: `workshop.go`, `workshop_store.go` (allow `Work: "claim_project"` handled transactionally in `workOrder`)
- Modify: `event_ledger.go`, `protocol.go`, `standing.go`, `surge.go`, `weather.go` (publish `wireMessage.Community` on lobby/enter, apply temporary non-destructive failure consequences: `+10%` supply fee, `60s` earlier Surge, or mild tremor boost)

- [ ] **Step 1:** Write failing tests in `community_test.go` covering Schema v7 migration, 7-day active Real pilot count frozen at project start, exact-once contribution on settlement, duplicate receipt/run ID rejection, persistence across DB close/reopen, project completion + idempotent participation reward claim (`claim_project`), and expired failed project temporary consequence with zero equipment/unlock loss.
- [ ] **Step 2:** Run `go test -run "^TestCommunity" .` — confirm RED.
- [ ] **Step 3:** Implement `community.go`, `community_ledger.go`, and wire `ledger.go`, `expedition.go`, `workshop_store.go`, `event_ledger.go`.
- [ ] **Step 4:** Run `gofmt -w .`, `go test -timeout 5m .`, `go vet .`, `npm run build:wasm` — confirm GREEN.
- [ ] **Step 5:** Commit Task 3.

---

### Task 4: Client Endgame Command UI, Live HUD, Survey Markers & Unit Tests

**Files:**
- Create: `web/endgame_types.ts` (wire types + pure logic helpers)
- Create: `web/endgame_lobby.ts` (Deep Frontier Rank I–V selector, Operation selector/stage tracker, Community Project card + Claim Reward button, mounted in `#raid` for Real Frontier)
- Create: `web/endgame_hud.ts` (live HUD Rift Rank / Dual Anomaly / Operation Stage tracker, world-space Operation facility/console marker, debrief lines)
- Create: `web/endgame.css` (Frostline frosted Command Deck styling, WCAG AA contrast, `>= 44px` controls, responsive mobile collapse)
- Create: `web/rc_wp10_endgame.ts` (registers lobby, overlay world, and overlay HUD hooks via `web/rc_hooks.ts`)
- Create: `tests/endgame.unit.mjs` (Node unit tests for Rift Rank gating, Sector matching, Operation formatting, Community Project progress/claim state, and join payload gating)
- Modify: `web/protocol.ts`, `web/scene.ts`, `web/rank.ts`, `web/briefing.ts`, `web/survey.ts` (add `Endgame` catalog, `Community` wire field, `Deep`/`Op` frame fields, `Career` scalar fields, `endgameJoinFields` in `joinFields`)

- [ ] **Step 1:** Write failing unit tests in `tests/endgame.unit.mjs`.
- [ ] **Step 2:** Run `node --test tests/endgame.unit.mjs` — confirm RED.
- [ ] **Step 3:** Implement `web/endgame_types.ts`, `web/endgame_lobby.ts`, `web/endgame_hud.ts`, `web/endgame.css`, `web/rc_wp10_endgame.ts`, and wire protocol/scene/briefing/survey.
- [ ] **Step 4:** Run `node --test tests/endgame.unit.mjs`, `npm run typecheck`, `npm run lint`, `npm run build` — confirm GREEN.
- [ ] **Step 5:** Commit Task 4.

---

### Task 5: Playwright E2E Suite, Docs, Full Verification, Server Restart & Push

**Files:**
- Create: `tests/m5_endgame_living_world.spec.js`
- Modify: `DESIGN.md` (document Endgame & Living World architecture & rules)
- Modify: `PROGRESS.md` (record M1–M4 + M5 Endgame & Living World completion)

- [ ] **Step 1:** Write `tests/m5_endgame_living_world.spec.js` covering: Real Frontier Deep Frontier toggle & Rift Rank lock/unlock deployment, 3-Stage Operation lobby select & live HUD/facility marker, Community Project card progress/consequence/reward claim, and Fast/Vault/P2P isolation.
- [ ] **Step 2:** Run `npx playwright test tests/m5_endgame_living_world.spec.js` — confirm GREEN.
- [ ] **Step 3:** Update `DESIGN.md` and `PROGRESS.md`, run `gofmt -w .`, `npx prettier --write`, and full `npm run check` — fix any issues or warnings.
- [ ] **Step 4:** Rebuild `rift.exe`, restart the background local server cleanly via `Invoke-CimMethod`, verify HTTP 200 on `http://127.0.0.1:8080`, and push commits to GitHub.
