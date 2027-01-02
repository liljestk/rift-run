# Living NPCs, Faction Turf Wars, Underground Ecosystem & Fortified Dwellings — Combined Master Spec

**Date:** 2027-01-02  
**Status:** Ready for Approval

## Intent & Why

Rift Run's worlds have rich geology, lighting, weather, and loot, yet their inhabitants still behave like static level props:
- Flyers orbit fixed 5–10 tile loops around `b.home`; ground units pace 16–22 tiles; snipers stand frozen when idle; and Real Sectors (`4,480 × 1,200`) spawn zero roaming patrols or ambient wildlife between POIs.
- Units look uniform within each archetype, share only a raw `lastSeen` coordinate on alert, walk straight into lava/fire, and never use terrain height, cover peeking, or squad synergy.
- Dwellings and bases only come in two fixed silhouettes (`span 13` hut and `span 24` base) without layered fort defenses, pillboxes, alarms, or breachable vaults.
- Underground strata share the same surface enemy kit plus small `digger` worms, lacking distinct subterranean life ranging from tiny swarmers to Predator-style optical-camo ambushers to colossal Dune-style tunneling worms.

This master spec transforms the Frontier and Real Sectors into a **living, varied, reactive ecosystem**: NPCs with distinct visual/scale variety roam broad territories in solo units and coordinated packs, rival faction dwellings raid and take over each other dynamically, underground caverns host tiny critters, cloaked ambushers, and vibration-sensing tunneling worms, and structures range from lone shacks to multi-tier fortresses built for tactical raids.

## Goals, Non-Goals & Anti-Goals

### Goals
1. **Alive, Wide-Roaming, Biome-Matched NPCs:** Solo wanderers, migrating neutral drifter flocks, and roaming squads/packs patrol 60–160 tile territories across open terrain, roads, and caves in both Real Sectors and Fast Frontier, with rosters shaped by biome and vertical stratum.
2. **Tiered Intelligence & Smarter Movement/Tactics:** Not every NPC thinks the same—instinctive creatures (Tier 0) swarm and react to stimuli, squad units (Tier 1) avoid hazards, jump/drop ledges, and coordinate fire/cover, and elite/tactical units (Tier 2) seek high ground, peek cover, flank opposite allies, fire-and-relocate, and respond to alarms/lights/flares.
3. **True Visual & Size Variety:** Deterministic per-unit scale variation (within validated collision bounds), biome/faction color trim, armor/crest/silhouette variants (`Variant 0..7`), and faction banners so individual NPCs and dwellings feel distinct rather than cloned.
4. **Faction Dwellings & Dynamic Takeovers:** Dwellings belong to rival factions (`Syndicate`, `Remnant`, `Reclaimers`); when a roaming patrol wanders onto a rival dwelling, they assault its defenders and turrets, trigger its alarm, and can **capture and flip the dwelling** (banners, lights, turret allegiance, and garrison ownership) in real time.
5. **Underground Ecosystem (Tiny to Colossal):** Distinct cave life—tiny `skitter` swarmers, Predator-style partially-invisible `wraith` ambushers (with systemic cloak counterplay), and colossal Dune-style `wyrm` tunneling worms that sense vibrations and carve permanent traversable tunnels.
6. **Varied Dwellings & Fort Raids:** Compositional 4-tier structures (Shack → Outpost → Compound → Multi-Tier Fortress) with varied footprints, asymmetric wings, pillboxes, overlapping ground/ceiling turrets, alarm relays, marked breachable weak points, and inner reward vaults.
7. **Progressive Escalation in Real + Full Mix in Fast:**
   - **Real Ch 1 (Outer Ridge / Frostbite):** Light roaming pairs/wanderers, drifter flocks, Shacks & Outposts, tiny `skitter` cave critters, smarter scouts/walkers; spawn pads and Foothills quiet starter roads stay safe for Rank 1 Handgun pilots.
   - **Real Ch 2 (Red Mesa / Sunken Quarry):** Fortified Compounds with pillboxes & alarms, rival faction skirmishes/takeovers, tactical squads, and **Predator-cloak `wraith` ambushers**.
   - **Real Ch 3–4 (Fungal Abyss / Cinder Caldera / Blackout Citadel):** Full multi-tier **Fortresses** and colossal **Dune `wyrm` tunneling worms** in deep strata.
   - **Fast Frontier:** Full sandbox mix immediately (roaming packs, faction raids/takeovers, all 4 dwelling tiers, cloak wraiths, and tunneling wyrms).

### Non-Goals
- Building a global destructible A\* / flow-field nav-graph across all 5.3M tiles (local smart traversal + territory waypoints stay fast at 30 Hz native & WASM P2P).
- Mutating the 12 hash-pinned base enemy specs in `content/enemies.json` (`TestContentParity` must remain 100% intact).
- Replacing Vault Run's compact central-vault arena (Vault Run keeps its focused 360×170 format without giant worms, fortresses, or faction takeovers).
- Altering Milestone 4 `outpost_turret` safe-hub Standing semantics or Hideout/Workshop recipe costs.

