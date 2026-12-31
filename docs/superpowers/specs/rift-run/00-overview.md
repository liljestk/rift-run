# 00 — Architecture and design review

## Review findings

The original plan has a strong direction. The main implementation risk is introducing progression, content and infrastructure simultaneously.

The existing game already has substantial capabilities worth preserving.

| System | Current state | Decision |
|---|---|---|
| Terrain physics | Advanced | Extend |
| Movement | Fast and Real implemented | Preserve |
| Weapons | 340 catalog entries | Extend item model |
| Enemy AI | Ten hostile archetypes | Extend |
| Bosses | Leviathan implemented | Generalize |
| Extraction | Functional | Expand |
| Economy | Basic purchases and persistent inventory | Redesign around existing custody rules |
| Missions | Three fixed contracts | Replace with extensible mission engine |
| World generation | Five biomes, repetitive districts | Refactor |
| Progression | Fast XP and basic achievements | Expand |
| Persistence | Individual JSON profiles | Migrate |
| Multiplayer | Four fixed rooms | Refactor |
| Offline P2P | Functional Go/WASM simulation | Preserve |
| Mobile support | Functional | Maintain parity |

## Problems to resolve before expansion

| Priority | Finding | Resolution |
|---|---|---|
| P0 | Settlement is marked complete before storage succeeds | Durable, retryable settlement |
| P0 | Server recovery could duplicate equipment transferred between pilots | Track expedition item custody |
| P0 | Growing profiles would increase every snapshot | Separate profile and simulation messages |
| P0 | World width and room structure are hardcoded | Introduce configurable world and room definitions |
| P1 | Every starting district has substantially identical progression | Procedural landmark layouts |
| P1 | Existing extraction requires equipment or currency | Allow completed mission cargo |
| P1 | Existing weapon rarity determines firing pattern | Separate future rarity and behavior definitions |
| P1 | Campaign targets can be destroyed by other pilots | Provide objective recovery rules |
| P1 | Regional progression could divide a small player population | Immediate solo deployment and compact worlds |
| P1 | The current boss is positioned using fixed coordinates | Landmark-relative guardian placement |

## Changes to the original plan

- Introduce data-driven content before producing additional regions.
- Implement persistence reliability before introducing valuable character progression.
- Build one complete region before expanding the campaign.
- Keep the existing Leviathan available while developing regional guardians.
- Introduce Deep Frontier as a Frontier difficulty configuration.
- Keep character progression independent of the existing Fast XP field.
- Defer community projects until individual progression is proven.
- Avoid implementing public infrastructure during private playtesting.

## Architectural invariants

- Go owns gameplay, inventory, combat, rewards and progression.
- TypeScript owns presentation, input and rendering.
- Simulations advance at 30 Hz.
- One writer owns each raid.
- All queues, generated entities and payloads have explicit bounds.
- Existing numeric equipment IDs remain stable.
- Offline P2P cannot affect persistent progression.
- Existing reference projects remain untouched.
- All new gameplay modules receive direct tests.
