# 08 — Economy and inventory

## Objective

Make successful expeditions valuable without creating inventory-management chores.

## Currency

Amber remains the only general-purpose currency.

Cores retain their current five-amber value, hunter behavior and visibility consequences.

## Pricing

Use the following initial Frostline reference prices.

| Rarity | Weapon purchase | Weapon sale |
|---|---:|---:|
| Common | 3 | 1 |
| Uncommon | 6 | 2 |
| Rare | 15 | 5 |
| Epic | Unavailable | 10 |
| Legendary | Unavailable | 20 |
| Relic | Unavailable | 35 |

Preserve individual pricing for existing basic tools and armor where already defined. Restrict new shop stock to Common through Rare.

Apply regional pricing multiplier `1.5^(tier−1)`, rounded to the nearest whole amber.

Special named items use explicit sale values.

## Inventory actions

Support:

- Equip
- Keep
- Sell
- Sell duplicates
- Favorite
- Save loadout
- Restore loadout

Protect favorite and selected equipment from bulk sales.

When restoring a loadout, use owned copies only. Substitute the current region's free starter equipment for missing selections.

## Transaction rules

- All purchases and sales occur in the lobby.
- The server determines price and ownership.
- Reject negative quantities and unavailable stock.
- Use transaction identifiers to prevent repeated requests.
- Never allow a negative balance.
- A buy-and-sell cycle cannot generate amber.
- Free equipment cannot be sold, banked or multiplied.

## Economic targets

| Expedition | Expected extracted amber |
|---|---:|
| Short recovery | 5–10 |
| Standard | 12–25 |
| Exceptional | 30–60 |

Include mission bonuses and recovered currency in these targets. Track equipment resale separately.

## Acceptance criteria

- [ ] A bankrupt player can immediately deploy.
- [ ] One basic extraction provides a useful purchase.
- [ ] Selling duplicates preserves protected copies.
- [ ] Saved loadouts never cause automatic purchases.
- [ ] Repeated transaction requests cannot create currency.