### Anti-Goals
- Off-screen NPC wars wiping out every fort before players ever arrive (combat/takeover AI is active-bubble gated near live pilots).
- Tunneling worms chewing through spawn pads, extraction gates, `quietRoad`, hard-anchored stations, or `'v'` Vault Alloy seals.
- Unfair zero-telegraph invisible one-shots (Predator cloak always emits subtle visual shimmer + audio/cue and has multiple counterplays).
- Exceeding 30 Hz tick budgets (20-pilot benchmark & WASM P2P) or `CODING_STANDARDS.md` 300-line/file & AST limits.

## Constraints

- **Engineering limits (`CODING_STANDARDS.md`, `quality_test.go`, `eslint.config.js`):** max 300 lines/file (split before 260), max 160 chars/line, max 60 lines/fn, max complexity 15, max nesting 4. All gameplay authority stays in Go.
- **Content parity (`content_test.go`):** Original 12 base entries (`mite`, `scout`, `leaper`, `walker`, `digger`, `sentry`, `striker`, `sniper`, `turret`, `colossus`, `drifter`, `leviathan`) keep identical hashed `enemySpec` JSON fields. New archetypes (`skitter`, `wraith`, `wyrm`) append cleanly to `content/enemies.json` alongside existing post-parity additions (`shield_carrier`, `repair_drone`, `warden`, `sweeper`, `stalker`, `outpost_turret`).
- **Hostile cap (`director.go`):** Respect `maxOrdinaryHostiles = 96` active ordinary hostiles per room (ambient neutral drifters & guardians excluded; deferred overflow queue continues draining cleanly).
- **Route & spawn invariants:** `validRoutes()`, `TestFrontierSurvey` (1,000 seeds), `TestAllSevenSectorsGenerateAndValidate`, `TestFoothillsRoutes`, `quietRoad`, and `spawnSafeRadius = 46` must remain strictly green; roaming hostiles turn back before entering `quietRoad` or `spawnSafeRadius`.
- **Determinism:** All world generation, dwelling composition, faction assignment, NPC scale/variants, and patrol seeds derive deterministically from `w.Seed`.

## Approaches Considered

1. **Approach A — Modular Layered AI + Native Subterranean Archetypes + Tiered Compositional Forts + Faction Takeovers *(Selected)***:
   Territory waypoint patrols, squad roles, 3 intelligence tiers, active-bubble faction ecosystem & dwelling takeovers, per-unit visual/scale variation, 3 new subterranean archetypes (`skitter`, `wraith`, `wyrm`), and 4-tier compositional destructible dwellings/forts.
2. **Approach B — Live Destructible A\* Nav-Grid + Freeform Room Solver:**
   High CPU/WASM risk across 4,480×1,200 destructible tiles at 30 Hz and fragile collapse edge cases.
3. **Approach C — Lightweight Tuning + Scaled Reskins:**
   Cannot deliver true Predator cloak counterplay, vibration-sensing Dune worms, faction fort takeovers, or varied multi-tier fort raids.

**Decision:** **Approach A** enhanced with strong per-unit/per-building visual & scale diversity and dynamic faction dwelling raids/takeovers.

---

## Pillar 1: Living Roaming AI, Visual Variety & Tiered Intelligence

### 1.1 Factions & Ecosystem Rules (`enemy_faction.go`)
Every NPC and dwelling carries a server-owned `Faction uint8` (`json:",omitempty"`):

| ID | Constant | Name / Identity | Banner / Accent | Behavior |
|---:|---|---|---|---|
| 0 | `factionNone` | Unaligned / Legacy | Steel `#9bb0bc` | Hostile to pilots only (used for `approach` scouts, Vault Run, Surge waves) |
| 1 | `factionSyndicate` | Iron Syndicate | Industrial Amber `#ff9d3b` | Heavy armor preference (`walker`, `colossus`, `turret`, `shield_carrier`) |
| 2 | `factionRemnant` | Frost Remnant | Glacier Cyan `#5fd4ff` | Ranged/aerial precision (`sniper`, `striker`, `sentry`, `scout`, `repair_drone`) |
| 3 | `factionReclaimers` | Rift Reclaimers | Crimson Violet `#d954ff` | Aggressive rush/ambush (`leaper`, `stalker`, `sweeper`, `walker`, `mite`) |
| 4 | `factionFauna` | Subterranean Fauna | Bioluminescent Acid `#7dff9e` / Ember `#ff7c24` | Wild cave ecosystem (`skitter`, `digger`, `wraith`, `wyrm`); hostile to pilots AND rival factions (`1..3`) |
| 5 | `factionNeutral` | Alpine Drifters | Warm Sand `#ffd894` | Migrating ambient scavenger flocks (`drifter`); flee gunfire, pilots (< MinRange), and Fauna; only retaliate if provoked |
| 6 | `factionHub` | Outpost Safe Hub | Mint `#68ffb3` | Reserved exclusively for Milestone 4 `outpost_turret` (never attacked by factions; preserves Standing rules) |

- **Hostility Matrix (`factionsHostile(a, b uint8) bool`):**
  - Factions `1`, `2`, `3` are mutually hostile to each other, hostile to `factionFauna (4)`, and hostile to pilots.
  - `factionFauna (4)` is hostile to pilots and factions `1..3` (worms & predators hunt noisy patrols as well as pilots).
  - `factionNeutral (5)` is passive unless provoked; flees from gunfire, close pilots, and nearby `factionFauna`.
  - **Protected Exclusions *(engineering call)*:** `factionNone (0)`, `factionHub (6)` (`outpost_turret`), Guardians (`warden`, `leviathan`), Named Elites (`Elite != ""`, covering Bounty, Escaped, and Rift elites), and Surge waves (`zone == "surge"`) are strictly excluded from NPC-vs-NPC hostility (pilot-only combat) so `wardenScaleHP` participant locks, Bounty objectives, and Surge pressure can never be disrupted off-screen by rival factions.
