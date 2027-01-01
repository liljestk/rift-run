# Frostline Extended World, Loot, Progression & PvPvE Design

**Date:** 2027-01-01  
**Status:** Approved  
**Target Mode:** Real Frontier (Fast and Vault Run remain intact as quick-action modes)  
**Delivery Model:** Approach 1 — Modular Phased Architecture across 4 Playable Milestones

---

## 1. Intent & The Why

Transform **Real Frontier** from a short 45-minute, 3-tier repeating-strip raid into a deeply atmospheric, month-long survival extraction game blending:

- **Terraria:** Organic surface-to-underground vertical exploration, ravines and mine mouths opening into stratified rock layers, excavation tool tiers, subterranean lakes, vaults, and magma cores.
- **Fallout:** Scavenging distinct, non-repeating wasteland landmarks (rail depots, collapsed highways, ruined labs, mineshafts), hauling diverse salvage and schematics home to upgrade hideout benches, and living with lasting faction/karma consequences.
- **Modern Extraction Shooters & Survival:** Quiet, eerie opening minutes where players dig, climb, stalk, hide, and loot; genuine backpack greed-vs-survival tension; uncertain human encounters where you can cooperate or betray; late-raid dread as the Sector collapses; and a ~30-day daily-play progression curve (~60–90 hours to endgame, Diablo 4 / Tarkov cadence).

### Goals
1. **Every Sector feels like a new place:** Replace repeating 640-tile strips and auto-tier matchmaking with **7 Named Unlockable Sectors** selected on an intuitive lobby **Mission Map**.
2. **Exploration beats blind digging:** Natural surface-to-underground entryways + 4 rock hardness strata reward scouting, rope climbing, stealth, and Terraria-style cutter/breaching progression without removing tactical digging.
3. **Meaningful hauling & month-long growth:** Upgradable 10→20 slot Expedition Pack, 6 grounded loot categories, Sector-specific materials, Schematics, 4 upgradable Hideout Stations, modular weapon mods, Rank 1–50 across 4 Chapters, and a Codex Trophy Room.
4. **Late-raid dread, fair extractions:** Sparse early surface enemies escalate with depth, noise, and time into a **Staged Rift Surge** that seals outer exits and pushes players into a desperate final scramble — balanced by 6–8 spread-out extractions so PvP is tense without single-choke camping.
5. **Real social ambiguity with lasting weight:** Neutral unknown contacts, breakable **Field Truce** pacts with co-op revive & extraction bonuses, and **Persistent Standing** where repeated PvP or betrayal shifts a pilot across future raids toward hostile outpost defenses, Black Market/Raider contracts, and delayed Bounty Pings.

### Non-Goals & Anti-Goals
- **Non-Goal:** Rewriting Fast mode or Vault Run rules, or preserving legacy development saves (`AGENTS.md` allows resetting dev saves cleanly when schemas advance).
- **Non-Goal:** Real-money economy, voice chat, or 100-player battle-royale scaling (server cap stays ≤ 20 connected profiles, 10 pilots per Frontier room).
- **Anti-Goal (Failure Modes to Reject):**
  - *Day-1 straight-down core cheese:* A fresh pilot must never tunnel directly from spawn to Stratum 4 Abyssal Vaults in 2 minutes using starter tools.
  - *Spawn mob-spam:* Early surface routes must feel quiet and tense — never arcade enemy waves right outside spawn.
  - *Forced extraction meat-grinder:* Sealing exits must never leave fewer than 2 viable extraction paths during Surge Warning or collapse all subterranean routes before surface ones.
  - *Self-defense punishment:* Shooting back at an attacker who struck you first must never drop your Standing.
  - *Bloat / Stutter:* Server tick time must stay `< 1.5 ms/tick` even on `4,480 × 1,200` worlds, client stays 1080p HD (`renderScale = 2`), and every source file stays within `CODING_STANDARDS.md` caps (`≤ 300` lines/file, complexity `≤ 15`).

---

## 2. Technical Constraints & Engine Invariants

- **Codebase & Parity:** Go **30Hz** authoritative server (`raid.go:hz = 30`, `< 1.5 ms/tick` budget) + TypeScript/Three.js 1080p client (`web/*.ts`, interpolating smoothly at display refresh) + WASM offline worker (`!js` build isolation preserved).
- **Content Parity Guard:** `TestContentParity` pins `tools[:inventorySize]`, `armorShop`, and the 12 base `enemySpecs`. All new extended content lives in **new versioned embedded JSON registries** (`content/sectors.json`, `content/loot.json`, `content/hideout.json`, `content/chapters.json`) plus additive enemy entries (`sweeper`, `stalker`, `outpost_turret`) outside the pinned 12-enemy slice — keeping `TestContentParity` SHA-256 unchanged.
- **Real vs. Fast / P2P Decoupling `[Design Call]`:**
  - The 7 Sectors, 24-mission 4-Chapter Campaign, Hideout Stations, Expedition Pack, Standing/Truce, and Surge Collapse are **Real Frontier** systems. Fast Frontier keeps its existing 6-district multi-biome shuffle, legacy `missions.json`, and free loaners; Real Vault Run keeps its 360×170 arena, uses the pilot's Real loadout/consumables, and is **exempt from Persistent Standing**.
  - Existing `stations.go` console actions (Relay hatch reveal, Supply Depot resupply, structural collapse alt-routes) remain active on matching Sector POIs. *The Warden* guards Ch 3–4 Sectors (*Fungal Abyss, Cinder Caldera, Blackout Citadel*), and the 3 site-bound Named Legendaries (*Last Avalanche, Landlord, Dinner Bell*) map to Ch 3–4 Sector signature POIs/Vaults.
  - **Offline P2P Real (`p2p_hub.go`):** Keeps zero persistence and allows the host to pick any Sector on the Mission Map in sandbox mode with baseline tools unlocked.
