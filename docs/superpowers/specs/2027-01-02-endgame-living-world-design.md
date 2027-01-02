# Rift Run · Frostline Endgame & Living World Design (M13–M14)

**Date:** 2027-01-02  
**Status:** Approved (Direct Build)  
**Target Mode:** Real Frontier (Fast, Vault Run, and M1–M4 flows remain intact; Offline P2P supports Deep Frontier/Operations in local sandbox without SQLite persistence)  
**Source Spec:** [docs/superpowers/specs/rift-run/11-endgame.md](rift-run/11-endgame.md)

---

## 1. Intent & Fit With M1–M4

Deliver the three repeatable endgame & living-world systems from `11-endgame.md` integrated cleanly onto Frostline's M1–M4 Real Frontier foundation (7 Sectors, 4-stratum rock hardness, Staged Rift Surge, Hideout Stations, Rank 1–50, Codex, and PvPvE Standing):

1. **Deep Frontier (Rift Ranks I–V):** High-intensity 8-minute (`480s`) expeditions on Chapter 3–4 Guardian Sectors (`fungal_abyss`, `cinder_caldera`, `blackout_citadel`) with cumulative Rift Rank modifiers I–V, isolated by `roomKey.riftRank` (`1..5`) so endgame pilots match within their chosen Rift Rank without splitting standard Sector rooms (`riftRank == 0`).
2. **Three-Stage Operations:** Three named multi-expedition Operations (`op_spore_vault`, `op_cinder_forge`, `op_blackout_spire`), each progressing through three independently settled stages — (1) Locate hidden subterranean facility, (2) Disable facility defenses, (3) Defeat *The Warden* and extract — where completed stages persist on SQLite and failed runs retry the current stage cleanly.
3. **Server-Wide Community Projects:** Timed UTC project cycles persisted in SQLite (Schema v7) whose target freezes at project start based on the preceding 7 days of active Real profiles (`max(1, activePilots) * basePerPilot`). Committed settlements contribute exactly once per expedition run ID, survive restarts, pay idempotent participation rewards on success, and apply strictly temporary non-destructive world/supply consequences on failure (never removing essential equipment).

---

## 2. Core Rules & Invariants

### Deep Frontier (Rift Ranks I–V)
- **Eligibility & Unlock:** Opens automatically at Rift Rank I once a Real pilot reaches Rank 40 (`Blackout Citadel`), finishes Chapter 4 (`ChapterStage >= 24`), or records at least 1 Guardian kill (`Journal.BossKills >= 1`). Offline P2P unlocks Rift Ranks I–V in local sandbox.
- **Advancement:** Deploying at the pilot's current highest unlocked Rift Rank (`1..4`), earning Guardian kill credit (`p.credits.guardian`), and extracting with required Guardian cargo (`Cores >= 1` or an Apex Relic in Pack) unlocks the next Rift Rank (`RiftRank + 1`, capped at `5`). Replayed receipts check `c.RiftRank == rep.RiftRank` so duplicate settlements never advance twice.
- **Clock & Compressed Surge:** Default `480s` (`8m`, admit minimum `360s`), scaled proportionally by `RIFT_FRONTIER_SECONDS` overrides. Rift Surge Warning opens at `3:00` (`180s`), outer bunkers seal at `2:15` and `1:30`, Final Evac starts at `1:00` (`60s`) with `60s` Collapse Overtime.
- **Cumulative Rift Rank Modifiers:**
  - **Rank I:** Extra crowned durable elite patrols near major POIs and cave entryways; `+20%` material yield & high-tier loot bias.
  - **Rank II:** *The Warden* aggression: `+25%` HP, `0.78×` attack/recovery cooldowns, `+16`-tile leash; `+35%` yield.
  - **Rank III:** **Two simultaneous environmental modifiers** (`anomalies.go` pairs two distinct modifiers on weather, hazard ticks, and HUD); `+50%` yield + 1 bonus Relic vault container.
  - **Rank IV:** **Coordinated reinforcements & restricted exits:** Surge waves spawn at `0.67×` cadence with heavier squads, and outer surface bunkers start pre-sealed while preserving `>= 2` open spread-out exits (lifts/hatches/deep lifts) at all times; `+65%` yield.
  - **Rank V:** **Advanced Warden Phase 3 (< 25% HP)** adding rapid triple barrage, seismic shock stomp, and `2.0×` overcharged reactor vent, plus **maximum Relic opportunities** (2 extra Relic vaults + guaranteed Apex Relic & extra Core on Warden wreckage); `+85%` yield.
