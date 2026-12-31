# 18 — Elements and terrain

Go owns material quantities, collisions and effects. Clients display state and predict aim only.
Use validated content for the four projectiles, surface sources, reaction costs, radii, cooldowns and durations.
Both Fast formats offer the full set from the first deployment. Real shares liquid and thermal rules at slower rates.

## Simulation

1. Sweep water bombs, frost bolts, incendiary globs and gusts against terrain and pilots.
   Tanks, vents, fuel and fans can trigger the same local effects. Allow an ordinary route to every case.
2. Queue only affected cells and immediate neighbors. Bound active cells, work per tick and the number of secondary effects.
   Deduplicate dirty cells. Process collisions in a stable order independent of client arrival order.
3. Flow finite liquid volumes down and sideways into free space. Resolve quenching before ignition and freezing.
   Consume the reacting quantity before adding any product. Cooldowns prevent a tile cycling in a single tick.
4. Update collision surfaces, support and hazard damage before validating routes. Do not encase a pilot or the last exit.
   Send nearby state including remaining lifetimes to fresh and late joiners. Keep particles local and bounded.

| Inputs | Authoritative result | Warning or counter |
|---|---|---|
| Water and fire | Extinguish burning tiles or pilots and vent steam | Hiss, short plume, disperse with wind |
| Wind and fire | Spread toward connected dry fuel downwind | Embers show direction, wet the next tile |
| Ice and water | Freeze connected surface within a limited radius into a load-bearing bridge | Frost edge, cracks before thaw |
| Fire and ice | Return frozen volume to liquid | Drips, fracture, refreeze or jump |
| Water and lava | Consume contact volumes to form diggable stone and steam | Dark crust, lava can remain underneath |
| Wind, spray and ice | Fast only, one bounded hail burst | Visible spray cone and cover |
| Updraft and steam | Fast only, launch pilots and light shots | Visible plume and capped impulse |

## Acceptance

- [x] Test each pair in reversed input order, repeated contacts and simultaneous conflicting reactions.
- [x] Cross a frozen lake, melt it under pursuit and escape through a steam updraft. Assert pilot support and final terrain.
- [x] Flood, freeze and destroy a case site. Verify recovery and no extra prize. Check late join and two-client agreement.
- [x] Confirm finite volumes, queue recovery and a 20-pilot server workload.
- [ ] Check sustained frame pacing on physical phones under overlapping effects.