- **Deterministic Generation:** Seeded PCG streams per subsystem (surface terrain, POIs, natural entryways, deep strata, loot, guards) so every Sector seed is reproducible and route-validated.
- **Protocol Evolution:** Clean additive bump (`protocolVersion = 3` across Go + TS + unit tests when introducing Sector/Pack/Container wire structs); reliable ordered lobby/profile/receipt messages + replaceable live `"raid"` frames.
- **Snapshot Window & Chunk Cache:** Client keeps `172 × 98` tile overscan snapshots and `32 × 32` world-aligned padded chunk caching (56-chunk LRU) so raising world size from `3,840 × 900` to `4,480 × 1,200` incurs zero per-frame client render overhead.

---

## 3. Approaches Considered & Chosen Strategy

| Approach | Summary | Tradeoffs | Verdict |
|---|---|---|---|
| **1. Modular Phased Architecture (4 Playable Milestones)** | Build on versioned JSON registries across 4 self-contained playable milestones (M1 World/Map/Surge → M2 Loot/Pack/UI → M3 Hideout/Rank 50/Codex → M4 Standing/Truce/Outlaw). | Small additive profile extensions between milestones; every milestone ships green `npm run check` + live playable server for tuning and swarm-parallel build. | **Selected** |
| **2. Flagship Vertical Slice First** | Build all 4 systems inside 1 Sector (*Outer Ridge*) first, then expand to Sectors 2–7 in Wave 2. | Earliest feel of complete loop on one map, but bundles a massive initial UI/protocol surface and delays Mission Map progression. | Rejected |
| **3. Big-Bang Unified Overhaul** | Rewrite world, inventory, hideout, reputation, and lobby UI together in one pass. | Zero transitional glue, but extreme integration risk across 60+ files and no playable tuning checkpoints mid-build. | Rejected |

---

## 4. Milestone 1 — World Redesign, Mission Map & Staged Rift Surge

### 4.1 Seven Named Unlockable Sectors (`content/sectors.json`)

Replace auto-matched `Foothills / Mines / Depths` rooms with explicit Sector selection on `roomKey{real, compact, sectorID}` (Fast Frontier keeps its 6-district multi-biome shuffle; Real Vault Run keeps its 360×170 arena keyed by Chapter bracket).

| # | Sector ID & Name | Chapter | Unlock Gate (M1 → M3 wired to Survey Command) | Dominant Biome & Signature POIs | Native Materials (M2+) | Threat & Hazard Profile |
|---|---|---|---|---|---|---|
| 1 | `outer_ridge` **Outer Ridge** | Ch 1 | Unlocked at start (Rank 1) | Alpine valley · Rail Checkpoint, Ranger Tower, Abandoned Mine Mouth, Timber Lodge | Scrap Steel, Copper Wiring | Sparse lone scouts, shallow springs, mild blizzards |
| 2 | `frostbite_railworks` **Frostbite Railworks** | Ch 1 | Complete Ch 1 intro mission (Rank 4) | Alpine/Ruins border · Derailed Freight Yard, Switching House, Frozen Culvert, Signal Bunker | Scrap Steel, Copper Wiring, Cryo Cells | Patrol pairs at yards, cryo vents, destructible viaducts |
| 3 | `red_mesa` **Red Mesa Badlands** | Ch 2 | Survey Cmd Lv 2 / Rank 10 | Canyon · Sun-Bleached Convoy, Radar Array, Canyon Fissure, Fuel Depot | Copper Wiring, Sandstone Silica | Crosswind ballistic drift, fuel drums, snipers on mesas |
| 4 | `sunken_quarry` **Sunken Quarry** | Ch 2 | Survey Cmd Lv 2 / Rank 14 | Ruins/Alpine · Flooded Pit, Pumping Station, Sunken Armory, Hydro Shafts | Cryo Cells, Sandstone Silica, Basalt Ore | Flooded Stratum 2–3 galleries, O₂ pressure, diggers |
| 5 | `fungal_abyss` **Fungal Abyss** | Ch 3 | Survey Cmd Lv 3 / Rank 22 | Cavern roofed valley · Biolume Sinkhole, Mycology Lab, Echo Chasm, Sealed Bio-Vault | Bio-Spores, Cryo Cells, Basalt Ore | 1.45× acoustic alerts, dark stealth caverns, stalkers |
| 6 | `cinder_caldera` **Cinder Caldera** | Ch 3 | Survey Cmd Lv 3 / Rank 30 | Volcanic · Geothermal Plant, Obsidian Bridge, Magma Sluice, Smelter Ruins | Basalt Ore, Abyssal Alloy | Thermal vents, active magma pools, high-tier squads |
| 7 | `blackout_citadel` **Blackout Citadel** | Ch 4 | Survey Cmd Lv 4 / Rank 40 | Ruined megastructure over magma · Viaduct Fortress, Core Silo, Ancient Deep Vaults | Abyssal Alloy, Rift Shards | Apex Guardian, reinforced vault seals, heavy Sweepers |

