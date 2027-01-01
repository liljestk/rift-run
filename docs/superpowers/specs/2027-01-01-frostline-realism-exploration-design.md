# Rift Run · Frostline — Realism, Playtest Polish & Deep Exploration Design

**Date:** 2027-01-01  
**Status:** Ready for approval (builder check complete)  
**Target Branch:** `main` (post-`ea56ade` Frostline Complete RC)

---

## 1. Intent & Why

Live playtesting of Frostline RC exposed five immediate gameplay/rendering defects alongside a clear creative direction for where Rift Run needs to go next:

1. **Real mode weapon inflation & frustration:** A Real Frontier world currently spawns ~30–40 weapon caches drawn across all 16 families (all Level 2–9 + Core-locked, zero Level 1 weapons), turning Foothills into a field of unusable grey guns. Finding a good weapon should be genuinely **rare**, scaled by **difficulty/tier, depth, and pilot level**, and **"found is found"** — immediately usable during that run, with Workshop research gating *future* buying, crafting, deploying from stash, and full ammo resupply.
2. **Fast basic laser visual defect:** `Pulse`/`Lance` beams draw on the low-res WebGL layer behind the HD overlay pilot, start at the pilot's center instead of the gun muzzle, engulf the pilot in a 47px orange glow, and strobe for 1 un-interpolated tick.
3. **Movement jitter & frame hitches:** Scrolling shifts `f.Origin` by 1 tile almost every server tick, forcing a full synchronous CPU terrain contour + double `Path2D` stroke + 960×540 texture upload up to 30×/sec; camera overscan is only 2 tiles/side (clamping during Fast dashes); and `session.deliver()` drops frames whenever 1 deflated WS frame is still queued.
4. **Unrealistic elemental encasements & flat placeholder props:** Fast mode builds floating brick bathtubs of water/lava 20 tiles in mid-air; world elemental emitters render as floating dark-blue Unicode icon boxes (`≈`, `❄`, `▲`, `»`); pickups, weapons, stations, bunkers, and non-Alpine backdrops read as flat geometric placeholders rather than matching the realistic industrial-alpine standard set by `web/frostline.png`.
5. **Generic explosion/breakage debris:** `Blast` carries no material tag, so snow, basalt, sandstone, concrete, ice, and metal drones all throw identical alpine-grey stone + brown wood splinters, and destroyed enemies produce no mechanical scrap wreckage.
6. **Shallow, rushed exploration:** Frontier is currently `2,560 × 450` (~228 tiles underground, 3 tiny cave worms/district) with a hard 7-minute timer — far too small and rushed for genuine Terraria-style multi-layered underground exploration paired with realistic non-pixel visuals.

---

## 2. Goals, Non-Goals & Anti-Goals

### Goals
- **Scarce, exciting, immediately usable Real field weapons:** Cut world weapon cache density in Real by ~75–80% (converting ordinary spots into grounded salvage/supply crates with Amber & Workshop parts); scale remaining weapon quality by tier, depth, and pilot level; allow **any** field-found weapon to equip and fire in-run with scarce field ammo, while preserving Workshop research + level gates for stash deployment, buying, crafting, and field ammo resupply.
- **Terraria-scale layered Exploration Frontier:** Expand Frontier worlds to **`3,840 × 900`** default (`6 × 640` districts, scaling to `8 × 640 × 900` = `5,120 × 900` for high-pop rooms — **3× deeper** underground and **3× larger** total area, spanning all 5 biomes every run) with 4 distinct vertical strata (Surface, Upper Caves, Deep Caverns, Abyssal Magma Core), subterranean extraction lifts/hatches, and a **25-minute Real Frontier** / **12-minute Fast Frontier** exploration clock (Vault Run stays `360 × 170` / 90s).
- **Realistic non-pixel art direction:** Bring all 5 biomes, terrain materials, water lakes, lava pits, grounded pressurized barrels, weapons, pickups, stations, and bunkers up to a cohesive, grounded, painted/textured 2.5D sci-fi realism matching `web/frostline.png` — zero pixel-art, zero floating sky tubs, zero Unicode boxes, zero generic boxes.
- **Butter-smooth rendering & crisp Fast laser:** World-aligned padded 32×32 terrain chunk caching (~95% less CPU/upload per scroll), wider snapshot overscan (`172 × 98` for 8-tile margin per side), non-stuttering WS frame delivery, and HD muzzle-origin beam rendering with smooth decay.
- **Material-matched destruction:** Every blast, crater, cave-in, barrel rupture, gate collapse, and destroyed enemy throws biome-accurate, material-accurate chunks, shards, smoke, and sparks.

### Non-Goals
- No pixel-art tilesets or retro sprite aesthetics.
- No breaking changes to SQLite schema v6 (`Profile` layout stays identical) or `TestContentParity` pinned catalog entries (`tools[:340]`, `armorShop`, original 12 enemy specs).
- No changes to Vault Run's compact `360 × 170` / 90s arena format.
- No persistent cross-session terrain mutation (worlds remain deterministic per-seed raids).

### Anti-Goals (Failure Conditions)
- **Visual seams or hitches** between cached 32×32 terrain chunks or during high-speed grappling/dashing.
- **Broken surface spawn routes** (`traversal.go` and `TestTierRoutes` 10-start admission invariants MUST remain 100% valid across all tiers and seeds).
- **Unresearched weapon exploit:** Picking up an unresearched weapon in Real must never let a player deploy it from stash, buy/craft it, or infinitely refill its ammo at stations before researching it.
- **Slow generation or tick budget regressions:** Expanding Frontier to `3,840 × 900` must keep Go worldgen fast (<40ms) and simulation tick benchmarks comfortably under 3 ms/tick (snapshot stays bounded).
- **AST / lint ceiling breaches:** Every Go and TS file stays ≤ 300 lines (target ≤ 260), ≤ 160 chars/line, ≤ 60 lines/fn, complexity ≤ 15, nesting ≤ 4, `eslint --max-warnings 0`.

