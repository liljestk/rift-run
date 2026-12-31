# 19 — Player journey and usability

Extends 10. Treat the screen and input states below as acceptance criteria for each gameplay change.
Use one prominent next action. Retain the pale blue lobby, cyan selection, gold action and mint exit styling.

## First-run prototype

| Step | Player sees | Primary action |
|---|---|---|
| Play | Real · Frontier · Foothills · duration · modest loot · handgun and rope · nothing owned at risk | Deploy |
| Spawn | Salvage · Recover one field weapon · nearby shelter marker | Pick up |
| Find | Item name, grade, usable or stored, reward at risk and closest known bunker | Return or take the Core detour |
| Exit | Clear approach, hold progress and interruption reason | Hold to extract |
| Saving | Pending rewards and reconnect status | Wait for committed receipt |
| Debrief | Saved and lost items, XP earned, active minutes, unlocked projects and one next goal | Deploy again or inspect new project |

## Screen contracts

- **Missions.** Separate contract, campaign and hourly event. Show reward, danger, duration, likely finds and unavailable reasons.
  Preserve selection on return. Show posting time separately from raid time. Switching mode updates all stakes and controls together.
- **Loadout.** Remember choices separately by mode. Show owned count, spares, lost gear risk and direct comparisons.
  Offer family filters for Fast and a free fallback in Real. Never substitute a purchase.
- **Progress.** Show committed Real XP, next threshold, tier time and requirements independently of Fast mastery.
  Link unlocked projects directly to the Workshop. Do not promise an upgrade while the receipt is pending.
- **Workshop.** Prioritize ready projects. Show level, Cores, material shortfall, sources, current balances and balances after spending.
  Pin one target. Link a missing input to a suitable mission and label that find during play. Show Research, Build and Equip separately.
  Disable duplicate spending while saving, retain selection on errors and skip building when a usable copy is owned.
- **Field.** Keep center clear. Always show health, ammo, objective, timer and exit direction.
  Prioritize breath, heat and threat warnings over loot. Show rope placement and an explicit release action.
  Use distinct icons for a Core and the case. Show explored shafts, depth, return paths and hazards on the map.
- **Return.** Preserve kill-cam, spectator controls and last mission. Explain cause of loss. Show profile changes only after commit.
  After a loss, offer the free recovery loadout. Keep a valid repeat deployment one action away.

## Verification

- [ ] Browser tests cover keyboard, touch, reconnect, failed save, narrow landscape and Canvas fallback.
  Keep focus visible, touch targets at least 44 CSS pixels and essential cues independent of hover, color and sound.
- [x] Follow the pinned hook from level 3 through Redline, research, circuit recovery, building, equipping and replacement.
- [x] Win a locked laser in Fast, inspect its exact requirements, unlock it in Real and equip without paying construction costs.
- [ ] At least four of five first-time testers can pick a mission, use the rope, extract and explain their next unlock without help.
  Repeat with funded profiles for research and building. Target under ten seconds for returning pilots to redeploy.
