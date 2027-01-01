// Persistent organic terrain bloodstains, floor puddles and animated oozing wall/ceiling drips.
import { scale } from "./art";
import type { Frame } from "./scene";

type Paint = CanvasRenderingContext2D;

export type Stain = {
  tx: number;
  ty: number;
  ox: number;
  oy: number;
  r: number;
  drip: number;
  maxDrip: number;
  pool: boolean;
  ceiling: boolean;
  seed: number;
  color: string;
};

const maxStains = 560;

export function solidCell(f: Frame, wx: number, wy: number): boolean {
  const row = Math.floor(wy) - f.Origin.Y;
  const col = Math.floor(wx) - f.Origin.X;
  const ch = f.Rows[row]?.[col];
  return Boolean(ch && ch !== ".");
}

export function addStain(
  stains: Stain[],
  f: Frame,
  wx: number,
  wy: number,
  r: number,
  color: string,
) {
  if (stains.length >= maxStains) {
    stains.shift();
  }
  const tx = Math.floor(wx);
  const ty = Math.floor(wy);
  const airAbove = !solidCell(f, tx + 0.5, ty - 0.5);
  const airBelow = !solidCell(f, tx + 0.5, ty + 1.5);
  const pool = airAbove && !airBelow;
  stains.push({
    tx,
    ty,
    ox: (wx - tx) * scale,
    oy: (wy - ty) * scale,
    r: Math.min(3.8, r * 0.72),
    drip: 0.4,
    maxDrip: pool ? r * 0.5 : r * (1.8 + Math.random() * 3.4),
    pool,
    ceiling: airBelow,
    seed: Math.random() * Math.PI * 2,
    color,
  });
}

function drawSplatterCluster(c: Paint, px: number, py: number, s: Stain) {
  c.fillStyle = s.color;
  c.globalAlpha = 0.58;
  c.beginPath();
  if (s.pool) {
    c.ellipse(
      px,
      py - 0.3,
      s.r * 1.35,
      Math.max(0.9, s.r * 0.36),
      0,
      0,
      Math.PI * 2,
    );
  } else {
    c.ellipse(px, py, s.r * 1.05, s.r * 0.75, s.seed, 0, Math.PI * 2);
  }
  c.fill();
  const satX = px + Math.cos(s.seed) * s.r * 1.2;
  const satY = py + Math.sin(s.seed) * s.r * 0.9;
  c.beginPath();
  c.arc(satX, satY, Math.max(0.7, s.r * 0.34), 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#b82434";
  c.globalAlpha = 0.16;
  c.beginPath();
  c.ellipse(
    px - s.r * 0.25,
    py - s.r * 0.25,
    s.r * 0.4,
    s.r * 0.22,
    0,
    0,
    Math.PI * 2,
  );
  c.fill();
}

export function paintStains(
  c: Paint,
  f: Frame,
  stains: Stain[],
  dt: number,
  onCeilingDrip: (wx: number, wy: number, color: string) => void,
) {
  c.save();
  for (let i = stains.length - 1; i >= 0; i--) {
    const s = stains[i];
    const ch = f.Rows[s.ty - f.Origin.Y]?.[s.tx - f.Origin.X];
    if (ch === undefined) {
      continue; // Off-screen: keep it for later.
    }
    if (ch === ".") {
      stains.splice(i, 1); // The stained tile was destroyed.
      continue;
    }
    if (s.drip < s.maxDrip) {
      s.drip = Math.min(s.maxDrip, s.drip + dt * (s.ceiling ? 4.8 : 2.6));
    } else if (s.ceiling && Math.random() < dt * 0.32) {
      onCeilingDrip(s.tx + s.ox / scale, s.ty + 1.05, s.color);
    }
    const px = s.tx * scale + s.ox;
    const py = s.ty * scale + s.oy;
    drawSplatterCluster(c, px, py, s);
    if (!s.pool && s.drip > 0.6) {
      c.fillStyle = s.color;
      c.globalAlpha = 0.76;
      const w = Math.max(1, s.r * 0.36);
      c.fillRect(px - w * 0.5, py, w, s.drip);
      c.beginPath();
      c.arc(px, py + s.drip, w * 0.68, 0, Math.PI * 2);
      c.fill();
    }
  }
  c.restore();
}
