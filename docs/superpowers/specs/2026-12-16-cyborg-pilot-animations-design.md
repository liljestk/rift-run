# Cyborg Pilot Animations Design

## Intent

Replace the static oval pilot in `web/actors.ts` with a responsive, articulated small human-cyborg whose locomotion, airborne posture, grappling, dashing, and landing react physically to momentum and terrain—while keeping server movement physics (`movement.go`) fast and untouched.

## Goals, Non-Goals, and Anti-Goals

- **Goals**
  - Clear small human-cyborg silhouette (~22–24 px tall at `scale = 6`, aligned with `bodyHeight = 1.5` tiles) with cyan (local) / pink (rival) identity preserved.
  - Smooth procedural states: `idle` (breathing/micro-shift), `walk`, `run` (sprint lean + high-cadence stride), `jump` (knee tuck + thruster kick), `fall` (brace/airborne limbs), `land` (spring compression & recovery), `grapple` (swing alignment toward rope tension), `dash` (horizontal thrust + ghost trail), and `extract` (crouched channeling stance when `Hold > 0`).
  - Terrain-aware 2-bone leg IK probing `f.Rows` so feet plant on slopes, steps, and ledges rather than floating or clipping.
  - Secondary spring physics: landing compression spring, velocity-driven torso lean, and a 3-node trailing tactical scarf/cable.
  - Articulated arms and head tracking aim (cursor for local pilot; active beam, velocity, or facing for remote pilots), plus weapon muzzle recoil.
  - Subtle visual cues from equipped suit/armor/weapon color without cluttering the silhouette.
- **Non-Goals**
  - Changing server movement, acceleration, jump, dash, or grapple physics (`movement.go` stays untouched).
  - Adding new snapshot fields over WebSocket.
  - Replacing `web/gore.ts` death/hit effects.
- **Anti-Goals**
  - Any perceived sluggishness or lag between player input and visual response.
  - Silhouette inflation that misrepresents the pilot hitbox.
  - Heavy per-frame allocations or Canvas effects (`shadowBlur`) that hurt 60 FPS performance with 20 pilots.

## Constraints

- Adhere to `CODING_STANDARDS.md`: split modules before 260 lines (max 300 lines/file, 60 lines/function, complexity 15, nesting 4).
- Client-only rendering change; keep rendering independent of simulation.
- Must pass `npm run check` (strict TypeScript, ESLint zero warnings, production build, Go vet/tests, two-browser Playwright test).

## Approaches

1. **Procedural Articulated Cyborg Rig + Terrain IK & Spring Physics (Selected)**
   - Two-bone analytical leg IK probing `f.Rows`, smoothed client velocity, spring-driven landing compression and 3-node scarf/cable, plus layered Canvas 2D cyborg drawing.
   - *Tradeoffs:* More kinematic math than fixed poses, but adapts seamlessly to arbitrary speeds, destructible slopes, aim angles, and grapple swings at 60 FPS with zero asset overhead.
2. **Pose-Blended Articulated Rig (Rejected)**
   - Same body parts driven by blended pose curves without terrain probing or secondary springs. Simpler, but feet float on uneven terrain and landings/swings feel disconnected.
3. **Pre-rendered Sprite Sheets (Rejected)**
   - Fast blitting, but cannot aim arms/head continuously or match slopes and grapple angles.

## Architecture

- **`web/pilot_rig.ts`** (<260 lines):
  - Holds per-pilot `PilotState` map (pruned for absent pilots and cleared on seed change or teleport jumps > 8 tiles).
  - Estimates smoothed velocity (`vx, vy`) from frame positions and `dt` (clamped to `[4, 50]` ms).
  - Updates stride phase (proportional to horizontal ground speed), landing compression spring (impulse scaled by pre-landing downward speed), torso lean, aim angle, 3-node trailing scarf/cable, and short dash afterimage ring buffer (3 entries).
  - `solveLegIK(hip, foot, thighLen, shinLen, bendDir)` computes knee position analytically with reach clamping.
  - `probeGround(rows, origin, worldX, worldY)` probes `f.Rows` vertically within a small window to snap grounded feet onto slopes/ledges cleanly.
  - Outputs a plain `PilotPose` struct consumed by the renderer.
- **`web/pilot_draw.ts`** (<260 lines):
  - Renders `PilotPose` in layered back-to-front order: dash ghosts → trailing scarf/cable → back thruster & flame → back arm → back leg (thigh, glowing knee joint, shin, armored boot) → pelvis & armored cyborg torso (with glowing chest/spine core and subtle plate accent) → helmeted head (chin/jaw, dome, glowing visor) → front leg → front articulated arm + weapon barrel (with tool accent glow and recoil kick).
  - Keeps health bar above head and preserves cyan (`#38f4ff`) / pink (`#ff4078`) readability.
- **`web/actors.ts` & `web/scene.ts`**:
  - Thread `eye` and `aim` into `drawActors(c, f, now, eye, aim)` so the local pilot aims smoothly at the cursor.
  - Anchor the grapple rope draw origin to the pilot's shoulder/hand area rather than raw center.
  - Replace the static `pilot()` call with `updatePilotRig()` + `drawPilot()`.

## Verification

- Direct unit tests for `web/pilot_rig.ts` covering: 2-bone IK reach/clamping, terrain slope foot probing, locomotion state selection (idle/walk/run/jump/fall/grapple/dash/extract), landing spring impulse, and teleport/seed reset safety.
- Full `npm run check` including strict TypeScript, ESLint, Vite production build, Go tests, and the two-browser Playwright integration test.
