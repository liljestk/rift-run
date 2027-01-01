# Rift Run

Use Node 22.22+, Go 1.27.3 and a WebGL2 desktop browser.

```sh
npm ci
npm start
```

Open [the local game](http://127.0.0.1:8080). Open a private window for a second pilot. Use one tab per profile.
Keep this prototype local. RIFT_ADDR changes the listen address. RIFT_DATA selects the parent of the profiles directory.
Set RIFT_TLS_CERT and RIFT_TLS_KEY to serve HTTPS directly on a LAN (required on phones/iPads for Service Worker caching and camera QR scanning).

On first start the server imports existing JSON saves into `profiles/rift.db` under `RIFT_DATA`
(default current directory). It preserves the originals and stores a backup in each imported row.
Invalid legacy saves stop the import. Correct the reported file and restart. Use one host per data directory.
Stop the host before backing up the profiles directory. Keep it out of Git.

The server upgrades the SQLite schema to version 6 on startup (Workshop orders, unique prize claims, Real skill trees, active utilities, favorites, saved loadouts and Journal backfill). Protocol v2 requires matching
server, browser and offline worker builds. Restart the host and reload each device after upgrading.

Set `RIFT_FRONTIER_SECONDS` to an integer from 60 through 3599 before starting the server
to override the seven-minute default. For example, in PowerShell, run
`$env:RIFT_FRONTIER_SECONDS = "600"` before `npm start`. This applies to Fast and Real.
Offline hosts use the definitions in `content/frostline.json`. Rebuild after changing embedded content.

## Offline P2P (iPad & phone)

Click **Offline P2P** in the lobby (or open the cached PWA while offline) to host or join a local Wi-Fi / hotspot room
with up to **10 players** and no internet connection. The host device runs the Go simulation in WebAssembly and pairs each
joiner with a QR code or Copy/Share invite code. P2P matches keep stats local on each device with progression and shop
disabled for now. On phones, landscape orientation is recommended for live play; lobby and QR pairing work in portrait
and landscape.

## First extraction

Pick Real, Frontier and Salvage. Hold D and F to take the first cache to the right of the main spawn. Continue through
the shelter and hold E at the mint bunker for two seconds. Open Workshop to see your Real XP, research costs and next goal.
Real provides a free handgun and rope. Practice in the shaft just left of the main spawn. Hold S and right mouse
at the edge to lower a line, then climb using W and S. On touch, pull the left stick down at a ledge.
If your nearest exit is a lift, collect the cache between you and the lift. Hold E at the lift to call it.
Wait ten seconds and hold E again to extract without crossing the guarded base.
The native Fast armory lends every weapon family and armor grade. Choose a family in Loadout. Each owned weapon you deploy in Real costs one stash copy. Extract it to bring it back.
Death and disconnect drop carried gear and amber. Other players can take your pack.

Frontier starts with four to eight districts and seven minutes per world. Continue east past the gate for guarded bases.
Hold **M** or tap **Map** to find landmarks, see local search hints and check the distance to the nearest gate.
At a landmark console hold **E** or **Hold use** for one second. The first pilot earns two amber to extract.
Try drilling below the relay or shooting both red crosses on the freight bridge. Check marks show completed
actions. The weapon cache may still be there.

Vault Run gives you 90 seconds to rush the central vault and return to an edge gate. Look for violet cores
worth five temporary amber each in Fast. Real keeps them intact on extraction. Taking one attracts a hunter. Dodge when its red line locks or shoot it down.

| Input | Action |
|---|---|
| A / D, Shift, Space | Move, sprint, jump |
| Right mouse, W / S | Hold to throw and climb in Real, grapple and reel in Fast |
| Left mouse | Fire the selected weapon or element |
| Z / X / C / B | Fast water, ice, fire or wind. Select again or change weapons to stow |
| 1–8 / 0 | Choose pack slot / unlimited backup |
| R | Reload the selected weapon |
| Q | Real digs toward the cursor. On touch, tap Dig and aim. Fast dashes toward the cursor |
| F | Take one item. Release and repeat to take more |
| E | Hold one second to use a landmark or two seconds to extract |
| G | Trigger equipped Active Utility (Medical Injector, Survey Pulse, Remote Charge) |
| H / J / K / L | Send quick alliance signal (Friendly, Danger, Help, Extract) |
| M / V | Enlarge route map / toggle sound (use header ⚙ Settings for volumes, shake, flashes & gore) |

In Fast, release the grapple to carry speed or jump off with Space. Destroying a drone or hunter recharges your dash.
Scout recharges a dash in two seconds. Vanguard starts with 135 HP and recharges in three seconds.

## Controller & TV couch play

Plug a **PS5 DualSense**, Xbox, or any standard W3C controller into your PC via Bluetooth/USB (or stream via Steam Link / Moonlight to a TV) and press any button — no external key remapper needed. Prompts automatically adapt to PlayStation or Xbox glyphs.

| DualSense / Xbox | Live Raid | Lobby / Workshop / Spectate |
|---|---|---|
| Left Stick | Move, sprint (>72%), climb / reel / swim · L3 Active Utility | Move focus (with D-Pad) |
| Right Stick | 360° aim (with on-screen reticle) | Scroll Loadout / Workshop / Skills / Journal panels |
| R2 / RT | Fire weapon or armed element | Quick-step `<select>` next |
| L2 / LT | Grapple (Fast/Hook) or throw & hold Rope (Real) | Quick-step `<select>` prev |
| L1 / LB or ✕ / A | Jump | L1/R1 switch tabs · ✕/A confirm or edit `<select>` · Spectate prev / skip kill-cam |
| R1 / RB | Dash (Fast) / Dig (Real) | Next lobby tab · Spectate next |
| ○ / B | Loot / Pick up nearby item | Back / close Settings or P2P dialog / exit spectate |
| □ / X | Reload (tap) · Extract / Use console (hold) | — |
| △ / Y · R3 | Cycle weapon / stow element · R3 backup slot 0 | — |
| D-Pad | Fast: Water/Ice/Fire/Wind · Real: prev/next weapon, backup, map | Navigate menus / step editing `<select>` |
| Options / Menu · Create / View | Toggle route map (or DualSense Touchpad) · Tap Mute / Hold + D-Pad Quick Signal | Quick Drop in · Mute |

## Fast hourly case

The board shows this hour’s prize, its Real requirements and the next prize in local time.
Every server room has one permanent prize, even solo. The gold case opens 45 seconds into a normal Frontier
or 15 seconds into Vault Run. Approach it to take it, even with a full pack. Rivals can track the carrier.
Extract with the case to keep its contents. Death drops it for other pilots. All other Fast gear is temporary.
Offline cases are for practice.

Try freezing a lake, melting a bridge, dousing fire or cooling lava into stone. Aim wind at a fire to spread
it along fuel. Gust through steam for a lift or across wet ice for hail. Tap the element buttons on touch.

## Your first Real upgrade

Open **Workshop**, choose **Grade 1 armor** and **Common Vest**, then **Choose Redline**.
On the main Frontier route, pick up the first cache for scrap. Sprint past the mint bunker to the violet Core,
turn back and hold E at the bunker. After extraction, research the grade for one Core and build the vest for
one scrap and four amber. **Equip in Real** selects the new copy. Only a deployed copy is at risk.

Real level and research both apply to new finds and older stored copies. You can extract a locked item and use
it after both requirements are met. Pin a blueprint to track it between runs. Collect amber in the field and from contracts. The level 4 grappling hook
replaces the rope when equipped. Losing the hook leaves its research intact.

## Exploring Real

Foothills offers Common gear, intact Cores and scrap. Dig through the floor of the practice shaft for a torchlit loop.
At **level 3 and 15 active minutes**, Mines opens flooded passages and adds circuits at wrecks, depots and guarded caches.
At **level 6 and 45 active minutes**, Depths adds lava, alloy, sealed vaults and the guardian. The next deployment
uses your highest eligible tier. Check the map for return shafts. Hold up to swim and surface before air runs out.

## Gear and contracts

Grades run from Common through Uncommon, Rare, Epic and Legendary. Vampire heals on drone kills,
Popcorn scatters amber, Static chains through nearby drones and Comet pushes you backwards.
Contracts pay only after extraction. Salvage pays three for a weapon find, Blackout pays six for
three drone or hunter kills, and Redline pays nine for collecting a core.

## Verification

```sh
npx playwright install chromium --only-shell
npm run check
npx impeccable detect http://127.0.0.1:8080
go test -run '^$' -bench 'BenchmarkFrontier|BenchmarkElements' -benchtime=100x .
$env:RIFT_MAP_SWEEP = '1'
go test -run '^TestTierRoutes$' -timeout 8m .
Remove-Item Env:RIFT_MAP_SWEEP
```

Project-tuned UI detector waivers live in `.impeccable/config.json` (with `designSystem` disabled so root `DESIGN.md` remains the game architecture spec). Read [DESIGN.md](DESIGN.md) and [AGENTS.md](AGENTS.md) before changing the game.

## Field finds

Each seed selects twelve families from the projectile catalog. Research their blueprints to build copies.
Look for colored beacons. A nearby cache shows the item name and traits. Press F to collect it. Locked finds travel as cargo.
Guarded bases have better rolls. Real tiers limit weapon and armor grades.

The new weapons have one magazine loaded and three in reserve. Empty magazines reload automatically.
Switching away pauses a reload. Dropped copies retain their ammo. Extracted copies start the next raid full.
Press 0 to return to your unlimited backup.

Research helmets, vests and greaves by grade in Workshop, then choose each piece under Loadout. The blue bar tracks
armor and the green bar tracks health. F equips an eligible dropped piece if its remaining armor is higher,
replacing your current piece. Extract to repair surviving armor. Nova can fell trees or destroy
shelters. Cut through the middle of a floating shelf to dislodge rock. Falling fragments hurt you too.
