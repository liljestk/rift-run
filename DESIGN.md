# Rift Run · Frostline

Fast side-view extraction across alpine ruins. Cyan marks the player, pink marks danger, gold marks amber and mint marks exits.

## World and session rules

The hub owns two independently rotating rooms with up to 20 connected profiles across the server.
Frontier spans 12,800 × 450 tiles. Twenty starting districts spaced 640 tiles apart contain shelters, a short
route to a gate, and a more dangerous base further east. Vault Run spans 360 × 170 tiles. Opposing spawns
flank a central cache guarded by drones. Its two exits are at the edges. Vault Run lasts 90 seconds and
Frontier lasts four minutes. Late arrivals share the remaining time. Rooms regenerate after the last pilot leaves.

- world.go, biomes.go and world_shapes.go build seeded multi-biome geology across five environments (`alpine`, `cavern`,
  `canyon`, `volcanic`, `ruins`) with continuous ridges, subterranean cavern ceilings/tunnels, stepped mesas with arches,
  volcanic calderas/spires, and ruined multi-tier viaducts, while intentionally placing roads, roofs, houses, bases, exits and loot.
  Frontier shuffles biomes across its 20 districts without adjacent repeats; Vault Run rolls one biome per seed.
  Roofs, side walls and floors are solid and destructible. Interior decoration lives in the background.
- materials.go updates loose cells near destruction. Snow falls vertically, sand can slide diagonally.
  Only disturbed material enters the bounded work queue. Settling costs at most 1,400 updates per tick.
  Airborne flakes are a separate visual effect.
- rooms.go serializes lobby transactions, deployments and both simulations. snapshot.go crops the view
  to 160 × 90 tiles, sends nearby objects and players and reports the total active count for that room.
  Each WebSocket carries input intents and compressed snapshots. Slow consumers skip frames.

## Movement and combat

Go advances at 30 Hz. A held grapple attaches to the first solid tile within 88 tiles. The rope limits radial movement
while preserving tangential velocity. Reeling adjusts the constraint. A release keeps momentum,
a jump detaches with upward speed, and drilling out the anchor breaks the line on the next step.
Downward impacts above 2.78 tiles per tick cause damage. The rope can cross terrain without wrapping.
A dash propels a pilot toward the cursor. Destroying a drone or hunter refreshes the dash.

Cores are worth five amber, make the carrying pilot glow in violet (with a rival target ping for other players)
and attract a recurring hunter. It tracks briefly, locks a line, then dives through rock.
A timely dash avoids the dive. Ten hostile enemy archetypes (`mite`, `scout`, `leaper`, `walker`, `digger`, `sentry`, `striker`, `sniper`, `turret`, `colossus`
in enemy_specs.go, enemies.go, enemy_env.go, enemy_move.go, enemy_ai.go and enemy_ground.go) plus neutral alpine `drifter` NPCs
span tiny swarmers to towering siege mechs with size-scaled hitboxes, knockback mass, and sight/attack ranges from 22 to 64 tiles.
Terrain collision uses scaled body bounds separate from combat radii. Ground units sweep in half-tile steps,
rest on their soles, clear one-tile rises with headroom, and fall when support is removed. Turret bases sit flush
against their mounting tile. Flyers use momentum steering with obstacle whiskers and pack separation; ground units jump small gaps and ledges; shooters
lead moving pilots, broadcast squad alerts, investigate nearby explosions, remember last-known positions, seek cover when
wounded, and fire plasma bolts, long-range sniper rails or lobbed cratering mortars (`Hostile` shots in shots.go).
Direct and splash hits focus hostiles on the latest attacker for six seconds within 200 tiles. Each hit refreshes
the timer. Melee enemies can outrun a walking pilot, ranged units return fire beyond normal sight, and colossi
advance into mortar range. Cover still blocks direct fire. Turrets track threats behind cover and investigate blasts
by turning toward them. The Leviathan retains its home leash and committed attacks. Drifters still flee.
NPCs physically interact with terrain: stomps, landings and thruster wash wake loose snow/sand, colossi fell pine trees and
breach thin barricades, ceiling turrets mount inverted, and ambient drifters locate and scan surface ore/caches.
On the client (web/enemy_rig.ts, web/enemies.ts, web/enemy_heavy.ts, web/enemy_armor.ts), NPCs render on the high-DPI overlay with layered
outlined armor, two-bone IK legs with heel and toe terrain probes, contact shadows, landing compression, weapon recoil, and kinematic digger trails.
Zoned placement (enemy_spawn.go) keeps starting areas clear, scatters wanderers, mite packs and neutral drifters across open
terrain, guards surface loot and buried caches (with diggers), and garrisons bases with coordinated squads, snipers and colossi.
Frontier buries select high-value weapon, armor and ore caches inside rock that must be dug or blasted out.
Pulses drill rock or hit the first target in range.
The first twenty IDs preserve existing pulse gear and saves. IDs 20 through 339 combine sixteen projectile
families, five firing patterns and four perks. Catalog order is persistent. Append new families without
reordering existing entries. The browser requests the catalog once and snapshots use numeric IDs.
The server rolls twelve distinct families per seed. Common and uncommon appear outside strongholds.
Guarded caches roll rare and epic variants with a one-in-three chance of one legendary cache per world.
The shop cannot sell the new variants.