---

## 3. Architectural Approaches Considered

### A. World Expansion Strategy
1. **Option 1 — Keep `district = 640`, raise default to 6 districts (`3,840` wide) and double height to `900` (`spawnY = 214`, giving `686` vertical underground tiles).** *(Recommended & Selected)*
   - *Pros:* Preserves every district-relative X coordinate (`spawnX`, `exitX`, `baseX`, `realLiftX`, landmarks `392..606`) and existing surface route validation (`traversal.go`), guarantees all 5 biomes appear in every Frontier run, triples underground depth for 4 rich Terraria strata, uses only ~3.4 MB per room (6-district), and keeps `snapshot.go` O(view) constant-time.
   - *Tradeoff:* Surface districts stay 640 tiles wide individually (variety comes from crossing 6–8 adjacent biome districts + descending 686 tiles vertically).
2. **Option 2 — Widen `district` from `640` to `1,280` and double `height` to `900`.**
   - *Pros:* Longer horizontal surface treks between landmarks.
   - *Cons:* Rewrites dozens of hardcoded district-offset constants across `world.go`, `landmarks.go`, `approaches.go`, `exits.go`, `foothills.go`, `traversal.go`, and tests; risks destabilizing the 3,000-world route sweep for little exploration gain over 6×640 + deep strata.
3. **Option 3 — Infinite chunk-streamed Terraria world with persistent disk storage.**
   - *Pros:* Unbounded size.
   - *Cons:* Massive rewrite of `World.Rows`, room recycling, extraction matchmaking, and WASM P2P memory limits; out of scope for bounded multiplayer extraction raids.

### B. Realistic Visual Pipeline (Non-Pixel)
1. **Option 1 — Hybrid Painted Vistas (4 generated photorealistic WebP backdrops matching `frostline.png`) + Prebaked Seamless Procedural PBR-Style Material Patterns + High-DPI Layered Vector/Shaded World Props.** *(Recommended & Selected)*
   - *Pros:* Instant cohesion with `frostline.png`; crisp at any DPR (1×–2×) without pixelation; tiny bundle footprint (~1.5–2 MB total for 4 compressed WebP vistas); procedural micro-textured rock/brick/snow/sand patterns adapt dynamically to destruction contours and biome lighting; zero external runtime asset pipelines to break.
   - *Tradeoff:* Handcrafted Canvas2D prop art requires careful shading/highlights (`props_draw.ts`, `weapon_silhouettes.ts`, `materials.ts`) so silhouettes read cleanly at 6px/tile world scale and HD overlay scale.
2. **Option 2 — Full external sprite-sheet atlas for all tiles, weapons, crates, and enemies.**
   - *Cons:* Rigid square tile edges clash with Rift Run's smooth rounded destructible contours (`contours.ts`), bloats PWA Service Worker cache, and creates dozens of static images to maintain.
3. **Option 3 — Pure WebGL custom GLSL fragment shaders for terrain + lighting.**
   - *Cons:* Breaks the Canvas 2D fallback (`compositor.ts`), adds high shader complexity/compatibility risk across integrated GPUs and headless Playwright tests.

### C. Terrain Rendering Performance (Jitter Elimination)
1. **Option 1 — World-aligned padded `32×32` offscreen chunk cache (2-tile overlap border) + expanded terrain layer canvas + smooth WebGL plane translation + widened `172×98` snapshot overscan.** *(Recommended & Selected)*
   - *Pros:* Eliminates 30×/sec full-screen `contours()` + double `Path2D` strokes during scrolling; 2-tile border padding eliminates chunk-seam stroke artifacts; works identically on WebGL2 and Canvas 2D fallback; only dirty 32×32 chunks re-rasterize on blasts/digging.
2. **Option 2 — Dirty-rectangle clipping directly on the single 960×540 terrain canvas.**
   - *Cons:* Still requires shifting/scrolling and re-stroking complex `Path2D` boundaries every 1-tile pan; doesn't eliminate per-tick texture uploads.

---

## 4. Detailed Subsystem Design

### 4.1 Real Weapon Scarcity, "Found Is Found" & Ammo Research Gate (WP1)

