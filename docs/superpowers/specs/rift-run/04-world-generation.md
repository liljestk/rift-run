# 04 — World generation and exploration

## Objective

Make terrain, exploration and destruction central to every expedition.

## Generation pipeline

```text
Select region
→ Select environmental condition
→ Generate geological structure
→ Select district templates
→ Place landmarks
→ Connect traversal routes
→ Place exits and spawns
→ Place mission anchors
→ Populate encounters
→ Distribute loot
→ Validate world
```

Use separate deterministic random streams for generation categories so changing loot does not unexpectedly relocate landmarks.

## Frostline district templates

| Template | Layout |
|---|---|
| Village | Shelters, ruined buildings and accessible surface routes |
| Pass | Elevated cliffs, suspended infrastructure and exposed crossings |
| Quarry | Deep excavation pits and buried machinery |
| Facility | Fortified industrial structures and underground rooms |

Every initial Frontier expedition contains at least one of each.

## Landmark requirements

| Landmark | Primary interaction | Destructive alternative |
|---|---|---|
| Relay station | Activate transmitter | Excavate access to its control room |
| Mining camp | Recover supplies | Collapse buried storage foundations |
| Freight bridge | Open suspended carriage | Sever supporting cables |
| Research bunker | Restore door power | Breach a weakened wall |
| Excavation pit | Descend through machinery | Dig a parallel tunnel |
| Machine depot | Disable generators | Collapse structural supports |

## Traversal validation

For every starting location, validate:

- A reachable standard extraction gate.
- Basic loot accessible with starter equipment.
- A safe initial movement area.
- An accessible mission opportunity.
- Real-compatible ledges and rope handholds.
- An alternative route toward the interior.

Use traversal checks based on actual Real movement limits. Validate destructible routes using bounded excavation costs.

Attempt up to eight deterministic generation retries. Fall back to a known valid regional template if generation fails.

## Environmental conditions

### Normal

Baseline movement, visibility and encounter behavior.

### Blizzard

- Reduce visibility of distant objects.
- Increase snow particles within existing performance budgets.
- Attenuate distant audio.
- Preserve extraction directions and critical warnings.

### Seismic activity

- Produce a warning before each tremor.
- Disturb nearby unsupported terrain.
- Activate existing bounded collapse queues.
- Never bypass final-exit protection.

## Extraction types

| Type | Activation |
|---|---|
| Standard gate | Available immediately |
| Emergency lift | Activate, wait ten seconds, then extract |
| Maintenance exit | Discover and expose the entrance |

All exits retain the existing two-second vulnerable extraction hold.

A completed mission token qualifies as extraction cargo.

If destruction makes every normal route unusable, activate a recovery exit at a validated accessible anchor. Announce its location to the room.

## Acceptance criteria

- [ ] Validate at least 1,000 seeded worlds per region.
- [ ] All generated worlds have viable Real traversal.
- [ ] Landmark arrangements differ materially between seeds.
- [ ] Destruction can reveal alternative routes.
- [ ] No mandatory objective relies exclusively on dash movement.
- [ ] A destroyed or buried gate cannot permanently invalidate extraction.
