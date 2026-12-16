# Death Screen, Spectating, Kill-Cam & Run Debrief

## Intent
Keep eliminated pilots in the active world as read-only spectators with a clear death banner, replay a short ~3.5s kill-cam when killed by another human pilot, and present a structured post-run status debrief showing everything gained on extraction or lost on death once the pilot exits to the lobby.

## Goals & Non-Goals
- **Goals:**
  - Server-authoritative death attribution (human killer ID & weapon ID, drone, hunter, fall, collapse, gate, timeout) and structured run receipt (`RunReport`) captured before pack drop or deposit.
  - Eliminated pilots enter `Status = "spectating"` and remain in the room (keeping the room alive until no `live` or `spectating` pilots remain, or the timer hits 0).
  - Server-driven spectator focus: defaults to the human killer if alive, otherwise another live pilot, or the death coordinates if no live pilots remain. Spectators can cycle targets or exit via `Input`.
  - Client-side ~3.5s (105-frame) ring buffer of live frames for human kill-cam playback with killer callout and Skip control, transitioning seamlessly into live spectating.
  - Structured post-run debrief in the lobby screen showing what was gained (extraction) or lost (death).
- **Non-Goals:**
  - No server-side full-world replay history or free-roam noclip spectator camera.
  - No persistent cross-session match history or player usernames.

## Approaches Considered
1. **Client-side frame ring buffer (Selected):** Browser buffers the last ~105 live snapshots (~3.5s at 30 Hz) and replays them on human kill before handing off to live server-driven spectating. Zero server memory/bandwidth overhead; fits existing 300-line module limits.
2. **Server-side room replay buffer:** Server records terrain/entity history per room and streams killer-centered frames. Rejected due to high memory/GC cost and module complexity.

## Architecture
- **Go (`spectate.go` + minimal hooks in `raid.go`, `blasts.go`, `enemies.go`, `pursuit.go`, `movement.go`, `gates.go`, `physics.go`, `inventory.go`, `rooms.go`, `main.go`, `snapshot.go`):**
  - `RunReport` struct on `Pilot`: `Outcome`, `Cause`, `KillerID`, `KillerGear`, `Amber`, `Bonus`, `Cores`, `Weapons []int`, `Armor outfit`, `Kills int`.
  - `Pilot` tracks `lastCause`, `killerID`, `killerGear`, `watchID` (spectate target ID), `Report *RunReport`.
  - `Input` adds `Leave bool` and `Watch int` (`-1` prev, `+1` next spectator target).
  - `r.eliminate(p, cause, killerID, killerGear)` captures `RunReport` before `r.drop(p)`, sets `p.Status = "spectating"` (unless disconnect/timeout), and initializes `p.watchID`.
  - `finished(r)` checks for any `live` or `spectating` pilot; when `r.Ticks <= 0`, spectators transition to `"lost"` so the room resets cleanly.
  - `snapshot.go` resolves spectator focus (`r.focusFor(id)`) and includes `WatchID` in `frame`.
- **Browser (`web/spectate.ts`, `web/spectate.css`, `web/debrief.ts`, + minimal hooks in `web/client.ts`, `web/motion.ts`, `web/actors.ts`, `web/scene.ts`, `web/index.html`):**
  - `spectate.ts` manages the 105-frame ring buffer, kill-cam playback state (0.75x speed, killer highlight, Skip button), death banner, and live spectator bar (watching label, Prev/Next target buttons, Exit button / `Esc`).
  - `debrief.ts` renders the structured `#debrief` summary card for `"banked"` (what you got) and `"lost"` (what you lost) right in the post-run lobby view.
