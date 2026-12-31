# 09 — Character progression

## Objective

Deliver a substantial RPG progression path with genuine equipment and character growth.

## Real progression

| Levels | Region |
|---|---|
| 1–10 | Frostline |
| 11–20 | Hollow Reach |
| 21–30 | Rust Canyon |
| 31–40 | Ashfall |
| 41–50 | The Remains |
| 50+ | The Rift |

Maintain an explicit unlocked region alongside character level.

At a regional ceiling, stop XP accumulation until the promotion mission is complete. Successful promotion unlocks the next region and advances to its starting level.

Level fifty unlocks endgame access after the final campaign guardian.

## Initial XP model

| Action | XP |
|---|---:|
| Ordinary hostile kill | 5 |
| Elite kill | 20 |
| New landmark encountered during raid | 10 |
| Contract completed and extracted | 40 |
| Campaign stage completed | 100 |
| Successful extraction | 20 |
| Guardian contribution and extraction | 100 |

Required XP for the next level:

```text
120 + 12 × (current level − 1)
```

Cap ordinary combat XP at 100 per expedition and exploration XP at 50.

Failed expeditions award 25% of eligible combat and exploration XP, rounded down.

PvP kills provide loot opportunity without direct character XP.

## Skill trees

Award one point at every level from three through fifty.

Total available points at level fifty is 48.

### Initial skill nodes

| Tree | Skill | Effect per rank |
|---|---|---|
| Excavator | Cutting Edge | 10% faster drilling |
| Excavator | Reinforced Suit | 5% less blast damage |
| Excavator | Demolition | 10% more structural damage |
| Ranger | Rope Handling | 8% faster rope deployment |
| Ranger | Sure Footing | 5% higher safe fall threshold |
| Ranger | Ascender | 8% faster climbing |
| Enforcer | Quick Hands | 5% faster reload |
| Enforcer | Reinforcement | 5% additional armor strength |
| Enforcer | Targeting | 5% additional weak-point damage |

Each initial node supports three ranks.

Expand each tree to twelve nodes across four rows. Unlock deeper rows after investing 3, 8 and 15 points in the corresponding tree.

Introduce mutually exclusive specializations at levels 10, 20, 30 and 40.

Skill changes occur in the lobby. Deployment freezes calculated character statistics for that raid.

Respecialization is free through level ten. Later respecialization costs 20 amber multiplied by regional pricing.

## Fast mastery

Preserve the current Fast XP formula.

Add cosmetic mastery milestones every five Fast levels. Track weapon families, movement achievements and extraction records separately.

Fast mastery never contributes to Real levels or economic rewards.

## Acceptance criteria

- [ ] Fast and Real progression remain isolated.
- [ ] A level-one pilot cannot enter advanced Real regions.
- [ ] Promoted characters cannot enter earlier Real brackets.
- [ ] Maximum available skill points cannot be exceeded.
- [ ] Equipment and skill effects are applied authoritatively.
- [ ] Existing Fast XP survives migration.
- [ ] Progression timing is measured against the 25–40-hour campaign target.
