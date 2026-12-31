# 05 — Missions and campaign

## Objective

Create repeatable gameplay objectives and authored stories using shared mission mechanics.

## Mission structure

Each player can have:

- One selected expedition contract.
- One active campaign stage.
- One optional dynamic opportunity.

Progress can overlap.

## Objective types

| Type | Completion event |
|---|---|
| Collect | Acquire specified item or cargo |
| Eliminate | Kill qualifying enemy |
| Destroy | Destroy designated structure |
| Activate | Interact with designated device |
| Discover | Reach or expose a location |
| Deliver | Bring cargo to a destination |
| Defend | Keep a target operational for a duration |
| Escort | Bring a mobile target to safety |
| Extract | Successfully leave the expedition |

## Mission state

```text
Available
→ Accepted
→ Active
→ Objectives complete
→ Awaiting extraction
→ Completed
```

Failure returns repeatable missions to availability and campaign missions to their last committed stage.

Progress is calculated from authoritative gameplay events.

Use stable mission IDs and per-objective progress records. Replace the existing contract completion bitmask for new content.

## Frostline repeatable contracts

| Mission | Requirement | Bonus |
|---|---|---:|
| Salvage | Recover equipment | 3 amber |
| Blackout | Destroy three hostile machines | 6 amber |
| Redline | Extract a Core | 9 amber |
| Dead Frequency | Restore a relay | 7 amber |
| Buried Treasure | Expose a buried cache | 6 amber |
| Demolition | Destroy a guarded depot | 12 amber |
| Bounty | Eliminate a named elite | 15 amber |
| High Voltage | Deliver a power cell | 10 amber |

Count newly recovered equipment for Salvage. Repeatedly dropping and recovering owned items cannot advance it.

## Frostline campaign

| Stage | Objective | Unlock |
|---|---|---|
| First Light | Recover equipment and extract | Dispatch office |
| Dead Air | Restore the radio relay | Survey station |
| Something Below | Recover a buried recorder | Underground intelligence |
| Structural Problems | Collapse the machine depot | Guardian location |
| The Warden | Defeat the guardian and extract its control unit | Regional promotion eligibility |

## Shared objective rules

- Shared destruction can advance objectives for pilots who contributed.
- Individual recovery objectives provide separate mission tokens to eligible participants.
- Physical valuable loot remains contested.
- A pilot joining after an objective becomes unavailable receives an equivalent valid target.
- Unrecoverable objectives are replaced without consuming campaign progress.
- Promotion requires successful extraction.

## Acceptance criteria

- [ ] Missions survive disconnect and reconnect at the correct committed stage.
- [ ] Duplicate gameplay events cannot award duplicate progress.
- [ ] Multiple players can pursue the same campaign stage.
- [ ] One player cannot permanently block another player's campaign.
- [ ] Mission-only cargo permits extraction.
- [ ] Failed raids do not complete extraction-dependent missions.