Shots sweep in sub-tile steps. Splitting is limited to one generation. Each room caps active shots at 360
and recent blast effects at 100. Explosions excavate, displace pilots and damage opponents. Owners can
ride the knockback. Despawning a pilot removes their active shots. Magazines belong to individual copies.
Field pickups retain remaining ammo from the previous owner. Redeploying from storage replenishes it.

## Leviathan

Each raid has one hovering Leviathan above the second Frontier base (1,400 HP) or central Vault base (750 HP).
A global beacon points to it and a health bar appears within 140 tiles. Frontier limits pursuit to 220 tiles from home.
The boss telegraphs alternating siege salvos and piercing beam sweeps, with a seismic slam against nearby pilots.
Below half health it fires more often and adds two shots per salvo and sweep. Terrain impacts use normal collapse
and gate protection. Falling debris, gates and chain kills cannot instantly remove it.

The server credits actual HP removed per deployment. Live pilots with at least 5% of surviving damage split
36 amber (Vault 24) by qualifying damage, rounded individually with a minimum of two. Each gets kill credit,
a dash refresh, one Core and a Rare weapon (Epic at 20%, Legendary at 35%). The leader always gets Legendary gear.
The leader and anyone with at least 40% receive a second Core. Pilot ID breaks ties. Full packs spill the weapon.
An empty armor slot earns a matching grade 3–4 plate at the pilot’s feet (4–5 for the leader).
The wreck scatters a Legendary weapon, grade 5 armor, one Core and six amber. All rewards require extraction.

## Economy

Contracts reward extraction. Salvage requires one find, Blackout three drone or hunter kills and Redline one core.
Pressing F arms one pickup until released. The eight-slot pack carries all finds and the last pickup becomes active.
Holding E within eight tiles of an exit with cargo or gear stops movement for two seconds.
Damage is still possible. Death and timeout take precedence over extraction.

- The shop is lobby only. It deducts banked amber and adds a copy to the stash.
  On deployment, one selected non-loaner copy is removed from the profile before the pilot enters play.
  The two starter tools and suit selections are free. The earlier unlock mask migrates into single item copies.
- Successful extraction stores carried copies, cargo, contract rewards and completion flags in one profile update,
  recording a structured `RunReport` for the lobby debrief (amber, bonus, cores, weapons, armor, kills).
  Death or disconnect removes the pack and drops its contents as loot for remaining pilots. World reset clears drops.
  Eliminated pilots record their lost haul and cause of death, then stay in the room in `spectating` state until
  they exit (`Leave`) or the raid timer expires. The server focuses spectator snapshots on the human killer (if alive),
  another live pilot (cycled with `Watch`), or the death site; rooms stay active while live or spectating pilots remain.
  When killed by another pilot, the client replays the last ~3.5 seconds from a bounded 105-frame ring buffer as a
  kill-cam before handing off to live spectating, and displays the casualty debrief upon exiting to the lobby.
  A cookie identifies the local profile. Players can create named passwordless profiles and switch between
  profiles created from the same client IP via `/profiles`. Clearing cookies loses access to unlinked profiles.
- Lifetime amber drives level and achievements. One level per five earned amber starting at level one.
  First escape unlocks on one success, Prospector at ten amber and Regular at five escapes.

## Client and verification

Three.js composites orthographic layers over per-biome parallax vistas (web/vista.ts, using frostline.png for alpine and
procedural vistas for cavern, canyon, volcanic and ruins). Cached per-biome rock textures (web/biomes.ts, web/terrain.ts),
biome flora/props (web/forest.ts), weather particles (web/effects.ts), rounded contours, directional shading and contact shadows
preserve the side view. Web Audio starts on deployment.
Adjacent snapshots interpolate at display cadence with up to one tick of visual delay.
Effects are bounded to 420 particles and 24 flashes. Pilot hits and kills emit bounded server gore events (`Gore` in
gore.go) rendered in web/gore.ts, web/gibs.ts and web/splatter.ts as arterial blood spray, crimson mist clouds,
kill shockwaves, tumbling pilot gibs (cracked helmets, limbs, bone shards, viscera), a splattered local hit vignette,
and persistent organic terrain bloodstains with oozing wall/ceiling drips and floor puddles (capped at 420 drops,
48 mist puffs, 64 gibs, 560 stains) that clear automatically when their tile is destroyed.
Under sustained load below 54 FPS, the framebuffer drops from 960 × 540 to 768 × 432 until the next lobby.
A transparent native-DPI 2D overlay (`#overlay`, `web/markers.ts` and `web/marker_icons.ts`) renders crisp icon-first
world markers (cores, loot pips, gate beacons, directional edge pointers), pilot callsigns, and proximity-only `[F]` / `[E]`
prompts aligned with camera shake without upscaling the WebGL canvas.
The browser test measures WebGL submissions over four seconds of sprinting and firing.
The Go benchmark measures 20 simulated pilots including serialization, excluding sockets and browser rendering.