### 4.2 Non-Repeating Sandbox World Generation (`4,480 × 1,200`)

- **Dimensions:** `W = 4,480` tiles, `H = 1,200` tiles (`sectorWidth = 4480`, `sectorHeight = 1200`), keeping the same `172 × 98` snapshot crop and `32 × 32` chunk cache.
- **Non-Repeating Surface Topology (`sector_world.go` + `sector_pois.go`):**
  - Instead of stamping identical 640-tile strips, each Sector composes **7 macro terrain zones** (e.g., *West Ridge → Highway Valley → Rail Yard → Central Ravine → Ruined Facility → East Cliff → Outskirts*) from its `sectors.json` biome + POI deck (8–10 unique surface POIs chosen without duplicates per raid).
  - **10 Spread-Out Insertion Points:** Placed across outer/mid safe ridges with ≥ 320 tiles separation, each guaranteed grounded solid earth (`depth >= 44`), an overhead grounded grapple gantry/overhang, a nearby starter Salvage Container, and an enemy-free `spawnSafeRadius = 56` tiles so early surface exploration is eerie and quiet.
- **Four Vertical Strata & Stratified Rock Hardness (`hardness.go`):**
  - Each solid cell carries a deterministic hardness tier `1..4` (derived from stratum depth + material byte `'b'` masonry / `'v'` reinforced vault alloy; stored lazily or as a compact `[]uint8` byte grid `W*H` = 5.3 MB per active room, only allocated when modified or computed from `(y, mat)` + per-cell damage map for zero idle RAM waste!):
    - **Stratum 1 — Surface (`Y = 0..300`, Hardness 1):** Loose soil, snow, sandstone, weathered rock. `Mk I` starter cutter clears in `1` dig pulse (8 ticks).
    - **Stratum 2 — Upper Mines (`Y = 300..580`, Hardness 2):** Compacted shale & bedrock. `Mk I` clears in `2` pulses (slow & audible); `Mk II` clears in `1` pulse.
    - **Stratum 3 — Deep Caverns (`Y = 580..880`, Hardness 3):** Dense granite & reinforced masonry. `Mk I` requires `4` pulses (loud, draws nearby patrols); `Mk II` takes `2`; `Mk III` takes `1`; **Breaching Charge** blasts instantly.
    - **Stratum 4 — Abyssal / Magma Core (`Y = 880..1192`, Hardness 4):** Volcanic basalt & Ancient Vault Alloy (`'v'`). `Mk I` **bounces off with sparks** (cannot cheese straight down on Day 1); `Mk II` chips basalt in `4` pulses (cannot breach `'v'` vault doors); `Mk III` digs basalt in `2` and breaches `'v'` in `4`; **Breaching Charge** opens `'v'` vault seals cleanly.
  - **Explosives, Drill Beams & Collapse vs. Hardness `[Design Call]`:** Standard explosive blasts (`blasts.go:craterScaled`: grenades, rockets, fuel drums) and falling rubble (`fracture.go`) break Hardness `1–2`, chip Hardness `3` slowly (radius-scaled partial damage), and **never** break Hardness `4` basalt or `'v'` Vault Alloy. Only `Cutter Mk III`, `Breaching Charge`, matching `Vault Keycard`, or Ch 4 Siege Legendaries (*Landlord*, *Last Avalanche*) can breach `'v'` Vault Seals. Legacy `Clip == 0` pulse/drill beams (`Pulse / Lance / Flare / Nova`) respect the same hardness cap as `Mk I` (`Mk II` for `Nova`) in Real mode so they cannot bypass Cutter progression.
  - *Visual clarity:* Client renders subtle stratum rock tint/vein texture shifts + crisp spark/clink feedback + HUD cutter-tier indicator when digging harder rock (`"Hard Rock · Mk II+ recommended"` / `"Vault Seal · Mk III or Charge"`).
- **Natural Surface-to-Underground Entryways (`entryways.go`):**
  - Every Sector carves **3–4 wide, organic entryways** from the surface down through Stratum 1 → 2 → 3 (and 1–2 deep fissures/shafts connecting Stratum 3 → 4):
    1. *Timbered Mine Adit:* Sloping 10-tile-wide shaft with wood bracing, support beams, and flickering lanterns.
    2. *Collapsed Highway / Sinkhole:* Jagged vertical chasm with ruined ledges and rope handholds descending into Stratum 2 caverns.
    3. *Canyon / Volcanic Fissure:* Winding diagonal gorge descending cleanly into subterranean springs or caverns.
    4. *Ruined Bunker Stairwell:* Multi-floor broken concrete facility dropping into underground maintenance tunnels.
  - Guarantees every pilot can explore deep via climbing, ropework, and stealth **without blind vertical drilling**, while digging remains vital for flanking, escape routes, and buried stashes.
