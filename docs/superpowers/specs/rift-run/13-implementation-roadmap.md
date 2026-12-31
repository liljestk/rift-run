# 13 — Implementation sequence

The [implementation tracker](../../../../PROGRESS.md#active-implementation-tracker) breaks M6–M11 into playable increments.
Specs 14–19 cover the current Real survival and Fast competition plan. They supersede conflicting targets below.

Each milestone should be independently playable and reviewable.

| Milestone | Work | Dependencies |
|---|---|---|
| M0 | Regression tests and performance baselines | Existing game |
| M1 | Content definitions and validation | M0 |
| M2 | Reliable persistence and migration | M0 |
| M3 | Configurable sessions and seven-minute Frontier | M1, M2 |
| M4 | Frostline generation and landmarks | M3 |
| M5 | Missions and campaign engine | M4 |
| M6 | Equipment tiers and inventory transactions | M1, M2 |
| M7 | Economy and saved loadouts | M6 |
| M8 | Character progression and initial skills | M5, M6 |
| M9 | Encounter director and Warden | M4, M6 |
| M10 | Haven, HUD, onboarding and debrief | M5–M9 |
| M11 | Frostline balancing and private playtest | M10 |
| M12 | Additional regions and campaign chapters | M11 |
| M13 | Endgame and operations | M12 |
| M14 | Community projects | M13 |
| M15 | Private release stabilization | M14 |
| M16 | Public multiplayer preparation | Successful private release |

## First release candidate — Frostline

The immediate development target is M11.

| Content | Required |
|---|---:|
| Complete region | 1 |
| District templates | 4 |
| Unique landmarks | 6 |
| Campaign missions | 5 |
| Repeatable contracts | 8 |
| Environmental conditions | 3 |
| Dynamic events | 3 |
| New enemy variants | 2 |
| Regional guardians | 1 |
| Named legendary weapons | 3 |
| Utilities | 3 |
| Character levels | 10 |
| Initial skill nodes | 9 |
| Saved loadouts | 3 |
| Extraction types | 3 |

The three initial dynamic events are a crashed supply transport, an exposed underground vault and an escaped elite machine.

## Frostline release gate

Expand to additional regions when playtesting demonstrates:

- Successful solo and multiplayer gameplay.
- Meaningful choices between early extraction and deeper exploration.
- Reliable equipment and progression persistence.
- Multiple viable character builds.
- A sustainable economy.
- Enjoyable recovery after death.
- Repeated expeditions with materially different experiences.
- Stable desktop, mobile and offline functionality.
