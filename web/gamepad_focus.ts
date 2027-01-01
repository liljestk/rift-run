// Pure spatial focus scoring, select option stepping, and reticle raycast math.
import type { Point } from "./scene";

export type Dir = "up" | "down" | "left" | "right";
export type Rect = { left: number; top: number; right: number; bottom: number };

export function readNavDirection(
  pad: {
    axes: readonly number[];
    buttons: readonly { pressed: boolean; value: number }[];
  },
  threshold = 0.25,
  stick = 0.5,
): Dir | null {
  const down = (i: number) => {
    const b = pad.buttons[i];
    return Boolean(b && (b.pressed || b.value > threshold));
  };
  if (down(12) || (pad.axes[1] ?? 0) < -stick) {
    return "up";
  }
  if (down(13) || (pad.axes[1] ?? 0) > stick) {
    return "down";
  }
  if (down(14) || (pad.axes[0] ?? 0) < -stick) {
    return "left";
  }
  if (down(15) || (pad.axes[0] ?? 0) > stick) {
    return "right";
  }
  return null;
}

export function reticlePoint(
  origin: Point,
  rows: readonly string[],
  me: Point,
  dir: Point,
  maxTiles = 14,
): Point {
  for (let t = 0.5; t <= maxTiles; t += 0.5) {
    const x = me.X + dir.X * t;
    const y = me.Y + dir.Y * t;
    if (rows[Math.floor(y) - origin.Y]?.[Math.floor(x) - origin.X] === "#") {
      return { X: x, Y: y };
    }
  }
  return { X: me.X + dir.X * maxTiles, Y: me.Y + dir.Y * maxTiles };
}

export function eligibleWeaponSlots(
  backup: number,
  bag: readonly number[] | null | undefined,
  isLocked: (weaponId: number) => boolean,
): number[] {
  const slots = [0];
  void backup;
  (bag ?? []).forEach((id, i) => {
    if (!isLocked(id)) {
      slots.push(i + 1);
    }
  });
  return slots;
}

export function stepSelectIndex(
  options: readonly { disabled: boolean }[],
  current: number,
  delta: -1 | 1,
): number {
  const n = options.length;
  for (let step = 1; step <= n; step++) {
    const idx = (((current + delta * step) % n) + n) % n;
    if (!options[idx].disabled) {
      return idx;
    }
  }
  return current;
}

export function pickSpatialTarget(
  origin: Rect,
  candidates: readonly Rect[],
  dir: Dir,
): number {
  const ox = (origin.left + origin.right) / 2;
  const oy = (origin.top + origin.bottom) / 2;
  let best = -1;
  let bestScore = Infinity;
  for (let i = 0; i < candidates.length; i++) {
    const c = candidates[i];
    const dx = (c.left + c.right) / 2 - ox;
    const dy = (c.top + c.bottom) / 2 - oy;
    const primary =
      dir === "right" ? dx : dir === "left" ? -dx : dir === "down" ? dy : -dy;
    const perp =
      dir === "left" || dir === "right" ? Math.abs(dy) : Math.abs(dx);
    if (primary <= 4 || perp > primary * 2.5 + 48) {
      continue;
    }
    const score = primary + perp * 2.5;
    if (score < bestScore) {
      bestScore = score;
      best = i;
    }
  }
  return best;
}
