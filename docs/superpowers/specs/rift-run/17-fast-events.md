# 17 — Fast competition and hourly postings

Give all Fast pilots the complete temporary catalog, grapple and dash. Use no Real checkout.
Keep existing Fast XP and award a cosmetic milestone every five levels. The case is the only persistent loot in a Fast room.
Local P2P can simulate a contest without paying out server rewards.

## Posting

Derive an hourly posting ID from the UTC server hour and the versioned rotation. Publish the current and next posting
to the lobby on connect and rollover, including start, end, objective, arena, exact reward and Real requirements.
Use local display time. The server owns the clock, including after a restart. No external scheduler is required.

Rotate one weapon copy, one armor piece, an amber amount or a rare component bundle.
Validate IDs and quantities at startup. Check the selected posting ID at join. Show a changed posting before deployment.
Join the fullest eligible room in that hour and format. Keep each active room's original reward and expiry independent of rollover.
One posting may have many rooms. Each room has a distinct claim ID. Personal contracts never create extra cases.

## Case lifecycle

| State | Transition |
|---|---|
| Guarded | Mark the site immediately. Open at 45 seconds in Frontier or 15 in Vault Run, scaled for shortened clocks |
| Available | Resolve a valid nearby pickup once, breaking simultaneous ties by pilot ID |
| Carried | Dedicated slot, visible rival ping, sufficient cargo for extraction. Close admissions on first pickup |
| Dropped | On carrier loss, release the same case after settlement. Move stranded cases to a marked reachable pad |
| Saving | Winning extraction reserves the claim. Death and timeout still win same-tick ties before this transition |
| Paid | Commit the unique claim, actual reward and expedition receipt together. Announce the winner |
| Expired | If nobody extracts it, pay nothing |

Solo rooms keep the full prize and AI guards. The winner receives a single Real stash, locker, bank or material credit.
Real level and research checks still apply. The other pilots may finish personal objectives. Keep the case out of ordinary
gear custody and loot tables. Freeze reward details in the journal so recovery cannot reroll the posting.

## Acceptance

- [x] Two pilots, different contracts, one case. Full pack, simultaneous pickup, death, disconnect, theft and extraction.
- [x] Test rollback, duplicated commands, crash recovery and multiple rooms. At most one durable reward per room.
- [x] Fake the hour boundary with an idle lobby and an active carrier. Check preview, join, stale posting and server restart.
- [x] Verify ordinary loot never reaches Real and offline play cannot produce server claims.
