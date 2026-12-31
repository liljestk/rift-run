# 15 — Research, equipment and rank

Extends specs 02, 07, 08 and 09. The [level table](../../plans/2026-12-18-progression-and-hourly-prizes.md#real--earn-the-right-to-use-gear)
defines the ten Frostline levels. Fast XP stays separate. The single [case](17-fast-events.md) is the exception to economic isolation.

## Profile and settlement

Preserve old IDs, inventory, amber, Fast XP, wins and campaign. Initialize Real XP and active ticks to zero.
Derive level from XP using the thresholds in 09. Cap at level 10 until promotion exists. Record stable project IDs,
Core count, scrap, circuits, alloy, utility copies and the pinned goal. Keep comparable profile projections and bounded catalogs.
Validate definitions and references at server and WASM startup. Migrate inside the ledger transaction.

| Credit | Extraction | Death or timeout |
|---|---|---|
| Combat | Ordinary hostile 5, elite 20, ordinary cap 100 | 25% of eligible combat and exploration combined, rounded down |
| Exploration | 10 per distinct landmark, cap 50 | Included above |
| Completion | Extract 20, contract 40, campaign 100, qualifying guardian 100 | Zero |
| Materials | Carried quantities, equipment and amber plus contract payout | Lose carried resources |

PvP kills grant no direct Real XP. Disconnect grants no XP. Count active living Real ticks with server-confirmed movement,
actions or objective holds. Ignore idle aim packets, spectating and Fast. Freeze results per expedition. A receipt replay
cannot grant XP, campaign credit, time or inventory twice. Keep pending saves and interrupted checkout recovery from spec 02.

## Two independent checks

Use the higher of family and grade levels, then require a researched family. Armor uses one project per grade for all three slots.
The hook uses its own project. Validate both checks on the server for purchases, building, deployment, pickup, slot changes,
auto-equip and restore. Locked copies remain visible in storage. Carry locked finds in the eight-slot pack with their original
custody tokens. They never attack, absorb damage or replace equipment. Count recovered weapons for Salvage once.

## Workshop commands

Each lobby command carries a request ID and a stable definition ID. Read current balances and prices server-side.
Debit and grant in one transaction. Duplicate commands return the same result. Reject mismatched repeats,
unavailable, unaffordable or already researched projects. No operations during deployment or a pending save.

| Operation | Inputs consumed | Result |
|---|---|---|
| Research | Project Core cost once | Permanent blueprint |
| Build | Recipe ingredients and amber | One copy that can be lost |
| Sell Core | One stored Core | Five amber |
| Equip | Nothing until deployment | Select an eligible owned copy |

Bank intact Cores from the ground, other pilots and guardian. Remove the automatic five amber in every Real source.
Preserve the hunter and Redline. Release unbanked resources for pickup only after loss commits.
Guarantee scrap on starter routes. Source circuits at drones and depots and alloy at guarded and buried caches.
Restrict shop stock to eligible Common items. Keep an entirely Real path to every recipe.

## Acceptance

- [x] Two ordinary extracted contracts earn level 2. Test boundary XP, caps, idle time, disconnects and retries.
- [x] Extract scrap and a Redline Core, research grade 1 for one Core and build a vest for one scrap and four amber.
- [x] A level 2 prize laser is inert until level 6 and research for three Cores. Equip the stored copy without crafting.
- [x] Lose and rebuild the hook without paying twice for research. Exercise forged inputs and concurrent spending.
- [x] Legacy saves and pending journals retain balances and custody. Verify interrupted checkout, staged payout,
  failed Workshop save and committed order replay after restart. P2P never writes the ledger.

See [the tracker](../../../../PROGRESS.md#step-2), rank_test.go, workshop_test.go, upgrade_test.go, recovery_test.go and tests/workshop.spec.js.
The stored laser test starts with an owned copy. Winning a Fast case is covered by the subsequent event milestone.
