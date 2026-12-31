# 07 — Equipment and loot

## Objective

Deliver deep equipment progression through complete, memorable items.

## Equipment model

Separate permanent item identity from the physical copy carried during a raid.

```go
type ItemKey struct {
    DefinitionID int
    RegionTier   int
    RiftRank     int
}

type FieldItem struct {
    InstanceID uint64
    Key        ItemKey
    Magazine   Magazine
    Durability int
    Charges    int
}
```

Stored identical items stack by `ItemKey`. Physical state belongs to individual field copies.

## Equipment slots

- Primary weapon
- Free backup weapon
- Helmet
- Vest
- Greaves
- Suit
- Utility

Retain eight field-pack slots. A deployed primary occupies one slot. Armor and equipped utility occupy dedicated slots.

## Rarity definitions

| Rarity | Intended value |
|---|---|
| Common | Reliable baseline |
| Uncommon | Improved specialization |
| Rare | Strong behavior |
| Epic | Powerful combinations |
| Legendary | Build-defining behavior |
| Relic | Unique endgame mechanics |

Preserve all existing 340 equipment catalog entries.

Generate new equipment definitions independently from the existing firing-pattern formula.

## Power progression

Initial regional scaling:

| Tier | Power multiplier |
|---|---:|
| 1 | 1.00 |
| 2 | 1.20 |
| 3 | 1.44 |
| 4 | 1.73 |
| 5 | 2.07 |

Apply multipliers to weapon damage and armor strength. Keep projectile speed, blast radius, ammunition, movement and special effects individually balanced.

Use the same calculation for displayed and authoritative statistics.

## Initial loot weights

| Rarity | Ordinary | Guarded | Elite |
|---|---:|---:|---:|
| Common | 55% | 10% | 0% |
| Uncommon | 28% | 30% | 10% |
| Rare | 13% | 40% | 45% |
| Epic | 3.5% | 17% | 35% |
| Legendary | 0.5% | 3% | 10% |

Named equipment uses separate source-specific tables.

Relics are restricted to endgame encounters.

## Initial named weapons

| Weapon | Source | Special behavior |
|---|---|---|
| Last Avalanche | Frostline guardian | Disturbs loose material above impact |
| Landlord | Machine depot | Increased structural damage and debris ejection |
| Dinner Bell | Hidden research bunker | Consecutive kills release explosive mechanical chickens |

Every special behavior must obey existing projectile, particle and secondary-explosion limits.

## Initial utilities

| Utility | Charges | Effect |
|---|---:|---|
| Medical injector | 2 | Restore 30 HP |
| Survey pulse | 3 | Reveal nearby buried discoveries for six seconds |
| Remote charge | 2 | Place and detonate a directional explosive |

Use `G` on desktop and a dedicated touch action.

Charges persist when transferred between players during a raid. Storage replenishes recovered utilities.

## Acceptance criteria

- [ ] Existing equipment remains compatible.
- [ ] Field transfers preserve ammunition, charges and armor durability.
- [ ] Full packs never silently discard equipment.
- [ ] Touch assistance cannot automatically replace valuable equipment.
- [ ] Loot distributions pass seeded statistical tests.
- [ ] Named equipment has identifiable acquisition sources.
