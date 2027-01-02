# Rift Run handoff

Read AGENTS.md, DESIGN.md and CODING_STANDARDS.md first. Preserve uncommitted Fast/Real,
UI, WebAssembly and test changes. Never edit reference projects or commit player data.
The [roadmap](docs/superpowers/specs/rift-run/13-implementation-roadmap.md) and sibling
specs describe targets. DESIGN.md describes the running game.

## Foundation

- M0 baseline passed on Windows with Go 1.27.3 and Node 22.22.3. BenchmarkFrontier ran at
  5.96 ms/tick with 20 players and 100 iterations.
- Saved the reviewed extraction RPG specifications under docs/superpowers/specs/rift-run/.
- M2 server persistence passed targeted Go tests for migration, invalid saves, atomic receipts,
  retry after disconnect, crash recovery, transfer, Fast/Real isolation and duplicate connections.
  See ledger.go, migration.go, expedition.go, progression.go, rooms.go, main.go, profile.go,
  ledger_test.go and progression_test.go. SQLite is server-only. Drops stay locked until
  the owner’s loss commits.
- M1 content.go embeds versioned Frostline, mission, projectile and enemy definitions in content/.
  TestContentParity matched the pre-conversion catalog, armor and enemy values. Validation,
  extra missions, seeded rotations, structure and biome tests passed.
- M3 modes.go and formats.go share room selection, spawn checks and clocks across both hosts.
  Frontier defaults to 420 seconds. Vault Run stays at 90. README.md documents the server override.
  Late join, capacity, Fast/Real separation, room disposal, offline play and 4/6/8 district tests passed.
  snapshot.go omits inventory from live feeds. web/briefing.ts and web/hud.ts reflect formats and save state.

## Verification and limits

- npm run check passed with 13 Node tests, Go vet/tests and 22 Playwright tests. Vite flagged a
  JavaScript chunk over 500 kB. Node reported FORCE_COLOR overriding NO_COLOR. ESLint was clean.
- Targeted rollback tests in recovery_test.go covered failed checkout, partial import and restart
  between journal and receipt. Go's WASM dependency list excluded database/sql and modernc.org.
- BenchmarkFrontier measured 3.16 ms/tick across two rooms with 20 players over 100 iterations.
  The original benchmark used one larger world. Browser performance varies by hardware.
- Tests use isolated data. Existing player files migrate on the first native server start. A host failure before
  the journal write can lose the result. Unresolved checkouts then refund original gear.
- The current milestone covers existing content types. Future skills, events, equipment
  tiers and loot tables still need schemas and validation. Deep Frontier and progression brackets are pending.

## Protocol v2

- Reproduced idle lobby traffic, then separated catalog, profile, receipt, error, lobby and raid
  packets in protocol.go and web/protocol.ts. Commands in commands.go are versioned and bounded.
  The WebSocket and WebRTC paths share ordering rules. P2P uses reliable delivery for transitions.
- Feed, input, ordering and queue tests passed. All 10 targeted browser tests passed.
  Server, pages and offline workers must use the same build. Protocol changes and restarts are OK during development.

## Equipment custody

- Version 2 of the SQLite schema adds item_moves and recoveries. custody.go tracks each Real copy
  through checkout, generation, armor destruction, drops and boss rewards. transfer.go journals
  one transfer per source before settlement. No copy IDs reach browsers or Fast/P2P progression.
- Transfer chain, duplicate claim, rollback, disconnect and retirement tests pass.
  Live swaps are still outside the current rules. Keep the transfer checks when adding them.

## M4 in progress

- content/districts.json and landmarks.go define four templates and six sites. Layout and loot use
  independent streams. approaches.go bridges gaps along starter routes. formats.go supplies overflow spawns.
- web/survey.ts shows a district survey on M or Map. tests/survey.spec.js covers desktop and touch
  and checks that live snapshots omit the chart. Vault Run keeps its existing map.
- landmarks_test.go and traversal_test.go cover all ten starts in 1,000 Real and 50 Fast worlds.
  Pilots collect a weapon, earn Salvage and reach gate range without fall damage. This excludes combat,
  the extraction hold and subsequent terrain damage. A separate test digs through to buried loot.