- **Solo-Completable:** Warden HP still scales strictly by live nearby pilots (`1×` solo), and exit invariants keep `>= 2` viable routes open.

### Three-Stage Operations
- **Comparable Career State:** `OpID uint8` (`0..3`), `OpStage uint8` (`0..2`), `OpClears uint16`, `OpDoneMask uint8` on `career`.
- **Selection:** Lobby command `workshop` (`Work: "operation"`, `Target: "<op_id>"` or `""` to clear). Switching to a different Operation resets `OpStage` to `0`; selecting the active Operation is a no-op.
- **Stages (all solo-completable, settle independently, `OpDone` permits extraction on its own):**
  1. **Stage 1 — Locate Hidden Facility:** Each Operation sector places a hidden subterranean facility beacon (`Stratum 2–3`, grounded floor). Entering within `10` tiles with LOS or scanning within `24` tiles (`Headlamp N` / `Survey Pulse`) completes Stage 1 (`+Amber/+XP` on extraction).
  2. **Stage 2 — Disable Defenses:** Spawns a Defense Console at the Operation facility guarded by 2 hostiles (`turret`/`striker`/`shield_carrier`). Holding `E` for `2s` within `4.5` tiles with LOS disables defenses (`+Amber/+XP/+Alloy` on extraction).
  3. **Stage 3 — Defeat Guardian & Extract Reward:** Earn Guardian kill credit (`p.credits.guardian`) and extract with `>= 1` Core or `>= 1` Relic/Amber haul. Extracting clears the Operation (`OpClears++`, sets `OpDoneMask`, resets `OpStage` to `0`, pays large Amber/XP/Cores/Rift Shards payout). Failing any stage keeps `OpStage` intact for retry.

### Server-Wide Community Projects (SQLite Schema v7, `!js` Server-Only)
- **Schema v7 Tables (`ledger.go`):** `profile_activity(owner, last_real_unix)`, `community_projects(cycle, def_id, start_unix, end_unix, active_pilots, target, progress, status, consequence_until)`, `community_contributions(run, cycle, owner, amount)`, `community_claims(cycle, owner)`.
- **Target Calculation & Freeze:** Cycle length defaults to `72h` (`RIFT_PROJECT_SECONDS` override for dev/tests). At cycle start, `active_pilots = max(1, COUNT(profile_activity WHERE last_real_unix >= start_unix - 7*86400))` and `target = basePerPilot * active_pilots`, frozen in SQLite for the full cycle.
- **Exact-Once Contributions:** Computed from committed Real extractions inside `finishRun`'s SQLite transaction and inserted via `INSERT OR IGNORE INTO community_contributions(run, ...)`. Progress increments iff `RowsAffected() == 1`. Survives server restarts and receipt replays.
- **Resolution, Rewards & Safe Failure Consequences:**
  - When `progress >= target`, `status` flips to `'succeeded'`; any pilot with committed contributions in that cycle can claim the participation reward once via `Work: "claim_project"` (`community_claims` primary key guarantees idempotency).
  - When `now >= end_unix` and `progress < target`, `status` flips to `'failed'` and activates a strictly temporary `24h` world/supply consequence (`+10%` Base supply fee, `60s` earlier Surge warning keeping `>= 2` exits, or heightened mild tremors) — **never** removing owned weapons, armor, tools, materials, or unlocks.

---

## 3. Architecture & Constraints

- **Go 30Hz Server + SQLite Schema v7 + Embedded `content/endgame.json` + Modular TS (`web/rc_wp10_endgame.ts`):** Builds directly on M1–M4's hook pattern (`m5_hooks.go` embedded via `rc_hooks.go`, `web/rc_wp10_endgame.ts` auto-registered via `web/rc_boot.ts`).
- **Zero Regression Invariants:** `TestContentParity` SHA-256 unchanged; `Profile` remains Go `==`-comparable; all files `<= 300` lines, `<= 160` chars/line, functions `<= 60` lines, complexity `<= 15`, nesting `<= 4`; WASM `!js` build stays clean (`community_ledger.go` tagged `//go:build !js`).
