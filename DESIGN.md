# Rift Run · Frostline

Fast side-view extraction across alpine ruins. Cyan marks the player, pink marks danger, gold marks amber and mint marks exits.

## World and session rules

Fast and Real run in separate rooms. The server accepts up to 20 connected profiles.
Both hosts use modes.go to choose the most populated compatible room with a free spawn.
A fresh room opens immediately if all eligible rooms are full or too close to timeout.
Live pilots and spectators occupy places. Empty rooms release their worlds, and the lobby keeps debriefs.

| Format | Default length | Minimum remaining at admission | Pilots per room |
|---|---:|---:|---:|
| Frontier (Fast / Real) | 12 minutes / 25 minutes | 9 minutes / 20 minutes | 10 |
| Vault Run | 90 seconds | 75 seconds | 6 |

Shorter server overrides scale the minimum remaining time proportionally, rounded up to seconds.
A new Frontier has 6 or 8
districts of 640 × 900 tiles (`3,840 × 900` default for 1–8 pilots, `5,120 × 900` for 9–10 pilots), pinning surface
biome valley shapers (`world_shapes.go`) to `surfaceBaseline = 450` while filling solid bedrock down to `900`. Use the highest
peak among compatible active rooms and the last closed room, defaulting to six districts.
Active worlds never resize. Each district starts with a shelter route, a gate or lift and a base farther east.
Overflow spawns have their own ledges and starter caches. Vault Run spans 360 × 170 tiles. Opposing spawns
flank a central cache guarded by drones. Its two exits are at the edges.

