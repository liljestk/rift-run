// Fuzzy crimson Bounty Zone overlays for the Survey Map (route strip, cross-section, footer).
import type { Frame, Point } from "./scene";
import { clampBountyCircle, formatBountyZone } from "./standing_calc";

type Paint = CanvasRenderingContext2D;
const sans = '700 12px "Space Grotesk",sans-serif';

export function drawRouteBounties(c: Paint, f: Frame, w: number, now: number) {
  const zones = f.BountyZones;
  if (!zones?.length) {
    return;
  }
  const pulse = 0.18 + 0.08 * Math.sin(now * 0.008);
  c.save();
  c.setLineDash([4, 3]);
  c.lineWidth = 1.4;
  for (const z of zones) {
    const x0 = Math.max(0, ((z.X - z.Radius) / f.Size.X) * w);
    const x1 = Math.min(w, ((z.X + z.Radius) / f.Size.X) * w);
    const span = Math.min(w, Math.max(10, x1 - x0));
    const x = Math.max(0, Math.min(w - span, x0));
    c.fillStyle = `rgba(255, 56, 92, ${pulse.toFixed(2)})`;
    c.fillRect(x, 22, span, 30);
    c.strokeStyle = "#ff385c";
    c.strokeRect(x, 22, span, 30);
  }
  c.restore();
}

export function drawCrossSectionBounties(
  c: Paint,
  f: Frame,
  idx: number,
  width: number,
  now: number,
) {
  const zones = f.BountyZones;
  if (!zones?.length) {
    return;
  }
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  const boxW = Math.min(176, width * 0.31);
  const boxH = 56;
  const pulse = 0.2 + 0.09 * Math.sin(now * 0.008);
  c.save();
  c.translate(16, 126);
  c.setLineDash([4, 3]);
  c.lineWidth = 1.4;
  for (const z of zones) {
    if (z.X + z.Radius < x0 || z.X - z.Radius > x0 + dw) {
      continue;
    }
    const local = { ...z, X: z.X - x0 };
    const maxY = Math.max(450, f.Size.Y);
    const { cx, cy, rx, ry } = clampBountyCircle(local, dw, maxY, boxW, boxH);
    c.beginPath();
    c.ellipse(cx, cy, rx, ry, 0, 0, Math.PI * 2);
    c.fillStyle = `rgba(255, 56, 92, ${pulse.toFixed(2)})`;
    c.fill();
    c.strokeStyle = "#ff385c";
    c.stroke();
  }
  c.restore();
}

export function drawBountyRows(
  c: Paint,
  f: Frame,
  me: Point,
  width: number,
  height: number,
  exitCount: number,
  range: (a: Point, b: Point) => string,
) {
  const zones = f.BountyZones ?? [];
  zones.forEach((z, i) => {
    const y = height - 14 - exitCount * 20 - (zones.length - 1 - i) * 20;
    c.fillStyle = "#ff7a92";
    c.font = sans;
    c.textAlign = "left";
    c.fillText(formatBountyZone(z), 16, y, width - 110);
    c.textAlign = "right";
    c.fillText(range(me, z), width - 16, y);
  });
}