For public play add authenticated profiles, independent room workers, durable raid receipts and rate limits.


## Collapse and protection

Go tracks support in connected rock around each cut. Ground and buried shelf anchors support rock.
Search stops at 1,200 cells per component. Larger masses remain supported until split further.
Disconnected rock becomes rotating chunks, grouped in batches of 55 cells with 96 active bodies per room.
Sub-tile sweeps resolve damage to pilots, drones and hunters, plus secondary craters and one-generation
shattering of heavy rock or concrete slabs on high-speed impact. Shells of snow and sand use the sediment queue.
Trees sway on the client and break on the server. Shelters fail at blast radius 5 and bases at 9,
or when most of the foundation is gone, ejecting mixed concrete slabs, steel beams, panels, timber and a shockwave.
Client destruction renders seeded polygonal debris, cached volumetric smoke/dust/fire sprites (capped at 150 plumes
and 220 shards), distance-attenuated camera shake and filtered noise rumble.
Crates, loose amber and cores fall, rebound and receive up to 16 local shock impulses per tick.
Extraction gates are heavy physics bodies (600 HP, 20 flat armor) that fall, tilt and rebound when undermined
or blasted, crush targets beneath them, and require sustained heavy explosives to shatter into structural debris.
The final remaining gate in a room holds at 1 HP so pilots are never left without an exit.

The lobby sells five grades each of helmet, vest and greaves. Go validates owned copies and slots,
then checks out the selected armor and weapon in one profile write. Armor absorbs damage in slot order.
Broken pieces are lost. Remaining pieces drop at their current durability and repair on extraction.

## Offline P2P and phone UI

- Pure-Go `p2pHub` (`p2p_hub.go`, `profile_types.go`) compiles to WebAssembly (`wasm_js.go` → `sim.wasm`) and runs
  at 30 Hz inside a host Web Worker (`web/sim_worker.ts`), keeping 100% of gameplay simulation in Go.
- P2P rooms cap at 10 pilots (1 host + up to 9 WebRTC peers over local `iceServers: []` DataChannels: reliable
  `control` for catalog/status, unreliable `stream` with `deflate-raw` compression and 64 KB backpressure frame drop).
- Offline pairing (`web/p2p_signal.ts`, `web/qr.ts`, `web/p2p_ui.ts`) exchanges compressed `RIFT1:` Offer/Answer codes
  via QR display + camera scan or Copy/Share without any signaling server.
- P2P mode disables shop and cross-raid stash/armor progression (loaners and free suits only), records device-local
  stats in `localStorage` (`web/p2p_stats.ts`), and displays an in-UI notice explaining that stats stay local.
- A generated Service Worker (`scripts/gen-sw.mjs` → `web/dist/sw.js`) and `manifest.webmanifest` cache static assets
  and `sim.wasm` for offline PWA launch; relative asset paths (`./`) and optional `RIFT_TLS_CERT`/`RIFT_TLS_KEY` in
  `main.go` support both static HTTPS hosting and local LAN HTTPS.
- Touch play fills the available viewport. web/viewport.ts follows the pilot within the 160 × 90 snapshot,
  cropping at a uniform scale. Aim uses the translated playfield rectangle. The native overlay draws
  world markers in that same transform and keeps navigation, map and HUD in screen coordinates.
  The active item opens the pack, dash shows its
  cooldown, and fullscreen is optional on supported browsers. Desktop retains its full 16:9 view.

### Shared controls and touch assistance

Desktop and touch share the pale blue lobby, outlined cards, cyan selection highlights and gold deployment action.
Touch sends an Assist intent. Go checks the normal pickup radius, solid terrain, armor strength and pack limit
each tick, collecting at most one eligible cache. The first find equips when idle. Later finds and finds while firing
keep the current selection. Empty magazines reload as usual. An exhausted weapon switches to the backup on touch.
Drag farther to sprint, tap a pack slot to equip, and hold the contextual Exit control at a gate to extract.
Keyboard players retain manual pickup, selection and extraction.

The floating left stick jumps on an upward flick. After 230 ms held up, or on a downward pull,
Go tries an overhead grapple, favoring the movement direction. It checks a bounded fan against
the normal reach and first-solid rules, independently of firing. Up and down reel, neutral holds
and lifting the left thumb releases. The right stick aims relative to the pilot and fires outside
a six-pixel dead zone. Direct touches on the world still aim and fire. Dash stays separate.
