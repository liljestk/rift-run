# 06 — Combat and encounters

## Objective

Increase tactical depth while preserving responsive movement and physical destruction.

## Combat rules

- Full equipment and skill effectiveness applies to pilots and machines.
- PvP is enabled throughout every active expedition.
- No formal teams or protected alliances.
- Equipment never grants immunity to all environmental hazards.
- Critical attacks have visible or audible warnings.
- Real combat must remain survivable without dash.

## Encounter director

Control spawning using regional encounter budgets.

Initial Frostline budget costs:

| Enemy | Cost |
|---|---:|
| Mite | 1 |
| Scout | 2 |
| Walker | 3 |
| Leaper | 3 |
| Digger | 4 |
| Sentry | 4 |
| Sniper | 5 |
| Shield carrier | 6 |
| Repair drone | 5 |
| Colossus | 12 |

Allocate ten points for a standard encounter and twenty-four for a fortified site. Elite variants cost twice their normal value.

Reuse current enemy simulation limits and add an explicit maximum of 96 ordinary active hostiles per Frontier room.

Additional encounters wait when their budget is exhausted.

## First new enemies

### Shield carrier

Protects nearby enemies using a directional barrier.

- Exposed from behind.
- Vulnerable to terrain collapse.
- Shield temporarily fails after sustained damage.

### Repair drone

Restores nearby damaged machines.

- Emits a visible repair beam.
- Breaks its connection when line of sight is blocked.
- Cannot heal guardians or other repair drones.

## Guardian framework

Every guardian defines:

- Home landmark
- Health and engagement radius
- Attack phases
- Vulnerable components
- Telegraph durations
- Environmental effects
- Contribution rules
- Reward table

### First guardian — The Warden

A heavy industrial mech guarding the Frostline machine depot.

**Phase one**

- Patrols the depot.
- Fires telegraphed bursts.
- Uses short-range ground stomps.
- Exposes vulnerable leg joints while firing.

**Phase two**

Triggered below 50% health.

- Breaches nearby structures.
- Launches explosive barrages.
- Temporarily exposes its central reactor.

Initial solo health is 900 HP. Add 40% of base health per additional participant detected in the engagement area at first damage, capped at four participants.

Retain the existing contribution model with qualifying personal rewards, contested wreckage and extraction requirements.

Preserve the Leviathan in Vault Run and later introduce it as the fifth regional guardian.

## Informal alliances

Add four quick signals:

- Friendly
- Danger
- Help
- Extract

Signals display locally for three seconds within 160 tiles. Limit each pilot to one signal every two seconds.

## Acceptance criteria

- [ ] All guardians can be completed solo.
- [ ] Environmental damage remains meaningful.
- [ ] Attack telegraphs work on mobile.
- [ ] Killing a guardian cannot duplicate rewards.
- [ ] Every guardian contribution is tied to a deployment.
- [ ] Combat remains functional if an encounter destroys its original landmark.
