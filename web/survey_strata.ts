// Survey Map 4-stratum cross-section, natural entryways, and Surge exit markers.
import type { Frame, Gate, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
const ice = "#88edff";
const mint = "#8cf6c9";
const gold = "#ffd383";
const red = "#ff5a72";
const deepY = 380;
const sans = '700 12px "Space Grotesk",sans-serif';

export type StratumCuts = readonly [number, number, number, number, number];

export function stratumCuts(maxY: number): StratumCuts {
  return maxY >= 1100 ? [0, 300, 580, 880, maxY] : [0, 262, 490, 700, maxY];
}

export function hasMagma(
  f: Pick<Frame, "Real" | "Tier" | "SectorID" | "Sectors">,
): boolean {
  const sec = f.SectorID
    ? f.Sectors?.find((s) => s.ID === f.SectorID)
    : undefined;
  return sec ? sec.HasMagma : !f.Real || f.Tier >= 3;
}

function gateMarkerColor(g: Gate, isFinal: boolean) {
  if (g.Sealed) {
    return red;
  }
  if ((g.SealSec ?? 0) > 0 || g.Wait) {
    return gold;
  }
  return isFinal ? "#75ffdc" : mint;
}

function drawEntryways(
  c: Paint,
  f: Frame,
  x0: number,
  dw: number,
  w: number,
  h: number,
) {
  const maxY = Math.max(450, f.Size.Y);
  c.save();
  c.beginPath();
  c.rect(0, 0, w, h);
  c.clip();
  c.strokeStyle = "#88edffaa";
  c.lineWidth = 1.6;
  c.setLineDash([3, 2]);
  for (const e of f.Entryways ?? []) {
    if (e.SurfaceX < x0 - 40 || e.SurfaceX > x0 + dw + 40) {
      continue;
    }
    const sx = ((e.SurfaceX - x0) / dw) * w;
    const sy = (e.SurfaceY / maxY) * h;
    const bx = ((e.BottomX - x0) / dw) * w;
    const by = (e.BottomY / maxY) * h;
    c.beginPath();
    c.moveTo(sx, sy);
    c.lineTo(bx, by);
    c.stroke();
    c.fillStyle = ice;
    c.fillRect(sx - 1.5, sy - 1.5, 3, 3);
  }
  c.restore();
}

function drawGateRing(
  c: Paint,
  g: Gate,
  gx: number,
  gy: number,
  isFinal: boolean,
  pulse: number,
) {
  if (g.Sealed) {
    return;
  }
  if (isFinal) {
    c.save();
    c.strokeStyle = `rgba(117, 255, 220, ${pulse.toFixed(2)})`;
    c.lineWidth = 1.6;
    c.beginPath();
    c.arc(gx, gy, 5.5 + pulse * 2.5, 0, Math.PI * 2);
    c.stroke();
    c.restore();
    return;
  }
  if ((g.SealSec ?? 0) > 0) {
    c.strokeStyle = gold;
    c.lineWidth = 1.3;
    c.beginPath();
    c.arc(gx, gy, 5, 0, Math.PI * 2);
    c.stroke();
  }
}

function drawCrossSectionGates(
  c: Paint,
  f: Frame,
  x0: number,
  dw: number,
  w: number,
  h: number,
  now: number,
) {
  const maxY = Math.max(450, f.Size.Y);
  const finals = new Set(f.Surge?.Phase === 3 ? (f.Surge.Final ?? []) : []);
  const pulse = 0.55 + 0.45 * Math.sin(now * 0.008);
  for (const g of f.Gates) {
    if (g.X < x0 || g.X >= x0 + dw) {
      continue;
    }
    const gx = ((g.X - x0) / dw) * w;
    const gy = (g.Y / maxY) * h;
    const isFinal = finals.has(g.ID);
    const col = gateMarkerColor(g, isFinal);
    drawGateRing(c, g, gx, gy, isFinal, pulse);
    const special = g.Sealed || (g.SealSec ?? 0) > 0 || isFinal;
    if (g.Kind === "lift" && g.Y >= deepY) {
      c.fillStyle = col;
      c.fillRect(gx - 2, gy - 2, 5, 5);
    } else if (special) {
      c.fillStyle = col;
      c.fillRect(gx - 2, gy - 3, 4, 6);
    }
  }
}

function drawBands(
  c: Paint,
  f: Frame,
  idx: number,
  w: number,
  h: number,
  now: number,
) {
  const maxY = Math.max(450, f.Size.Y);
  const magma = hasMagma(f);
  const cuts = stratumCuts(maxY);
  const col = ["#1b4557", "#153647", "#122738", magma ? "#3b1d20" : "#0f1f2f"];
  for (let i = 0; i < 4; i++) {
    const y0 = (cuts[i] / maxY) * h;
    const y1 = (Math.min(maxY, cuts[i + 1]) / maxY) * h;
    c.fillStyle = col[i];
    c.fillRect(0, y0, w, Math.max(1, y1 - y0));
    c.fillStyle = "#3a6578";
    c.fillRect(0, y0, w, 1);
  }
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  drawEntryways(c, f, x0, dw, w, h);
  drawCrossSectionGates(c, f, x0, dw, w, h, now);
}

function drawLayers(c: Paint, f: Frame, idx: number, w: number, h: number) {
  const seen: string[] = [];
  if (!f.Layers?.length || f.Tier <= 0) {
    return seen;
  }
  const me = f.Players[f.ID];
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  const maxY = Math.max(450, f.Size.Y);
  const sy = (218 / maxY) * h;
  for (let i = 0; i < f.Tier; i++) {
    const n = idx * f.Tier + i;
    const l = f.Layers[n];
    if (!l) {
      continue;
    }
    const y = (l.Floor / maxY) * h;
    const lx = ((l.Left - x0) / dw) * w;
    const rx = ((l.Right - x0) / dw) * w;
    c.fillStyle = "#7290a4";
    c.fillRect(lx, sy, 1.5, Math.max(2, y - sy));
    c.fillRect(rx, sy, 1.5, Math.max(2, y - sy));
    if (!((me.Explored ?? 0) & (1 << n))) {
      continue;
    }
    c.fillStyle = mint;
    c.fillRect(lx, y, Math.max(4, rx - lx), 1.5);
    c.fillStyle = l.Hazard === 5 ? "#ff8451" : "#63caff";
    const px = ((l.Pool - l.Span / 2 - x0) / dw) * w;
    c.fillRect(px, y - 1, Math.max(3, (l.Span / dw) * w), 3);
    seen.push(l.Hazard === 5 ? "Lava" : "Water");
  }
  return seen;
}

function depthCue(
  f: Frame,
  me: Point,
  idx: number,
  x0: number,
  dw: number,
  range: (a: Point, b: Point) => string,
) {
  const entryCount = f.Entryways?.length ?? 0;
  if (f.Surge?.Phase === 3) {
    return f.Surge.OvertimeSec
      ? `Collapse Overtime · ${f.Surge.OvertimeSec}s left`
      : "Final Evac · 2 exits open";
  }
  const lift = f.Gates.find(
    (g) =>
      !g.Sealed &&
      g.Kind === "lift" &&
      g.Y >= deepY &&
      g.X >= x0 &&
      g.X < x0 + dw,
  );
  if (lift) {
    return "Deep lift " + range(me, lift);
  }
  const ent = f.Layers?.[idx * f.Tier];
  if (ent) {
    return "West shaft " + range(me, { X: ent.Left, Y: 218 });
  }
  return entryCount > 0 ? `${entryCount} natural entryways` : "Deep lifts";
}

export function depthChart(
  c: Paint,
  f: Frame,
  idx: number,
  width: number,
  range: (a: Point, b: Point) => string,
  now = 0,
) {
  const me = f.Players[f.ID];
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  const maxY = Math.max(450, f.Size.Y);
  const cuts = stratumCuts(maxY);
  const magma = hasMagma(f);
  const w = Math.min(176, width * 0.31);
  const h = 56;
  c.save();
  c.translate(16, 126);
  c.textAlign = "left";
  drawBands(c, f, idx, w, h, now);
  const seen = drawLayers(c, f, idx, w, h);
  const mx = Math.min(w - 3, Math.max(2, ((me.X - x0) / dw) * w));
  const my = Math.min(h - 3, Math.max(2, (me.Y / maxY) * h));
  c.fillStyle = gold;
  c.fillRect(mx - 2.5, my - 2.5, 5, 5);
  const m = Math.round(Math.max(0, me.Y - 218) * 0.6);
  const z = [
    "Surface",
    "Upper Caves",
    "Deep Caverns",
    magma ? "Magma Core" : "Abyssal",
  ];
  const zi = me.Y < cuts[1] ? 0 : me.Y < cuts[2] ? 1 : me.Y < cuts[3] ? 2 : 3;
  const tx = w + 14;
  const tw = width - w - 48;
  c.font = sans;
  c.fillStyle = "#f1fbff";
  c.fillText(z[zi] + " · " + m + "m", tx, 13, tw);
  c.fillStyle = mint;
  const def = magma ? "4 Strata · Water & Magma" : "4 Strata · Flooded Caverns";
  c.fillText(seen.length ? "Explored: " + seen.join(" / ") : def, tx, 31, tw);
  c.fillStyle = f.Surge?.Phase === 3 ? "#ff8fa3" : ice;
  c.fillText(depthCue(f, me, idx, x0, dw, range), tx, 49, tw);
  c.restore();
}