- **Active-Bubble Gating (Performance & World Integrity):**
  - **Active Simulation Bubble (`<= 220` tiles of any live pilot):** Full combat perception, NPC-vs-NPC targeting, flanking, cover, vibrations, and dwelling siege/takeover run at 30 Hz.
  - **Far Background Roam (`> 220` tiles from all live pilots):** Units skip expensive LOS/combat scans and advance their waypoint patrol at a lightweight 5 Hz (`r.Ticks%6 == 0`) cadence so patrols genuinely travel between regions without burning CPU or wiping out distant forts off-screen before any pilot gets close.
  - **NPC-vs-NPC Damage Scaling & Anti-Passive-Farm *(engineering call)*:** Rival NPC hits deal `0.65×` normal damage to other NPCs so turf wars last 15–35 seconds—giving approaching pilots time to witness, exploit, or interrupt a battle. When an NPC dies to another NPC (`source == nil`), wreck loot (`Circuits`, `Ore`, `wyrm` drops) is suppressed to prevent passive battlefield farming inside the 220-tile bubble (fort vaults and world containers remain fully lootable).

### 1.2 Wide Territory Roaming, Packs & Biome Ecology (`enemy_roam.go`, `sector_roam.go`)
- **Territory Patrols (replaces static `b.home` loops):**
  - Add runtime fields on `Drone`: `Faction uint8`, `Variant uint8`, `Alert uint8`, `Cloak uint8` (all `json:",omitempty"`), plus server-only fields `squadID int`, `role uint8` (`roleSolo`, `roleLeader`, `roleFlanker`, `roleSuppressor`, `roleAnchor`), `homeSiteID int`, `roamCenter Point`, `roamRadius float64`, `waypoint Point`, `pauseTicks int`, `intelTier uint8`, `relocateCool int`, `targetDroneID int`.
  - **Roam radii by zone/role:**
    - Garrison / Dwelling Defenders (`roleAnchor`): `24–48` tiles around their dwelling perimeter (including upper decks/roofs & outer approaches).
    - Roaming Patrols & Packs (`zone == "patrol"` / `"wander"`): **`75–150` tiles** along surface terrain, roads, and connected cave tunnels; **Expedition Raiding Patrols** can pick a waypoint toward a neighboring rival dwelling (`120–240` tiles away) to spark organic raids!
    - Ambient `drifter` Flocks (`2–4` drifters sharing a `squadID`): migrate **`110–180` tiles** between POIs, ore seams, and open valleys, pausing 2–5s to scan interesting landmarks/caches before drifting on.
    - Underground Roamers (`skitter`, `wraith`, `digger`): roam **`60–130` tiles** through carved Stratum 2–4 caverns and tunnels.
  - **Natural Idle Rhythm:** When reaching a waypoint, units pause (`pauseTicks = 45..150`, 1.5–5s), sweep their facing/aim to scan surroundings (`State = "scan"` / `"patrol"`), then pick a new reachable waypoint within `roamRadius` (strictly rejecting `quietRoad` and `spawnSafeRadius` for hostiles!).
- **Real Sector Ambient & Roaming Spawning & Budget Reallocation *(engineering call)* (`sector_roam.go`, `sector_strata.go`):**
  - Real Sectors currently spawn **zero** wanderers/drifters between POIs. Add deterministic Sector roaming spawns budgeted cleanly under `maxOrdinaryHostiles` by reallocating part of static POI guard slots into mobile patrols (preserving `sector_world_test.go:checkCh1SurfaceDensity` `<= 14` Ch 1 surface hostiles, `12..15` containers, `nonStarter <= 26` caches, and `Ore <= 52`):
    - Ch 1: 3 light roaming pairs + 2 neutral drifter flocks + 2–3 `skitter` packs underground (remaining static POI guards capped so total Ch 1 surface hostiles stay `<= 14`).
    - Ch 2: 5–6 faction patrol squads + 2 drifter flocks + `skitter` packs + 2–3 `wraith` ambushers.
    - Ch 3–4: 6–8 faction squads + 2 drifter flocks + `skitter` packs + 3–4 `wraith` ambushers + 1–2 `wyrm` tunneling worms.
  - **Legacy Real Frontier (`SectorID == ""`) Scope *(engineering call)*:** Legacy non-Sector Real Frontier worlds retain their existing `tiers.go:tuneGuards()` and `TestDirectorTierGating` roster rules unchanged. The full Living Ecosystem, 4-tier Compositional Forts, Faction Takeovers, and Underground Archetypes apply across **all 7 Real Sectors AND Fast Frontier**.
- **Biome-Matched Rosters:**
  - `alpine`: Remnant snipers/scouts, Syndicate walkers, drifter flocks, leapers on ridges.
  - `canyon`: Remnant strikers/snipers on mesas, Syndicate colossi/shield squads, agile scouts in crosswinds.
  - `volcanic`: Syndicate heavy walkers/colossi, Reclaimer sweepers/stalkers, fire-resistant deep `wyrm` & `digger` swarms.
  - `cavern`: Reclaimer stalkers/mites, heavy `skitter` swarms, `wraith` cloak ambushers in dark halls.
  - `ruins`: Mixed faction turf-war squads contesting multi-tier viaduct fortresses, `sentry`/`repair_drone` teams, roof snipers.