#### Rules & Progression Loop
- **Deployment & Workshop (unchanged strict gate):** Deploying a weapon from `Stash`, buying in the Supply shop, or crafting in Workshop continues to require `Career.eligible(weaponKey(id))` (both required pilot level and Core research for that weapon family, or Level 10 for Named Legendaries `343–345`).
- **Field Pickup ("Found Is Found"):**
  - Any physical weapon (`id >= loanerWeapons`) picked up from a world cache or dead pilot drop in Real mode **can be equipped (`1–9`) and fired immediately** during that raid, even if `!p.canUse(weaponKey(id))`.
  - **Field Ammo Limit on Unresearched Finds:**
    - Researched & level-eligible weapon pickup (`p.canUse(weaponKey(id))`): normal full field ammo (`Loaded: clip`, `Reserve: clip * 3`, or `c.Remaining` if dropped by another pilot).
    - Unresearched / above-level weapon pickup (`!p.canUse(weaponKey(id))`): arrives with **scarce field ammo** (`Loaded: clip`, `Reserve: clip` for Common/Uncommon, and `Reserve: 0` for Rare/Epic/Legendary — only the loaded magazine! If picked up from a drop with `c.Remaining`, keeps `c.Remaining`).
    - **Field Resupply Gate (`station_resupply.go`):** Mining Camp / Machine Depot resupply skips adding reserve magazines to any carried weapon where `!p.canUse(weaponKey(id))` (still resupplies researched weapons and patches intact armor).
    - **Extraction & Custody:** Extracting banks all carried weapons via existing `custody.go`/`transfer.go` into `Stash[id]++`. In the lobby, unresearched weapons remain visibly stored in Stash with `"Research required to deploy / craft / resupply"` until unlocked.
  - **Locked Armor (`PackedArmor`):** Unchanged — unresearched armor plates travel inert in pack and bank on extraction. Real armor caches remain under existing strict tier caps (Foothills = Grade 1, Mines = Grade 2–3, Depths = Grade 3–5 via `armorGrade`) so players aren't flooded with inert armor.
  - **`p.Finds` & Salvage invariant:** `p.Finds` continues to track weapon finds (keeping `traversal.go` starter routes, `web/discovery.ts` weapon reveal banner, and `TestLockedHaul` intact); Supply/Salvage Crates (`Gear: -1`) award Amber + Workshop Parts with a dedicated compact salvage pickup toast without falsely triggering weapon banners.

#### Scarcity & Difficulty/Level/Depth Loot Table (`real_loot.go`)
- Runs inside `World.tuneDrops()` for `w.Real`:
  - **Starter cache preserved:** The 1 near-spawn cache per district (`foothills.go`) remains a humble Common starter weapon (`Scrap: 1`, `Amber: 1`) so brand-new Lv 1 pilots and `traversal.go` / `TestTierRoutes` Salvage checks always succeed cleanly.
  - **World cache thinning (scarcity):** Across all remaining non-armor, non-starter, non-named, non-recorder caches in Real Frontier:
    - **Surface / ore / ordinary base / ordinary landmark caches:** **~80% in Foothills, ~75% in Mines, ~70% in Depths** are converted to **Supply / Salvage Crates** (`Gear: -1`), granting bonus Amber (`+1..+4` by tier/depth) and Workshop Parts (`Scrap` in Foothills, `Scrap`/`Circuits` in Mines, `Circuits`/`Alloy` in Depths).
    - **High-value exploration spots** (buried caches, underground cabins, deep cavern vaults, sealed magma chambers, dynamic events) have higher weapon odds (~35–60%), making deep Terraria exploration the true source of exciting weapons.
  - **Grade & Family Pool by Tier + Depth:**
    - **Foothills (Tier 1, Lv 1–2):** Weapon pool biased toward early families (research Level ≤ 4; rare 15% chance of an advanced family). Grades: **85% Common, 12% Uncommon, 3% Rare** (capped at Rare — rare thrilling find with 1 loaded mag!).
    - **Mines (Tier 2, Lv 3–5):** Families up to research Level ≤ 7 (20% chance of higher). Grades: **20% Common, 58% Uncommon, 18% Rare, 4% Epic** (deep cavern vaults guarantee ≥ Uncommon, boost Rare/Epic).
    - **Depths (Tier 3, Lv 6–10):** All 16 families + Named Legendaries in abyssal vaults/landmarks. Grades: **5% Uncommon, 65% Rare, 25% Epic, 5% Legendary** (sealed abyssal magma vaults guarantee ≥ Epic, 15% Legendary).
    - **Pilot-Level Bonus:** Dynamic event crates (`dynamic_events.go`) and Guardian drops (`boss_rewards.go`) add a small upward rarity shift (`+2%` per pilot level above tier floor) computed server-side from the triggering/top pilot's committed `career.level()`.
- **HUD & Lobby Feedback (`web/discovery.ts`, `web/briefing.ts`):**
  - Picking up an unresearched weapon shows `"FIELD FIND · Limited ammo · Research to craft/deploy/resupply"` (instead of `"Cargo only"`), and the hotbar slot remains clickable/selectable with an amber `FIELD` ammo indicator.

---

### 4.2 Terraria-Scale Exploration Frontier & Grounded Natural Hazards (WP2)

#### World Scale & Clocks
- **Frontier Dimensions:**
  - `height = 900` (was `450`), `spawnY = 214`, `roadY = 218` → **`682` tiles of vertical underground depth** (`Y = 218 .. 899`) instead of `232`!
  - `defaultDistricts = 6` (`3,840 × 900` for 1–4 pilots; `6` for 5–8; `8` = `5,120 × 900` for 9–10 pilots). Every single Frontier run spans all 5 distinct biomes (`alpine`, `cavern`, `canyon`, `volcanic`, `ruins`) + 1 extra.
  - Vault Run remains `360 × 170` (`Compact = true`), 90s clock.
- **Exploration Timers (`content/frostline.json` / `formats.go`):**
  - **Real Frontier:** `1500` seconds (**25 minutes**), admit window `1200` seconds (20 minutes).
  - **Fast Frontier:** `720` seconds (**12 minutes**), admit window `540` seconds (9 minutes).
  - **Vault Run (Fast & Real):** `90` seconds, admit window `75` seconds.
  - `RIFT_FRONTIER_SECONDS` override remains supported (valid range `60..3599` seconds) for tests and local tuning.

