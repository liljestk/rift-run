// World markers, grounded loot props, locked dive paths and dash trails. Go resolves all contact.
import { scale } from "./art";
import { light } from "./effects";
import type { Frame, Point } from "./scene";

export type Challenge = {
  Jammed?: boolean;
  Hunter: (Point & { Charge: number; Dive: number; Target: Point }) | null;
  Dash: number;
  Evade: number;
  Cores: number;
  Kills: number;
  Mission: number;
  Progress: number;
  Standby?: boolean;
  Cell?: boolean;
  Stage?: number;
  StageDone?: boolean;
  StageBlocked?: boolean;
  Bonus: number;
  Gear: number;
  Suit: number;
};

type Paint = CanvasRenderingContext2D;
type CacheItem = Frame["Caches"][number];

function hunter(c: Paint, h: NonNullable<Challenge["Hunter"]>, now: number) {
  const x = h.X * scale;
  const y = h.Y * scale;
  c.save();
  if (h.Charge) {
    c.strokeStyle = "#ff345dbd";
    c.setLineDash([6, 4]);
    c.lineWidth = 1.6;
    c.beginPath();
    c.moveTo(x, y);
    c.lineTo(h.Target.X * scale, h.Target.Y * scale);
    c.stroke();
    c.beginPath();
    c.arc(
      h.Target.X * scale,
      h.Target.Y * scale,
      13 + h.Charge,
      0,
      Math.PI * 2,
    );
    c.stroke();
  }
  c.translate(x, y);
  c.rotate(now * 0.003);
  for (let i = 0; i < 3; i++) {
    c.rotate((Math.PI * 2) / 3);
    c.fillStyle = "#1d1126";
    c.beginPath();
    c.moveTo(-9, -5);
    c.lineTo(3, -21);
    c.lineTo(7, 6);
    c.lineTo(-7, 7);
    c.fill();
    c.fillStyle = "#ff2555";
    c.fillRect(1, -15, 2, 9);
  }
  light(c, 0, 0, 32, "#ff1647", 0.92);
  c.fillStyle = "#fff6e3";
  c.beginPath();
  c.arc(0, 0, 4, 0, Math.PI * 2);
  c.fill();
  c.restore();
}

function drawCrate(c: Paint, x: number, y: number, color: string) {
  c.fillStyle = "#1c2624";
  c.fillRect(x - 11, y - 7, 22, 13);
  c.fillStyle = "#36453e";
  c.fillRect(x - 10, y - 6, 20, 11);
  c.fillStyle = "#4d5e54";
  c.fillRect(x - 10, y - 6, 20, 3);
  c.fillStyle = "#131b1a";
  c.fillRect(x - 10, y - 2, 20, 1.5);
  c.fillRect(x - 7, y - 4, 3, 5);
  c.fillRect(x + 4, y - 4, 3, 5);
  c.fillStyle = color;
  c.fillRect(x - 3, y - 5, 6, 2);
}

function drawBin(c: Paint, x: number, y: number, color: string) {
  c.fillStyle = "#27333b";
  c.beginPath();
  c.moveTo(x - 6, y - 7);
  c.lineTo(x + 6, y - 7);
  c.lineTo(x + 5, y + 6);
  c.lineTo(x - 5, y + 6);
  c.closePath();
  c.fill();
  c.fillStyle = "#465864";
  c.fillRect(x - 5, y - 4, 10, 1.5);
  c.fillRect(x - 5, y, 10, 1.5);
  c.fillStyle = "#5c6f7c";
  c.save();
  c.translate(x, y - 8);
  c.rotate(-0.14);
  c.fillRect(-7, -2, 14, 2.5);
  c.restore();
  c.fillStyle = color;
  c.fillRect(x - 2, y - 7, 4, 1.5);
}

function drawRack(c: Paint, x: number, y: number, color: string) {
  c.strokeStyle = "#536570";
  c.lineWidth = 2;
  c.beginPath();
  c.moveTo(x - 6, y + 6);
  c.lineTo(x - 3, y - 12);
  c.lineTo(x + 3, y - 12);
  c.lineTo(x + 6, y + 6);
  c.moveTo(x - 7, y + 6);
  c.lineTo(x + 7, y + 6);
  c.stroke();
  c.fillStyle = "#233440";
  c.fillRect(x - 5, y - 9, 10, 10);
  c.fillStyle = color;
  c.fillRect(x - 4, y - 8, 8, 3);
  c.fillRect(x - 2, y - 13, 4, 3);
}

