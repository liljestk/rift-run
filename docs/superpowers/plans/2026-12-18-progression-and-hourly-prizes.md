# Rift Run · Real survival, progression and Fast competition

Proposed Frostline rules. [DESIGN.md](../../../DESIGN.md) describes the running game.
This plan revises the [economy](../specs/rift-run/08-economy.md) and [progression](../specs/rift-run/09-progression.md) targets.
All numbers below are starting values for playtesting. Keep the two experiences distinct.

| Mode | First decision | Reason to push farther | What lasts |
|---|---|---|---|
| Real | Take the safe route or descend for a part I need? | Better gear, Cores and rare materials | XP, active time, research and extracted loot |
| Fast | Which loadout can win this hour's prize? | Steal the case or change the terrain to escape | Mastery, campaign progress and the winner's prize |

[First run](#real--first-run) · [Tiers](#real--map-tiers) · [Underground](#real--exploration-and-extraction) ·
[Research](#real--research-once-build-each-copy) · [Fast](#fast--one-prize-per-room) ·
[Elements](#elemental-combat-and-terrain) · [Player experience](#player-experience) · [Delivery](#implementation-and-tests)

## What a win means

Imagine winning a Rare Glass Choir laser in Fast at Real level 2. It appears in your Real stash marked
**Requires level 6 and Glass Choir research · 3 Cores**. You can pin that goal and see where to find Cores.
At level 6, spend the Cores and equip your prize. You saved the cost of building one laser.
If you lose it in Real, you keep the research and can build a replacement.

## Real · First run

Start with **one weapon, a handgun**. The first recommended contract is Salvage. Recover a weapon from a shelter,
try the rope in a shallow shaft and follow the mint lights to a bunker. Offer a detour to a visible Core.
Preview the hunter warning and what that Core could research before the player takes it.

- Give the handgun renewable ammo. Digging is a short-range terrain action, with no combat damage or weapon slot.
  Keep the handgun, digging and basic rope free after every loss. Remove Pulse and Lance as free Real combat options.
- Increase walking from 0.19 to 0.22 tiles per tick (about 16%). Keep sprint at 0.54, then test stopping distance on narrow ledges.
- Put one slow, clearly telegraphed scout or walker on the first optional fight. Keep spawns and the first pickup out of enemy fire.
  Shorten pursuit, stagger attacks and delay the first Core hunter. Give enough warning to evade on foot.
  Keep snipers, swarms, siege units and boss attacks away from beginner routes.

### Rope first, grapple later

| | Basic rope, always available | Grappling hook, proposed level 4 |
|---|---|---|
| Place | Throw at a solid lip or pin at your feet and drop over an edge | Aim at a more distant solid anchor |
| Travel | The line falls vertically. Walk to it, grab, climb straight up or down and step off | Swing across gaps under tension and reel toward the anchor |
| Cost | Free to recover and throw again | Research for 2 Cores, then build with 2 scrap, 1 circuit and 6 amber |

Simulate the throw with gravity, travel time, a 24-tile limit and first-surface collision. Show a valid anchor and where the line will hang.
Block the line at terrain. Grabbing it requires reach. No sideways pull or swing on the basic rope.
Hold position when idle. Release or break the anchor to resume falling with existing momentum and fall damage.
Allow one placed rope per pilot. The grapple occupies a utility slot and can be lost. Fast starts with its full grapple and dash.

Desktop uses aim and RMB to throw, S + RMB to drop, RMB beside the line to grab, W/S to climb and jump to release.
Touch shows one contextual Throw, Drop or Grab action with a placement preview, vertical stick climbing and a separate release.
Teach both directions above a safe landing. Never require a mid-air menu or a precise cursor on touch.

## Real · Map tiers

Real XP unlocks research. **Both Real level and active Real playtime** unlock harder maps with better loot.
Use server-recorded time spent playing alive, including failed runs. Exclude idle time, lobby, spectating, disconnects and Fast.
Credit each expedition once. Show both counters, apply promotion between runs and keep ranks through death.

| Map tier | Entry | Terrain and enemies | Typical finds |
|---|---|---|---|
| Foothills | Level 1 | Short, dry loops, forgiving ledges, shallow pools, isolated enemies | Common gear, grade 1 armor, scrap, amber and a reachable Core |
| Mines | Level 3 and 15 min | Branching shafts, underground lakes, pairs of guards and flank routes | Uncommon gear, circuits and occasional Rare caches |
| Depths | Level 6 and 45 min | Flooded ruins, lava, squads and optional guardians | Rare gear and alloy, Epic vaults and a chance of Legendary gear |

- Match by the highest unlocked tier within each Real format. Keep veterans out of beginner rooms and start solo without waiting.
  Keep the tier fixed for the raid. Losing a loadout never forces a player to fight advanced AI to recover.
- At every tier offer a clearly marked, low-risk surface contract with modest loot. Each mandatory route works with the handgun,
  digging and basic rope. Grappling opens shortcuts and optional caches. Check every mission against the available terrain and equipment.
- Give each depth a recognizable source of value. Show likely finds before deployment and highlight materials needed by a pinned recipe.
  A guarded chest should beat a roadside cache. Put the best rolls behind visible danger, including the return trip.
  Keep higher-tier gear out of beginner world drops, including boss rewards. Fast prizes still follow the Real equipment rules.

## Real · Exploration and extraction

Expand the existing Frontier caves into connected, destructible layers. A pilot should be able to descend through a mine,
break into a flooded ruin and dig a different way home. Vary the connections and hazards between seeds.

| Layer | Route choices | Survival pressure |
|---|---|---|
| Surface | Shelters, bunker lights, shafts and natural cave mouths | Pick an exit and estimate the return trip |
| Shallow tunnels | Looping passages, rope drops, torchlit cabins and breakable walls | Read loose ceilings, find air pockets and drain pools |
| Flooded works | Submerged side chambers, old pumps and dry maintenance ledges | Watch breath, open a drain or take the longer dry route |
| Hot caverns | Lava pockets, narrow shelves and sealed alloy vaults | Read heat shimmer and rising steam, divert water to form stone |

Use depth, darkness, breath, heat and the raid clock for survival pressure. Light the immediate area around the pilot.
Water flows into breaches, slows movement and drains breath only while submerged. Surface to recover.
Lava flows slowly and burns on contact. Telegraph hazards before a blind drop. Keep a dry way back from mandatory objectives.
Foothills use the first two layers, Mines add flooded works and Depths add hot caverns.
Keep Real Vault Run compact with two edge bunkers and a short, tier-appropriate encounter.

### Sparse bunker exits

- Start with one main bunker per two Frontier districts, at least two per map. Replace the repeated gate, lift and hatch cluster
  with concrete entrances, steel blast doors, mint beacons and two approaches to limit camping.
  Use a lift or buried hatch as an alternate entrance to a bunker. Distinguish extraction from the research landmark.
- Space beginner spawns near safe bunker paths. Mark known entrances and show direction, elevation and available time.
  Retain the vulnerable two-second extraction hold. Show progress and interruption clearly.
- Validate a route to a working bunker from every spawn and back from each required objective with starter movement.
  Replace the current one-gate-per-district checks. Protect the final exit. If collapse or flooding cuts the last route,
  open and announce a recovery exit on safe, dry ground. Recheck it when terrain changes.

## Real · Earn the right to use gear

- **Every weapon, armor piece and utility beyond the starter kit requires both its level and its research to use in Real.**
  Enforce this for existing saves, purchases, prizes, crafting, player drops, caches and boss rewards.
  Locked gear travels as cargo in the eight-slot pack. It grants no protection and cannot fire, even via touch or automatic switching.
  Allow extraction with it, count recovered weapons for Salvage and never replace equipped armor with a locked piece.
- Real gets its own XP bar. Use the existing progression proposal's curve of 120 XP for level 2, then 12 more per level.
  Award 20 for extraction, 40 for an extracted contract, 5 per hostile kill and 10 per new landmark visited that run.
  Keep the proposal's caps, elite, campaign and guardian bonuses. Death or timeout keeps 25% of combat and exploration XP.
  Disconnect gives none. Two simple contract extractions reach level 2 even if First Light was completed in Fast.

| Real level | Research becomes available | New gear grades |
|---|---|---|
| 1 | Grade 1 armor | Common |
| 2 | Pocket Riot, Briar, Pulse | |
| 3 | Bad Forecast, Out & Back, Lance, grade 2 armor | Uncommon |
| 4 | Grappling hook, Ice Pick, Doom Plum, Flare | |
| 5 | Moon Bus, Bank Holiday, Nova, grade 3 armor | Rare |
| 6 | Glass Choir, Firefly | |
| 7 | Mother Clucker, Yolk's On You | |
| 8 | Pinwheel, Bath Bomb, grade 4 armor | Epic |
| 9 | Solar Whale, Disco Inferno | |
| 10 | Grade 5 armor | Legendary |

Research a weapon family once. Each variant requires the higher of its family and grade levels.
Each armor grade has one research project covering helmet, vest and greaves. Show the next unlock and missing costs after each run.

## Real · Research once, build each copy

1. Extract Cores intact. Keep the violet ping, hunters and Redline bonus. In the lobby, spend a Core on research
   or sell it for five amber. Remove automatic Real conversion from both pickups and boss payouts.
2. Collect scrap in starter caches, circuits from drones and depots, and rare alloy in buried caches and guarded bases.
   Allow extraction with resources alone. Bank them on extraction. Death or disconnect drops unbanked resources for rivals, including intact Cores.
3. Use a lobby Workshop with **Research**, **Build** and **Equip** actions. Show owned copies, costs, missing materials and sources.
   Each build spends amber and components for one physical copy. Limit shop sales to researched, level-eligible Common gear.

| Example | Permanent research | Cost per copy |
|---|---|---|
| Grade 1 vest | 1 Core for grade 1 | 1 scrap + 4 amber |
| Common Pocket Riot | 1 Core for Pocket Riot | 2 scrap + 5 amber |
| Rare Glass Choir | 3 Cores for Glass Choir | 2 circuits + 1 rare alloy + 12 amber |

Guarantee one scrap on the starting route. A first Redline extraction with that scrap, one Core and the nine-amber bonus
can fund a vest immediately. All materials remain obtainable in Real without winning a Fast event.

## Fast · One prize per room

- Offer the full weapon and armor catalog as free temporary loadouts from the first run. Keep Fast XP and award cosmetic
  milestones every five levels. Preserve shared campaign progress. Ordinary finds, Cores, boss drops and amber expire.
- Every online Fast room has exactly one guarded prize contested by everyone, regardless of personal contract.
  Solo pilots face AI for the same prize. Mark a central Frontier landmark or the Vault center at entry.
  Announce the opening time so rivals can converge. Try 45 seconds in Frontier and 15 in Vault Run.
- Pick up the sealed prize in a dedicated slot, even with a full pack. Ping the carrier to rivals.
  Death or disconnect drops the same prize. Return an unreachable prize to a marked safe spot.
  The prize alone permits normal extraction. Timeout without extraction leaves no winner.
- Only the extracting carrier gets the advertised reward in their Real stash, locker, bank or materials.
  Announce the winner after settlement. Others can finish their contracts and earn Fast XP.
  Close the room to new arrivals once the prize is taken, including while it is being saved.

## Hourly mission board

> **14:00–15:00 · Bunker breach** — Extract the guarded case. Win a Rare Glass Choir.
>
> **Next at 15:00 · Depot raid** — Win 2 rare alloy.

Post automatically every hour on the server clock. Show local times, countdown, exact reward, Real requirements
and a Join button. Rotate weapons, armor, amber and rare components. Keep the event alongside personal contracts.
Show the objective location for each format. A single posting covers all new Fast rooms for that hour.
Each room has its own prize. An active raid keeps its original posting through rollover.
Match new arrivals to the busiest eligible room for their posting and format. Keep solo deployment immediate.

## Elemental combat and terrain

Design Fast arenas around things players can change during a chase. Put the case across a lake, below a water tank or beside
wind vents and combustible timber. Provide a conventional route as well. Rotate the layout with the hourly event and preview
one useful interaction on its mission card. Both Fast formats get elemental weapons from the first deployment.

| Element | Projectile | World source | Immediate use |
|---|---|---|---|
| Water | Burst a water bomb on impact | Lakes, tanks, leaking pipes | Douse a burning pilot, fill a trench or wash fire off an escape route |
| Ice | Fire a freezing bolt | Frost vents, frozen pools | Grow a walkable shelf across connected water or slow a wet target |
| Fire | Lob an incendiary glob | Burning wrecks, fuel drums | Ignite dry timber, deny a path or melt a rival's bridge |
| Wind | Launch a directional gust | Fans, vents, gusts through open tunnels | Push pilots, bend light shots or fan flames downwind |

### Reactions players can learn

| Combination | Effect | Readable cue and counterplay |
|---|---|---|
| Water + fire | Extinguish burning tiles and pilots, leaving a short steam cloud | Hiss and white plume. Blow steam aside |
| Wind + fire | Flames lean, flare and spread to nearby dry fuel downwind | Embers trace the path. Soak the fuel or break the connection |
| Ice + water | Freeze a strip of lake surface into a walkable bridge | Frost races across the surface. Cracks warn before thaw |
| Fire + ice | Heat melts the bridge back into water | Drips and fractures give time to jump or refreeze |
| Water + lava | Cool the contact edge into solid, diggable stone and vent steam | Dark crust marks safe footing. Digging can release trapped lava |
| Wind + spray | In Fast, scatter droplets, then freeze them into a short hail burst | A visible spray cone gives rivals time to duck behind cover |
| Wind + steam | In Fast, fire upward through steam to launch pilots and light projectiles | A spiraling plume reveals the temporary shortcut |

**Example Fast escape.** Freeze a lake, race across with the prize, then fire behind you to melt the bridge.
A pursuer bursts a water tank over the flames and rides a gust through the steam to cut you off.
Keep reactions consistent so players can discover their own combinations. Real uses slower flows and predictable material changes.

Go owns material state, collisions, damage and reaction order. Use finite liquid volumes, local active cells, bounded spread,
cooldowns and fixed work per tick. Resolve simultaneous contacts consistently. Never let a reaction regenerate its inputs indefinitely.
Keep the final exit, mission items and prize recoverable. Send nearby changes only. The client draws effects and warnings.

## Player experience

Design and test the whole path on desktop and phone with each feature. Keep the existing pale blue lobby, cyan selection,
gold primary action and mint exit language. Use one prominent next action per screen. Show what it does and what it costs.

### 1. Choose a mission

- **Play** remembers the last mode and valid loadout. Start new Real pilots on a recommended Foothills Salvage card.
  Show mode, format, map tier, duration, danger, likely loot, equipment at risk and **Deploy** together.
- **Missions** separates personal contracts, the campaign and the hourly Fast event. Show one recommended mission first.
  Compare objective, payout, terrain, route difficulty, enemy types and prerequisites before selecting.
  Explain unavailable missions and link to a reachable alternative. Returning to Play preserves the selection.
- **Fast** shows the current case, time left to join this posting, next reward and a suggested elemental tactic.
  Distinguish the posting countdown from the raid timer. Explain that only the extracted case becomes permanent loot.
  If the posting changes during selection, show the replacement before deployment.

### 2. Prepare and understand progress

- **Loadout** shows equipped gear, spares, locked finds and the cost of replacing what is at risk. Compare selected items side by side.
  Group Fast variants by family with filters and favorites. Keep Fast and Real loadouts separate.
- **Progress** shows Real XP, next-level unlocks and two map requirements, for example **Level 3 ✓ · Active time 11/15 min**.
  Show Fast mastery separately. A level-up names the new projects and links straight to research.
- **Workshop** groups weapons, armor and traversal gear. Show ready projects first. Each row says why it is locked or what can be done.
  Show current and resulting balances before spending. A single pinned goal follows the player from mission selection to debrief.

| Example Workshop state | Primary action | Result |
|---|---|---|
| Grappling hook · Level 3 of 4 | Pin goal | Show XP needed and a suggested contract |
| Level 4 · 1 of 2 Cores | Find Cores | Open Redline with the reward and hunter warning visible |
| 2 of 2 Cores | Research for 2 Cores | Permanently learn the blueprint |
| Researched · Missing 1 circuit | Find circuits | Highlight a suitable depot mission |
| All materials owned | Build 1 hook | Show the exact parts and amber spent, then offer Equip |
| Hook in stash | Equip | Show the new utility and loss risk on Play |

Skip Build when a usable copy is already owned. Keep **Research** and **Build** distinct in text, icons and receipts.
Disable repeat spending while saving. On failure preserve the selection and show a useful recovery action.

### 3. Explore, fight and extract

- Keep the center clear. Always show health, ammo, objective, time and bunker direction. Show breath, heat, rope placement,
  elemental hazards and extraction progress only when relevant. Prioritize urgent warnings over pickup messages.
- A loot prompt says what was found, why it matters and whether it can be equipped. For example, **Circuit · Last part for grappling hook**.
  Require a deliberate swap for valuable gear. Give the case and Core carrier distinct icons and sound cues.
- Map view shows explored tunnels by depth, shaft connections, hazards, pinned objectives and known bunker entrances.
  Mark the route back through explored terrain. Avoid drawing a straight path through rock as if it were walkable.

### 4. Return and decide what to do next

Show saved, lost and pending rewards separately. Give an XP breakdown, level changes, active minutes credited, tier progress
and the next unlock. A win can lead straight to **Research**, **Build** or **Equip**. After a loss, offer the free recovery loadout.
Keep **Deploy again** within one action for a valid kit. Preserve the kill-cam, spectator controls and last mission selection.

### Usability targets

- Use keyboard focus, touch targets of at least 44 CSS pixels, readable contrast and icons with text. Avoid hover-only information.
  On phones give details their own sheet and keep the main action visible. Respect safe areas and reduced motion.
- Test with first-time players. Aim for four of five to choose a mission, use the rope, extract and explain their next unlock
  without coaching. With a funded test profile, they should also research, build and equip unaided.
  Target under ten seconds for returning players to redeploy. Check narrow phones, desktop and Canvas fallback.

## Implementation and tests

Extend the [roadmap](../specs/rift-run/13-implementation-roadmap.md) in playable steps. Prototype the mission-to-debrief flow first.
Each step includes its desktop and touch UI, server validation, automated tests and a DESIGN.md update when the rules ship.

1. **First Real run.** Build a Foothills route from spawn to bunker. Test handgun combat, faster walking, throwing and dropping rope,
   blocked lines, broken anchors, fall damage and extraction. Have a new player complete it with no advanced equipment.
2. **Progress and Workshop.** Preserve catalog IDs, Fast XP, gear, balances and campaign history. Start Real at level 1.
   Ship XP, time tracking, Core banking, level and research checks, recipes and the grapple together. Test each gate independently,
   forged loadouts, locked cargo, duplicate requests, failed saves, first vest and replacing a lost hook without paying Cores again.
3. **Map tiers and survival.** Add Mines, Depths, bunkers and liquid simulation. Test time and XP boundaries, idle exclusions,
   room separation and seeded loot distributions. Validate 1,000 seeds per tier using actual starter movement and digging.
   Exercise return routes after cave-ins, floods, tunneling and loss of a bunker. Verify no mission requires a missing unlock.
4. **Fast contest.** Start with a fixed prize in both formats. Give each room a unique prize ID.
   Commit the claim and reward with the extraction receipt in SQLite. Test two pilots contesting one case, solo play,
   full packs, carrier death, disconnect, simultaneous timeout, save retries and restart. At most one payout can commit.
5. **Mission board.** Rotate validated postings with a testable server clock. Cover idle lobbies, late joins, hour boundaries,
   restart and multiple rooms. Show the next goal in the debrief. Keep offline P2P local with no persistent rewards.
6. **Elemental arenas.** Ship each projectile with its terrain source, interactions, warnings and counters.
   Test crossing and melting a lake, conflicting reactions, chain limits, late joins and two clients seeing the same terrain.
   Stress 20 pilots across rooms at 30 Hz and check frame rate with overlapping effects on phones.
7. **Playtest.** Measure beginner escapes, time to first craft and grapple, navigation errors, tier pacing and recovery after death.
   Compare contested pickups and prize value per hour. Tune Vault Run if 90-second runs crowd out Frontier or Real scavenging.
