# 14 — First Real deployment

Applies to the native and offline simulation. The [plan](../../plans/2026-12-18-progression-and-hourly-prizes.md)
sets the intended experience. [PROGRESS.md](../../../../PROGRESS.md) tracks what works today.

## Route

Recommend Frontier and Salvage. Put the first Common weapon within a short walk of every spawn.
The first optional fight is one slow scout or walker with a visible windup. Shield the start, the first pickup
and the direct exit route from sniper lines, packs, boss attacks and chain alerts. The return must work without fighting.
Offer a shallow practice shaft with a safe landing, a nearby Core detour and a mint bunker entrance.
Show the hunter risk before pickup. Give a first carrier enough time to reach cover and evade on foot.
Vault Run retains a short contested center and edge extractions.

## Starter kit

| Action | Server rule | Feedback |
|---|---|---|
| Deploy | One free handgun in slot 0. No free beam, armor or grapple | Show the weapon, risk and movement before deployment |
| Fire | Swept pistol rounds, limited cadence, renewable ammunition | Muzzle flash, visible projectile, ammo or reload state |
| Dig | Short ray stops at first terrain, no direct combat damage | Show the tool reach and displaced terrain |
| Loot | Only stored, eligible copies can be brought in | Distinguish carrying a locked item from equipping it |
| Lose gear | Handgun, digging and basic rope remain available | Offer a free recovery loadout |

Keep the established 340 item IDs. Exclude the handgun from the shop, field drops, pack, currency, stash, checkout and refund.
Resolve both former starter selections and invalid selections to the handgun in Real. Fast retains its original starters.
An owned primary uses a pack slot. Returning to slot 0 must never restore a beam in Real.

## Movement

Walk at 0.22 tiles per tick and sprint at 0.54. Keep the 30 Hz clock, existing gravity, landing damage and no dash.
Use one line per pilot. The server owns every transition.

1. **Aim.** Show the first reachable lip or overhead surface. Limit placement to 24 tiles.
2. **Place.** Throw with visible flight and gravity, or pin the near lip and drop over it. Stop at solid terrain.
3. **Hang.** Pay out vertically until the ground or the length limit. A missed throw never moves the pilot.
4. **Climb.** Grab only within reach. Climb at 0.15 tiles per tick, hold still when idle and step onto a clear ledge.
   Never reel a pilot diagonally into a wall. Swing and reel belong to the researched hook.
5. **Leave.** Release, jump or break the anchor to resume gravity. Cancel safely on extraction and loss.

Desktop uses RMB to throw or grab, S + RMB at a lip and W/S to climb. Touch provides placement, grab, climb and release
without changing firing direction. Show what a failed placement needs. Keep Fast grapple physics independent.

## Acceptance

- [x] Fresh, bankrupt, offline and malicious starter requests get the correct weapon. All checkouts settle once.
- [x] Test live rounds, misses, switching, sustained fire, terrain-only digging and empty-pack extraction rules.
- [x] Test climb, descent, idle, side input, release, intervening terrain, broken anchors, falls and Fast momentum.
- [x] From each start, take Salvage and extract with starter controls under live AI. Verify the optional Core route separately.
- [ ] Exercise desktop and touch from briefing through debrief. A new player can complete the route without coaching.