function drawPack(c: Paint, x: number, y: number, color: string) {
  c.fillStyle = "#2c342e";
  c.beginPath();
  c.ellipse(x, y, 9, 5.5, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#4c564c";
  c.fillRect(x - 6, y - 4, 12, 3);
  c.fillStyle = color;
  c.fillRect(x - 2, y - 2, 4, 4);
}

function drawBuried(
  c: Paint,
  x: number,
  y: number,
  color: string,
  now: number,
) {
  const pulse = 0.25 + 0.22 * Math.sin(now * 0.005 + x);
  light(c, x, y, 16, color, pulse);
  c.strokeStyle = "#0e1820";
  c.lineWidth = 1.5;
  c.beginPath();
  c.moveTo(x - 6, y - 3);
  c.lineTo(x, y);
  c.lineTo(x + 6, y - 2);
  c.moveTo(x, y);
  c.lineTo(x - 2, y + 5);
  c.stroke();
  c.fillStyle = color;
  c.globalAlpha = 0.55 + pulse;
  c.fillRect(x - 2, y - 1, 4, 2);
  c.globalAlpha = 1;
}

// Loot identity shared by the world prop and its overlay pip: armor plate or tool, accent color and rarity.
const plainGrades = ["Common", "Uncommon"];
const amberColor = "#ffd174";

export function cacheLoot(cache: CacheItem, f: Frame) {
  const tool = f.ArmorShop[cache.Armor - 1] ?? f.Tools[cache.Gear];
  const color = tool?.Color ?? amberColor;
  const rare = Boolean(tool?.Grade && !plainGrades.includes(tool.Grade));
  return { tool, color, rare };
}

function drawProp(
  c: Paint,
  cache: CacheItem,
  x: number,
  y: number,
  loot: ReturnType<typeof cacheLoot>,
) {
  const { tool, color, rare } = loot;
  if (cache.Drop) {
    drawPack(c, x, y, color);
  } else if (cache.Armor > 0) {
    drawRack(c, x, y, color);
  } else if (tool?.Grade && plainGrades.includes(tool.Grade)) {
    drawBin(c, x, y, color);
  } else {
    drawCrate(c, x, y, color);
  }
  light(c, x, y - 2, rare ? 24 : 14, color, rare ? 0.34 : 0.18);
}

function drawCache(c: Paint, cache: CacheItem, f: Frame, now: number) {
  const loot = cacheLoot(cache, f);
  const x = cache.X * scale;
  const y = cache.Y * scale;
  const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
  if (row?.[Math.floor(cache.X) - f.Origin.X] === "#") {
    drawBuried(c, x, y, loot.color, now);
    return;
  }
  drawProp(c, cache, x, y, loot);
}

export function encounters(c: Paint, f: Frame, now: number) {
  c.save();
  for (const cache of f.Caches) {
    drawCache(c, cache, f, now);
  }
  for (const core of f.Cores) {
    const x = core.X * scale;
    const y = core.Y * scale + Math.sin(now * 0.004) * 2;
    c.strokeStyle = "#f1bcff";
    c.lineWidth = 2;
    c.beginPath();
    c.arc(x, y, 10, now * 0.003, now * 0.003 + 5);
    c.stroke();
    light(c, x, y, 36, "#9f20ff", 0.95);
    light(c, x, y, 10, "#ffc5ff", 1);
  }
  for (const p of Object.values(f.Players)) {
    if (p.Status !== "live") {
      continue;
    }
    if (p.Hunter) {
      hunter(c, p.Hunter, now);
    }
    if (p.Evade) {
      light(c, p.X * scale, p.Y * scale, 45, "#32daff", 0.98);
      c.strokeStyle = "#7dfbff";
      c.beginPath();
      c.arc(p.X * scale, p.Y * scale, 34 - p.Evade * 4, 0, Math.PI * 2);
      c.stroke();
    }
  }
  c.restore();
}
