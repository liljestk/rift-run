# 03 — Session and multiplayer architecture

## Objective

Support immediate deployment into independently configured, appropriately populated expeditions.

## Room configuration

```go
type RoomKey struct {
    Rules   Ruleset
    Format  RaidFormat
    Region  RegionID
    Tier    int
    RiftRank int
}
```

Each running room additionally has a unique ID, world seed, start tick, remaining time and capacity.

## Game formats

| Property | Frontier | Vault Run | Deep Frontier |
|---|---:|---:|---:|
| Duration | 420 s | 90 s | 480 s |
| Minimum remaining time for admission | 300 s | 75 s | 360 s |
| Initial room capacity | 10 | 6 | 10 |
| Minimum population | 1 | 1 | 1 |

Keep the current server-wide limit of twenty connected profiles during development.

## Match selection

1. Determine the authoritative progression bracket.
2. Find an eligible room with a valid unoccupied spawn.
3. Prefer the most populated eligible room.
4. Create a room immediately when none qualifies.
5. Never mix Fast, Real or incompatible progression tiers.

No queue is required for solo play.

## World sizing

Determine world dimensions when creating a room.

| Expected population | Districts | Width |
|---|---:|---:|
| 1–4 | 4 | 2,560 tiles |
| 5–8 | 6 | 3,840 tiles |
| 9–10 | 8 | 5,120 tiles |

Use recent compatible room occupancy to estimate population. Default to four districts.

Generate enough separated spawn locations for the room's configured capacity. Never resize an active world.

## Networking

Separate existing combined snapshot responsibilities into:

| Message | Frequency |
|---|---|
| Catalog | Connection or content-version change |
| Profile | Connection and persistent changes |
| Lobby | Relevant lobby changes |
| Raid snapshot | Simulation cadence |
| Receipt | Completed or recovered expedition |
| Error | Rejected operation or storage failure |

Keep the existing 160 × 90 visible terrain crop.

Maintain a versioned protocol and update both the browser and P2P transport adapters together.

Use bounded command-specific payload sizes. Preserve compact movement inputs and send equipment, purchasing and skill requests separately.

## Acceptance criteria

- [ ] Solo deployment always succeeds when capacity is available.
- [ ] Late arrivals receive a suitable expedition.
- [ ] Room selection cannot bypass progression restrictions.
- [ ] Empty rooms release resources.
- [ ] Spectating remains functional.
- [ ] Persistent inventory size does not increase normal raid snapshot size.
- [ ] Slow database operations do not block unrelated raid ticks.
