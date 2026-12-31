import { camTilesH, camTilesW } from "./art";
import type { Point } from "./scene";

// Q and the touch tool selector share the same authoritative Real dig intent.
export function moveState(
  keys: ReadonlySet<string>,
  real: boolean,
  firing: boolean,
  hooking: boolean,
) {
  const dig = real && (keys.has("KeyQ") || (keys.has("Dig") && firing));
  return {
    Dash: !real && keys.has("KeyQ"),
    Dig: dig || undefined,
    Assist: document.body.classList.contains("touch"),
    Pick: keys.has("KeyF"),
    Reload: keys.has("KeyR"),
    Select:
      Array.from({ length: 9 }, (_, i) => "Digit" + i).findIndex((key) =>
        keys.has(key),
      ) + 1,
    Left: keys.has("KeyA"),
    Right: keys.has("KeyD"),
    Up: keys.has("KeyW"),
    Down: keys.has("KeyS"),
    Fire: firing && !dig,
    Hook: hooking,
    Jump: keys.has("Space") || keys.has("Flick"),
    Climb: keys.has("Climb"),
    Use: keys.has("KeyE"),
    Boost: keys.has("ShiftLeft") || keys.has("ShiftRight"),
  };
}

// Convert pointer client coordinates to camera-tile space, ignoring collapsed layouts.
export function aimFromEvent(
  canvas: HTMLCanvasElement,
  e: MouseEvent,
  aim: Point,
) {
  const box = canvas.getBoundingClientRect();
  if (box.width <= 0 || box.height <= 0) {
    return;
  }
  aim.X = ((e.clientX - box.left) * camTilesW) / box.width;
  aim.Y = ((e.clientY - box.top) * camTilesH) / box.height;
}
