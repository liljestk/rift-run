# Rift Run

Use Node 22.22+, Go 1.27.3 and a WebGL2 desktop browser.

```sh
npm ci
npm start
```

Open [the local game](http://127.0.0.1:8080). Open a private window for a second pilot. Use one tab per profile.
Keep this prototype local. RIFT_ADDR changes the listen address. RIFT_DATA selects the parent of the profiles directory.
Set RIFT_TLS_CERT and RIFT_TLS_KEY to serve HTTPS directly on a LAN (required on phones/iPads for Service Worker caching and camera QR scanning).

## Offline P2P (iPad & phone)

Click **Offline P2P** in the lobby (or open the cached PWA while offline) to host or join a local Wi-Fi / hotspot room
with up to **10 players** and no internet connection. The host device runs the Go simulation in WebAssembly and pairs each
joiner with a QR code or Copy/Share invite code. P2P matches keep stats local on each device with progression and shop
disabled for now. On phones, landscape orientation is recommended for live play; lobby and QR pairing work in portrait
and landscape.

## First extraction

Pick Frontier and Salvage. Hold D and F to take the first cache to the right of spawn. Continue through
the shelter and hold E at the mint gate for two seconds. Spend amber in Shop and select equipment in Loadout.
Pulse and Lance are free loaners. Each other weapon you deploy costs one stash copy. Extract it to bring it back.
Death and disconnect drop carried gear and amber. Other players can take your pack.

Frontier has 20 starting districts and four minutes per world. Continue east past the gate for guarded bases.
Vault Run gives you 90 seconds to rush the central vault and return to an edge gate. Look for violet cores
worth five amber each. Taking one attracts a hunter. Dodge when its red line locks or shoot it down.

| Input | Action |
|---|---|
| A / D, Shift, Space | Move, sprint, jump |
| Right mouse, W / S | Hold to grapple, reel in or pay out |
| Left mouse | Fire or drill |
| 1–8 / 0 | Choose pack slot / unlimited backup |
| R | Reload the selected weapon |
| Q | Dash toward cursor. Destroy a drone or hunter to recharge |
| F | Take one item. Release and repeat to take more |
| E | Hold to extract |
| M / V | Enlarge route map / toggle sound |

Release the grapple to carry speed or jump off with Space. Catch a high fall before landing to avoid damage.
Scout recharges a dash in two seconds. Vanguard starts with 135 HP and recharges in three seconds.

## Gear and contracts

Grades run from Common through Uncommon, Rare, Epic and Legendary. Vampire heals on drone kills,
Popcorn scatters amber, Static chains through nearby drones and Comet pushes you backwards.
Contracts pay only after extraction. Salvage pays three for a weapon find, Blackout pays six for
three drone or hunter kills, and Redline pays nine for collecting a core.

## Verification

```sh
npx playwright install chromium --only-shell
npm run check
go test -run '^$' -bench BenchmarkFrontier -benchtime=100x .
```

Read [DESIGN.md](DESIGN.md) and [AGENTS.md](AGENTS.md) before changing the game.

## Field finds

Each seed selects up to twelve new variants from a pool of 320. They cannot be purchased.
Look for colored beacons. A nearby cache shows the item name and traits. Hold F to equip it.
Guarded bases have better rolls. A world has a one-in-three chance of a single legendary field find.

The new weapons have one magazine loaded and three in reserve. Empty magazines reload automatically.
Switching away pauses a reload. Dropped copies retain their ammo. Extracted copies start the next raid full.
Press 0 to return to the loaner. Its drill has no ammo limit.

Buy a helmet, vest or greaves under Shop, then choose each piece under Loadout. The blue bar tracks
armor and the green bar tracks health. F equips a dropped piece if its remaining armor is higher,
replacing your current piece. Extract to repair surviving armor. Nova can fell trees or destroy
shelters. Cut through the middle of a floating shelf to dislodge rock. Falling fragments hurt you too.