- stations.go and station_terrain.go implement six shared actions and alternate routes. Hold E or
  Hold use for one second to gain two unbanked amber per site. stations_test.go covers interruptions,
  concurrent claims, falls, deck collapse, firing the starter Pulse and loss. tests/stations.spec.js
  uses a visual fixture to check input and completion on desktop and touch. Keep loot separate from actions.
- traversal.go and station_routes.go now validate before opening each Frontier, including Real movement
  to the gate and base, handholds, spawn safety and two-shot shaft breaches. All 1,050 seeds passed on
  the first layout. Forced failures exercised eight retries and fallback seed 44 at each size and mode.
- The local Tailscale game proxies to loopback port 8080. Keep the native host independent of the
  coding session. A foreground command that ends with the turn leaves the proxy returning HTTP 502.
  Start-Process also dies with the session. To deploy, run `go build -o rift.exe .` after `npm run build`, stop the
  old host, back up `profiles/` (ignored as `profiles-backup-*/`), then launch with
  `Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{CommandLine="<repo>\rift.exe"; CurrentDirectory="<repo>"}`.
  M5 went live this way on 2026-12-17. The host migrated to schema 3 and https://duplo.tailc4de35.ts.net returned 200.

- weather.go adds weighted normal, blizzard and seismic conditions. tests/weather.spec.js covers desktop and touch.
- exits.go and recovery_exit.go add district lifts, hidden maintenance hatches and a recovery beacon
  when no starting route reaches a standard gate. exits_test.go covers each one and last-gate protection.
  The missing browser module web/exits.ts was restored (labels, hints, recovery alert). npm run check passed with
  13 Node tests, Go tests and 24 Playwright tests. The only warning is Vite's chunk size warning (806 kB).

## M5 missions and campaign (complete)

- tests/exits.spec.js covers lift, recovery labels and the recovery alert on desktop and touch (web/exits.css).
  tests/weather.spec.js already covered weather and tremor cues on touch.
- objectives.go evaluates nine objective types from per-pilot credit flags (missionCredits). missions.go applies
  contract fallbacks. events.go owns buried exposure (each second), the named elite (crownElite, durable, triple HP,
  names in frostline.json) and personal power cell tokens. station_terrain.go credits depot collapse within
  48 tiles. boss_rewards.go credits guardian contributors.
- All 8 contracts from spec 05 ship in content/missions.json. Demolition now uses depot collapse.
- campaign.go and content/campaign.json add the five stages. Profile.Campaign is the committed index. It advances
  only on a successful Fast or Real server extraction with StageDone and a matching stage, so replays do nothing.
- Schema 3: records.go stores {ID, Count} mission records in a fixed array (Profile stays comparable).
  migrateMissionRecords converts legacy Completed bits in the startup transaction. Journals carry MissionID.
  profileView sends a projected Completed mask and CampaignStage. The catalog sends Campaign.
- web/objectives.ts shows the lobby campaign line, HUD stage status, elite nameplates and the cell route.
- Tests: missions_test.go, events_test.go, campaign_test.go (stages, commit table, ledger replay, records,
  schema migration) and tests/missions.spec.js. All spec 05 acceptance criteria have direct tests.
- Limits: Something Below uses any buried cache rather than an authored recorder. Collapse credit uses proximity,
  not the cutting shot. Dynamic opportunities belong to the M9 encounter director. P2P shows no campaign.
- npm run check passed: 13 Node tests, Go vet/tests and 28 Playwright tests. ESLint was clean. Vite still warns about
  the large chunk. BenchmarkFrontier ran at 1.88 ms/tick. A performance spec repeat gave 60 fps and 16.7 ms p95.

## Underground depth & caves (config-driven)

- content/caves.json holds all cave generation and client depth/lighting parameters (cavernOffset, floorMargin, worm
  tunnel/pocket/ore rules, cabin dimensions/amber/torches, lighting fade/darkness/radii/alphas/flicker and per-biome
  palettes + pocketTorches + radiusBonus). caves_config.go validates bounds and hex colors at startup.
