import { scale } from "./art";
import { ratio } from "./constants";
import type { Drone } from "./enemies";
import type { Frame, Point } from "./scene";
import type { Paint } from "./marker_icons";

const gold = "#ffd47a",
  ink = "#100e20",
  red = "#ff2854";
// Smallest half extent, in CSS pixels, the off-screen beacon may travel from the centre.
const minBeaconTravel = 8;
function panel(c: Paint, fill: string, ...points: number[]) {
  c.beginPath();
  c.moveTo(points[0], points[1]);
  for (let i = 2; i < points.length; i += 2) {
    c.lineTo(points[i], points[i + 1]);
  }
  c.closePath();
  c.fillStyle = fill;
  c.fill();
  c.strokeStyle = ink;
  c.lineWidth = 2;
  c.stroke();
}

function ring(c: Paint, r: number, color: string, w: number) {
  c.beginPath();
  c.arc(0, 0, r, 0, Math.PI * 2);
  c.strokeStyle = color;
  c.lineWidth = w;
  c.stroke();
}

function nacelle(
  c: Paint,
  side: number,
  angle: number,
  flare: string,
  pulse: number,
) {
  c.save();
  c.scale(side, 1);
  c.translate(42, 0);
  c.shadowBlur = 12;
  c.shadowColor = flare;
  panel(c, flare, -8, 12, 8, 12, 0, 40 + pulse * 7);
  c.shadowBlur = 0;
  panel(c, "#fff5cd", -4, 12, 4, 12, 0, 30 + pulse * 4);
  panel(c, "#30354b", -13, -16, 6, -24, 14, -10, 10, 14, -9, 14);
  panel(c, "#798899", -10, -14, 5, -21, 10, -10, -4, -4, -10, 6);
  c.fillStyle = gold;
  c.fillRect(-8, 9, 16, 3);
  c.translate(-5, 10);
  c.rotate(side === 1 ? angle : Math.PI - angle);
  panel(c, "#191b2a", -7, -7, 19, -6, 19, 6, -7, 7);
  c.fillStyle = "#778396";
  c.fillRect(4, -4, 10, 3);
  c.fillStyle = flare;
  c.fillRect(16, -5, 3, 10);
  ring(c, 7, ink, 4);
  ring(c, 5, gold, 2);
  c.restore();
}

export function drawBoss(c: Paint, b: Drone, now: number) {
  const rage = b.HP * 2 < b.MaxHP;
  const flare = rage ? red : "#bd75ff";
  const pulse = Math.sin(now * 0.016);
  c.save();
  c.translate(b.X * scale, b.Y * scale);
  c.lineJoin = "round";
  panel(
    c,
    "#252339",
    -52,
    -12,
    -23,
    -28,
    23,
    -28,
    52,
    -12,
    28,
    13,
    0,
    32,
    -28,
    13,
  );
  for (const side of [-1, 1]) {
    nacelle(c, side, b.Angle ?? Math.PI / 2, flare, pulse);
    c.save();
    c.scale(side, 1);
    panel(c, "#485268", 0, -36, 23, -30, 39, -14, 25, 4, 0, 17);
    panel(c, "#94a4b1", 0, -36, 23, -30, 37, -15, 14, -23, 0, -21);
    panel(c, gold, 17, -16, 34, -13, 23, -6, 14, -8);
    if (rage) {
      panel(c, red, 9, -14, 20, -28, 18, -18, 28, -20, 11, -7);
    }
    c.restore();
  }
  c.translate(0, 2);
  ring(c, 14, ink, 13);
  ring(c, 17, gold, 1.5);
  c.shadowColor = flare;
  c.shadowBlur = 14;
  ring(c, 8, flare, 10 + pulse * 2);
  ring(c, 4, "#fff4fa", 7);
  if (b.Lock) {
    const t = (now % 500) / 500;
    ring(c, b.State === "slam" ? 60 : 24 + 12 * t, red, 2);
    c.rotate(now * 0.005);
    c.setLineDash([9, 7]);
    ring(c, 30 - 8 * t, gold, 2);
  }
  c.restore();
}