#### Four Vertical Exploration Strata (`world_shapes.go`, `underground_explore.go`, `caves.go`, `strata.go`)
- **Surface Baseline Pinning (`world_shapes.go`):** All five biome shapers pin surface valley floors to `surfaceBaseline = 450` (preserving every existing surface silhouette, mesa, caldera, viaduct, `biomes_test.go`, and `traversal.go` surface route unchanged) while filling solid bedrock all the way down to `w.H = 900`.
- **Underground Carving Safety:** All underground carving stays strictly below `cavernLine` (`roadY + 44 = 262`) and existing surface valley floors on independent seeded RNG streams (`caveStream`, `strataStream`), keeping all surface routes and `traversal.go` probes 100% intact.
- **Real Tier Gating of Deep Hazards & Rewards:** All 4 physical strata exist in every Frontier world so every player gets the full `3,840 × 900` Terraria exploration space, while Real tier controls hazards and loot ceilings:
  - *Foothills (Tier 1):* Cool flooded caverns & deep stone vaults (Amber, Scrap, rare Uncommon/Rare weapon finds; **no lava or Alloy**).
  - *Mines (Tier 2):* Flooded lakes, submerged rooms, support patrols, **Circuits** caches, rare Epic finds, small steam/heat vents.
  - *Depths (Tier 3) & Fast Frontier:* Full **Magma Core** with natural sunken **lava lakes**, **Alloy** caches, sealed Ancient Deep Vaults (Epic/Legendary + Named Legendaries), and elite/colossus guards.
- **Mineral / Alloy Seams:** Represented as buried Supply/Mineral Caches (`Cache{Gear: -1, Amber: 4..8, Parts: {Circuits/Alloy}}`) ringed by glowing wall `Ore` nuggets — zero new `World`/snapshot pickup array required.
- **Integrated `strata.go` Galleries:** Existing Real paired shaft galleries scale vertically across the 3 underground strata (`floor = roadY + level*170`, landing at `Y ~ 388`, `558`, `728`) with 15-tile climbable ledges, linking Surface → Upper Caves → Deep Caverns → Magma Core while preserving `p.Explored` (`uint32` bitmask, `8 × 3 = 24 bits`).

| Stratum | Depth Band (`Y`) | Generation & Features |
|---|---|---|
| **1. Surface & Valleys** | `0 .. 262` (valleys to `392`) | Existing biome-sculpted ridges/mesas/calderas/viaducts (pinned to `surfaceBaseline = 450`), shelters, bases, landmarks, surface bunkers/lifts, **natural terrain-embedded water ponds** (alpine/ruins) and **natural lava fissures** (volcanic in Fast/Depths). **Fast sky-floating brick tubs deleted.** |
| **2. Upper Caves** | `262 .. 490` | 6 winding interconnected worm tunnels per district, natural springs/water pools carved organically into stone hollows (no uniform brick U-boxes), buried ore veins, timber-framed underground mine cabins (2 per district) with torches & salvage crates, tier-1 gallery linked into the cave network. |
| **3. Deep Caverns** | `490 .. 700` | Grand vaulted cavern halls (`rx = 22..38, ry = 10..18`) with hanging rock stalactites, natural pillars, subterranean lakes with hidden air-pocket treasure alcoves, glowing mineral veins, subterranean enemy packs (`digger`, `mite`, `sentry`, `shield_carrier` in Mines+), and **Deep Emergency Lifts** (1 per 2 districts at `Y ~ 560..600`). |
| **4. Abyssal / Magma Core** | `700 .. 892` | Deep basalt cavern network with natural sunken **lava lakes & magma pits** (Fast & Real Depths; flooded dark basalt pools in Foothills/Mines), obsidian/stone land bridges, thermal steam vents, buried Alloy/Circuits mineral caches + Ore clusters, and sealed **Ancient Deep Vaults** (rare weapon caches, Cores, Alloy). |