- **Sparse Early Pacing & Depth-Scaled Density:**
  - Surface roaming patrols are cut by ~55% vs today's Frontier in Ch 1–2 Sectors (mostly isolated scouts and scavengers around major POIs).
  - Underground Stratum 2–4 POIs, Vaults, and high-tier Sectors hold tighter patrols, ambush Diggers/Stalkers, and elite squads, keeping `maxOrdinaryHostiles = 96` budgeted toward high-value POIs and underground chambers.
- **Spread-Out Extractions (7–8 per Sector):**
  - `2` Quiet Outer Surface Bunkers (west & east edges; 2s hold).
  - `2` Mid-Map Emergency Lifts (10s loud call-in; alerts patrols within 52 tiles).
  - `2` Hidden Maintenance Hatches (revealed within 32 tiles or via Relay POI; requires drilling 4-tile roof).
  - `1–2` Deep Subterranean Lifts (Stratum 3, `Y ~ 660..760`; loud 10s call-in, lets deep explorers extract without climbing 700 tiles back up).

### 4.3 Staged Rift Surge & Sealing Exits (`surge.go`)

Real Frontier raid duration stays **25 minutes** (`1500s`) plus a **90-second Overtime Collapse window**:

| Phase | Clock | World & Exit Rules | Threat Escalation | Visual / Audio Cues |
|---|---|---|---|---|
| **Phase 1: Quiet Incursion** | `25:00 → 7:00` | All 7–8 exits open. Normal Sector weather. | Sparse surface; danger driven by depth, noise, and breached POIs. | Calm ambient weather, distant radio chatter. |
| **Phase 2: Surge Warning** | `7:00 → 2:00` | At `7:00`, outer easy surface bunkers begin a **90s visible seal countdown** (one seals at `5:30`, second at `3:30`), keeping mid-map lifts, hatches, and Deep Lifts active. | Weather intensifies (blizzard/ash storm/tremors); **Sweeper** and **Stalker** squads spawn from map borders pushing inward (never inside `18` tiles of a live pilot). | Amber HUD warning banner (`"RIFT SURGE — OUTER BUNKERS SEALING"`), Survey Map countdown rings, rising wind/alarm audio. |
| **Phase 3: Final Evac / Collapse** | `2:00 → 0:00` + `90s` Overtime | Only **2 final open exits** remain (1 surface Emergency Lift + 1 Deep Lift/Evac Pod, marked with pulsing mint beacons on HUD & Map). | High-intensity Rift Storm deals periodic exposure chip damage (`4 HP / 3s` on exposed surface after `0:00`, `6 HP / 3s` underground after `-45s`), Apex Hunter patrols converge toward beacons. | Red emergency strobe, storm screen edge frost/static, loud evac horn. At `-90s` remaining pilots are MIA (carried non-secure gear lost). |

### 4.4 Interactive Lobby Mission Map (`web/mission_map.ts`)

- Replaces the tiny `Frontier / Vault Run` toggle card in Real mode with a visual **Frostline Sector Map** canvas/SVG overlay inside the `DEPLOY` tab:
  - Displays all **7 Sectors** pinned across an atmospheric painted Frostline region map with connecting supply trails.
  - Clicking a Sector highlights its **Chapter, Unlock Status / Requirement, Biome & Weather Forecast, Native Materials, Threat Rating, Active Contracts, and Online Pilot Count** (fuzzy band: *Quiet / Active / Contested* — never exact player count so ambiguity stays tense!).
  - Locked Sectors clearly show their exact unlock condition (e.g., `"Requires Survey Command Lv 2 + Rank 10"`) and let you pin that requirement with one click.

---

## 5. Milestone 2 — Loot Overhaul, Expedition Pack & Survival Consumables

### 5.1 Upgradable Expedition Pack, Tool Custody & Secure Case (`pack.go`, `content/loot.json`)

- **Expedition Pack (Slot-Based, Zero Tetris):**
  - Every carried unequipped item or stack occupies **1 pack slot** (no awkward shaped rectangles that slow down 2D action, while still creating hard greed-vs-survival decisions when slots fill up).
  - **Capacity Tiers (Permanent Hideout Upgrades):** `Pack Mk I` (10 slots, free starter) → `Mk II` (14 slots, Ch 1 Fabrication) → `Mk III` (17 slots, Ch 2) → `Mk IV` (20 slots, Ch 3). Once crafted, **Pack Mk II–IV** and **Rock Cutter Mk II–III** are **permanent account/Hideout gear** (never lost on death, so a bad death never locks you out of Sectors you already unlocked).
  - **Lost-on-Death Raid Tools:** **Tactical Headlamp** (wider cave light cone + buried-cache/hatch pulse scan) and **Grapple Winch** occupy **two separate dedicated utility slots** (never mutually exclusive) and are **physical copies lost on death** (tracked via `custody.go`, spares held in Stash).
  - **Equipped Slots (separate from Pack):** `Primary Weapon`, `Backup Weapon` (Handgun fallback always available if empty; only Primary & Backup are combat-swappable via `1/2` — extra looted weapons sit in the Pack as inert cargo until swapped via the Pack drawer), `Armor` (Helmet / Vest / Greaves), `Rock Cutter` (permanent Mk I–III), `Pack` (permanent Mk I–IV), `Headlamp` (physical), `Grapple Winch` (physical), `Quick Consumables` (3 active belt slots bound to `G` / `5–7` or gamepad radial), `Secure Case` (1–2 slots).
  - **Real Ammo Economy:** Beyond the infinite-ammo starter **Handgun**, **every Real firearm** deploys with **1 loaded magazine** in the gun and pulls all reserve reloads from **Caliber Ammo Boxes** packed in your Expedition Pack or scavenged in-raid (making ammo crates genuinely valuable loot and giving Fabrication Bench ammo crafting real purpose; `Clip == 0` energy beams consume `Energy` cells per reload cycle).
  - **Real Gadget Consolidation:** The 5 new **Survival Consumables** (`Field Medkit`, `Breaching Charge`, `Chem Flare`, `O₂ Canister`, `Smoke Dampener`) **replace** the 3 legacy Real `gadgets.go` utilities (`Medical Injector`, `Survey Pulse`, `Remote Charge`), with buried-cache/hatch scanning moved onto the **Tactical Headlamp** and **Survey Command** intel (Fast mode retains legacy gadgets untouched).
