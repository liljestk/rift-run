# 01 — Content architecture

## Objective

Make additional regions, weapons, missions and enemies inexpensive to introduce and maintain.

## Content organization

```text
content/
  regions/
  landmarks/
  enemies/
  guardians/
  equipment/
  missions/
  campaigns/
  skills/
  conditions/
  loot/
  events/
```

Use versioned JSON definitions embedded into Go builds. Both the native server and WASM simulation consume the same gameplay definitions.

Go implements reusable behavior. Content definitions select and configure those behaviors.

## Core definitions

| Definition | Required information |
|---|---|
| Region | ID, level bracket, biome, landmarks, encounters, guardian |
| Landmark | ID, geometry template, placement requirements, interaction points |
| Enemy | ID, behavior, health, movement, attacks, rewards |
| Weapon | ID, family, rarity, projectile behavior, modifiers |
| Mission | ID, objectives, eligibility, rewards, extraction requirements |
| Skill | ID, ranks, prerequisites, effects |
| Loot table | Eligible items, weights, guarantees |
| Condition | ID, environmental modifiers, presentation |
| Event | ID, schedule, encounter budget, rewards |

## Illustrative region definition

```json
{
  "id": "frostline",
  "version": 1,
  "tier": 1,
  "minLevel": 1,
  "maxLevel": 10,
  "biome": "alpine",
  "guardian": "warden",
  "conditions": ["normal", "blizzard", "seismic"],
  "landmarks": [
    "relay_station",
    "mining_camp",
    "freight_bridge",
    "research_bunker",
    "excavation_pit",
    "machine_depot"
  ]
}
```

## Validation

Reject content containing:

- Duplicate IDs.
- Missing references.
- Invalid numerical ranges.
- Unknown behaviors.
- Circular skill prerequisites.
- Empty mandatory loot pools.
- Incompatible mission and landmark combinations.
- Regions without valid extraction placement.

## Acceptance criteria

- [ ] Native and WASM builds consume equivalent definitions.
- [ ] Existing equipment IDs remain unchanged.
- [ ] Invalid content fails validation before gameplay starts.
- [ ] Adding a standard mission requires no new simulation behavior.
- [ ] Seeded content selection is reproducible.