### 1.3 Tiered Intelligence, Varied Movement & Tactical Weapon Use (`enemy_tactics.go`)
Each archetype receives a clear `intelTier`:
- **Tier 0 — Instinctive (`mite`, `skitter`, `drifter`, basic `leaper`, `digger`):**
  - Simple stimulus-response: pack cohesion/separation, pounce/rush on sight or vibration, immediate scatter when wounded or blasted; do not coordinate flanks or seek high ground. `skitter` packs split slightly left/right when rushing so a single narrow beam doesn't erase all of them at once.
- **Tier 1 — Squad-Aware (`scout`, `walker`, `shield_carrier`, `repair_drone`, `colossus`):**
  - **Hazard Avoidance:** Before stepping or flying into lava, active fire strips, or deep water (for non-flyers), probe ahead 2–3 tiles and steer/jump around hazards unless trapped.
  - **Smarter Ground Traversal (`walkSmart` upgrade):** Can step up 1–2 tiles, vault low walls up to 3 tiles, jump gaps up to 5 tiles, AND **deliberately drop off ledges up to 10 tiles** (checking floor safety / no lava below) when pursuing a lower target or navigating multi-tier forts—eliminating ledge-pacing freezes.
  - **Improved Aerial Steering:** 8-direction whisker feelers + stuck-timer recovery (if displacement < 0.8 tiles over 18 ticks while moving, pick an orthogonal detour waypoint around ceilings/pillars).
  - **Squad Roles & Weapon Leverage:**
    - `walker` peeks from cover edge, fires controlled 2–3 round suppression bursts, steps back into cover while reloading/cooling if wounded (`HP < 55%`), and advances when a `shield_carrier` is in front.
    - `shield_carrier` positions between nearest ranged ally (`walker`/`sniper`) and the threat, angling its `±60°` barrier toward the incoming threat.
    - `repair_drone` hugs cover behind injured allies instead of hovering straight into gunfire.
    - `colossus` actively breaches thin walls/barricades blocking its squad's sightline and arcs mortars over cover when the target hides behind a barrier!
- **Tier 2 — Tactical Apex (`sniper`, `striker`, `sweeper`, `stalker`, `wraith`, named Elites):**
  - **High-Ground & Perch Seeking:** `sniper` no longer stands frozen when idle—it patrols elevated perches/battlements, climbs/jumps onto ledges `4–14` tiles above the target when available, fires a high-velocity rail shot, and **relocates** to a new firing angle after 1–2 shots (`relocateCool`) so players can't trivially counter-snipe a stationary pixel!
  - **Active Flanking & Crossfire:** If an ally is already engaging the target from side `-1`, a Tier 2 flanker (`sweeper`, `stalker`, `striker`, `wraith`) biases its approach vector to the **opposite side (`+1`) or elevated angle**, creating genuine crossfire.
  - **Reactive Tracking & Search:** When losing LOS (`memory > 0`), Tier 1–2 units no longer freeze at `lastSeen`—they sweep past `lastSeen` along the pilot's last velocity vector (`lastVel`), check flanks/corners for `memory` ticks (`State = "search"`), and react to gunshots, explosions, flares, and lit headlamps.

### 1.4 Visual & Size Variety (`enemy_variety.go`, `web/enemy_variety.ts`, `web/enemies.ts`)
- **Deterministic Scale Variation at Spawn:**
  - Ordinary mobile units roll deterministic `Scale` multipliers by role:
    - Swarmers (`mite`, `skitter`): `0.78×..1.18×` (noticeably mixed tiny-to-large critters in one pack!)
    - Standard infantry/flyers (`walker`, `scout`, `leaper`, `sentry`, `drifter`, `digger`): `0.86×..1.16×` (squad `roleLeader` biased to `1.12×..1.22×` with `+20%` HP)
    - Heavy/apex (`colossus`, `striker`, `wraith`, `wyrm`): `0.90×..1.22×` (juvenile vs elder variants!)
  - Collision hull (`hullFor`) and combat `Radius` scale proportionally (`Radius *= scaleMult`), verified with `fitsEnemy` so oversized units never spawn wedged in walls. `enemySpecs` stays unmodified (`TestContentParity` intact).
- **Silhouette, Marking & Faction Visuals (`Variant uint8 0..7`, `Faction uint8`):**
  - Client renderers tint accent trim/visors/armor stripes by `Faction` + `biome`, and render distinct `Variant`-driven hardware flourishes per unit:
    - Ground troops: antenna fin, twin shoulder pauldrons, heavy visor hood, ammo backpack, weathered rust/frost plates, or squad-leader crest/pennant.
    - Flyers/Drifters: asymmetric wing fins, cargo pods, sensor dishes, dual tail vanes, or glowing bio-spores.
    - State tells: compact subtle alert icon (`?` amber on `Alert == 1` suspicious/searching, `!` brief flash on spot, faction pip on leaders) rendered cleanly on the high-DPI overlay without UI clutter.

---