- **Multi-Item Containers, Loot Drawer & Secure Case Transfer `[Design Call]`:**
  - World loot containers (toolboxes, armory cases, server racks, vault safes) and dead pilot packs are **multi-item Container entities** (holding 1–20 slots) browsed via a fast inline **Loot Drawer** on `F` (instant tap-loot if 1 item & Pack has room; lock-free atomic per-slot take/swap commands on server so 20-slot corpse drops never flood physics caches).
  - **Secure Case (1 → 2 Slots):** `Case Mk I` (1 slot, free starter) → `Case Mk II` (2 slots, permanent Research Lab Lv 3 unlock). Strictly whitelisted to `schematic`, `intel`, and `keycard` items (`SecureAllowed: true`). **Cannot** store weapons, armor, ammo, consumables, raw materials, relics, or Rift Cores. Freshly looted eligible items can be stowed into an empty Secure Case slot mid-raid via a **`1.5s` stow channel** (safe during quiet scavenging, risky mid-gunfight).
- **Physical Item Instances & Stash Overflow `[Design Call]`:**
  - Weapons and Armor move from bare integer counts (`Profile.Stash[346]int`) to an **instance-backed Stash/Custody model** (`ItemInstance{UID, DefID, Mods, Lining, Durability}`) so **Weapon Attachments** (*Barrel, Mag, Optic, Masterwork*) and **Elemental Armor Linings** (*Cold / Toxic / Thermal*) stay permanently attached to each physical item copy — surviving drops and PvP looting (without modifying `tools[:inventorySize]` or `armorShop` so `TestContentParity` stays unchanged).
  - All physical Weapons, Armor, Tools, Consumables, Relics, Keycards, and stacked Material/Ammo bundles count against the Armory's `40 → 180` Stash slots (Materials stack up to `40`/slot in Stash; decoded Schematics & Codex Trophies do not consume Stash slots). Extracting when Stash is full moves overflow items into a **temporary Post-Raid Recovery Tray** (blocks next Real deploy until cleared/sold — never silently deletes loot).

### 5.2 Six Grounded Loot Categories (`content/loot.json`)

All pickups render as realistic grounded props/containers (`web/props_draw.ts`, `web/loot_containers.ts`) — toolboxes, locked armory cases, mineral ore veins, server racks, medical pouches, ammo tins, and containment canisters:

| Category | Examples | Stack Cap | Role in Gameplay Loop |
|---|---|---|---|
| **1. Sector & Stratum Materials (8)** | `Scrap Steel`, `Copper Wiring`, `Cryo Cells`, `Sandstone Silica`, `Bio-Spores`, `Basalt Ore`, `Abyssal Alloy`, `Rift Shards` | `8` / slot | Feeds Hideout Station upgrades, weapon/armor crafting, ammo, packs, cutters, and consumables. Different Sectors yield distinct mixes, motivating map travel. |
| **2. Schematics, Intel & Keycards** | Weapon Family Schematics, Ammo Formulas, Cutter/Pack Blueprints, Encrypted Field Drives, Sealed Vault Keycards | `1` / slot (Secure-eligible) | Unlocks or reduces Core cost of Research Lab projects; Vault Keycards open locked high-tier POI armories without loud breaching charges. |
| **3. Rare Field Weapons & Scarce Ammo** | Existing 16 weapon families + Named Legendaries; Caliber Ammo Boxes (`Sidearm`, `Kinetic`, `Energy`, `Ordnance`) | Weapon `1`, Ammo `2` mags / slot | Ultra-scarce per Sector & Stratum (Foothills/Ch 1 ~3–4 weapons total, Lv ≤ 3 families). Unresearched guns fire found ammo immediately; extracting unlocks Research Lab study; ammo boxes sustain unresearched guns in-raid. |
| **4. Gear & Exploration Tools** | Armor Plates (Standard + Cold/Toxic/Thermal lined), Packs Mk I–IV, Rock Cutters Mk I–III, Tactical Headlamps (wider cave cone), Grapple Winch | `1` / slot | Directly expands survivability, dark-cave visibility, haul capacity, and deep-stratum rock penetration. |
| **5. Survival Consumables (5)** | `Field Medkit` (+45 HP over 2.5s channel), `Breaching Charge` (timed 3s blast that opens Hardness 3–4 / `'v'` vault seals), `Chem Flare` (thrown 30s cave light source), `O₂ Canister` (+100% underwater breath), `Smoke Dampener` (6s vision/stealth screen) | `2–3` / slot | Gives tactical counterplay for flooded quarries, pitch-black caves, sealed vaults, and PvP disengages. Bound to quick belt slots (`G` / `5–7` or gamepad radial). |
| **6. High-Risk Relics & Rift Cores** | `Rift Cores` + 14 named Sector Relics (*Pre-Collapse Gyro, Cryo Heart, Mycelial Sample, Magma Prism*, etc.) | `1` / slot | Huge Amber/XP payout + permanent **Codex Trophy** credit on first extraction. Carrying a Core or Apex Relic triggers pursuit heat / faint scanner signature. |