- caves.go carves worm tunnels, pockets (with wall torches), tunnel-side ore and one enclosed brick cabin with amber
  and torches per Frontier district on stream 106, strictly below `roadY + cavernOffset` while preserving buried ore
  and caches. Vault Run stays cave-free.
- protocol.go includes `Depth` in `gameCatalog()`. web/depth.ts (backdrop walls, rock tint, topsoil, ore glints),
  web/cave_lights.ts (darkness with pilot/torch/core light holes and flickering torches), web/terrain.ts and
  web/weather.ts (no snow underground) read all values from `f.Depth` with no hardcoded depth constants or palettes.
- Tests: caves_test.go, content_test.go (invalid cave configs) and tests/depth.spec.js (desktop + touch).

## Active implementation tracker

[Survival and progression plan](docs/superpowers/plans/2026-12-18-progression-and-hourly-prizes.md) ·
[Player journey and screen criteria](docs/superpowers/specs/rift-run/19-player-journey.md)

The following increments refine M6–M11. Specs 14–19 take precedence over earlier targets where they differ.
Track desktop and touch coverage with every step. Mark a step complete only after its acceptance tests pass.

| Step | Spec | Status | Exit criterion |
|---|---|---|---|
| 1 | [First Real run](docs/superpowers/specs/rift-run/14-real-deployment.md) | In progress | Starter-only Salvage, climb, bunker and debrief |
| 2 | [Rank and Workshop](docs/superpowers/specs/rift-run/15-research-and-rank.md) | Implemented | Earn, research, build, lose and replace safely |
| 3 | [Survival maps](docs/superpowers/specs/rift-run/16-survival-worlds.md) | Implemented | Three verified map tiers and safe extraction |
| 4 | [Fast case](docs/superpowers/specs/rift-run/17-fast-events.md) | Implemented | Solo or contested case with one durable winner |
| 5 | [Hourly board](docs/superpowers/specs/rift-run/17-fast-events.md) | Implemented | Rollover, late join and recovery |
| 6 | [Elements](docs/superpowers/specs/rift-run/18-elements.md) | Implemented | Interactive arenas and bounded simulation |
| 7 | [Usability](docs/superpowers/specs/rift-run/19-player-journey.md) | Playtest pending | First-time playtest, economy and performance review |

### Step 1

- [x] Specify player journey, mode boundaries, progression, economy, maps, events and reactions.
- [x] Handgun, independent digging and faster walking. See starter.go, starter_test.go and tests/real.spec.js.
- [x] Gravity arc, vertical rope, assisted placement, drop and release. See real.go, rope_test.go and modes_test.go.
- [x] Main starter road, pistol caches, Core scout, practice shaft and bunker appearance. See foothills.go and foothills_test.go.
- [x] Automated main-spawn extraction and desktop and touch controls. See tests/extract.spec.js and tests/real.spec.js.
- [x] Tested 90 live-AI extractions across ten starts, three sizes and three seeds. Eastern overflow uses the lift at district tile 471.
- [x] Verify the Redline detour with live enemies across twelve seeds in redline_test.go.
- [ ] Test the rope with first-time players and refine the placement preview and touch release if needed.

The practice shaft is at the main district start. One bunker serves each pair of districts. Follow the lift marker from a remote start.
Offline P2P uses the starter controls without persistent rewards.

### Step 2

- [x] Separate Real XP, ten levels, active ticks, capped rewards, debrief and next unlocks.
- [x] Protect stored gear, pickup, armor, touch selection and checkout with level and research checks.
- [x] Bank intact Cores, scrap, circuits and alloy. Allow resource-only extraction and committed drops.
- [x] Research, build, pin, sell and equip. Rebuild the level 4 grappling hook after loss.
- [x] Test concurrent spending, interrupted checkout, replay, old profiles and locked laser custody. See upgrade_test.go and rank_test.go.
- [x] Test Redline through the first equipped vest and touch goal selection. See tests/workshop.spec.js.
- [x] Offer free online Fast loadouts across all families and armor grades. See step 4 for the permanent prize.

### Step 3 · Survival maps