## Pillar 2: Faction Dwellings, Rival Raids & Dynamic Takeovers (`fort_takeover.go`)

- **Dwelling Ownership (`Site` extension):**
  - Every non-starter dwelling/fort (`Site`) in Frontier and Real Sectors receives a deterministic initial `Faction` (`1..3`, ensuring neighboring districts/zones carry different factions so borders are naturally contested!).
  - Starter shelters near `Starts` stay unaligned (`Faction = 0`) and enemy-free.
  - Visual cues on client (`web/forts.ts`, `web/survey.ts`): faction-colored pennants/banners fluttering on rooftops/parapets, faction-tinted lamp glows, turret lens colors matching owner faction, and flashing amber/crimson alarm beacon during an active raid.
- **How a Faction Raid & Takeover Happens:**
  1. **Roaming Contact:** A roaming squad (`Faction A`) moves within sight/alert range of a dwelling owned by `Faction B` (within the active pilot bubble `<= 220` tiles).
  2. **Engagement & Alarm:** `Faction A` enters combat against `Faction B` defenders and turrets. If the dwelling has an intact Alarm Relay (Tier 3–4 Compound/Fortress), it sounds an alarm (`Site.Alarm = 10*hz`), summoning any idle `Faction B` patrol within `90` tiles to reinforce.
  3. **Breach & Assault:** `Faction A` units with demolition/heavy weapons (`colossus`, `striker`, explosives) or doors/parapets push into the dwelling interior; defenders hold pillboxes and cover.
  4. **Capture & Flip (`takeoverTicks = 5 * hz` = 5s):** When zero live `Faction B` defenders (excluding turrets, or including turrets disabled/destroyed) remain within `Site.Span + 8` tiles AND at least 1 live `Faction A` unit stands inside the dwelling footprint, `Site.Contested = true` and capture progress ticks up for 5 seconds.
  5. **Takeover Complete:**
     - `Site.Faction` flips to `Faction A`!
     - Any surviving mechanical turrets on the dwelling reprogram to `Faction A` (resetting cooldown, flipping lens/trim color).
     - The conquering `Faction A` squad converts its `homeSiteID` / `roamCenter` to the newly captured dwelling (`roleAnchor` + 1–2 roamers) and emits a brief faction-colored flare pulse so nearby players see the fort change hands!
     - If a player wipes out all defenders of a dwelling without a rival faction present, the dwelling becomes cleared/neutral (`Faction = 0`)—and a later roaming faction squad passing by can move in and claim the abandoned ruins!
- **Survey Map (`M`) Feedback:** Major Compounds/Fortresses show a small faction-colored diamond/shield marker and pulse `"CONTESTED"` while a siege/takeover is active within sensor range.

---

## Pillar 3: Underground Ecosystem — Tiny Critters, Predator-Cloak Ambushers & Dune Tunneling Worms

All three new archetypes append to `content/enemies.json` (preserving `TestContentParity` on the original 12 base entries!).

### 3.1 `skitter` — Tiny Subterranean Swarmer (Tier 0, `factionFauna`)
- **Role:** Fast, small, creepy-crawly cave critters that make Stratum 2–4 feel inhabited even in Real Chapter 1!
- **Stats:** `HP: 14`, `Radius: 0.85`, `Scale: 0.58` (spawns in packs of 3–5 with wide size jitter `0.78×..1.20×`), `Speed: 0.42`, `SightRange: 26`, `AttackRange: 2.0`, `Mass: 0.4`.
- **Behavior:** Scurries rapidly along cavern floors and short walls, hops ledges (`walkSmart` with agile low-profile leaps), scatters when flares/blasts hit nearby, flanks wide in packs, and flees if reduced to a lone wounded critter (`HP < 50%` & no packmates within 14 tiles).
- **Visuals (`web/enemy_underground.ts`):** Six articulated fast-skittering insectoid/arachnid legs, chitin carapace with biome-matched bioluminescent dorsal spots (`bio_spores` green in Cavern, ember orange in Volcanic, ice cyan in Alpine).

### 3.2 `wraith` — Predator-Style Partially-Invisible Ambusher (Tier 2, `factionFauna`)
- **Role:** High-tension subterranean stalker in Real Chapter 2+ (and Fast Frontier caves) that rewards observation, lighting tools, flares, and optics.
- **Stats:** `HP: 64`, `Radius: 1.45`, `Scale: 1.05` (`0.92×..1.16×`), `Speed: 0.34` (stalk `0.18`, lunge burst `0.95`), `SightRange: 44`, `AttackRange: 20` (plasma dart / pounce lunge), `MemoryTicks: 180`.
- **Server-Authoritative Optical Cloak (`d.Cloak uint8` `0..100`):**
  - Default stalking state in dark/dim caves: **`Cloak = 86`** (semi-transparent refractive shimmer — faint curved distortion outline + occasional soft 3-dot Predator visor glint every ~2.5s so observant players can spot it even without gadgets!).
  - **Cloak Disruption (drops `Cloak` to `0..20` for `3–5s`):**
    1. **Attacking:** Drops to `0` during windup/lunge or plasma dart fire (telegraphed 0.45s decloak flash before strike!).
    2. **Fast movement / pouncing:** Drops to `40` while sprinting/leaping.
    3. **Taking damage / elemental exposure:** Drops to `0` on any hit, and stays `<= 15` while `Wet > 0`, `Burn > 0`, or `Chill > 0` (water puddles, fire, and frost literally ruin its camouflage!).
    4. **Lighting & Optics Counterplay:**
       - Inside a thrown **`ChemFlare`** radius (`14` tiles) or torchlight (`<= 8` tiles): cloak degrades to `35` (clearly silhouetted).
       - Active **`HeadlampScan` (`N`)** or **`SurveyPulse`** scan: reveals `wraith` with a crisp thermal/sonar outline (`Cloak` visually overridden to revealed for scan duration).
       - Equipped **`thermal_optic`** weapon mod: highlights cloaked `wraith` with a warm amber thermal silhouette on the local pilot's view!