#### Deep Underground Extraction Exits (`exits.go`, `bunkers.go`, `underground_explore.go`)
- Place **Deep Emergency Lifts** (`Kind: emergencyLift`, `Wait: inactive`, 10s callable wait + patrol alert, consistent in both Fast and Real) inside carved fortified underground lift stations (`1 per 2 districts`, `Y ~ 560..600`), added in `geology()` **after `pairBunkers()`** so `bunkers.go` never wipes them.
- Assign deterministic non-colliding IDs (`100 + districtIndex`, well clear of `recovery_exit.go`'s `3*len(Chart)+1`), stored in `w.exits` (keeping `len(w.Gates)` unchanged for `TestTierAdmission`).
- Make `exits.go:nearest(p Point)` **stratum-aware**: weight vertical delta heavily (`dy * 2.5`) and prefer same-stratum exits (`Y < 380` vs `Y >= 380`) so surface pilots are never pointed straight down into 350 tiles of solid rock while deep explorers smoothly route to their nearest Deep Lift.

#### Realistic Water, Fire & Grounded Elemental Hazards (`strata.go`, `real_hazards.go`, `matter.go`)
- **Zero floating sky tubs:** Delete `strata.go`'s mid-air `roadY-20` basins completely. In Fast Frontier, place natural sunken ground-level **water ponds** and **volcanic lava pits** carved into the road's flanking terrain hollows (with dry rock causeway bridges/arches over them, never blocking `validRoutes`).
- **Natural Organic Basins (`naturalBasin`):** Carve irregular rounded rock depressions for water lakes and lava pits (using `#` natural rock walls/floors instead of artificial `'b'` brick boxes, reserving `'b'` only for man-made bunkers, cabins, and sealed vaults).
- **Grounded Industrial Emitters (`real_hazards.go` + `strata.go`):**
  - Every `emitter` (`water`, `frost`, `flame`, `gust`) scans down to rest **flush on solid ground** (`Y = floorY - 0.5`, sitting physically on the surface — never floating 2 tiles in mid-air!) and records its `Kind` cleanly (barrels/cisterns/cryo-tanks/vent manifolds).
  - Fuel strips (`w.fuel`) lie directly on the floor surface adjacent to red fuel barrels (`flame`) as visible dark oil slicks.
- **Fluid Scale & Spatial Index (`matter.go`):**
  - Raise `maxVolume` from `16,000` → **`48,000`** (capping worldgen natural basins to `≤ 2,400` cells/district = `≤ 19,200` at 8 districts, preserving `> 28,000` cells of permanent headroom for Fast `Z/X/C/B` and shootable barrels!).
  - Maintain a **`32×32`-tile spatial bucket index** (`buckets map[cell]map[cell]struct{}`) inside `World.change()` and `basin()` so `nearbyMatter(x, y)` runs in **O(visible cells)** instead of scanning all 48,000 cells linearly, keeping `BenchmarkElements` well under `3 ms/tick`.
  - Improve `World.flow()` so water and lava spread sideways across flat floors when supported rather than stacking in unnatural vertical columns, while respecting the `maxActive = 1800` per-tick cap.
- **Deep Survey Map (`web/survey.ts`):**
  - Upgrade `depthChart` on `M` to render all 4 vertical strata bands (Surface / Upper Caves / Deep Caverns / Magma Core), current depth in meters, explored strata & hazards, and directional distance to the nearest exit (whether Surface Bunker/Lift or Deep Underground Lift!).

---

### 4.3 Zero-Jitter Frame Pacing, Chunked Terrain Cache & Fast Basic Laser HD Render (WP3)

#### Terrain Chunk Cache (`web/terrain_cache.ts`, `web/terrain.ts`, `web/scene.ts`)
- **Architecture:**
  - World terrain is tiled into **`32 × 32`-tile world-space chunks** (`192 × 192` px at `scale = 6`).
  - Each cached chunk stores `{ canvas, hash, biome, seed, lastUsed }` inside an LRU cache capped at `56` chunks (~8 MB).
  - **2-Tile Overlap Border Padding:** When rasterizing chunk `(cx, cy)`, assemble a `36 × 36` tile slice (`cx*32 - 2 .. cx*32 + 34`) from the current frame's `Materials`/`Rows`, run `backdrop`, `interiors`, `contours`, biome rock pattern fill (world-aligned `DOMMatrix`), `materials`, `strata`, double rock outline/rim stroke, and `relief` snow ledges, then clip/transfer only the inner `32 × 32` region. **Result: zero contour seams, zero rim breaks, zero double-strokes at chunk borders.**
  - **Chunk Content Hashing:** Compute fast FNV-1a hash over the chunk's `36 × 36` `Materials` bytes + visible `Sites`/`Ore` signature inside the chunk. On scroll, unchanged chunks are **100% cache hits** (zero `contours()`, zero `Path2D` strokes!). Only chunks modified by explosions/digging re-rasterize.
  - **Oversized Terrain Staging Plane:** Size `terrain.ctx` to `176 × 104` tiles (`1056 × 624` px) snapped to 8-tile increments (`stageX, stageY`). While `eye` stays within that 8-tile buffer and no visible chunk dirties, **zero `terrain.ctx` blits and zero WebGL `texImage2D` uploads happen** — only `terrain.plane.position` updates smoothly in WebGL!

#### Overscan & Network Smoothing (`snapshot.go`, `web/art.ts`, `web/motion.ts`, `main.go`)
- Increase `viewWidth = 172`, `viewHeight = 98` (matching `web/constants.ts`: `viewTilesW = 172, viewTilesH = 98`), giving **8 tiles of overscan margin on every side** of the `156 × 87.75` camera (`smoothEye` never clamp-snaps during max-speed Fast dashes/grapples!).
- Update `session.deliver()` in `main.go`: drop replaceable `"raid"` frames only when `len(s.updates) >= 2` (instead of `> 0`), preventing 1-frame deflate pipeline overlap from dropping frames and inducing 66ms hitches.

#### Fast Basic Laser (`Pulse` / `Lance` / `Flare` / `Nova`) HD Muzzle Render (`web/beam_fx.ts`, `web/actors.ts`, `web/scene.ts`, `web/effects.ts`, `web/projectiles.ts`)
- **Remove** the pelvis-origin `p.Beam` drawing loop and 47px orange fireball from `web/scene.ts`.
- **Add `web/beam_fx.ts`** rendered inside `drawPilotsOverlay` on the crisp native-DPI `#overlay` canvas:
  - Computes exact **world muzzle position** from `PilotPose` (`p.X + (pose.frontHand.x + cos(aim)*6.2)*facing/scale`, `p.Y + (pose.frontHand.y + sin(aim)*6.2)/scale`).
  - Records a short decaying beam trace (`120ms` lifetime for Pulse/Flare, `165ms` for Lance/Nova) whenever a pilot's `p.Beam` fires, so beams fade smoothly with zero 1-tick strobe flicker!
  - Draws a 3-layer realistic energy beam: soft additive tool-colored plasma aura (width tapers with decay), vivid saturated mid-core, and crisp white-hot inner filament — plus a compact **muzzle lens flare at the barrel tip** (colored to match the weapon, ~16px instead of a 47px orange body blob!) and clean localized scorch/spark impact ring (`web/effects.ts` flash radius scaled to tool `Blast` / damage: ~32px crisp cyan/white plasma flare for basic Pulse instead of a 108px orange bomb ring!).
  - Fix `web/projectiles.ts` `"laser"` (`Glass Choir`) so `Age <= 1` shots clip their visual trail length to actual distance traveled (no tail sticking out behind the pilot).

---

### 4.4 Material-Matched Explosion & Breakage Debris (WP4)

#### Authoritative Material Tagging (`shots.go`, `debris_material.go`, `blasts.go`, `fracture.go`, `enemies.go`, `gates.go`)
- Extend `Blast` in `shots.go`:
  ```go
  type Blast struct {
      Point
      Radius, ID, Age int
      Material        string `json:",omitempty"`
  }
  ```
- **Material detection in `craterScaled` (`blasts.go` + `debris_material.go`):**
  - Tally destroyed cells by type: `rock ('#')`, `snow ('s')`, `sand ('a')`, `brick ('b')`, `ice (frost phase)`.
  - Determine dominant material (`dominantMaterial`) and pass it to the `Blast` AND to `ejectMaterial(at, radius, mat, owner)` so ejected `Chunk` bodies match what actually shattered (`"rock"`, `"snow"`, `"sand"`, `"brick"`, `"ice"`). Also eject brick/masonry chunks when `'b'` is blasted even if zero `'#'` cells were hit!
- **Entity & Prop Destruction Material Tags:**
  - **Trees (`fracture.go:breakTrees`):** Emit `"wood"` chunks + small `"wood"` burst (`Material: "wood"`).
  - **Shelters & Bases (`fracture.go:collapseSite`):** Shelters emit `"wood"` / `"brick"` / `"panel"` blast; fortified bases emit `"brick"` / `"metal"` (`slab`, `beam`, `panel`).
  - **Enemies (`enemies.go:onEnemyDestroyed`):** Emit a `"metal"` `Blast` (radius `2..6` scaled by enemy `Scale`) and spawn `2..6` tumbling `"scrap"` / `"panel"` mechanical chunks (so drones, turrets, sentries, colossi, and guardians burst into real flying steel hull plating, sparks, and oily black smoke!).
  - **Extraction Gates (`gates.go:destroyGate`):** Tag gate destruction blast as `"metal"` (ejecting `beam`, `panel`, `slab`, `scrap`).
  - **Elemental Barrels (`elements.go` / `reactions.go`):** Triggering a grounded barrel emits `"barrel_water"`, `"barrel_frost"`, `"barrel_fire"`, or `"barrel_gust"` blast + 2–3 ruptured `"scrap"` metal drum pieces!

#### Client Biome-Aware & Material-Exact Rendering (`web/debris_styles.ts`, `web/destruction.ts`, `web/collapse.ts`)
- **`web/debris_styles.ts`:** Resolves material + biome (`biomes[biomeAt(f, x)]`) into exact shard colors, plume type (`smoke`, `dust`, `snow_mist`, `fire`, `frost_mist`, `water_spray`), shard shapes (angular rock, soft clod, splinter, crystal, metal shard), and spark fraction:
  - `"rock"` → exact biome rock dark/mid/lit tones + mineral dust (volcanic rock adds ember sparks; alpine/canyon/cavern/ruins rock has **zero brown wood**!).
  - `"snow"` → biome snow cap tones + billowy white powder puff, zero sparks/wood.
  - `"sand"` → biome sand tones + sandy ochre dust cloud, zero wood.
  - `"brick"` → biome masonry grey/terracotta tones + concrete chunks + grey dust.
  - `"wood"` → bark & warm split timber splinters + sawdust puff.
  - `"ice"` → cyan/white translucent crystal shards + cold frost mist.
  - `"metal"` / `"scrap"` → dark gunmetal/charcoal armor shards + bright welding sparks + oily dark smoke.
  - `"barrel_*"` → ruptured steel shards + matching water droplets / cryo mist / fuel fireball / compressed air shock ring.
- **`web/collapse.ts`:** Upgrade `rockPoly` to tint from `biomes[biomeAt(f, b.X)]` instead of hardcoded alpine blue-grey, and add dedicated realistic shapes for `"snow"`, `"sand"`, `"brick"`, `"ice"`, and `"scrap"` (jagged riveted hull plates with charred edges).
- **`web/effects.ts`:** Beam drill impact particles sample the impacted tile's actual material (`f.Materials[row][col]`) + biome palette instead of hardcoded white/black squares!

---

### 4.5 Realistic Non-Pixel Environment Visuals (WP5)

1. **Four Cohesive Photorealistic Painted Biome Vistas (`web/vista.ts`):**
   - Generate 4 high-resolution painted atmospheric backdrops matching `web/frostline.png`'s grounded cinematic realism (no cartoon flat polygons, no pixel art) and save as compressed `.webp` assets (~250–450 KB each, 1280×720):
     - `web/vista_cavern.webp` — vast damp misty limestone & luminescent mineral cavern with suspended industrial steel walkways.
     - `web/vista_canyon.webp` — moody golden-hour red sandstone canyon mesas with weathered mining cranes and dust haze.
     - `web/vista_volcanic.webp` — dark volcanic basalt caldera with distant glowing magma channels, ash clouds, and dark geothermal refinery silhouettes.
     - `web/vista_ruins.webp` — rain-slicked misty mountain concrete viaducts, collapsed arched bridges, and weathered radar towers.
   - `web/vista.ts` loads all 5 images cleanly with instant procedural fallback while downloading and zero terrain-repaint thrash.
2. **Prebaked Seamless PBR-Style Material Textures (`web/terrain_textures.ts` + `web/district.ts`):**
   - Replace flat single-color `fillRect` strips for `'b'`, `'s'`, `'a'` with prebaked seamless 256×256 procedural `CanvasPattern`s per biome:
     - `'b'` (Concrete/Masonry): staggered weathered stone/concrete blocks, recessed dark mortar joints, micro-pitting noise, top edge bevel highlight.
     - `'s'` (Snow/Moss/Ash Cap): organic wind-sculpted surface grain, cool subsurface shadow gradient where cap meets rock, specular top edge.
     - `'a'` (Sand/Gravel): stratified sedimentary grain and pebble variation.
   - Upgrade shelter & vault interiors (`web/district.ts`) with weathered corrugated steel wall plating, structural concrete columns, realistic caged tungsten wall lamps with soft radial falloff, conduit pipes, and grounded floor slabs.
3. **Realistic Water Lakes, Lava Pits & Grounded Barrels (`web/materials.ts`):**
   - **Water:** Depth-darkened translucent blue body, animated refracted caustic bands, bright meniscus surface shimmer, and shoreline mist/foam ticks.
   - **Lava:** Incandescent orange-gold molten core with drifting dark cooling basalt crust plates, glowing cracks, and slow rising heat embers.
   - **Grounded Industrial Hazards (replacing blue Unicode boxes):**
     - `water` → riveted galvanized steel **Water Cistern / Coolant Drum** on floor brackets with glass level-gauge showing blue liquid and brass valve.
     - `frost` → brushed-steel **Cryo-Nitrogen Tank** with frost rime, ice-blue pressure band, dial gauge, and drifting cold vapor.
     - `flame` → corrugated red **Industrial Fuel Barrel** with stenciled hazard band, steel ribs, cap, and dark glossy **oil slick** rendered along adjacent `fuel` tiles.
     - `gust` → heavy bolted **Compressed-Air Vent Manifold** with ribbed steel intake housing and spinning metallic fan blades.
     - Cooldown state (`source.Wait > 0`) renders the barrel visibly ruptured/dented and venting thin smoke/steam instead of a grey rectangle.
4. **Upgraded Biome Flora (`web/forest.ts`):**
   - Upgrade cavern fungi, canyon cacti, volcanic spires, and ruins steel masts with multi-layered directional lighting, organic bark/stone/metal shading, and grounded base shadows matching `alpineTree`.

---

### 4.6 Realistic Grounded Pickups, Weapons, Stations & Bunkers (WP6)

1. **Grounded Weapon Silhouettes & Loot Props (`web/props_draw.ts`, `web/weapon_silhouettes.ts`, `web/chase.ts`):**
   - Every pickup rests flush on terrain with an ambient contact shadow:
     - **Weapons:** Open padded tactical gun case with metallic latches, subtle rarity LED bar, and a **recognizably detailed weapon silhouette** drawn per `tool.Kind` (tactical sidearm, pulse carbine, scoped laser rifle, shoulder-fired rocket launcher, compound rail-bow, drum-fed grenade launcher, heavy shotgun, siege mortar cannon, rotary borer drill, disc launcher, plasma rifle, bio-launcher).
     - **Armor:** Grounded rugged gear crate displaying realistic ballistic helmet, ceramic-plate vest, or armored greaves with straps & highlights.
     - **Salvage / Supply Crates (`Gear: -1`):** Weathered steel field footlocker with corner brackets, latches, and visible amber shards / circuit modules / scrap plates.
     - **Amber Ore (`drawOreCluster`):** Faceted natural amber crystal cluster rooted in dark host rock with internal warm glow & specular facets (hooked cleanly via `web/rc_hooks.ts` so `web/actors.ts` stays owned by WP3).
     - **Cores:** Grounded heavy titanium-ribbed **Containment Core Canister** with armored endcaps and a glowing violet plasma sphere inside a clear glass core tube (replacing the bare floating diamond).
     - **Dropped Packs & Gadgets:** Tactical field rucksack with buckles & straps; medical injector kit / survey scanner / satchel charge silhouettes.
2. **Realistic Landmark Machinery & Extraction Bunkers (`web/stations.ts`, `web/gates.ts`):**
   - `web/stations.ts`: Detailed steel lattice comms tower & parabolic dish (`relay_station`), corrugated shipping container with steel corner castings (`freight_bridge` / `mining_camp`), industrial generator housing with multi-blade rotor & exhaust stack (`machine_depot`), hydraulic mining bore rig (`excavation_pit`), and weathered steel field terminals with recessed glowing glass CRT monitors & floor cables.
   - `web/gates.ts`: Weathered poured-concrete extraction bunker facade with beveled steel blast doors, painted yellow-black hazard chevrons, recessed warm/mint overhead work lights, hydraulic struts, and steel rubble footings.
3. **Comprehensive E2E Verification (`tests/realism_exploration.spec.js`):**
   - Verifies expanded `3,840 × 900` exploration world, Real weapon scarcity + immediate in-run usability + limited unresearched field ammo + preserved Workshop/stash lock, grounded barrel rupture + material debris, zero sky tubs, HD Fast laser beam rendering, and frame pacing smoothness during high-speed sprinting/dashing.

---

## 5. Parallel Swarm Execution Plan (File Ownership Map)

To enable conflict-free parallel implementation across 6 isolated worktree subagents (`Workspace: "share"`), work runs in 3 waves:

- **Wave 0 (Sequential Spine — main coordinator):**
  - `shots.go` (`Blast.Material`), `world.go` (`height = 900`, `defaultDistricts = 6`), `world_shapes.go` (pin surface valley shapers to `surfaceBaseline = 450` while filling solid bedrock to `w.H = 900`), `content/frostline.json` + `formats.go` + `modes.go` (25m Real Frontier / 12m Fast Frontier), `content/caves.json` (expanded strata cave config), `rc_hooks.go` + `web/rc_hooks.ts` (additive hook slots for `drawOreCluster`, `realLootTune`, `blastMaterial`, `enemyWreck`, `undergroundExplore`), update baseline clock/size tests (`formats_test.go`, `matchmaking_test.go`).
  - Generate & compress the 4 photorealistic biome vistas (`web/vista_cavern.webp`, `web/vista_canyon.webp`, `web/vista_volcanic.webp`, `web/vista_ruins.webp`) via `image-generator` so WP5 and Playwright have real assets ready immediately.
- **Wave 1 (6 Disjoint Parallel Subagents):**
  - **WP1 (Real Scarcity & Field-Usable Weapons):** `real_loot.go`, `real_loot_test.go`, `magazine.go`, `tiers.go`, `station_resupply.go`, `foothills.go`, `inventory.go`, `web/discovery.ts`, `web/briefing.ts`, `rank_test.go`, `tiers_test.go`.
  - **WP2 (Terraria Strata, Deep Lifts, Grounded Hazards & Fluid Spatial Index):** `underground_explore.go`, `underground_explore_test.go`, `strata.go`, `caves.go`, `real_hazards.go`, `matter.go`, `elements.go`, `exits.go`, `stability_core_test.go`, `real_hazards_test.go`, `caves_test.go`, `web/survey.ts`.
  - **WP3 (Zero-Jitter Chunk Cache, Overscan, WS Delivery & HD Fast Laser):** `web/terrain_cache.ts`, `web/beam_fx.ts`, `web/terrain.ts`, `web/scene.ts`, `web/motion.ts`, `web/actors.ts`, `web/effects.ts`, `web/art.ts`, `web/constants.ts`, `snapshot.go`, `main.go`, `snapshot_test.go`, `web/motion_cache.test.mjs`.
  - **WP4 (Material-Matched Explosion & Breakage Debris):** `debris_material.go`, `debris_material_test.go`, `blasts.go`, `fracture.go`, `physics.go`, `enemies.go`, `gates.go`, `web/debris_styles.ts`, `web/destruction.ts`, `web/collapse.ts`.
  - **WP5 (Realistic Painted Vistas, PBR-Style Terrain Textures & Grounded Barrels/Fluids):** `web/vista.ts`, `web/terrain_textures.ts`, `web/district.ts`, `web/materials.ts`, `web/forest.ts`.
  - **WP6 (Realistic Pickups, Weapon Silhouettes, Landmarks, Bunkers & E2E):** `web/props_draw.ts`, `web/weapon_silhouettes.ts`, `web/chase.ts`, `web/stations.ts`, `web/gates.ts`, `web/projectiles.ts`, `tests/realism_exploration.spec.js`.
- **Wave 2 (Integration, Whole-Branch Review & Live Restart):**
  - Merge WP1–WP6 sequentially into `main`, wire any cross-WP hook registrations, update `DESIGN.md`, run `gofmt -w .`, Prettier, full `npm run check`, `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$'` (3,000-world route verification!), Go benchmarks, whole-branch review subagent, and rebuild/restart local `rift.exe` on `127.0.0.1:8080`.

---

## 6. Verification & Acceptance Criteria

1. **`npm run check`:** 100% green (`build:wasm`, `tsc --noEmit`, `vite build`, `gen-sw.mjs`, `eslint --max-warnings 0`, Node unit tests, `go vet .`, full `go test .`, `TestStructure`, `TestContentParity`, all Playwright E2E specs including new `tests/realism_exploration.spec.js`).
2. **Route & Worldgen Reliability:** `RIFT_MAP_SWEEP=1 go test -run '^TestTierRoutes$'` passes across all 3 tiers and sizes (including expanded `3,840×900` and `5,120×900` worlds).
3. **Performance Budget:** `BenchmarkFrontier` & `BenchmarkElements` stay under `3 ms/tick`; browser movement/sprinting benchmark shows zero terrain contour-repaint stalls during scrolling.
4. **Observable Playtest Criteria:**
   - Real Foothills spawns mostly grounded salvage/parts crates and only rare weapon caches; picking up an unresearched gun lets you equip and fire its limited field ammo right away, refuses station ammo resupply, banks safely on extraction, and locks stash deployment until researched.
   - Fast `Pulse`/`Lance` laser fires smoothly from the rendered gun barrel on the HD overlay with plasma glow and zero orange crotch fireball.
   - Water & lava appear in natural terrain lakes/pits and grounded steel cisterns/red fuel barrels/cryo tanks — zero floating sky tubs or floating blue Unicode boxes.
   - Blasting snow throws snow powder; blasting basalt throws dark volcanic rock; blasting brick throws masonry; destroying drones throws steel scrap + sparks + smoke; breaking pines throws timber splinters.
   - Frontier worlds feel vast, deep, and genuinely Terraria-like to explore underground with painted realistic backdrops and detailed grounded props throughout.

---

## 7. Open Decisions Left to Builder

- Exact subtle color values, bevel widths, and procedural noise octaves inside `web/terrain_textures.ts`, `web/props_draw.ts`, and `web/debris_styles.ts` (must harmonize with `web/frostline.png` and maintain crisp silhouette readability at `1280×720` and mobile touch resolutions).
- Exact cache size cap (`48..64` chunks) and dirty-chunk eviction policy in `web/terrain_cache.ts` (must keep memory bounded and prevent thrash during rapid camera sweeps).
- Exact distribution curve of underground cabins, stalactites, and deep extraction lift coordinates in `underground_explore.go` (must never break `canOpenShaft`, `validStations`, or `validExits`).
