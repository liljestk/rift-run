import type { Frame, Point } from "./scene";
import { scale, camWidth, camHeight } from "./art";

export type Weather = {
  Condition?: "normal" | "blizzard" | "seismic";
  Tremor?: number;
};

export function forecast(f: Frame) {
  if (f.Condition === "blizzard") {
    return "Blizzard";
  }
  if (f.Condition === "seismic") {
    const ticks = f.Tremor ?? 0;
    if (ticks > 0) {
      return "Tremor in " + Math.ceil(ticks / f.Hz) + "s";
    }
    return ticks < 0 ? "Tremor" : "Seismic activity";
  }
  const me = f.Players[f.ID];
  return me?.Hidden && !me.Cores ? "Shadow" : "";
}

// Only environmental sounds lose their high-distance presence. Warnings,
// extraction feedback and the pilot's own weapon always use full gain.
export function distanceGain(f: Frame, points: readonly Point[]) {
  if (f.Condition !== "blizzard" || !points.length) {
    return 1;
  }
  const me = f.Players[f.ID];
  let nearest = Infinity;
  for (const p of points) {
    nearest = Math.min(nearest, Math.hypot(me.X - p.X, me.Y - p.Y));
  }
  return Math.min(1, Math.max(0.2, 1 - (nearest - 12) / 65));
}

// Two batched strokes cover the entire storm. No particle objects are retained.
export function flurries(
  c: CanvasRenderingContext2D,
  f: Frame,
  eye: Point,
  now: number,
) {
  const t = now / 1000;
  const wind = 18 * Math.sin(t * 1.35);
  c.save();
  c.lineCap = "round";
  for (let layer = 0; layer < 2; layer++) {
    c.strokeStyle = layer ? "#effcffca" : "#d4f1ff8a";
    c.lineWidth = layer ? 1.65 : 1;
    c.beginPath();
    const speed = layer ? 150 : 84;
    for (let i = 1; i <= 180; i++) {
      const x =
        (i * 257.33 +
          wind +
          eye.X * (-2 - layer) +
          t * speed +
          camWidth * 100) %
        camWidth;
      const y =
        (i * 119.48 +
          4 * Math.sin(i + t * 2) -
          eye.Y * 3 +
          t * (27 + layer * 11) +
          camHeight * 100) %
        camHeight;
      const line = f.Depth?.CavernLine;
      const col = Math.floor(eye.X + x / scale) - f.Origin.X;
      const row = Math.floor(eye.Y + y / scale) - f.Origin.Y;
      if (
        (line !== undefined && eye.Y + y / scale > line) ||
        f.Rows[row]?.[col] === "#"
      ) {
        continue;
      }
      c.moveTo(x, y);
      c.lineTo(x + 2 + layer * 3, y + 1.5);
    }
    c.stroke();
  }
  c.restore();
}

// Fog covers terrain and actors before markers and warnings are drawn.
export function whiteout(
  c: CanvasRenderingContext2D,
  f: Frame,
  focus: Point,
  eye: Point,
  sx: number,
  sy: number,
) {
  if (f.Condition !== "blizzard") {
    return;
  }
  const depth = f.Depth;
  const cover = depth
    ? Math.max(
        0,
        Math.min(1, 1 - (focus.Y - depth.CavernLine) / depth.Lighting.FadeRows),
      )
    : 1;
  if (cover <= 0) {
    return;
  }
  c.save();
  c.globalAlpha = cover;
  c.scale(sx, sy);
  const x = (focus.X - eye.X) * scale;
  const y = (focus.Y - eye.Y) * scale;
  const fog = c.createRadialGradient(x, y, 76, x, y, 436);
  fog.addColorStop(0, "#a4d5fb00");
  fog.addColorStop(0.5, "#b5d9ee5e");
  fog.addColorStop(1, "#e2f5ffc2");
  c.fillStyle = fog;
  c.fillRect(0, 0, camWidth, camHeight);
  c.restore();
}