- [x] Match by Real level and active minutes, add paired bunkers, service lifts, shaft loops, a submerged room and lava vaults.
- [x] Test admission boundaries, dry starter routes, digging, pickup, lift calls, extraction, flooding and pad relocation.
- [x] Sweep 1,000 seeds per tier across 4, 6 and 8 districts. All 30,000 spawn routes passed. See tiers_test.go and elements_test.go.

Generated cache counts from the sweep, including supply-only caches in the first column.

| Tier | Common or supply | Uncommon | Rare | Epic | Legendary |
|---|---:|---:|---:|---:|---:|
| Foothills | 55,603 | 0 | 0 | 0 | 0 |
| Mines | 24,582 | 37,070 | 5,947 | 0 | 0 |
| Depths | 24,582 | 0 | 36,768 | 17,142 | 1,103 |

### Steps 4 and 5 · Fast cases and hourly events

- [x] One marked, guarded prize per online room, including solo. Practice cases stay local in offline P2P.
- [x] Test simultaneous pickup with a full pack, disconnect, death, theft, blocked pads, timeout and all four reward types.
- [x] Keep each room on its original posting. Verify a stale join, the next posting, rollback, replay, restart and locked laser checkout.
- [x] Show local hours, requirements, the carrier ping and committed winnings. Open a won blueprint directly in Workshop.
  See competition_test.go and tests/events.spec.js.

### Step 6 · Elements

- [x] Add four projectile types, devices, flowing liquids, thermal damage, ice support, steam lift and hail.
- [x] Verify reversed impact order, crossing and melting, air recovery, drainage, saturated queues and late views.
- [x] Exercise keyboard, touch and 20 active server pilots. BenchmarkElements measured about 1.3 ms per step
  including serialization across two rooms over 100 iterations. See elements_test.go, load_test.go and tests/events.spec.js.

### Step 7 · Usability and balance

- [x] Add tier previews, goal and hazard indicators, the depth survey, XP sources, Workshop links and a free recovery loadout.
- [x] Check a pinned level 3 hook through Redline, research, a depot circuit, construction, equipment and loss.
  journey_test.go uses a funded profile and positions the pilot at the depot and exit. workshop_test.go checks replacement.
- [x] Check the receipt and exact research requirements of a won laser on desktop. Check touch maps and elemental controls.
- [ ] Run the first-time rope, extraction, research and redeployment study with five new pilots.
- [ ] Collect human match data to tune time to first craft, tier pacing, prize value per hour and Vault Run versus Frontier.
- [ ] Profile sustained elemental effects on physical phones.

## Frostline Complete RC (M6–M10) · Implemented

[Design spec](docs/superpowers/specs/2027-01-01-frostline-rc-design.md) ·
[Swarmable plan](docs/superpowers/plans/2027-01-01-frostline-rc.md)

