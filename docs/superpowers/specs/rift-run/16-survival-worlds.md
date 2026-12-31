# 16 — Real maps and extraction

Extends 03 and 04. Select the highest eligible tier at deployment from committed Real level and active ticks.
Match on rules, format, region and tier. Keep each room fixed for its lifetime. Never backfill with veterans from higher tiers.
Start solo immediately. The map tier affects world drops, encounter budgets, routes and hazards. Item eligibility follows spec 15.

| Tier | Both minimums | World | Reward ceiling |
|---|---|---|---|
| Foothills | Level 1, 0 minutes | Dry loops, isolated enemies, shallow pools | Common weapons, grade 1 plates, scrap and Cores |
| Mines | Level 3, 15 minutes | Branching shafts, lakes, guard pairs | Uncommon with occasional guarded Rare, circuits |
| Depths | Level 6, 45 minutes | Lava, flooded ruins and optional guardian | Alloy, Rare, Epic vaults and limited Legendary |

## Generation contract

1. Use independent seeded streams for connections, hazards, spawns and rewards. Connect surface shelters, shallow torchlit tunnels,
   submerged side rooms and deep chambers as tier permits. Provide loops and diggable shortcuts.
2. Reserve a low-risk surface loop for rebuilding with the starter kit. Offer a more valuable detour at each depth.
   Never require a grapple, dash, breath upgrade or advanced gun for mandatory objectives.
3. Populate encounters and caches with tier-specific weights including landmarks and boss rewards.
   Show likely finds on the mission card. Validate the selected objective against the format and use declared fallbacks.
4. Put one bunker per two Frontier districts, minimum two. Provide two approaches, a steel door, mint beacon and a
   concrete silhouette distinct from the research site. Lifts and hatches can lead to the same bunker.
   Keep two edge bunkers and shallower encounters in Vault Run.
5. Replace the district-indexed gate assumption in generation, route probes, navigation and recovery.
   Check dry paths to extraction from every spawn and required objective. Retain the two-second hold, last-exit protection,
   bounded retries and tested fallback layout per size and tier.

## Survival

Restrict light at depth. Water flows into openings, slows movement and consumes breath while the head is submerged.
Recover breath in air. Lava burns on contact. Signal hidden danger with steam and light before a fall.
Use the finite material system in 18. Check the last route after flooding or collapse and open a recovery exit
on reachable dry ground when necessary. Relocate a destroyed recovery pad. Keep objective items recoverable.

## Acceptance

- [x] Test just below and exactly at each level and minute threshold, including late join and empty rooms.
- [x] Validate 1,000 seeds per tier across supported sizes with actual starter movement, digging and the extraction hold.
- [x] Sample reward distributions by tier and location. Confirm starter routes exclude high-grade world drops.
- [x] Test drainage, breath recovery, thermal damage, flooded returns and bunker destruction. Verify touch map legibility.