- **Tactics:** Approaches from flanks or upper cave ledges while cloaked, drops from ceilings/ledges behind targets, fires a brief 2-dart burst or performs a slashing pounce (`18` dmg), then leaps back into shadows and recloaks after `3s` if unbroken. Hunts both pilots and rival patrols that enter dark caverns!

### 3.3 `wyrm` — Colossal Dune-Style Tunneling Worm (Apex Fauna, `factionFauna`)
- **Role:** Rare, awe-inspiring deep-stratum leviathan (Real Chapter 3–4 & Fast Frontier, `1` in Ch 3 / Fast, up to `2` in Ch 4 *Blackout Citadel*) that physically reshapes underground tunnels as it roams.
- **Stats:** `HP: 420` (juvenile `0.85×` = `350 HP` to elder `1.20×` = `500 HP`), `Radius: 3.4`, `Scale: 2.3`, `Mass: 16.0`, `Speed: 0.36` (cruising through rock `0.26`, breach lunge `0.58`), `SightRange: 38`, `MemoryTicks: 240`, flat carapace armor `6` (head/mouth weak point `1.5×` when breaching open-jawed!).
- **Multi-Segment Body (`d.Segments []Point`):**
  - Server maintains `12` follow-the-leader body joints spaced `2.4 * scale` tiles apart (sent in snapshots only when visible inside the cropped camera!).
  - Head + body segments are shootable (`hit` checks head for `1.5×` or any body segment for `1.0×` armored damage, with blast splash damaging it once per detonation so explosions don't multiply 12×!).
- **Vibration Sensing (`r.vibrations` ring buffer, cap 16):**
  - Tracks loud vibration impulses with `(Point, Strength, Ticks)`:
    - Explosions / Breaching Charges / Colossi mortars (`Strength: 3`, radius `95` tiles)
    - Drilling / Digging (`Q` / Pulse on rock) & Colossus stomps (`Strength: 2`, radius `65` tiles)
    - Gunfire & Sprinting on rock (`Strength: 1`, radius `45` tiles)
    - **Quiet counterplay:** Walking slowly (no sprint), climbing on ropes, standing on `'b'` masonry floors, or using a `silencer` produces **zero** vibration—letting smart pilots freeze or creep past a roaming worm!
- **Permanent Tunnel Carving & Hard Protection Rules (`enemy_worm.go`, `hardness.go`):**
  - As the `wyrm` travels through **Stratum 2–4** (`Y >= content.Caves.cavernLine()` in Real; may breach upward in Fast Frontier outside safe corridors), it carves a permanent **3-tile-radius traversable tunnel** (`#` → `.`) behind its head every 3 ticks (budgeted at `<= 16` cells per carve pulse, waking adjacent loose snow/sand and emitting dust plumes).
  - **Stratum 4 H4 Basalt Carve Exception (Approved 1A):** The colossal `wyrm` is explicitly permitted to carve through Stratum 4 H4 basalt rock (`#` at `Y >= stratum4Y`)—so daring players can opportunistically follow a worm's newly bored cavern tunnel deep into Stratum 4 even before crafting Cutter Mk III—while **strictly blocking `'v'` Vault Alloy**!
  - **Strict No-Carve Boundaries (Never Violated):**
    - Never carves `'v'` Vault Alloy chambers, `'b'` structural masonry of stations/bunkers/forts (unless breaching thin non-critical walls during an attack), `Site` anchor foundations, or within `20` tiles of any `Start`, `Gate`/`exit`, `quietRoad`, or map borders (`[12..W-12]`, `[minY..H-10]`).
    - When approaching a protected boundary, the worm curves smoothly away along a tangent steering vector—so it never traps itself or destroys critical progression infrastructure.
- **Breach Telegraph & Combat:**
  - Before bursting from solid rock into open cavern air toward a vibration source (pilot *or* noisy hostile patrol!), the `wyrm` emits a **1.2s (36-tick) seismic dust/tremor warning** (`State = "windup"`, `Lock = &breachPoint`, localized camera shake + cascading dust particles at the breach spot).
  - On breach, it lunges through the cavern arc dealing `28` contact damage + heavy knockback, then dives back into rock on the far side—creating dramatic new passages and vertical shafts!
  - **Rewards:** Destroying a `wyrm` is a major achievement (`+30` Real elite/apex combat XP, counts toward Explore/Elite tier, drops `6` loose amber + `2` deep materials/alloy/parts cache at its head!).

---

## Pillar 4: Varied Compositional Dwellings, Outposts & Fortified Bases ("Fort Raids")

Replace the two fixed `world.go:build()` shapes (`span 13` / `span 24`) with a **4-Tier Compositional Structure Generator** (`fort_blueprints.go`, `forts.go`, `fort_defense.go`):
- **Placement Scope *(engineering call)*:**
  - **Real Sectors (`sector_pois.go`):** Upgrade/compose existing non-station Fallout POI structures into faction-owned compositional `Site`s across Tiers 1–4 by Sector Chapter, while keeping legacy stations (`relay_station`, `mining_camp`, `machine_depot`, `research_bunker`, `excavation_pit`, `freight_bridge`) intact with their consoles and reallocating existing POI caches/containers so scarcity bounds (`12..15` containers, `nonStarter <= 26`, `Ore <= 52`) stay intact.
  - **Fast Frontier (`world.go`):** Roll compositional Tiers 1–4 across the existing 1-per-district `baseX` sites (plus varied Tier 1 Shacks on shelter sites), preserving `validRoutes()` and `TestFrontierSurvey` (1,000 seeds).

### 4.1 Four Structural Tiers & Compositional Variation
Every generated dwelling rolls a deterministic `(Tier 1..4, Style 0..7, AsymmetricWing, Faction 1..3)` creating dozens of visually and tactically distinct layouts:

| Tier | Archetype | Footprint (`W × H`) | Defenses & Interior | Loot / Payoff | Where It Appears |
|---|---|---:|---|---|---|
| **1** | **Shack / Waystation** | `16–24 × 10–14` | Timber/brick shelter (H1), 1–2 doorways, rooftop lookout or cellar nook, 0–1 light lookout or drifter camp | Scrap/amber crate or small toolbox | Real Ch 1+, Fast |
| **2** | **Outpost / Watchtower** | `26–36 × 16–24` | 2-story watchtower or elevated sniper deck (H1), cover parapets, 2–3 faction guards; **Ch 1 Real omits armored turrets** *(engineering call)* using elevated `walker`/`scout` lookouts, while **Ch 2+ Real & Fast** add 1 mounted turret (floor or inverted ceiling) | Mid-tier crate/container + tactical sightline | Real Ch 1–4, Fast |
| **3** | **Fortified Compound** | `38–50 × 22–30` | **Reinforced H3 outer masonry shell** with embrasure firing slits (pillboxes), dual entry routes (main gate + roof hatch or cellar tunnel), 2 overlapping turrets (ground + ceiling), **Alarm Relay** (summons nearby faction patrols within 90 tiles), **2 marked soft `BreachPts`**, 3–5 squad defenders (`shield_carrier` / `walker` / `sniper`) | Guarded armory/server container + weapon/armor roll | Real Ch 2–4, Fast |
| **4** | **Fortress / Stronghold** | `54–72 × 28–38` | Multi-tier battlements, asymmetric wing tower + sunken bunker, **reinforced H3 masonry outer shell & inner Vault Room** (resists starter Mk I digging & light shots; breaks to explosives, Breaching Charges, `Landlord`, or `Colossus`), **2–3 glowing soft `BreachPts`** (breakable by any weapon to crack the vault roof or **permanently destroy/disable** the fort's turret power grid!), 3–4 overlapping turrets, **Alarm Relay**, coordinated 5–7 unit garrison (incl. `colossus`/`striker`/`repair_drone` + squad leader) | High-value inner vault cache + rare container / Core / high-grade gear | Real Ch 3–4, Fast (1–2 per map) |

- **Reinforced Fort Masonry & `BreachPts` (Approved 2A, `hardness.go`, `fort_defense.go`):**
  - Introduce a server-tracked reinforced fort masonry rule (e.g., fort perimeter/vault `'b'` tiles inside Tier 3–4 `Site` bounds evaluate as **Hardness 3** in `cellHardness`, resisting Mk I starter digging & light non-explosive shots with a clear `DigHint` cue, while yielding to heavy blasts, Breaching Charges, `Landlord`, Cutter Mk III, or `Colossus` slams).
  - Each Tier 3–4 fort exposes **2–3 glowing soft `BreachPts`** (structural joints & turret power relays, H1 — breakable by any weapon): breaking a **power junction** permanently disables/destroys the fort's mounted turrets with an electric shockwave; breaking a **structural joint** fractures/cracks the roof or inner vault wall cleanly.
  - **Alarm Relay interaction:** Pilots (or stealth players) can **shoot/destroy the glowing Alarm Relay** on a Compound/Fortress *before* alerting the garrison to prevent reinforcements from being called!
- **Compositional Variety Rules (No Cookie-Cutter Clones):**
  - Each tier varies: `width` (`±4..8` tiles), `height` (`±2..4` tiles), `leftWing` vs `rightWing` watchtower/bastion attachment, `roofStyle` (flat parapet, stepped battlement, sloped gable, twin antennae), `basement` (optional diggable cellar chamber below road level), and `biomeTrim` (weathered timber in Alpine, reinforced sandstone concrete in Canyon, obsidian-plated basalt masonry in Volcanic, girder viaduct decks in Ruins).
  - **Extended `Site` struct & `fracture.go` integration:**
    - Add `Span, Height, Threshold int`, `Tier, Style, Faction uint8`, `Alarm int`, `Contested bool`, `AlarmPos Point`, `BreachPts []Point` (`omitempty`) to `Site`.
    - `fracture.go:demolishScaled` uses `s.Span`, `s.Height`, and `s.Threshold` (`5 / 8 / 12 / 18` by tier) so small shacks shatter easily while Tier 4 Fortresses resist casual shots and reward targeting `BreachPts`, using breaching gear, or undermining supports.
- **Client Rendering (`web/forts.ts`):**
  - Draws distinct interior backdrops, support columns, pillbox embrasures, faction banners waving in wind/blizzard, pulsing alarm beacons, marked breach seams, and live turret allegiance colors matching `Site.Faction`.

---

## Protocol, Snapshot & Performance Budget

- **Protocol v2 Backwards-Compatible Extensions (`protocol.go`, `snapshot.go`, `web/scene.ts`, `web/enemies.ts`):**
  - All new fields on `Drone` (`Faction`, `Variant`, `Alert`, `Cloak`, `Segments`) and `Site` (`Span`, `Height`, `Tier`, `Style`, `Faction`, `Alarm`, `Contested`) use `json:",omitempty"` so untouched units/legacy tests serialize cleanly with minimal byte overhead.
  - `wyrm` `Segments` (12 points) only serialize for visible wyrms (`<= 2` per map), adding `< 350` bytes only while a worm is on screen.
- **CPU / 30 Hz Performance Budget:**
  - Spatial queries use existing `r.droneGrid` (`droneIndex`) extended for faction lookups so NPC-vs-NPC acquisition is O(local drones), never O(N²).
  - Active-bubble gating (`<= 220` tiles of any live pilot) keeps off-screen simulation cost near zero; `BenchmarkSectorStep` and the 20-pilot load test must stay well within existing tick-time ceilings.

---

## Phased Delivery Roadmap (Implementation Milestones)

Once this combined master spec is approved, implementation splits into **4 ordered, independently testable plans/milestones** (each passing `npm run check`, `TestContentParity`, `TestStructure`, and Playwright E2E):

- **Milestone A — Living Roaming AI, Visual Variety & Tiered Intelligence:** Factions, active-bubble gating, wide territory waypoint patrols, Sector roaming/drifter spawns, Tier 0/1/2 AI (hazard avoidance, ledge drop-down, 8-ray aerial steering, high-ground snipers, crossfire flanking, active search), and per-unit scale/variant/faction rendering.
- **Milestone B — Compositional 4-Tier Dwellings, Fort Defenses & Faction Takeovers:** Compositional Shack/Outpost/Compound/Fortress generator, `Site` collapse scaling in `fracture.go`, Alarm Relays & marked breach points, faction banners/client fort backdrop rendering, rival patrol dwelling raids, and live 5s capture/flip takeovers + Survey Map indicators.
- **Milestone C — Underground Ecosystem (`skitter`, Predator-Cloak `wraith` & Dune `wyrm`):** Append 3 new subterranean archetypes to `content/enemies.json`, implement `skitter` packs, `wraith` server-authoritative optical cloak + flare/scan/thermal/wet/burn disruption + shimmer renderer, and `wyrm` vibration ring buffer + multi-segment body + safe permanent tunnel carving + seismic breach telegraphs + deep loot drops.
- **Milestone D — Integration Tuning, Ecosystem Trials, Docs & Polish:** Balance tuning across Real Ch 1–4 and Fast Frontier, Playwright E2E coverage (fort raid, cloak reveal, worm breach/tunnel, faction takeover), `DESIGN.md` full update, and performance benchmark audit.

## Verification & Falsification Plan

- **Parity & Limits:** `TestContentParity`, `TestStructure` (<= 300L/file, <= 60L/fn, complexity <= 15, nesting <= 4), ESLint `--max-warnings 0`, `tsc --noEmit`, `go vet`.
- **World & Route Safety:** `TestFrontierSurvey` (1,000 seeds), `TestAllSevenSectorsGenerateAndValidate`, `TestFoothillsRoutes` (spawn pads & quiet starter roads strictly clear of roaming hostiles and worm carving).
- **Behavioral Proofs:**
  - Roaming units visit waypoints `>= 60` tiles from spawn, pause/scan, and stay clear of `quietRoad` / `spawnSafeRadius`.
  - Tier 1–2 units avoid stepping into lava/fire, drop down safe ledges, flank opposite an ally, and snipers relocate after shots.
  - Rival faction patrol raids an opposing dwelling inside the active bubble, triggers its alarm, defeats defenders, flips `Site.Faction` + turret allegiance after 5s, and adopts the dwelling; destroying the Alarm Relay beforehand suppresses reinforcement calls.
  - `wraith` cloak stays high (`>= 80`) when stalking in dark caves, drops on attack/hit/wet/burn/flare/HeadlampScan, and triggers thermal reveal with `thermal_optic`.
  - `wyrm` tracks explosions/sprinting/digging vibrations, ignores quiet walking on masonry, telegraphs breach before entering air, carves permanent rock tunnels without ever modifying `'v'` Vault Alloy, `quietRoad`, spawns, or exits, and awards kill loot/XP.
  - Compositional forts across Tiers 1–4 vary in size/silhouette/defenses, respect tier demolition thresholds, and render cleanly in Playwright E2E.

## Left to the Builder

- Exact Go/TS file splits beyond the named modules to keep every file comfortably under 260 lines.
- Exact Canvas2D vector paths and subtle particle polish for `skitter`, `wraith` shimmer distortion, `wyrm` segmented jaws/dust, and faction banners.