### 5.3 Intuitive Loadout, Pack & Stash Hub (`web/loadout_ui.ts`)

- Redesign the lobby `LOADOUT` tab into a clean two-column **Paper-Doll + Stash** interface:
  - **Left Column (Pilot Rig):** Visual pilot silhouette with clickable equipment slots (Primary, Backup, Helmet/Vest/Greaves, Cutter, Pack, Mobility, 3 Consumable Belt slots, 1–2 Secure Case slots), live stats readout (`HP / Armor / Pack Slots / Max Dig Tier / Cave Light`), and 3 one-click **Saved Kits**.
  - **Right Column (Base Stash):** Category filter tabs (`All / Weapons / Armor / Tools / Consumables / Materials / Schematics / Relics`), capacity counter (expandable via Armory level), click-to-equip/pack, favorite toggle, and single/bulk-dupe sell.

---

## 6. Milestone 3 — Month-Long Progression (Rank 1–50), Hideout Stations & Codex

### 6.1 Pacing Target (~60–90 Hours / ~1 Month at 2–3 hrs/day)

- **Rank 1 → 50 Pilot Career (`thresholds` curve in `career_curve.go`):**
  - Ranks 1–10 (~6–8 hrs, Week 1): Fast onboarding through Ch 1 (*Outer Ridge, Frostbite Railworks*), unlocking Fabrication Lv 1–2, Research Lab Lv 1–2, Mk II Pack/Cutter, and first crafted firearms.
  - Ranks 11–24 (~16–22 hrs, Week 2): Ch 2 (*Red Mesa, Sunken Quarry*), unlocking ammo/consumable production, modular Weapon Mods (Barrel/Optic/Mag), O₂/Hazmat kits, and mid-tier weapon research.
  - Ranks 25–39 (~20–28 hrs, Week 3): Ch 3 (*Fungal Abyss, Cinder Caldera*), unlocking Mk III Deep Cutter, Case Mk II (2nd Secure slot), thermal armor, high-tier families (lasers, launchers, grenades), and elite contracts.
  - Ranks 40–50 (~20–30 hrs, Week 4+): Ch 4 (*Blackout Citadel*), Apex Guardians, Masterwork crafting, full Skill Tree mastery, Mutated Sector Anomaly modifiers, and Codex Trophy Completion.
