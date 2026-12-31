# 02 — Persistence and equipment custody

## Objective

Provide reliable progression and inventory ownership across deployments, deaths, purchases, disconnects and server restarts.

## Storage

Introduce a server-only SQLite storage implementation behind a repository interface.

Keep database dependencies out of the WASM build.

### Persistent entities

| Entity | Responsibility |
|---|---|
| Profiles | Identity, bank, schema version |
| Characters | Real XP, level, region and specialization |
| Inventory | Equipment definitions, tiers and quantities |
| Loadouts | Three saved equipment selections |
| Skills | Allocated skill ranks |
| Missions | Campaign and objective progress |
| Collections | Discoveries and achievements |
| Expeditions | Deployment identity and lifecycle |
| Receipts | Final settlement and reward details |
| World projects | Shared event progress |

## Expedition lifecycle

```text
Lobby
  → Checkout
  → Active
  → Extracted / Eliminated / Timeout / Abandoned
  → Settlement pending
  → Settled
  → Lobby
```

### Checkout

Within one transaction:

1. Validate profile and requested equipment.
2. Reject existing active deployments.
3. Validate progression bracket.
4. Reserve a valid raid destination.
5. Remove deployed equipment from storage.
6. Create a unique expedition record.
7. Commit before entering the simulation.

Failed checkout leaves inventory unchanged.

### Settlement

- Identify settlement by expedition ID.
- Persist the terminal outcome and its calculated rewards.
- Apply inventory, currency, XP and campaign changes atomically.
- Return the committed receipt for duplicate requests.
- Retry failed writes without duplicating rewards.
- Prevent redeployment while settlement remains unresolved.

### Equipment custody

Assign temporary unique identities to deployed and newly generated valuable items.

Track transfers involving:

- Deployment
- World generation
- Pickup
- Drop
- Armor replacement
- Destruction
- Extraction

Durably record transfers that move checked-out ownership between pilots before subsequent banking.

Recovery must never restore an item to its original owner after another pilot has successfully extracted it.

### Disconnect handling

- A normal disconnect retains the current Real forfeiture rule.
- Remaining pilots can recover dropped items.
- Verified server failure restores unclaimed checked-out equipment.
- Successfully settled equipment remains with its receiving profile.
- Unextracted generated loot disappears when an interrupted raid is discarded.

## Migration

Import existing JSON profiles once.

Preserve:

- Profile identities
- Amber balances
- Fast XP
- Owned weapons
- Owned armor
- Extraction counts
- Existing contract completion
- Achievement progress

Assign existing equipment to regional tier one. Start Real characters at level one.

Create validated backups and record completed imports. Never overwrite original profiles during migration.

## Acceptance criteria

- [ ] Repeating settlement produces identical results.
- [ ] Storage failure cannot falsely report successful extraction.
- [ ] Restarting during checkout cannot duplicate equipment.
- [ ] Transferred equipment survives recovery correctly.
- [ ] Two simultaneous connections cannot deploy one profile twice.
- [ ] Existing profiles migrate without losing inventory.
- [ ] P2P builds contain no database dependency.