function beacon(
  c: Paint,
  dx: number,
  dy: number,
  w: number,
  h: number,
  d: number,
) {
  const touch = document.body.classList.contains("touch");
  const inset = touch && h < 390 ? 160 : 48;
  // Keep a minimum travel box so a narrow or short viewport never divides by a non-positive half extent.
  const halfW = Math.max(minBeaconTravel, w / 2 - inset);
  const halfH = Math.max(minBeaconTravel, h / 2 - 56);
  const t = Math.min(halfW / Math.abs(dx), halfH / Math.abs(dy));
  c.save();
  c.translate(w / 2 + dx * t, h / 2 + dy * t);
  if (touch) {
    c.scale(0.74, 0.74);
  }
  c.save();
  c.rotate(Math.atan2(dy, dx));
  panel(c, gold, 15, -6, 26, 0, 15, 6);
  c.restore();
  panel(c, red, 0, -16, 16, 0, 0, 16, -16, 0);
  panel(c, ink, 0, -12, 12, 0, 0, 12, -12, 0);
  c.fillStyle = gold;
  c.fillRect(-6, -5, 12, 8);
  c.fillRect(-3, 3, 6, 3);
  c.fillStyle = ink;
  c.fillRect(-5, -2, 4, 3);
  c.fillRect(1, -2, 4, 3);
  c.fillRect(-35, 17, 70, 15);
  c.textAlign = "center";
  c.font = "bold 11px monospace";
  c.fillStyle = gold;
  c.fillText(Math.round(d) + " tiles", 0, 28);
  c.restore();
}

function weakPointHint(kind?: string): string {
  if (kind === "legs") {
    return " · LEGS EXPOSED";
  }
  if (kind === "reactor") {
    return " · REACTOR EXPOSED";
  }
  return "";
}

function bossBarY(w: number, h: number): number {
  if (!document.body.classList.contains("touch")) {
    return h * 0.106 + 43;
  }
  return w <= 580 ? 123 : 79;
}

export function bossMarkers(
  c: Paint,
  b: NonNullable<Frame["Boss"]>,
  center: Point,
  focus: Point,
  w: number,
  h: number,
  now: number,
  pixelsPerTile: number,
) {
  const dx = (b.X - center.X) * pixelsPerTile;
  const dy = (b.Y - center.Y) * pixelsPerTile;
  const distance = Math.hypot(b.X - focus.X, b.Y - focus.Y);
  const outside = Math.abs(dx) > w / 2 || Math.abs(dy) > h / 2;
  if (outside) {
    beacon(c, dx, dy, w, h, distance);
  }
  if (outside && distance > 140) {
    return;
  }
  const width = Math.min(340, w * 0.44);
  const rage = b.Phase === 2;
  const hint = weakPointHint(b.WeakKind);
  const title = (b.Name || "Leviathan").toUpperCase() + "  /  ";
  c.save();
  c.translate(w / 2, bossBarY(w, h));
  c.fillStyle = "#100e20e8";
  c.fillRect(-width / 2 - 7, -14, width + 14, 31);
  if (hint) {
    c.strokeStyle = "#38f4ff";
    c.lineWidth = 1.5;
    c.strokeRect(-width / 2 - 7, -14, width + 14, 31);
  }
  c.textAlign = "center";
  c.font = "bold 12px monospace";
  c.fillStyle = hint ? "#38f4ff" : gold;
  c.fillText(
    title + (rage ? "II" : "I") + "   " + b.HP + " HP" + hint,
    0,
    -1,
    width + 6,
  );
  c.fillStyle = "#512442";
  c.fillRect(-width / 2, 4, width, 6);
  c.fillStyle = rage ? red : "#c285ff";
  if (rage) {
    c.shadowColor = red;
    c.shadowBlur = 10 + 6 * Math.sin(now * 0.012);
  }
  c.fillRect(-width / 2, 4, width * ratio(b.HP, b.MaxHP), 6);
  c.restore();
}