- **Material Migration & Research Gating `[Design Call]`:** The 8 Sector Materials cleanly replace `Scrap / Circuits / Alloy` across all Real recipes (`Scrap Steel` ≈ Scrap, `Copper Wiring / Cryo Cells` ≈ Circuits, `Basalt Ore / Abyssal Alloy / Rift Shards` ≈ Alloy+; Fast's hourly `3 Alloy` prize awards `3 Abyssal Alloy` when claimed for Real). Existing Lv `1..10` weapon/armor equip floors remap onto Rank `1..50` via `NewRank = (OldLevel - 1) * 4 + 1` (spanning Ranks 1–37, reserving Ranks 38–50 for Ch 4 Masterwork/Citadel). Extracting an unresearched weapon or matching Schematic enables early study at the Research Lab AND cuts its Core research cost by 50%.
- **Mutated Anomaly Sectors (Survey Command Lv 5) `[Design Call]`:** Rotate hourly onto 1–2 existing high-tier Sector rooms (e.g., *Seismic Overload*, *Deep Whiteout*, *Volatile Spores*, granting `+40%` Rare/Alloy/Shard yield) rather than opening separate queues — preventing matchmaking fragmentation on the ≤20-player server.
- **24 Progressive Story Missions (4 Chapters × 6 Missions, `content/chapters.json`):** Replaces the 5-mission starter arc in Real mode with guided Sector expeditions (recon, relay repair, subterranean breach, schematic recovery, Guardian hunt, Citadel assault) that visibly unlock Sectors, Hideout tiers, and lore entries.

### 6.2 Four Upgradable Hideout Stations (`content/hideout.json`, Levels 1 → 5)

| Station | What Upgrading Requires | What Each Level Unlocks |
|---|---|---|
| **Research Lab** (Lv 1–5) | Sector Schematics/Drives + Materials + Cores | Unlocks Weapon/Ammo/Armor research tiers (Lv 1: Ch 1 families; Lv 2: Ch 2 + Ammo formulas; Lv 3: Ch 3 + Secure Case Mk II; Lv 4: Ch 4 + Heavy Ordnance; Lv 5: Masterwork/Named synthesis). Decoding extracted Schematics cuts research Core cost by 50%. |
| **Armory** (Lv 1–5) | Scrap Steel, Copper Wiring, Basalt Ore, Alloy + Amber | Expands Stash capacity (`40 → 65 → 95 → 130 → 180` slots); unlocks **Modular Weapon Attachments** (Lv 2: Barrel [Silencer / Compensator / Long Barrel]; Lv 3: Magazine [Extended / Fast-Draw / Overcharge]; Lv 4: Optic/Emitter [Thermal / Low-Light / Focusing]; Lv 5: Masterwork Frame tuning). |
| **Fabrication Bench** (Lv 1–5) | Regional ores & salvage + Amber | Unlocks crafting of Packs (`Mk II–IV`), Rock Cutters (`Mk II–III`), Survival Consumables (`Medkits`, `Flares`, `O₂`, `Breaching Charges`, `Smoke`), specialized Ammo Boxes, and elemental-lined Armor Plates. |
| **Survey Command** (Lv 1–5) | Recorders, Intel Drives, Cores + Amber | Unlocks Sectors on the Mission Map (`Lv 1`: Sectors 1–2; `Lv 2`: Sectors 3–4; `Lv 3`: Sectors 5–6; `Lv 4`: Sector 7 Citadel; `Lv 5`: Mutated Anomaly Sectors + pre-raid weather/POI/exit intel + simultaneous 2 active Contracts). |

### 6.3 Expanded Skill Trees & Codex Trophy Room

- **Skill Trees (`skills.go`):** Expand from 9 nodes (8 pts max) to **15 nodes × 3 ranks (`24` points earned from Rank 3 to Rank 50, free respec through Rank 15, Amber respec thereafter)** across the 3 Real trees (*Excavator*: dig speed, hardness bonus, ore yield, breaching blast, structural demolition; *Ranger*: rope speed, safe fall, footsteps stealth, underwater O₂ efficiency, pack/heal speed; *Enforcer*: reload speed, armor integrity, weak-point damage, recoil control, co-op revive speed).
- **Codex & Trophy Room (`web/codex.ts`):** Upgrades the existing `JOURNAL` tab into a visual **Codex** tracking Sector discoveries, POI intel, Weapon mastery & schematics, Named Legendaries, extracted Sector Relics (displayed as physical trophy silhouettes), Recorders/Lore logs, and Guardian kills — awarding milestone cosmetic callsign badges and Amber/XP bonuses.

---

## 7. Milestone 4 — PvPvE Persistent Standing, Field Truce & Outlaw Path

### 7.1 Uncertain First Contact & Breakable Field Truce (`truce.go`)

- **Contact Readability:** Other pilots no longer display bright hostile pink markers automatically. Unscanned pilots appear with a **neutral steel-white visor & muted signal blip** until either:
  - Close visual/scanner inspection (`< 24` tiles line-of-sight for 1.5s) reveals their Standing tell (Trusted green-gold / Neutral / Suspicious static / Renegade red / Marked Man skull), OR
  - They open fire on you (instant hostile red flash).
- **Field Truce Handshake & Downed State `[Design Call]`:**
  - Press `T` (or Signal radial → *Offer Truce*) within 26 tiles of another pilot to broadcast a visible/audible **Truce Offer** (expires in 12s).
  - If the other pilot presses `T` back, both join a live **Field Pact** (up to **3 pilots** max per Pact, keeping tension high without zergs):
    - Subtle cyan pact indicator + shared ping visibility (`H–L` pings visible to Pact partners) + defending a Pact partner inherits full **Self-Defense Immunity**.
    - **Downed Stabilization / Revive:** Any pilot reduced to `0 HP` in Real Frontier (solo or Pact, from PvE or PvP) enters a `20s` **Downed** bleedout state. Either a Pact partner OR a friendly neutral stranger can hold `E` for `3s` (or `1.5s` with a Medkit) to stabilize/revive them at `35 HP` (`+8` Standing for reviving a neutral/trusted stranger); hostile attackers can finish/execute a downed pilot to loot their pack immediately.
    - **Co-op Extraction Bonus:** Extracting within `30s` of a Pact partner at the same exit awards **+25% Extraction XP**, **+10 Standing**, and shared kill credit on Guardians/Elites damaged together.
  - **Betrayal Remains Possible:** Friendly fire stays ON during a Field Pact. Damaging a Pact partner above a small accidental-graze threshold (`> 18` damage within 4s or lethal hit) immediately shatters the Pact with a **`-35` Betrayal Standing penalty** (vs `-12` for an unprovoked wild kill).

### 7.2 Persistent Standing Scale (`-100 .. +100`) & Dual Playstyles (`standing.go`)

| Standing Range | Tier | In-Raid & Base Consequences | Available Contracts |
|---|---|---|---|
| `+40 .. +100` | **Trusted** | Subtle green-gold scan tag; **15% Base supply discount**; friendly Emergency Lifts arrive `3s` faster; Outpost Turrets defend you against aggressed Renegades. | Standard + **Vanguard Co-op & Escort Contracts** |
| `-19 .. +39` | **Neutral** | Standard prices and mechanics; no scanner warning. | Standard Sector Contracts |
| `-49 .. -20` | **Suspicious** | Subtle amber radio-static tell on close scan; **+15% Base supply fee**. | Standard + Reparation Contracts |
| `-79 .. -50` | **Renegade** | **Automated Outpost Turrets** near safe surface shelters turn hostile to you; **+35% Base supply fee**; red scan tag. | **Black Market & Raider Contracts** (high Amber/Alloy payouts for vault heists, Core steals, convoy ambushes) + Reparation Contracts |
| `-100 .. -80` | **Marked Man** | All Renegade rules PLUS every `45s` in a Sector, a **delayed approximate Bounty Zone** (40-tile fuzzy circle, never exact position) pulses on every other pilot's Survey Map (`M`). Eliminating a Marked Man pays a tiered Amber bounty + `+12` Standing. | High-stakes Black Market Contracts + Reparation Contracts |

### 7.3 Anti-Abuse & Self-Defense Rules (Authoritative Server) `[Design Call]`
- **Self-Defense & Free-Fire Immunity:** The server tracks per-pair `aggressorUntil` timestamps (`20s` window, inherited across Pact partners). If Pilot A deals `> 8` damage to Pilot B (or B's Pact partner) first, killing Pilot A incurs **zero Standing loss**. **Renegades (`-79..-50`)** and **Marked Men (`-100..-80`)** are always free-fire targets (`0` Standing penalty for killing them). Wild ambush penalties (`-12`) trigger only on unprovoked **kills** (including player-attributed indirect kills from blasts, barrels, or collapse via `owner *Pilot`), never accidental grazing shots.
- **Standing Gain Throttling:** Co-op extraction / revive Standing gains cap at `+18` per raid and require real active raid participation (`>= 3 min` active time and looting/combat activity), preventing alt-account win-trading.
- **Redemption Path:** Clean non-PvP extractions (`+4` Standing), reviving neutral/trusted pilots (`+8`), and completing **Vanguard Reparation Contracts** (`+15`) allow an outlaw to work back to Neutral over several sessions without permanently locking their profile.

---

## 8. Core Promises, Failure-Mode Tests & Verification Plan

| Milestone | Central Promise | Concrete Counterexample Attack (Automated Test) | Pass Criterion |
|---|---|---|---|
| **M1** | Natural caves + rock hardness stop Day-1 core cheese while keeping every Sector navigable. | Spawn fresh `Mk I` pilot in all 7 Sectors × 100 seeds: (a) attempt straight-down dig to `Y=900`; (b) verify unbroken walkable/climbable natural entryway path from Surface → Stratum 3 without digging; (c) verify Surge Warning always leaves ≥ 2 open exits. | `Mk I` fails to breach `'v'` seals & Stratum 4 basalt; 100% seeds have valid natural cave entryways & ≥ 2 Surge exits; server `BenchmarkSectorStep < 1.5 ms/tick`. |
| **M2** | Pack capacity creates real loot choices; Secure Case protects only schematics/keys. | Attempt to insert weapon, armor, Core, and material into Secure Case via direct protocol packet; fill 10-slot Pack and verify swap/drop custody across disconnect and extraction. | Server rejects non-whitelisted Secure Case items; extraction settles exact Pack + Equipped + Secure inventory atomically; death preserves ONLY Secure Case. |
| **M3** | Month-long curve scales cleanly without soft-locks or runaway farming. | Simulate 4-week progression model (`go test`): compare ordinary multi-sector play vs repetitive Ch 1 farm-and-extract loop. | Ch 1 farming cannot unlock Ch 3–4 Stations or Sectors (requires Sector-specific materials + Schematics); Rank 1–50 XP curve matches 60–90 hr target model. |
| **M4** | PvPvE trust is rewarding, self-defense is fair, and repeated betrayal carries lasting multi-raid weight. | Simulate (a) defender killing aggressor; (b) Pact betrayal vs clean co-op extraction; (c) multi-raid Renegade persistence across profile reload + Outpost Turret aggro + delayed Bounty Zone fuzziness. | Defender loses `0` Standing; betrayer loses `35` and persists in SQLite; Bounty Ping offset stays ≥ 8 tiles fuzzy within 40-tile zone; co-op bonus awards `+25%` XP and `+10` Standing. |

---

## 9. Left to the Builder

The following implementation details are intentionally left to the milestone plans and implementers:
- Exact tile-by-tile blueprints of individual Sector POIs (within the non-repeating POI deck, grounded foundation, and route-validation bounds).
- Exact visual icon/canvas drawing code for new consumables, loot containers, and Mission Map styling (matching existing 1080p HD realistic Frostline art direction).
- Exact per-rank XP table entries between Ranks 1–50 and per-material craft costs (calibrated to hit the Week 1 / 2 / 3 / 4 milestones verified by simulation tests).
- Exact internal Go file splits (keeping every new/modified file `≤ 300` lines and complexity `≤ 15`).