content.go embeds the same versioned content/*.json files in native and WASM builds. Startup validates
Frostline formats, biomes, districts and landmarks, projectile families, enemies and missions. Existing family positions and
contract bits are stable. Missions use finds, kills, cores, exposed, site, collapse, bounty, delivery or guardian
objectives. Landmark objectives name a site and need exactly one completion. Objectives that can become unavailable
declare a finds, kills or cores fallback. content/campaign.json, content/caves.json and frostline.json elite names are validated too.

- world.go, biomes.go, biome_rules.go and world_shapes.go build seeded multi-biome geology across five environments (`alpine`, `cavern`,
  `canyon`, `volcanic`, `ruins`) with continuous ridges, subterranean cavern ceilings/tunnels, stepped mesas with arches,
  volcanic calderas/spires, and ruined multi-tier viaducts, while intentionally placing roads, roofs, houses, bases, exits and loot.
  Each biome adds one readable systemic rule surfaced on the survey map (`M`): `alpine` widens avalanche overhang wakes,
  `cavern` amplifies acoustic alerts (1.45×) and lowers the shadow threshold, `canyon` drifts weighted/elemental shots with
  crosswind and extends fuel fire spread, `volcanic` boosts steam updrafts and sparks heavy blast craters, and `ruins` widens
  structural fracture support checks on viaducts.
  Frontier shuffles biomes across its districts without adjacent repeats; Vault Run rolls one biome per seed.
  Roofs, side walls and floors are solid and destructible. Interior decoration lives in the background.
- landmarks.go shuffles templates from content/districts.json in groups of four, independently of loot.
  Every Frontier includes a Village relay station, Pass freight bridge, Quarry mining camp and excavation pit,
  and Facility machine depot and research bunker. These sites lie east of the bases. Each offers a weapon
  from the rotation and one amber. The pit and bunker offer three amber and a guarded roll, capped by the Real tier.
  approaches.go opens passages and bridges gaps on the starting routes. Pilots can destroy those crossings.
- Before admitting pilots, traversal.go checks all ten starts with Real movement, including Fast worlds.
  Each needs a clear spawn, a handhold within rope reach, a starter weapon and Salvage progress on the
  run to its gate, and a separate route to the guarded base. Probes run for at most 40 seconds of
  simulated movement per route, without combat. station_routes.go checks underground shafts against a
  two-cut roof breach. Invalid layouts get up to eight deterministic retries, then a tested fallback
  for the same size and rules. Later destruction can still change access.
- Hold M or tap Map in Frontier to see the district order, local landmarks, hints and distances to sites and
  the nearest gate. web/survey.ts uses the chart sent on entry. Snapshots carry completion and collapse
  flags per site. A check mark means the action paid out. The weapon cache is separate.
- materials.go updates loose cells near destruction. Snow falls vertically, sand can slide diagonally.
  Only disturbed material enters the bounded work queue. Settling costs at most 1,400 updates per tick.
  Airborne flakes are a separate visual effect.
- rooms.go owns deployments and simulations. The hub applies storage results between ticks. snapshot.go crops the view
  to 172 × 98 tiles (8-tile overscan margin around the 156 × 87.75 camera), sends nearby objects and players and reports the total active count for that room.
  `main.go` allows one pipelined replaceable `"raid"` snapshot in flight before skipping frames under backpressure, avoiding 1-frame WS deflate hitches.
- protocol.go, commands.go and web/protocol.ts share protocol v2 across native and offline hosts.
  Clients send bounded join, move, workshop, shop and watch commands (throttling aim-only movement to server cadence).
  Per-tick server input coalescing collapses bursts of movement updates while preserving discrete commands and short action pulses.
  The host sends the catalog on connection,
  profile on change, and ordered receipts, errors and lobby or entry updates. Only live raid snapshots
  can be skipped under load. Revisions and sequence numbers reject stale frames. Profile IP stays private.
- weather.go picks a weighted Frontier condition (normal, blizzard or seismic) from content/frostline.json. Seismic
  tremors follow the room clock with a fixed warning, so late joins cannot reset them; impacts disturb loose overhangs,
  briefly stagger nearby hostiles (non-boss) and crack open one buried cache cover within 22 tiles. Blizzards lower
  exposed surface enemy sight range (0.62×, or 0.85× against glowing Core carriers) and quench surface flames twice as
  fast, leaving underground caves sheltered. HUD cues stay visible.
- In Fast and Real, exits.go adds an emergency lift and a hidden maintenance hatch to each district. Hold use at the lift console to
  call the lift (loud); calling and arriving halfway alert nearby non-approach patrols within 52 tiles (scaled by cavern echoes),
  creating a trade-off between closer loud lifts, quiet distant bunkers, and hidden drilled hatches. It opens after 10 seconds.
  The hatch is revealed within 32 tiles (or by Relay station) and opens once its shaft is clear.
  recovery_exit.go rechecks starting routes every second. If none still reach a standard gate, it opens a recovery
  beacon on a safe pad and moves it if that pad is destroyed. Auxiliary exits need line of sight and never count
  toward last-gate protection. web/exits.ts only labels state. The server decides extraction range.
- caves.go, caves_config.go and underground_explore.go generate a four-stratum Terraria-style Frontier underground
  from content/caves.json on independent RNG streams (below `roadY + cavernOffset = 262`, preserving buried ore, caches,
  and all validated surface routes): Stratum 1 Surface (`0..262`, valleys pinned to `450`), Stratum 2 Upper Caves
  (`262..490`, 6 winding worm tunnels per district, natural rock springs, ore seams, and up to 2 timber-framed cabins),
  Stratum 3 Deep Caverns (`490..700`, vaulted cavern halls with stalactites, pillars, subterranean lakes with air-pocket
  caches, and Deep Emergency Lifts — 1 per 2 districts at `Y ~ 566..594` with IDs `100+idx` wired into `exits.go` with
  stratum-aware `nearest()` routing so surface pilots never route downward through rock), and Stratum 4 Abyssal / Magma
  Core (`700..892`, natural sunken basalt lava lakes, obsidian bridges, buried Alloy/Ore seams and sealed Ancient Deep
  Vaults in Fast and Real Depths; cool flooded chambers with Scrap/Circuits and zero lava/Alloy in Real Foothills/Mines).
  The catalog sends the resolved depth line, lighting parameters and biome palettes as `Depth`, and `snapshot.go` sends a per-column `Sky` exposure mask (`'1'`/`'0'` above `Origin.Y`, omitted in Vault Run). `web/depth.ts` draws
  biome-tinted cave backdrop walls, deeper rock tinting, topsoil and ore glints; `web/light_grid.ts`, `web/light_propagate.ts`, `web/light_rays.ts`, `web/light_sources.ts` and `web/cave_lights.ts` compute a `172 × 98` tile-blocked lightmap over world actors (before HUD markers) where depth scales darkness and daylight bounce (softly shaded outdoor overhangs/bridges via wide surface sky reflection, ramping to deep `maxDarkness: 0.95` darkness underground), open roofs/entryways cast vertical daylight and angled sunbeams (`dx = -0.38` / `+0.28`) with air-only bounce propagation and 4-ring solid wall bleed (zero bleed across solid rock walls), local pilots cast DDA ray-marched personal glows (`pilotLight: 6`, plus aimed surface-bouncing cones for Real `Headlamp` and Fast suit visors and `LowLightOptic` night-vision lift), and wall torches, chem flares, lava, fire, Cores, active shots/blasts, shelter lamps and unsealed gates illuminate reachable air while `web/markers.ts` conceals unlit cache pips (unless scanned) and unlit non-Pact non-Core rival callsigns; `web/weather.ts` stops snow below the
  cavern line. stealth.go couples cave darkness to enemy vision: unlit pilots below the cavern line (or under cavern
  roofs) cut enemy sight to 0.52× until illuminated by nearby torches, Cores, burning, or a 1-second muzzle flash, and
  shots, blasts, water and wind can extinguish wall torches. Vault Run has no caves.

## Landmark actions

Hold E or the touch Use button for one second within four tiles of a console with a clear line of sight.
Releasing, moving out of reach, losing sight or changing consoles resets progress. Extraction takes priority.
The first pilot to finish at either console adds two amber to their cargo. The whole room sees the completed
site until the raid ends. Standard extraction, loss and drop rules apply. Completing a Relay station also reveals
hidden maintenance hatches in that district, completing a Mining camp or Machine depot triggers a one-time field
resupply (station_resupply.go: +1 reserve magazine per carried gun up to cap and +35% patch to intact worn armor plates
for the operator and nearby allies, never restoring broken plates), and finishing a landmark via an alternate breach or
collapsed-deck route grants bonus Workshop parts in Real (scrap in Foothills, circuits in Mines+ at mining camp and bunker).

| Landmark | Action | Other route |
|---|---|---|
| Relay station | Activate the transmitter above the road | Drill into the control room below |
| Mining camp | Recover supplies in the hut | Break into the buried store |
| Freight bridge | Open the suspended carriage | Sever both marked cables to drop the deck |
| Machine depot | Disable the generator on the gantry | Cut both supports to bring it down |
| Research bunker | Restore hatch power on the surface | Drill through the roof and override the hatch inside |
| Excavation pit | Reach the drill via the shaft | Dig through the service passage on the right |

stations.go owns holds and shared rewards. station_terrain.go places machinery and resolves structural cuts.
The fallen console is at road level. Loose loot still follows gravity and blast impulses. web/stations.ts
renders machines, marked cuts and the current pilot's server-confirmed action.

## Fast and Real

Fast is the default. The native host lends any weapon family and armor grade for free. Ordinary loot lasts one run. The hourly case is the sole durable Fast loot.
The server awards one XP per find and two per hostile kill even on death or timeout.
Extracting adds one XP plus cargo and contract bonus. Every ten XP grants a level, starting at one. Every five levels add a star count to the callsign.
Real has a persistent Workshop, rank and stash. Death, disconnect and timeout forfeit only the equipment
taken into the raid and any unextracted finds. Banked amber, stored weapons and armor,
contract progress, achievements and Fast XP remain safe. Offline P2P supports both movement rules with local stats only.

Real uses a 1.8 metre pilot scale. Walk at 0.54 tiles/tick, sprint at 0.81 (about 9.7 and 14.6 m/s) with no dash.
Hold RMB to throw up to 24 tiles. The throw follows a gravity arc with a nominal speed of 1.2 tiles per tick.
The first solid surface catches the line. It hangs vertically to the ground or its length limit. Walk within 1.25 tiles
to grab it. Hold S when starting at a lip to lower the line over the edge. W and S climb at 0.15 tiles per tick.
Release to detach. Losing the anchor restores gravity. Falls above 0.84 tiles per tick hurt.

Real always supplies a free Handgun in slot 0. The catalog lists it at ID 340 for rendering and kill reports.
The original 340 IDs stay unchanged. The reserved Handgun slot never holds copies. IDs 341 and 342 are physical Pulse and Lance copies.
The Handgun fires a non-explosive 16-damage projectile every seven ticks with unlimited ammunition and a 44-tile sidearm reach.
Hold Q to excavate within seven tiles independently of the weapon, once per eight ticks. Digging can cause collapse.
The lobby remembers weapon and armor choices separately per mode. Real shows rank, XP and the next unlock. Fast shows mastery XP.

Each Real Frontier district has an eight-tile practice shaft with amber west of the main start.
Nearby starter caches supply grounded Salvage Crates (1 Scrap + 1 Amber, zero free starter weapons) that satisfy the
Salvage contract without handing out guns at spawn. The main road to the exit has a quiet approach with one slow,
short-range scout on the optional Core detour. The first ground Core delays the first Real hunter by four seconds.
Real has one numbered bunker per district pair. The other district gets a lift at tile 160.
Eastern overflow starts have a service lift at tile 471. Hold use to call a lift and wait ten seconds.
Vault Run retains its two edge exits. A two-second hold, last-gate protection and dry recovery pads apply.

### Real survival tiers

The server matches Real pilots to the highest tier allowed by both committed level and active time.
The room retains that tier. Both formats scale rewards and enemies. Frontier adds the full underground routes.

| Tier | Entry | Encounters and loot |
|---|---|---|
| Foothills | Level 1 | Isolated scouts, shallow water, salvage crates + rare Common (up to 3% Rare) field weapons, grade 1 plates and scrap |
| Mines | Level 11 and 15 active minutes | Patrol pairs, deep flooded caverns and submerged rooms. Rare weapon drops bias Uncommon (up to 4% Epic), grade 2–3 armor and circuits |
| Depths | Level 25 and 45 active minutes | Lava core, squads and guardian. Rare weapon drops bias Rare/Epic (up to 5% Legendary), grade 3–5 armor, alloy and sealed Ancient Vaults |

- tiers.go and real_loot.go separate rooms, enforce Real weapon scarcity, and grade fresh drops. Near-spawn starter
  caches become grounded Salvage Crates (`Gear: -1`, `Scrap: 1`, `Amber: 1`), and ~85–98% of ordinary Real Frontier
  surface/ore/base/landmark caches convert into Salvage Crates (2%/3%/4% surface weapon odds, 6%/10%/13% buried/cave,
  14%/18%/22% deep vaults, 34% sealed vaults) while preserving Named Legendaries, Recorders, Armor, Gadgets, and Vault
  Run central weapons. Weapons scale strictly by tier, depth, and family research level (Foothills locks families to
  Lv ≤ 9 with an 8% deep Lv 13 roll and mostly Common up to 2–4% Rare — zero grenades/rockets/lasers/meteors; Mines
  unlocks families up to Lv 21 with Uncommon baseline up to 4–8% Epic; Depths unlocks all 16 families up to 5–15%
  Legendary), while Real armor caches remain under strict tier caps (`rewardGrade`). Redundant surface/underground caches
  and loose ore are thinned across Real Sectors (`sector_pois.go`, `sector_strata.go`, `sector_world.go`) and Fast/Legacy
  Frontier (`world.go`, `world_shapes.go`, `caves.go`, `underground_explore.go`) while preserving Vault Run's central base
  and all starter/landmark/contract routes.
- strata.go builds one to three paired shafts spanning the three underground strata (`floor = roadY + level*170`,
  `Y ~ 388 / 558 / 728`), with torchlit landing ledges, natural organic `#`-rock water/lava basins (no mid-air sky tubs),
  and an upper dry route across each pool. Cut through a shaft floor to descend. The survey map (`web/survey.ts`) shows
  all four vertical strata, depth in meters, explored hazards, Deep Lifts, and return shafts.
  Water slows pilots. Hold up to swim. Nine seconds underwater exhausts breath. Lava and ignition cause ongoing damage.
- traversal.go probes the actual nearby bunker or lift from each spawn. recovery_exit.go checks for dry routes after
  terrain and liquid updates. Vault Run uses shallower pools and keeps the central base.

### Fast case and hourly posting

- postings.go uses UTC server hours and a versioned four-hour rotation. Rewards are one Rare Glass Choir laser,
  three alloy, one Rare vest or 24 amber. Postings carry exact item keys. The lobby resolves those keys against the
  catalog and saved career, shows local hours and sends the selected posting ID on join. Stale joins return to the board.
- The server sends current and next postings on entry and rollover. Match by posting and format. The original hour
  stays with an active room. Each room gets a unique random claim ID and one case, including solo rooms and mixed contracts.
- Two scouts guard a marked pad. The case unlocks 45 seconds into Frontier, scaled down on shorter clocks, or 15 seconds
  into Vault Run. The first live pilot within four tiles and line of sight takes it automatically. Sorted pilot IDs resolve ties.
  Pickup closes admissions. Rivals see a position ping and can steal a dropped case after the loss commits.
- competition.go keeps the case separate from gear and allows extraction with it alone. Floods, ice and collapse
  move it to dry ground. Death and timeout precede extraction. Saving freezes the claim. event_ledger.go commits
  the claim, reward and receipt together. A failed save retries before announcing the winner. An expired case pays nothing.
  Won copies still require both Real rank and research. Offline P2P uses a practice case without a claim or payout.

### Elements

- Fast offers water, ice, fire and wind on Z, X, C and B or touch. Select again or change slots for ordinary fire.
  content/elements.json sets projectile speeds, gravity, cooldowns, source delay, radii, quantities and phase lifetimes.
  Projectiles sweep for collisions. Grounded industrial cisterns, cryo tanks, red fuel drums (with floor oil slicks) and
  pneumatic vent manifolds snap flush onto solid floor (`real_hazards.go`, `strata.go`) and trigger the same reactions
  plus material-matched barrel rupture scrap when hit directly or by blasts. Natural sunken water ponds and lava pits
  replace floating reservoirs.
- matter.go keeps up to 48,000 finite cells indexed in a `32 × 32`-tile spatial bucket map (`nearbyMatter` queries only
  visible buckets in O(visible cells)) and processes up to 1,800 queued cells per update (every second tick in Real),
  with horizontal leveling across flat floors. elements.go sorts up to 64 impacts per tick. Reactions resolve in water, ice, fire and wind order.
  Ice supports pilots until thaw or breakage. Fire melts ice. Water extinguishes flames or forms diggable stone on lava.
  Wind spreads fire across connected fuel, fans burning enemies into an armor-piercing flare burst and stagger,
  drives a hail burst beside wet ice and lifts pilots, enemies and light shots in steam. Enemies also take elemental
  exposure (wet drag, frost chill slowing movement and fire rate with flash-freeze shatter on wet targets, burn and
  armor-piercing lava damage) in both modes, and wet enemies take bonus Static chain-lightning damage.
- Snapshots include sorted nearby material strips and lifetimes. web/materials.ts renders depth-shaded caustic water,
  basalt-crusted incandescent lava, grounded industrial barrels (with ruptured venting cooldown state) and the case marker.
  The HUD prioritizes air and thermal warnings. Local effects never decide support, damage, ownership or payment.

### Real rank and Workshop

- rank.go records active living ticks for movement, firing, throwing, drilling and objective holds. Idle aim, Fast,
  spectating and disconnects earn no Real time. Each expedition counts a landmark once within 16 tiles.
- Earn 5 XP per ordinary hostile up to 100, 20 per elite and 10 per landmark up to 50. PvP awards no XP.
  A new campaign stage and qualifying guardian each add 100 on extraction. Death and timeout keep a quarter of
  combat and discovery XP rounded down. Disconnect earns zero. Rank advances from 1 to 50 via `career_curve.go` (see Milestone 3 below).
- real_rewards.go uses the best matching row below. Only a completed contract earns the second column of XP.
  The first two clears of each stable contract ID in Real pay the full rate. Repeat clears keep all amber, parts and gear.
  The server previews capped XP for the current haul. Only settlement grants rewards.

| Best qualifying result | Exit XP | Contract XP |
|---|---:|---:|
| First two clears, a hunter jam or guardian credit | 20 | 40 |
| Landmark discovery, site or event credit, gallery cache, elite kill, hunter kill or three hostile kills | 10 | 10 |
| Carry a Core | 4 | 4 |
| Other recovery, combat or new stage | 1 | 1 |
| Withdrawal with no field gain | 0 | 0 |

- Withdrawing with only checked-out gear returns surviving copies and counts active time without a win or XP.
  New equipment from world or drop custody, cargo, parts, Cores, combat, discovery or objective credit qualify as field gains.
- research.go publishes 29 stable projects (20 weapon families, 5 armor grades, grappling hook, and 3 active utilities) and 359 recipes. Spend intact Cores once per family, armor grade, hook, or utility.
  Deploying a weapon from Stash, buying, or crafting in the Workshop requires both research and the higher of its family and grade levels (`remapRank`: grade floors 1, 9, 17, 29, 37; Named Legendaries require Rank 40).
  The server freezes these permissions at deployment. **Field-found weapons ("found is found")** are immediately equippable and usable during the raid they are picked up in (`magazine.go`); unresearched finds spawn with scarce field ammo (loaded mag + 1 reserve clip for Common/Uncommon, loaded mag only with 0 reserve for Rare+) and are skipped by Mining Camp / Machine Depot ammo resupply (`station_resupply.go`), banking into Stash on extraction where they stay locked for future deployment/crafting until researched. Unresearched armor (`PackedArmor`) and gadgets remain inert cargo until researched.
- Starter caches supply scrap. Recover circuits in Mines and Depths, and alloy from valuable Depths caches. Components and Cores permit extraction independently and drop on loss after commit.
  Build one physical copy with parts and amber. Eligible Common staples cost double the build amber in the supply shop.
  A recovered copy skips construction. One Core sells for five amber.
- At Rank 13 (remapped from legacy level 4), research a grappling hook for two Cores. Each copy costs two scrap, one circuit and six amber.
  Equipping one replaces the rope with an 88-tile swing and reel. Real walking, digging and fall damage still apply.
  Extraction returns the hook. A failed expedition destroys it. The basic rope and learned projects remain available.
- Separate from the Traversal rope/hook slot, `gadgets.go` and `web/gadgets.ts` add three consumable **Active Utilities** (`G`, touch Gadget button, or gamepad `L3`) — free in Fast and researched/crafted in Real (1 Core each; Medical Injector at Lv 1 / 2 charges / +30 HP refusing at full HP, Survey Pulse at Lv 5 / 3 charges / 6s buried-cache & hatch scan within 60 tiles, Remote Charge at Lv 9 / 2 charges / sticky directional breach charge with `blast: 7`, `structScale: 1.5`). Dropped gadgets preserve remaining charges and obey `transfer.go` custody; pickup requires an empty or 0-charge slot so manual `F` and touch Assist never overwrite a charged gadget; locked dropped gadgets travel inert and bank on extraction; extracting with `>= 1` charge returns the copy replenished to stash while spending the last charge retires it as `"consumed"`.
- `inventory_manage.go`, `web/inventory_manage.ts` and `web/saved_loadouts.ts` add single-item resale (strictly below craft/supply cost, blocking loaners), atomic bulk `"sell dupes"` preserving favorited items and keeping 1 copy of non-favorited items, weapon/armor favorites, and 3 saved Real loadouts (`Type: "loadout"`) that substitute free starters on restore without auto-purchasing.
- `skills.go` and `web/skills.ts` add three **Real-only skill trees** (*Excavator*, *Ranger*, *Enforcer* — 15 nodes × 3 ranks, 24 points across Ranks 3–50, free respec through Rank 15 and 15 Amber thereafter, frozen at deployment and excluded from Fast/P2P; see Milestone 3 below).
- web/workshop.ts shows requirements, sources, owned copies, favorites, resale and a persistent goal. Select a related contract or equip
  an eligible copy for Real. Fast remains independent. web/rank.ts drives XP, unlocks and goal markers.

## Named Sectors, Hardness, Entryways, Surge & Mission Map (Milestone 1)

- **Room compatibility (`modes.go`, `rooms.go`):** Compatibility room keys group by `(Mode, Real, Tier, Posting, SectorID)` so Real Frontier expeditions share one room per chosen Sector. Fast Frontier (`3,840 × 900`), Vault Run (`360 × 170`) and Real Vault Run remain unchanged.
- **7 Named Sectors (`content/sectors.json`, `sectors.go`):** Real Frontier deploys into `4,480 × 1,200` non-repeating 7-zone sandboxes across *Outer Ridge* (Ch 1, Lv 1, Alpine/Ruins), *Frostbite Railworks* (Ch 1, Lv 4, Alpine/Ruins), *Red Mesa Badlands* (Ch 2, Lv 10, Canyon/Ruins), *Sunken Quarry* (Ch 2, Lv 14, Ruins/Alpine), *Fungal Abyss* (Ch 3, Lv 22, Cavern/Ruins), *Cinder Caldera* (Ch 3, Lv 30, Volcanic/Canyon), and *Blackout Citadel* (Ch 4, Lv 40, Ruins/Volcanic). Sector metadata ships in `catalogMessage.Sectors`, active fuzzy population bands (`Quiet` / `Active` / `Contested`) ship in `wireMessage.SectorPop`, and active raids report `SectorID`, `Entryways`, `Surge`, and `DigHint`. Online servers enforce `MinLevel`; Offline P2P unlocks all 7 Sectors for local exploration.
- **4-Stratum Rock Hardness & Vault Alloy (`hardness.go`, `web/vault_texture.ts`, `web/depth.ts`):** Real Frontier uses 4 vertical strata (`0 / 300 / 580 / 880 / 1200` tiles; `262 / 490 / 700 / 900` on legacy `3,840 × 900` worlds): Stratum 1 Surface (H1), Stratum 2 Upper Caves (H2, masonry `'b'` H3), Stratum 3 Deep Caverns (H3, alerts hostiles on Mk I digging), and Stratum 4 Abyssal/Magma Core (H4 basalt) plus `'v'` Ancient Vault Alloy seals (H4 at any depth). Starter Mk I cutters, ordinary shots, borers, diggers, and colossi bounce off H4 basalt and `'v'` seals with a transient `DigHint` cue (`#dig-hint`); only breaching charges, `Landlord`, or `Last Avalanche` break `'v'` seals. `'v'` renders with a seamless riveted armored steel + bronze hazard trim pattern while mapping to solid `'#'` in collision rows.
- **Natural Surface-to-Underground Entryways (`sector_world.go`, `entryways.go`, `sector_strata.go`):** Each Sector carves 3–4 organic entryways (`mine_adit`, `highway_sinkhole`, `canyon_fissure`, `bunker_stairwell`) verified by a non-diggable BFS and standable interior landing ledge chain (`<= 12` vertical tiles apart) down to Stratum 3 (`Y >= 580`), paired with Fallout-style environmental POIs and sparser encounter pacing. `web/survey.ts` + `web/survey_strata.ts` display the active Sector header, dynamic 4-stratum cross-section cuts, natural entryway shafts, and live exit seal states.
- **Staged Rift Surge & 90s Collapse Overtime (`surge.go`, `surge_waves.go`, `web/surge_hud.ts`, `web/gates.ts`, `web/enemy_surge.ts`):** Real non-compact raids escalate across Phase 1 Calm (`> 7:00`), Phase 2 Rift Surge Warning (`7:00 → 2:00`, outer bunkers schedule seals at `5:30` and `3:30` with amber countdown tags `SealSec`, blizzard rolls in, border `sweeper` and `stalker` waves push every 45s — journal bits 15 & 16), and Phase 3 Final Evac & Collapse Overtime (`2:00 → -1:30`, exactly 2 final exits stay open with pulsing mint beacons while others seal, border waves push every 30s, clock displays `OVERTIME MM:SS` without negative values, and exposure chips `4 HP/3s` surface after `0:00` plus `6 HP/3s` underground after `-0:45`). Fast Frontier and Vault Run keep Surge disabled.
- **Interactive Lobby Mission Map (`web/mission_map.ts`, `web/mission_map.css`):** Displayed in Real Frontier (`#sector-map`) and hidden in Fast and Vault Run. Renders all 7 connected Sector nodes with rank locks, magma/guardian pips, fuzzy population bands, material chips, and keyboard-safe focus restoration without allowing deployment into locked Sectors.

## Loot, Expedition Pack, Consumables & Loadout Hub (Milestone 2)

- **Loot Catalog (`content/loot.json`, `loot_catalog.go`):** Embedded in native and WASM builds and shipped via `catalogMessage.Loot`. Defines sector-matched materials (8), secure-eligible schematics/intel (6) + `vault_keycard`, caliber ammo boxes (4), permanent/consumable tools (8: `pack_mk2–4`, `cutter_mk2–3`, `secure_mk2`, `headlamp`, `grapple_winch`), survival consumables (5), and sector relics (14, including apex relics).
- **Permanent Rig vs Lost-on-Death Custody (`pack.go`, `m2_hooks.go`, `custody.go`, `transfer.go`):** Expedition Pack tiers (`Mk I–IV`: `10 / 14 / 17 / 20` slots), Rock Cutter tiers (`Mk I–III`), and Secure Case tiers (`Mk I–II`: `1 / 2` slots) persist across death. Secure Case accepts only whitelisted `schematic`, `intel`, and `keycard` items via a 1.5s (45-tick) interruptible stow channel. Packed weapons, armor, ammo boxes, belt consumables, un-secured loot, and `headlamp` are lost on death and drop inside a corpse `pilot_pack` container gated by commit release.
- **Multi-Item Containers & Atomic `"loot"` Commands (`containers.go`, `container_state.go`, `container_spawn.go`, `container_quota.go`, `container_loot.go`, `commands.go`, `web/loot_containers.ts`):** Real Sectors spawn 12–15 grounded containers (`toolbox`, `armory_case`, `ore_seam`, `server_rack`, `medical_pouch`, `ammo_tin`, and Chapter 2+ keycard-locked `vault_safe`) using explicit per-stratum quotas across Surface POIs (POI-themed kinds), Entryways, Stratum 2, Stratum 3, and Stratum 4 with 28-tile primary spacing (16-tile fallback), 10-tile cache clearance, tighter stack quantities, guaranteed native materials/keycards, and underground guard anchoring on deep containers plus dead-pilot `pilot_pack` drops. Protocol v2 `"loot"` commands (`take`, `swap`, `drop`, `stow`, `equip_pack`, `cancel_stow`) execute atomically server-side within a 6-tile radius with keycard checks and copy-ref custody preservation.
- **Pack Caliber Ammo Boxes & Primary+Backup Slots (`ammo_boxes.go`, `magazine.go`):** Four caliber boxes (`sidearm` 8, `kinetic` 24, `energy` 12, `ordnance` 4) stack up to 2 per pack slot and 20 per stash slot. Reloads drain partial ammo boxes in-pack; partial boxes liquidate on extraction. Real deploy reserves selected belt consumables and up to 4 ammo boxes per caliber (defaulting to 1 matching box when omitted).
- **5 Survival Consumables & Headlamp (`consumables.go`, `consumables_fx.go`, `stealth.go`, `web/cave_lights.ts`, `web/consumables_fx.ts`):** Quick-belt keys `5 / 6 / 7` trigger `medkit` (2.5s stationary/slow channel, +45 HP, cancels on move-sprint/fire/damage/dash), `breaching_charge` (3s sticky fuse, radius 6, breaks H3–4 rock and vault seals, alerts within 32 tiles × biome echo), `chem_flare` (thrown 30s cave light, radius 14), `o2_canister` (full underwater breath restore), and `smoke_dampener` (6s radius-9 cloud scaling hostile sight to 0.35×). Equipped `headlamp` widens cave light to `1.45×` and adds a `N` scan pulse (15s cooldown) that scans buried caches and reveals nearby hatches.
- **Armory Stash Cap & Post-Raid Recovery Tray (`overflow.go`, `overflow_tray.go`, `web/recovery_tray.ts`):** Armory Stash scales `40 / 65 / 95 / 130 / 180` slots by Armory level (Lv 1 = 40). Extracted items exceeding free slots land in `Career.Overflow` (`#recovery-tray`), blocking Real `#drop` until cleared to stash or sold; overflow beyond the tray auto-liquidates to amber.
- **Live Inline Loot Drawer & Paper-Doll Loadout Hub (`web/loot_drawer.ts`, `web/loot_drawer_panes.ts`, `web/loot_drawer_ui.ts`, `web/loadout_ui.ts`, `web/loadout_calc.ts`, `web/stash_browser.ts`, `web/belt_hud.css`):** Live Real raids expose `#belt-hud` (`5/6/7`, optional `N` Scan, `I` Pack) and an inline non-modal `#loot-drawer` (`I` / `F` / `Escape`) showing nearby container, Pack, and Secure Case panes. The Real Loadout tab adds `#paperdoll-rig` (stats, Pack/Cutter/Secure Mk tiers, Headlamp toggle, Belt 5–7 pickers, ammo box steppers) and filterable 8-category `#stash-browser` while preserving legacy `#Gear`/`#slots`/`#Suit`/`#loadout-kits`/`#utility`/`#gadget-slot` controls. Fast and Vault Run keep these panels hidden.

## Progression, Hideout Stations, Mods, Anomalies & Codex (Milestone 3)

- **Rank 1–50 Curve (`career_curve.go`):** Real XP scales strictly across 50 ranks (`R2 = 120`, `R10 = 1,908`, `R24 = 11,036`, `R39 = 34,001`, `R50 = 60,005`, calibrated for ~60–90 hrs at ~800 XP/hr). Legacy grade/project floors remap via `(oldLv - 1) * 4 + 1` (Named Legendaries require Rank 40; Sector gates run Rank 1 / 4 / 10 / 14 / 22 / 30 / 40).
- **24-Mission Progressive Story Chapters (`content/chapters.json`, `chapters.go`):** Four 6-step chapters span Outer Ridge through Blackout Citadel (`loot_weapon`, `collect_amber`, `kill_enemies`, `loot_armor`, `visit_site`, `extract_core`, `extract_sector`, `survive_deep`, `kill_boss`), paying Amber, capped Real XP, and clearance notes on extraction.
- **4 Hideout Stations Lv 1–5 (`content/hideout.json`, `hideout.go`, `hideout_catalog.go`, `web/hideout_ui.ts`):** Mounted inside `#hideout-hub` on the Real Workshop tab alongside legacy `#bench`/`#supplies`. *Research Lab* gates weapon families, Secure Case Mk II, and synthesis while requiring decoded schematics; *Armory* expands Stash `40 / 65 / 95 / 130 / 180` and unlocks Barrel/Mag/Optic/Masterwork mod slots; *Fabrication Bench* crafts permanent Packs (`Mk II–IV`), Cutters (`Mk II–III`), Headlamps, consumables, ammo boxes, and elemental linings; *Survey Command* gates Sectors (`Lv 1` Ch 1, `Lv 2` Ch 2, `Lv 3` Ch 3, `Lv 4` Citadel) and unlocks **2 simultaneous Contracts** (`SecondMission`) at Lv 5.
- **Schematic Decoding (`hideout.go`):** Extracting `schematic_pistol`, `schematic_rifle`, `schematic_energy`, `schematic_ordnance`, `schematic_cutter`, or `encrypted_drive` lets the Research Lab decode it for a permanent **50% Core research discount** (rounded up, min 1) on matching families (`encrypted_drive` applies globally including armor).
- **Per-Copy Weapon Mods & Elemental Armor Linings (`mods.go`, `mods_custody.go`, `mods_effects.go`, `web/mod_bench.ts`):** Physical weapons accept 4 mod slots (*Barrel*: `silencer`, `compensator`, `long_barrel`; *Mag*: `extended_mag`, `fast_draw`, `overcharge_cell`; *Optic*: `thermal_optic`, `low_light_optic`, `focus_emitter`; *Masterwork*: `masterwork_frame`) and armor plates accept elemental linings (`cold`, `toxic`, `thermal`, scaling matching hazard damage to `0.60×`). Mods/linings persist per physical copy UID across checkout, stash, drops, and extraction.
- **15-Node × 24-pt Skill Trees (`skills.go`, `web/skills.ts`):** Expands *Excavator*, *Ranger*, and *Enforcer* to 5 nodes × 3 ranks each, adding *Deep Auger* (`+12%`/rank material yield, `+1` cutter hardness at R3), *Ore Vein* (`+15%`/rank ore value), *Silent Tread* (`-12%`/rank noise), *Rebreather* (`+20%`/rank O2, `-10%`/rank medkit channel), *Recoil Damp* (`-10%`/rank spread), and *Field Medic* (`+15%`/rank heal/revive). Pilots earn `min(24, floor((rank - 1) / 2))` points across Ranks 3–50 with free respec through Rank 15 and 15 Amber thereafter.
- **Hourly Rotating Mutated Anomaly Sectors (`anomalies.go`, `web/mission_map.ts`):** Each UTC hour rolls 1–2 Chapter 3–4 Sectors (`fungal_abyss`, `cinder_caldera`, `blackout_citadel`) with `seismic_overload`, `deep_whiteout`, or `volatile_spores`, applying hazard pressure plus `+40%` container material yield without splitting matchmaking queues.
- **Codex Trophy Room (`chapters.go`, `web/codex.ts`):** Mounted as `#codex-room` inside `#journal-panel`, displaying the 24-Mission Story Tracker, 7-Sector Discovery Matrix, 14-Relic Trophy Gallery, and 8 claimable Codex Milestones (*Trailblazer*, *Cartographer*, *Curator*, *Archivist*, *Apex Collector*, *Cryptographer*, *Deep Survey*, *Citadel Master*).

## PvPvE Persistent Standing, Field Truce, Downed Revive, Outpost Turrets & Bounty Pings (Milestone 4)

- **Persistent Standing (`standing.go`, `m4_hooks.go`, `web/standing_calc.ts`, `web/standing_hud.ts`):** SQLite-persisted on comparable `career.Standing` (`-100..+100`) across 5 tiers — *Trusted* (`>= +40`), *Neutral* (`-19..+39`), *Suspicious* (`-49..-20`), *Renegade* (`-79..-50`), and *Marked Man* (`<= -80`). Real Vault Run (`Compact`) and Fast stay exempt. `#standing-lobby-badge` displays the live tier, scale, and active perks in Real online lobbies and hides in Fast.
- **Economic & World Consequences (`standing.go`, `outpost_turrets.go`, `web/store.ts`, `web/armor.ts`, `web/standing_world.ts`):** Supply shop weapon/armor prices scale by Standing (`-15%` Trusted / `0%` Neutral / `+15%` Suspicious / `+35%` Renegade & Marked Man, integer-rounded identically in Go and TS). Trusted pilots cut Emergency Lift wait times by `3s` (minimum `1s`). Grounded surface `outpost_turret` defenders spawn near safe hubs (`X = 112, 1560, 2920`) in Real Sectors: they hold fire on peaceful pilots, fire on Renegades and Marked Men, and defend Trusted pilots within `44` tiles against live aggressors without provoking or alerting on incoming hits.
- **Self-Defense, Bounties & Anti-Win-Trade (`standing.go`, `real_settlement.go`):** Dealing `> 8` PvP damage opens a `20s` `r.raidM4.aggressors` (20s per-pair countdown expiry map) window inherited by Pact partners. Renegades and Marked Men are free-fire targets (zero penalty). Unprovoked wild kills cost `-12` Standing (including indirect blast, collapse, hail, and fire-barrel burn attribution). Killing a Marked Man grants `+25` Amber (`+40` at `<= -90`) and `+12` Standing; clean extraction grants `+4`. Positive Standing gains cap at `+18`/raid and require `>= 3` active minutes plus activity (`Amber`, `Kills`, `PackLoot`, `Cores`, `BountyAmber`, or `ReparationDone`); disconnects forfeit positive gains while settling penalties.
- **Uncertain First Contact (`contacts.go`, `web/actors.ts`, `web/standing_world.ts`):** Real Sector pilots render with neutral steel-white visors (`#dce8f2`) until a `< 24`-tile `1.5s` (`45`-tick) clear-LOS close scan reveals their Standing tell (`#7ef7b8` / `#dce8f2` / `#ffb84d` / `#ff7242` / `#ff385c`), while incoming gunfire flashes hostile crimson (`#ff385c`) for `15s`.
- **Breakable 3-Pilot Field Truce (`truce.go`, `truce_coop.go`, `web/standing_hud.ts`):** Pressing `T` within `26` tiles sends a `12s` offer (`2s` cooldown); mutual accept (or clicking `.truce-toast button`) merges up to 3 pilots into a cyan (`#52e5ff`) Field Pact with shared Pact signal halos. Friendly fire stays ON: `> 18` dmg in `4s` or a lethal/downing hit shatters the Pact for `-35` Betrayal Standing. Pact partners extracting at the same exit within `30s` (or with a live partner within `20` tiles) earn `+25%` Co-op Extract exit XP and `+10` Standing, and live partners within `48` tiles who dealt damage or gave recent support share Guardian and Elite credit.
- **20s Downed Bleedout & Revive (`downed.go`, `web/standing_hud.ts`, `web/standing_world.ts`):** Active strictly in Real Sectors (`r.Real && !r.Compact && r.SectorID != ""`); Fast and Vault Run retain instant death. Fatal hits drop pilots into `20s` bleedout (`40` execute HP). Holding `E` within `4.5` tiles stabilizes them to `35 HP` in `3s` (`1.5s` consuming a belt Medkit, awarding `+8` Standing once per target when reviving neutral/trusted pilots). Hostile execution or bleedout drops the corpse `"pilot_pack"`.
- **Standing-Tiered Contracts & Fuzzy Bounty Zones (`bounty_contracts.go`, `content/missions.json`, `web/mission_brief.ts`, `web/survey_bounty.ts`):** Appends three Real Frontier contracts (`8: vanguard_escort` at `>= +40`, `9: vanguard_reparation` `+15` Standing redemption with 0 PvP kills at `<= -20`, `10: black_market_heist` `+32 ◆` & `+2` Abyssal Alloy at `<= -50`). Marked Men broadcast delayed `45s` `40`-tile fuzzy crimson Bounty Zones offset `8..16` tiles from exact position across the Survey Map route strip, stratum cross-section, and footer rows.

## Endgame & Living World (M13–M14)

- **Endgame Registry & Comparable State (`content/endgame.json`, `endgame_catalog.go`, `m5_hooks.go`, `research.go`):** Embeds 5 Rift Ranks, 3 three-stage Operations, and 3 rotating Community Projects validated at startup and shipped via `catalogMessage.Endgame` without altering pinned `TestContentParity` tables. Comparable scalar `career` fields (`RiftRank`, `OpID`, `OpStage`, `OpClears`, `OpDoneMask`) preserve `Profile` Go comparability.
- **Deep Frontier — Rift Ranks I–V (`deep_frontier.go`, `deep_frontier_world.go`, `modes.go`, `warden.go`, `surge.go`):** Opens automatically at Rift Rank I for Real pilots at Rank 40, Chapter 4 complete, or `>= 1` Guardian kill (Offline P2P unlocks I–V in local sandbox). Runs 8-minute (`480s`, admit `360s`) high-intensity expeditions on Chapter 3–4 Guardian Sectors (`fungal_abyss`, `cinder_caldera`, `blackout_citadel`) with compressed Surge (`3:00` warning, `1:00` final evac, `60s` overtime), isolated per `roomKey.riftRank` (`1..5`) so standard Sector queues (`0`) never fragment. Cumulative modifiers escalate across I (extra elite patrols, `+20%` yield), II (Warden `+25%` HP, `0.78×` cooldowns, `+16`-tile leash, `+35%` yield), III (two simultaneous distinct environmental modifiers, `+50%` yield, bonus Relic vault), IV (accelerated Surge reinforcement waves and pre-sealed outer surface bunkers preserving `>= 2` open exits, `+65%` yield), and V (Apex Warden Phase 3 below `25%` HP with `2.0×` reactor vent + 2 extra Relic vaults + guaranteed Apex Relic & extra Core drop, `+85%` yield). Solo-completable; defeating *The Warden* and extracting with a Core or Relic at the current highest Rift Rank advances `Career.RiftRank` atomically and replay-safely up to V.
- **Three-Stage Operations (`operations.go`, `operations_world.go`, `workshop.go`):** `op_spore_vault`, `op_cinder_forge`, and `op_blackout_spire` track via `Work: "operation"` across three independently settled solo-completable expeditions: (1) locate the hidden Stratum 2–3 Operation Facility via proximity/LOS or Headlamp/Survey scan, (2) hold `E` for `2s` at its guarded Defense Console to disable defenses, and (3) defeat *The Warden* and extract with a Core, Relic, or Amber haul. Completed stages persist independently on extraction (`OpDone` permits extraction on its own), failed expeditions retry the current stage without resetting prior stages, and replayed receipts cannot double-pay.
- **Server-Wide Community Projects (`community.go`, `community_ledger.go`, `ledger.go`, `expedition.go`, `workshop_store.go`):** SQLite Schema v7 adds `profile_activity`, `community_projects`, `community_contributions`, and `community_claims` (server-only `!js`; omitted in Offline P2P). Each UTC cycle (`72h` default, `RIFT_PROJECT_SECONDS` override) freezes its target at start from the preceding 7 days of active Real profiles (`max(1, activePilots) * basePerPilot`). Committed Real extractions record contributions exactly once per expedition run ID inside `finishRun`, surviving restarts and receipt replays. Completed cycles offer idempotent one-time participation rewards via `Work: "claim_project"`. Expired failed cycles activate strictly temporary `24h` non-destructive consequences (`+10%` Base supply markup, `60s` earlier Surge warning keeping `>= 2` open exits, or mild tremors) and never remove stashed equipment or unlocks.
- **Client Endgame Command UI & HUD (`web/endgame_types.ts`, `web/endgame_lobby.ts`, `web/endgame_community.ts`, `web/endgame_hud.ts`, `web/endgame.css`, `web/rc_wp10_endgame.ts`, `web/survey.ts`):** Real Frontier displays `#endgame-panel` (Rift Rank selector, Operation stage tracker, and Living World Community Project bar/claim/consequence card), hidden in Fast and Vault Run (with Community Projects omitted in P2P). Live raids surface Rift Rank + dual anomaly badges, Operation stage progress, world-space Operation facility markers, Survey Map indicators, and debrief summary rows.

## Movement and combat

Go advances at 30 Hz. `locomotion.go` resolves pilot ground contact across a `±0.45`-tile stance (narrower `±0.35`-tile ceiling probe), stepping cleanly up 1- or 2-tile terrain rises with exact 3-tile headroom and snapping down 1- or 2-tile uneven cave slopes without losing ground support; `web/camera_step.ts` and `web/pilot_rig.ts` smoothly damp grounded micro-step vertical offsets. In Fast, a held grapple attaches to the first solid tile within 88 tiles. The rope limits radial movement
while preserving tangential velocity. Reeling adjusts the constraint. A release keeps momentum,
a jump detaches with upward speed, and drilling out the anchor breaks the line on the next step.
Downward impacts above 2.78 tiles per tick cause damage. The rope can cross terrain without wrapping.
A dash propels a pilot toward the cursor. Destroying a drone or hunter refreshes the dash.

Scout and Vanguard suits differentiate mobility and durability across both modes: Scout reduces enemy sight range to
0.80× while carrying no Core, raises safe fall tolerance 1.2×, speeds up Real upward rope climbs (1.35×), Fast grapple
reeling (1.2×) and Fast dash recharge (2s vs 3s); Vanguard starts with 135 HP and resists knockback (0.65×) at slightly
lower sprint/boost speed (0.90× Real / 0.92× Fast).

Fast Cores grant five temporary amber. Real Cores stay intact, including guardian shares. Both make the pilot glow in violet (with a rival target ping for other players)
and attract a persistent multi-phase Hunter (`pursuit.go`, `hunter_combat.go`, `web/chase.ts`) starting at 80 HP (+25 HP per extra carried Core, +15 HP per prior Hunter kill in the same raid, capped at 160 HP, rendered with a live crimson HP bar). Unlike earlier respawning interceptors, **once a Hunter is destroyed it does not respawn on a timer** (`HunterCleared: true`)—only picking up a *new* Core rearms pursuit (with a 4s Real / 2s Fast grace delay, or immediately escalating an active Hunter's HP/MaxHP if collected mid-chase). Between through-rock dive passes (32 / 40 / 48 damage via `r.inflict` with knockback, keeping remaining HP intact instead of resetting on miss), the Hunter flies into a flank-reposition phase (42 / 36 / 30 ticks) on alternating sides, tracks tightly until the final 9-tick (0.30s) lock window, and fires telegraphed LOS suppressive bolts (14 / 17 / 20 damage, 2 staggered bolts at 2+ Cores; blocked by solid rock, mitigated by Helmet). In Real Sectors, lethal Hunter dives trigger 20s Downed bleedout and the Hunter holds passive orbit while its target is Downed so teammates can revive. Destroying a Hunter refreshes dash, drops 3 amber, counts toward Blackout, and earns Explore-tier Real return XP (+10 exit / +10 contract, plus debrief credit), with kill-perk and combat XP triggers still capped at three Hunter kills per run across multiple Core pickups. Carrying 2+ Cores still pays a Real multi-Core extraction bounty (+6 amber per extra Core and Explore-tier return XP).
In Real Frontier a Core carrier with an active or pending Hunter (`!Jammed && !HunterCleared`) can hold Use for one second at an unused landmark console to jam the hunter for top-tier Full return XP (+20 exit / +40 contract).
The operator keeps all Cores and remains visible to rivals. Nearby allies share site credit only. A new Core restarts pursuit
after four seconds. At a bunker, cancel the hold to dodge or shoot during the hold.
A timely dash avoids the dive. Twelve hostile enemy archetypes (`mite`, `scout`, `leaper`, `walker`, `digger`, `sentry`, `striker`, `sniper`, `turret`, `colossus`, plus tactical support units `shield_carrier` with a `±60°` directional front barrier / 10-tile ally cover / 5s break stagger and `repair_drone` with a `3 HP/s` 22-tile LOS repair beam in `enemy_support.go` and `web/enemy_support.ts`) plus neutral alpine `drifter` NPCs
span tiny swarmers to towering siege mechs with size-scaled hitboxes, knockback mass, and sight/attack ranges from 22 to 64 tiles.
`director.go` enforces Frostline encounter budgets (10 standard, 24 fortified, 96 ordinary active hostiles max per Frontier room with deferred overflow draining as hostiles die) and Real tier gating (Foothills stays beginner-safe; Mines opens `shield_carrier`/`repair_drone`).
`dynamic_events.go` and `web/events_world.ts` trigger up to two distinct seeded Frontier events at 25% and 60% of raid time outside quiet roads (*Crashed Supply Transport*, *Exposed Underground Vault*, *Escaped Elite Machine*), clamped to Real tier ceilings.
`signals.go` and `web/signals.ts` add four quick alliance pings (`Friendly`, `Danger`, `Help`, `Extract` via `H/J/K/L`, touch Ping strip, or gamepad `Create/View + D-Pad`) visible for 3s within 160 tiles with a 2s per-pilot cooldown.
Terrain collision uses scaled body bounds separate from combat radii. Ground units sweep in half-tile steps,
rest on their soles, clear one-tile rises with headroom, and fall when support is removed. Turret bases sit flush
against their mounting tile. Flyers use momentum steering with obstacle whiskers and pack separation; ground units jump small gaps and ledges; shooters
lead moving pilots, broadcast squad alerts, investigate nearby explosions, remember last-known positions, seek cover when
wounded, and fire plasma bolts, long-range sniper rails or lobbed cratering mortars (`Hostile` shots in shots.go).
Direct and splash hits focus hostiles on the latest attacker for six seconds within 200 tiles. Each hit refreshes
the timer. Melee enemies can outrun a walking pilot (scaled to 1.3 tiles/tick in Fast and 0.62 in Real), ranged units return fire beyond normal sight, and colossi
advance into mortar range. Cover still blocks direct fire. Heavy mechanical units carry flat ballistic armor (`colossus` 9, `turret` 6); heavy blasts (`Blast >= 5`), elemental burn/lava/hail, collapse chunks and `Static` lightning bypass or halve this plating. Turrets track threats behind cover and investigate blasts
by turning toward them. The Leviathan retains its home leash and committed attacks. Drifters still flee.
NPCs physically interact with terrain: stomps, landings and thruster wash wake loose snow/sand, colossi fell pine trees and
breach thin barricades, ceiling turrets mount inverted, and ambient drifters locate and scan surface ore/caches.
On the client (web/enemy_rig.ts, web/enemies.ts, web/enemy_heavy.ts, web/enemy_armor.ts), NPCs render on the high-DPI overlay with layered
outlined armor, two-bone IK legs with heel and toe terrain probes, contact shadows, landing compression, weapon recoil, and kinematic digger trails.
Zoned placement (enemy_spawn.go) keeps starting areas clear, scatters wanderers, mite packs and neutral drifters across open
terrain, guards surface loot and buried caches (with diggers), and garrisons bases with coordinated squads, snipers and colossi.
Frontier buries select high-value weapon, armor and ore caches inside rock that must be dug or blasted out.
In Fast, buried armor rolls any slot at Common or Uncommon grade. Base armor caches roll any slot up to Rare.
Pulses drill rock or hit the first target in range.
The first twenty IDs preserve existing pulse gear and saves. IDs 20 through 339 combine sixteen projectile
families, five firing patterns (`Solo` single, `Skipper` +3 bounces with +25% ricochet damage, `Duet` tight twin shots at 0.78× per bolt, `Titan` 1.55× damage / +5 blast / halved clip heavy siege ordnance, and `Carnival` triple fan at 0.68× per bolt) and four perks (`Vampire` +12 HP on kill, `Popcorn` +2 amber on kill, `Comet` recoil jump with +20% shot speed and 1.6× knockback, and `Static` bounded 28-damage chain lightning, 42 against wet enemies). IDs `343–345` (`named_gear.go`) append three source-specific **Named Legendaries** usable at Real Rank 40 without Core research (and immediately when found in Fast): *Last Avalanche* (`343`, The Warden wreckage — triggers overhead avalanche/overhang fracture), *Landlord* (`344`, Frontier `machine_depot` cache — `2×` structural collapse/masonry/gate power), and *Dinner Bell* (`345`, Frontier `research_bunker` cache — every 2 kills within 6s releases 2 homing explosive mechanical chickens). Catalog order is persistent. Append new families without
reordering existing entries. The browser requests the catalog once and snapshots use numeric IDs.
The server rolls twelve distinct families per seed. Common and uncommon appear outside strongholds.
In Fast, guarded caches roll rare and epic variants with a one-in-three chance of one legendary cache per world. Real applies the tier table.
The shop cannot sell the new variants.

Shots sweep in sub-tile steps. Splitting is limited to one generation. Each room caps active shots at 360
and recent blast effects at 100. Explosions excavate, displace pilots and damage opponents. Owners can
ride the knockback. Despawning a pilot removes their active shots. Magazines belong to individual copies.
Field pickups retain remaining ammo from the previous owner. Redeploying from storage replenishes it.

## Guardians (The Warden & Leviathan)

`guardian.go`, `warden.go`, `boss.go`, `boss_rewards.go`, `web/warden.ts` and `web/boss.ts` run regional guardians in Fast and Real Depths (pruned in Real Foothills and Mines across both formats):
- **The Warden (Frostline Frontier):** Heavy industrial walker mech anchored to `machine_depot` (west depot yard in Real Depths outside `quietRoad`, depot roof in Fast). Spawns at 900 HP solo and locks participant scaling once on first hit (+40% / +360 HP per additional live pilot within 80 tiles, capped at 4 pilots = 1,980 HP). Phase 1 patrols with safe thruster recovery over collapsed floors, firing telegraphed 4-round kinetic bursts (exposing `1.5×` leg weak points) and short-range seismic stomps. Below 50% HP, Phase 2 breaches nearby depot masonry, fires 5-shell arcing barrages, and vents its central reactor (`1.75×` weak point). Its wreckage guarantees **Last Avalanche (`343`)**, grade 5 armor, one Core and six amber.
- **Leviathan (Vault Run):** Hovering central-vault guardian (750 HP) telegraphing alternating siege salvos, piercing beam sweeps, and close-range seismic slams (16-tile trigger, 17.5-tile shockwave), firing more often below half health.

Terrain impacts obey normal collapse and final-gate protection. Falling debris, gates and chain kills cannot instantly remove either guardian.
The server credits actual HP removed per deployment. Live pilots with at least 5% of surviving damage split
36 amber (Vault 24) by qualifying damage, rounded individually with a minimum of two. Each gets kill credit,
a dash refresh, one Core and a Rare weapon (Epic at 20%, Legendary at 35%). The leader always gets Legendary gear.
The leader and anyone with at least 40% receive a second Core. Pilot ID breaks ties. Full packs spill the weapon.
An empty armor slot earns a matching grade 3–4 plate at the pilot’s feet (4–5 for the leader).
All rewards require extraction.

## Profile persistence

The native server owns one SQLite ledger. On first startup, migration.go validates and imports legacy
JSON profiles in a transaction, keeping original bytes and the legacy files. Offline play never opens the ledger.
A profile can have one connected session and one active expedition. The hub permits at most one
outstanding storage operation per session. Only the hub mutates simulation state.

- Checkout reserves the Real loadout and creates the expedition atomically before spawning. Fast borrows its loadout. If a session disconnects while checkout is still in flight, the hub abandons and refunds the reservation instead of recording a disconnect loss.
- custody.go tracks individual Real weapons and plates on the server. transfer.go journals each copy's
  source and disposition with the pending result, including broken and replaced armor. Each source can be
  consumed once. A committed drop supplies a new source for its next owner.
- The server journals the terminal result, then commits the receipt and profile changes together.
  A repeat returns the same receipt. An extraction shows as banked only after commit. Pending saves
  block deployment and purchases and retry once per second, including after a disconnect.
- Equipment changes hands only after a loss. The server unlocks those drops for pickup after the
  loss commits. On restart, journaled outcomes settle first for their owners. Interrupted raids
  without an outcome refund only the original Real checkout. Unextracted finds disappear. The lobby
  displays a recovery notice until the next deployment.
  If storage fails before journaling and the host stops, that outcome cannot be recovered.
- Schema 3 (records.go, migration.go) stores contract completions as `{ID, Count}` records keyed by stable mission
  IDs in a fixed 16-entry array, so profiles stay comparable. Startup converts the legacy index bitmask once inside
  the open transaction. Journals carry the mission ID; older journals fall back to the index. The client still
  receives a `Completed` mask projected onto current catalog positions.

- Schema 5 adds prize_claims with unique room and expedition IDs. Journaled rewards survive restarts and rotation changes.
- Schema 6 (`ledger.go`, `rc_hooks.go`, `journal.go`) adds comparable `Profile` fields for Real skill ranks, gadget stash, favorites, 3 saved loadouts, and authoritative Journal records, backfilling `Journal.WeaponsSeen` from owned stash items on v5 → v6 upgrade and journaling per-run discoveries in `outcome.Journal` (committed on extraction/death/timeout across Fast & Real excluding Fast loaners and disconnects; personal records Real-only).
- Schema 4 adds work_orders to SQLite. Legacy profiles read with zero Real progress and keep Fast XP and owned gear.
  The server stores Workshop order IDs, actions and targets atomically with balances, including denied requests.
  Replays return the original decision and current balance. Interrupted checkouts also restore utility copies.
  Legacy pending results already included the Core sale price, so settlement skips the new Core credit.

## Campaign

campaign.go and content/campaign.json define five fixed stages: First Light (find), Dead Air (relay site),
Something Below (authored buried recorder cache in `events.go` with buried-cache fallback), Structural Problems (depot collapse crediting both nearby pilots and distant cutters in `station_terrain.go`) and The Warden (guardian contribution).
The profile stores the committed stage index. A pilot deploys with that stage, and the raid marks it done once the
objective credit exists. Any successful Fast or Real server extraction with the stage done advances it by one.
Loss, disconnect, an unfinished objective or a stale stage changes nothing, and replayed receipts cannot advance it
twice. Several pilots can pursue the same stage. If someone else uses up the target, the stage is unavailable for the
rest of the raid only. Fast loaners preserve the committed stage. A completed stage alone permits extraction.
The lobby shows the next stage or a route requirement. The three middle stages need Frontier, and The Warden
requires Fast or Real Depths. Offline P2P disables the campaign.

## Economy

Contracts reward extraction. objectives.go evaluates every contract and campaign stage from per-pilot credit flags set
once by gameplay events, so duplicate events and repeated frames add nothing. The eight base Frostline contracts plus three Standing-tiered Real Frontier contracts (`8..10`) are:

| Contract | Objective | Fallback |
|---|---|---|
| Salvage | one find | |
| Blackout | three drone or hunter kills | |
| Redline | one core | |
| Dead Frequency | finish the relay station action (`site`) | finds |
| Demolition | be near when the machine depot deck collapses (`collapse`, 48 tiles) | kills |
| Buried Treasure | be within 24 tiles when a buried cache is dug free (`exposed`, checked each second) | finds |
| Bounty | kill, or be within 24 tiles of, the named elite (`bounty`) | kills |
| High Voltage | carry a personal cell token from the excavation pit to the research bunker (`delivery`) | finds |
| Vanguard Escort | two finds at Trusted Standing (`>= +40`, `+24 ◆`, Real Frontier) | |
| Vanguard Reparation | two finds with 0 PvP kills at Suspicious Standing (`<= -20`, `+8 ◆`, `+15` Standing, Real Frontier) | |
| Black Market Heist | one core at Renegade Standing (`<= -50`, `+32 ◆`, `+2` Abyssal Alloy, Real Frontier) | |

The operator and live pilots within 24 tiles of a finished site share credit. Vault Run offers Salvage, Blackout and
Redline. The server maps incompatible requests to the matching backup before play. If a Frontier target is missing
or used up without this pilot, the HUD shows "Backup". The replacement contract owns the target, bonus, repeat rate
and saved completion. A kill backup requires all three Blackout kills. events.go crowns
one non-turret base enemy per Frontier as a named elite with triple health. It is durable like the guardian:
debris, gates and chain kills cannot delete it. Power cell tokens are never consumed and only High Voltage pilots see
the route. A contract bonus alone permits extraction.
Pressing F arms one pickup until released. The eight-slot pack carries weapons and locked armor. Manual pickup selects an eligible weapon.
Holding E within eight tiles of an exit with cargo or gear stops movement for two seconds.
Damage is still possible. Death and timeout take precedence over extraction.

- The shop is lobby only. It deducts banked amber and adds a copy to the stash.
  On Real deployment, one selected non-loaner copy is removed from the profile before the pilot enters play.
  Fast offers Pulse and Lance as free starters. Real offers the Handgun. Suits are free in both modes.
  The earlier unlock mask migrates into single item copies.
- Successful Real extraction stores carried copies, cargo, contract rewards and a mission record in one profile update,
  recording a structured `RunReport` for the lobby debrief (amber, bonus, cores, weapons, armor, kills).
  Both successful and lost Real runs report the first eight broken armor pieces and their damage sources.
  Death or disconnect removes the pack and drops its contents as loot for remaining pilots. World reset clears drops.
  Eliminated pilots record their lost haul and cause of death, then stay in the room in `spectating` state until
  they exit (`Leave`) or the raid timer expires. The server focuses spectator snapshots on the human killer (if alive),
  another live pilot (cycled with `Watch`), or the death site; rooms stay active while live or spectating pilots remain.
  When killed by another pilot, the client replays the last ~3.5 seconds from a bounded 105-frame ring buffer as a
  kill-cam before handing off to live spectating, and displays the casualty debrief upon exiting to the lobby.
  A cookie identifies the local profile. Players can create named passwordless profiles and switch between
  profiles created from the same client IP via `/profiles` (creating a named profile also binds any existing
  IP-less starter profile on the active cookie to that IP so it remains switchable). Clearing cookies loses access to unlinked profiles.
  `/profiles` only accepts `application/json` posts, which blocks simple cross-site form submissions.
  The cookie is `Secure` under TLS, and the host refuses to start with only one of the TLS variables set.
- Real achievements persist across deaths.
  First escape unlocks on one success, Prospector at ten amber and Regular at five escapes.

## Client and verification

The direct GPU-accelerated Canvas2D compositor (`web/compositor.ts`, `alpha: false`, `renderScale = 2` at `1920 × 1080`) composites cached background and terrain layers directly onto `#view` and draws dynamic world actors in-place without cross-API WebGL `CanvasTexture` uploads, over five
photorealistic painted biome parallax vistas (`web/vista.ts`, using `frostline.png` for alpine and `vista_cavern.jpg`,
`vista_canyon.jpg`, `vista_volcanic.jpg`, `vista_ruins.jpg` with instant procedural fallbacks). Surface biome floors
(`world_shapes.go`) and outpost foundations (`world.go:platform`, grounded grapple gantries in `traversal.go`) fuse
continuously into deep bedrock, while surface snow/crust (`materials.go`), flora (`fracture.go`), and surface weather
(`web/effects.ts`, `web/weather.ts`) stay above the cavern line and underground caves expose textured rock walls
(`web/depth.ts`). Prebaked per-biome rock textures and seamless procedural PBR-style material patterns scaled 1:1 to
physical HD pixels (`web/terrain_textures.ts`, `web/biomes.ts`, `web/district.ts`), quadratic organic rock contours
(`web/contours.ts`), world-aligned padded `32 × 32` 2× HD terrain chunk caching with a 56-chunk LRU and staged
`2064 × 1176` terrain backing plane (`web/terrain_cache.ts`, `web/terrain.ts`, `web/compositor.ts`), upgraded
biome flora (`web/forest.ts`) with biome-exact destruction materials (`rock` spires, `scrap` masts, weathered `wood`
pines), realistic grounded weapon silhouettes, tactical cases, salvage chests, faceted ore clusters, Core containment
canisters, industrial stations and poured-concrete bunkers (`web/weapon_silhouettes.ts`, `web/props_draw.ts`,
`web/chase.ts`, `web/stations.ts`, `web/gates.ts`), and HD muzzle-origin decaying plasma/laser beams (`web/beam_fx.ts`,
`web/actors.ts`) preserve the realistic side view. Web Audio starts on deployment.
Snapshots interpolate at display cadence through an adaptive jitter buffer (1.15–3 ticks) across consecutive or skipped frames,
while continuous sub-tile camera framing (156 × 87.75 tiles inside the 172 × 98 snapshot overscan) prevents integer-tile camera lurching.
Effects are bounded to 420 particles and 24 flashes. Pilot hits and kills emit bounded server gore events (`Gore` in
gore.go, tagged with the victim's ID so only that client flashes its hit vignette) rendered in web/gore.ts, web/gibs.ts and web/splatter.ts as arterial blood spray, crimson mist clouds,
kill shockwaves, tumbling pilot gibs (cracked helmets, limbs, bone shards, viscera), a splattered local hit vignette,
and persistent organic terrain bloodstains with oozing wall/ceiling drips and floor puddles (capped at 420 drops,
48 mist puffs, 64 gibs, 560 stains) that clear automatically when their tile is destroyed.
Under sustained load below 50 FPS, the framebuffer steps down from 1920 × 1080 to 1280 × 720 until the next lobby.
web/vite.config.js splits vendor bundles (`qr`) from the application chunk while `scripts/gen-sw.mjs` precaches all output assets.
A transparent native-DPI 2D overlay (`#overlay`, `web/markers.ts` and `web/marker_icons.ts`) renders crisp icon-first
world markers (cores, loot pips, gate beacons, directional edge pointers), pilot callsigns, and proximity-only `[F]` / `[E]`
prompts aligned with camera shake.
The browser test measures `#view` compositor submissions over four seconds of sprinting and firing.
The Go benchmark measures 20 simulated pilots including serialization, excluding sockets and browser rendering.

For public play add authenticated profiles, independent room workers and rate limits.


## Living NPCs, Faction Turf Wars, Forts & Underground Ecosystem

- **Factions, active-bubble ecology & wide territory roaming (`enemy_faction.go`, `enemy_roam.go`, `enemy_variety.go`, `sector_roam.go`):**
  Three mutually hostile surface factions (`factionSyndicate = 1`, `factionRemnant = 2`, `factionReclaimers = 3`), wild subterranean `factionFauna = 4`, passive alpine `factionNeutral = 5` (migrating drifter flocks), and safe-hub `factionHub = 6` (`outpost_turret`) populate all 7 Real Sectors and Fast Frontier (preserving legacy non-sector Real `SectorID == ""` `tuneGuards()` rules). Guardians (`warden`, `leviathan`), Named Elites, Surge waves, `factionNone`, and `factionHub` stay excluded from NPC-vs-NPC combat, and NPC-vs-NPC kills (`source == nil`) drop zero wreck loot to prevent passive farming. Full combat and takeovers run inside the `<= 220`-tile pilot active bubble while far roamers advance at 5 Hz across `60–180`-tile territories (strictly respecting `quietRoad` and `spawnSafeRadius`). Deterministic per-unit `Scale` (re-checked with `fitsEnemy`) and `Variant 0..7` hardware accessories (`web/enemy_variety.ts`) visually diversify squads.
- **Tiered tactical AI & smart movement (`enemy_tactics.go`, `enemy_move.go`, `enemy_ai.go`, `enemy_ground.go`, `enemy_support.go`):**
  Units split into Tier 0 Instinctive (`mite`, `skitter`, `drifter`, `digger`, `leaper`), Tier 1 Squad (`walker`, `scout`, `sentry`, `colossus`, `shield_carrier`, `repair_drone`), and Tier 2 Tactical (`sniper`, `striker`, `sweeper`, `stalker`, `wraith`, Elites). Ground navigation avoids lava/flame hazards (`hazardAhead`), safely drops off ledges up to 10 tiles when landing is clear (`canDropLedge`), and uses 8-ray aerial steering with stuck recovery. Squads crossfire flank opposite allies (`flankSideFor`), snipers patrol perches and relocate after firing (`relocateCool`), searching units extrapolate past `lastSeen` along `lastVel`, and rival factions trade `0.65×`-scaled faction-tagged projectiles (`hitRivalDroneHostile`).
- **4-tier compositional dwellings, forts & dynamic takeovers (`fort_blueprints.go`, `fort_defense.go`, `fort_takeover.go`, `web/forts.ts`):**
  Non-station Sector POIs and Fast Frontier bases generate varied Tier 1 Shacks (`16–24×10–14`), Tier 2 Outposts (`26–36×16–24`), Tier 3 Compounds (`38–50×22–30`), and Tier 4 Fortresses (`54–72×28–38`) across 4 roof silhouettes (flat, pitched, crenellated battlements, watchtower) with progressive Ch 1–4 turret gating (Ch 1 Outposts omit armored turrets). Tier 3–4 outer `'b'` masonry evaluates as Hardness 3 (`fortWallHardness`), while glowing H1 `BreachPts` break to any weapon to permanently disable fort turrets (power junction) or crack the vault roof, and destructible rooftop `AlarmPos` relays summon same-faction patrols within 90 tiles unless shot out first. Roaming rival squads raid neighboring forts; holding an undefended fort for 5 seconds flips `Site.Faction`, reprograms surviving turrets, and adopts the conquering squad.
- **Subterranean ecosystem (`enemy_underground.go`, `enemy_worm.go`, `web/enemy_underground.ts`):**
  `content/enemies.json` and `journal.go` add `skitter` (agile Stratum 2–4 cave packs that flank and flee when wounded and isolated, Ch 1+ & Fast), `wraith` (Predator-style optically cloaked ambushers in Ch 2+ & Fast whose `Cloak` drops on attack windup, hits for 3s, wet/burn/chill, and nearby `ChemFlare`/torchlight, and reveals thermally under `ScanUntil`/`thermal_optic`), and colossal 12-segment `wyrm` Dune worms (Ch 3–4 & Fast) that sense ground vibrations (explosions, digging, unsilenced gunfire, sprinting on rock; quiet walking and `'b'` masonry emit zero vibration), telegraph breaches for 36 ticks, permanently carve 3-tile tunnels through Stratum 2–4 rock including H4 basalt while curving away from `'v'` Vault Alloy, `quietRoad`, spawns, exits, and forts, expose a `1.5×` open-jaw head weak point with single-splash blast deduplication across segments, and drop 6 amber + deep alloy/parts plus `+30` apex XP on pilot kill.

## Collapse and protection

Go tracks support in connected rock around each cut. Ground and buried shelf anchors support rock.
Search stops at 1,200 cells per component. Larger masses remain supported until split further.
Disconnected rock becomes rotating chunks, grouped in batches of 55 cells with 96 active bodies per room.
Sub-tile sweeps resolve scaled crush damage (crediting the pilot who triggered the excavation or collapse) to pilots, drones and hunters, plus secondary craters and one-generation
shattering of heavy rock or concrete slabs on high-speed impact. Durable enemies (Elites and Leviathan) take capped impact damage without instant deletion. Shells of snow and sand use the sediment queue.
Trees sway on the client and break on the server. Shelters fail at blast radius 5 and bases at 9,
or when most of the foundation is gone, ejecting mixed concrete slabs, steel beams, panels, timber and a shockwave.
Client destruction (`debris_material.go`, `web/debris_styles.ts`, `web/destruction.ts`, `web/collapse.ts`) tags blasts
(`Blast.Material`) and ejected chunks with the authoritative destroyed material or entity (`rock`, `snow`, `sand`,
`brick`, `ice`, `wood`, `metal`/`scrap`, `barrel_*`), rendering biome-accurate polygonal chunks, shaped shards,
material-specific cached plume sprites (smoke, dust, fire, snow powder, frost mist, water spray, sand cloud; capped at
150 plumes and 220 shards), mechanical enemy wreckage on every hostile kill, distance-attenuated camera shake and filtered noise rumble.
Crates, loose amber and cores fall, rebound and receive up to 16 local shock impulses per tick.
Extraction gates are heavy physics bodies (600 HP, 20 flat armor) that fall, tilt and rebound when undermined
or blasted, crush targets beneath them, and require sustained heavy explosives to shatter into structural debris.
The final remaining gate in a room holds at 1 HP so pilots are never left without an exit.

The Workshop builds five grades each of helmet, vest and greaves. Go validates owned copies and slots,
then checks out the selected armor and weapon in one profile write. Each armor slot specializes and absorbs matching
damage first with mitigation before overflow falls through remaining plates: Helmet reduces collapse, sniper, hunter
and gate hits by 35% and adds 3–7s of underwater breath; Vest reduces direct combat and blast damage by 35%; Greaves
reduce fall, lava and fire damage by 45% and raise safe fall speed by 30%.
Broken pieces are lost. Remaining pieces drop at their current durability and repair on extraction.

## Offline P2P and phone UI

- Pure-Go `p2pHub` (`p2p_hub.go`, `modes.go`, `profile_types.go`) compiles to WebAssembly (`wasm_js.go` → `sim.wasm`) and runs
  at 30 Hz inside a host Web Worker (`web/sim_worker.ts`), keeping 100% of gameplay simulation in Go.
- P2P rooms cap at 10 pilots (1 host and up to 9 local WebRTC peers with `iceServers: []`).
  Reliable `control` carries the catalog, state transitions and join, shop and watch commands.
  Unreliable `stream` carries movement and `deflate-raw` raid snapshots. The host skips frames
  when the stream buffer exceeds 64 KiB.
- Offline pairing (`web/p2p_signal.ts`, `web/qr.ts`, `web/p2p_ui.ts`) exchanges compressed `RIFT1:` Offer/Answer codes
  via QR display + camera scan or Copy/Share without any signaling server.
- P2P mode disables shop and cross-raid stash/armor progression (loaners and free suits only), records device-local
  stats in `localStorage` (`web/p2p_stats.ts`), and displays an in-UI notice explaining that stats stay local.
- A generated Service Worker (`scripts/gen-sw.mjs` → `web/dist/sw.js`) and `manifest.webmanifest` cache static assets
  and `sim.wasm` for offline PWA launch. Online navigation requests the current page first, falling back to
  the cached entry page offline. Relative asset paths (`./`) and optional `RIFT_TLS_CERT`/`RIFT_TLS_KEY` in
  `main.go` support both static HTTPS hosting and local LAN HTTPS.
- Touch play fills the available viewport. web/viewport.ts follows the pilot within the 172 × 98 snapshot,
  cropping at a uniform scale. Aim uses the translated playfield rectangle. The native overlay draws
  world markers in that same transform and keeps navigation, map and HUD in screen coordinates.
  The active item opens the pack, dash shows its
  cooldown, and fullscreen is optional on supported browsers. Desktop retains its full 16:9 view.

### Shared controls and touch assistance

Desktop and touch share the dark frosted alpine-slate Command Deck (`web/ui_tokens.css`, `web/ui_header.css`, `web/ui_shell.css`, `web/ui_components.css`, `web/deploy.css`), with widescreen multi-column layouts on desktop (2-column Deploy + 7-Sector Mission Map, Pilot Rig + Stash Loadout via `web/loadout_rig.ts`, Master-Detail Workshop via `web/workshop_catalog.ts` and `web/workshop_blueprint.ts`, 3-column Skills, and tabbed Field Codex via `web/journal.ts`), cyan selection highlights, persistent bottom `Drop in` rail, and single-column responsive collapse on mobile.
Touch sends an Assist intent. Go checks the normal pickup radius, solid terrain, armor strength and pack limit
each tick, collecting at most one eligible cache. The first eligible weapon equips when idle. Later finds and finds while firing
keep the current selection. Empty magazines reload as usual. An exhausted weapon switches to the backup on touch.
Drag farther to sprint, tap a pack slot to equip, and hold the contextual Exit control at a gate to extract.
Keyboard players retain manual pickup, selection and extraction.

The floating left stick jumps on an upward flick. After 230 ms held up, Go tries an overhead anchor,
favoring the movement direction. Pulling down from a ledge drops a line in Real. Up and down climb or reel,
neutral holds and lifting the left thumb releases. The right stick aims relative to the pilot and fires outside
a six-pixel dead zone. Direct touches on the world also aim and fire. In Real, the Dig button toggles the
aim control between firing and excavation. It resets on deployment and focus loss. Fast retains its dash button.

### Native Gamepad API (couch play)

Standard-mapped W3C Gamepad controllers (`mapping === "standard"`, auto-detecting PlayStation DualSense vs. Xbox
glyphs from `gamepad.id`) run end-to-end across lobby (`Deploy`, `Loadout`, `Workshop`, `Skills`, `Journal`), `#settings-dialog`, P2P dialog, raids and spectating with zero Go
server changes (`web/gamepad_map.ts`, `web/gamepad_rc.ts`, `web/gamepad_focus.ts`, `web/gamepad_hud.ts`, `web/gamepad_dom.ts`,
`web/gamepad_nav.ts`, `web/gamepad_haptics.ts`, `web/gamepad.ts`). Live controller intents merge non-destructively with
keyboard state in `web/field_input.ts` (`L3` activates Active Utilities with zero Jump/Dash latency while auto-sprint stays on Left Stick > 72%; holding `Create`/`View` + D-Pad emits quick signals while a short `< 240ms` tap toggles mute). `web/settings.ts` persists accessibility & audio preferences (`rift.settings.v1`: SFX/ambient volume, camera shake, reduced flashes, gore level, and `prefers-reduced-motion` defaults) wired into `web/sound.ts`, `web/collapse.ts`, `web/effects.ts` and `web/gore.ts`. `web/journal.ts` renders the Journal tab. Activating a controller suspends `body.touch` (`Assist: false` on join and move)
for full 16:9 HUD, pack visibility, adaptive button prompts and a native-DPI overlay aim reticle; real keyboard, mouse
(>12 px) or touch input exits gamepad mode seamlessly. Spatial D-pad/stick focus navigation preserves focus across
`replaceChildren()` lobby/Workshop rebuilds and steps `<select>` menus inline (`Cross`/`A` edit mode or `L2`/`R2`).
Polling stops when no standard pad is connected or `document.hidden` is true, and disconnect/blur immediately transmits
neutral intents. Supported controllers emit throttled `dual-rumble` haptics on hits, blasts and completions.
