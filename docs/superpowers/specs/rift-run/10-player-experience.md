# 10 — Lobby, HUD and player experience

## Objective

Make a deep RPG accessible within seconds.

## Main lobby

```text
┌───────────────────────────────────────────────┐
│ RIFT RUN                 Pilot · Level · ◆   │
├───────────────────────────────────────────────┤
│                                               │
│          Animated Haven settlement            │
│                                               │
│   FAST / REAL             FROSTLINE            │
│   Frontier                Blizzard             │
│                                               │
│   Mission: Dead Air                            │
│   Restore the abandoned relay                 │
│                                               │
│   Equipment             Risk: 18 ◆             │
│                                               │
│             [ DROP IN ]                        │
│                                               │
├───────────────────────────────────────────────┤
│ Loadout   Missions   Skills   Journal   Shop  │
└───────────────────────────────────────────────┘
```

Retain existing typography, cyan selection, gold deployment action and visual clarity.

## Secondary screens

### Loadout

- Equipped items.
- Recommended replacements.
- Direct statistical comparison.
- Recently recovered items.
- Three saved kits.
- Estimated equipment risk.

### Missions

- Current contract.
- Campaign progress.
- Optional opportunities.
- Regional guardian intelligence.

### Skills

- Three visible branches.
- Current and next-rank effects.
- Remaining points.
- Specialization and respec controls.

### Journal

- Equipment collection.
- Enemy discoveries.
- Landmark discoveries.
- Regional completion.
- Achievements and personal records.

## HUD

Keep the central playfield clear.

Persistent elements:

- Health and armor
- Equipped weapon and ammunition
- Utility charges
- Raid timer
- Current objective
- Carried amber
- Extraction direction

Use native-resolution markers for world interactions. Keep detailed item comparisons in the pack.

## Debrief

Every terminal expedition displays:

- Outcome and cause
- Equipment recovered or lost
- Amber balance changes
- XP gained
- Mission progress
- Significant discoveries
- Recommended next objective

Primary action is **Deploy again**.

Retain kill-cam playback and live spectating. Allow immediate return to the lobby.

## Onboarding

Offer three introductory Fast missions:

1. Collect and extract.
2. Climb and excavate.
3. Recover a Core and evade a hunter.

Explain the Real equipment-loss rules before the first persistent deployment.

## Accessibility

- Independent sound and music controls.
- Camera shake intensity.
- Reduced flashes.
- Adjustable gore.
- Visible equivalents for important audio warnings.
- Touch-compatible inventory and progression screens.
- Color-independent interaction icons.

## Acceptance criteria

- [ ] Returning players can deploy with one action.
- [ ] Redeployment takes under ten seconds.
- [ ] Every mandatory interaction works on touch.
- [ ] Equipment loss is clearly communicated.
- [ ] Small screens retain readable objectives and extraction information.
- [ ] WebGL and Canvas fallback rendering remain functional.