- **Wave 0 (Schema v6 & Protocol v2 spine):** `rc_hooks.go`, `web/rc_hooks.ts`, `web/rc_boot.ts`, `schema6_test.go`. Extended `storageSize` to 346 (`343–345` Named Legendaries) and `projects` to 29 (`+3` utilities) while preserving `TestContentParity` on `tools[:340]`, `armorShop`, and the original 12 enemies. Schema v5 → v6 backfills `Journal.WeaponsSeen` from owned stash while keeping `Profile` Go-comparable.
- **WP1 (Combat, Director, Dynamic Events, Support & Signals):** `director.go` (10/24 site budgets, 96-hostile cap, overflow queue, Real tier gating), `dynamic_events.go` (3 seeded Frontier events: Supply Transport, Exposed Vault, Escaped Elite), `enemy_support.go` (Shield Carrier `±60°` barrier & Repair Drone `3 HP/s` LOS beam), `signals.go` (4 quick pings `H/J/K/L`), and `web/enemy_support.ts`, `web/signals.ts`, `web/events_world.ts`.
- **WP2 (Guardian Framework & The Warden):** `guardian.go`, `warden.go`, `web/warden.ts`, `web/boss.ts`. *The Warden* guards Frostline Frontier's `machine_depot` (Fast & Real Depths; 900 HP solo + 40%/extra pilot up to 4; Phase 1 bursts/stomps/leg weak points `1.5×`; Phase 2 breach/barrages/reactor weak point `1.75×`; guaranteed *Last Avalanche* drop); *Leviathan* stays in Vault Run.
- **WP3 (Active Utilities, Named Legendaries & Inventory QoL):** `gadgets.go` (`G` Medical Injector, Survey Pulse, Remote Charge separate from Traversal rope/hook, persistent drop charges, overwrite-safe custody), `named_gear.go` (*Last Avalanche*, *Landlord*, *Dinner Bell*), `inventory_manage.go` (single/duplicate resale, favorites, 3 saved Real loadouts with safe starter fallback), and `web/gadgets.ts`, `web/saved_loadouts.ts`, `web/inventory_manage.ts`.
- **WP4 (Real Skill Trees):** `skills.go`, `web/skills.ts` — Excavator, Ranger, Enforcer (9 nodes × 3 ranks, `max(0, level − 2)` points up to 8 at level 10, free respec, Real-only isolation).
- **WP5 (Journal, Settings & M5 Polish):** `journal.go`, `web/journal.ts`, `web/settings.ts` (SFX/ambient volume, camera shake, reduced flashes, gore level, `prefers-reduced-motion` wired into `sound.ts`/`collapse.ts`/`effects.ts`/`gore.ts`), authored buried recorder (`events.go`), and distant depot-collapse cutter credit (`station_terrain.go`).
- **WP6 (Touch/Gamepad Parity & E2E Hardening):** `web/gamepad_rc.ts` (`L3` Utility, `Create/View + D-Pad` quick signals, `< 240ms` mute tap, Settings/Skills/Journal nav), touch Gadget & Ping controls (`>= 44px`), `tests/frostline_rc.spec.js`, and `tests/reconnect.spec.js` (disconnect/reconnect, save-failure lockouts, narrow-landscape a11y).

## Extended Frostline (M1–M4) & Endgame / Living World (M13–M14) · Implemented

- **M1–M4 Extended World, Loot, Progression & PvPvE:** Implemented across `sectors.go`, `hardness.go`, `surge.go`, `pack.go`, `containers.go`, `consumables.go`, `career_curve.go`, `hideout.go`, `mods.go`, `anomalies.go`, `chapters.go`, `standing.go`, `truce.go`, `downed.go`, `outpost_turrets.go`, and Command Deck UI + Canvas2D direct compositor + tile-blocked cave lighting.
- **M13–M14 Endgame & Living World:** [Design spec](docs/superpowers/specs/2027-01-02-endgame-living-world-design.md) · [Plan](docs/superpowers/plans/2027-01-02-endgame-living-world.md)
  - `content/endgame.json`, `endgame_catalog.go`, `m5_hooks.go`, `deep_frontier.go`, `deep_frontier_world.go`: Deep Frontier 8-minute expeditions across Rift Ranks I–V, room separation by `riftRank`, solo-completable cumulative modifiers, Apex Warden Phase 3, and replay-safe rank unlocks.
  - `operations.go`, `operations_world.go`: 3 three-stage Operations (`op_spore_vault`, `op_cinder_forge`, `op_blackout_spire`) with subterranean facility placement, guarded defense console, independent stage settlement, and failure retry preservation.
  - `community.go`, `community_ledger.go`, Schema v7 (`ledger.go`): Server-wide Community Projects with 7-day active Real target frozen at cycle start, exact-once run contributions surviving restarts, idempotent reward claims, and temporary non-destructive failure consequences.
  - `web/endgame_types.ts`, `web/endgame_lobby.ts`, `web/endgame_community.ts`, `web/endgame_hud.ts`, `web/endgame.css`, `web/rc_wp10_endgame.ts`, `tests/endgame.unit.mjs`, `tests/m5_endgame_living_world.spec.js`.

**Development deployment · 2 January 2027**
Rebuilt and verified full `npm run check` with Endgame & Living World (M13–M14) live on [127.0.0.1:8080](http://127.0.0.1:8080). No public release.
