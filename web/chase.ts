// World markers, grounded loot props, locked dive paths and dash trails. Go resolves all contact.
import { scale } from "./art";
import { light } from "./effects";
import {
  drawArmorKit,
  drawBuriedVein,
  drawCoreCanister,
  drawFieldPack,
  drawGadgetCase,
  drawSupplyFootlocker,
  drawWeaponCase,
} from "./props_draw";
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

// Loot identity shared by the world prop and its overlay pip: armor plate or tool, accent color and rarity.
const plainGrades = ["Common", "Uncommon"];
const amberColor = "#ffd174";

export function cacheLoot(cache: CacheItem, f: Frame) {
  const tool = f.ArmorShop[cache.Armor - 1] ?? f.Tools[cache.Gear];
  const color = tool?.Color ?? amberColor;
  const rare = Boolean(tool?.Grade && !plainGrades.includes(tool.Grade));
  return { tool, color, rare };
}

function hasParts(parts?: CacheItem["Parts"]) {
  return Boolean(parts?.Scrap || parts?.Circuits || parts?.Alloy);
}

function drawProp(
  c: Paint,
  cache: CacheItem,
  f: Frame,
  x: number,
  y: number,
  loot: ReturnType<typeof cacheLoot>,
  now: number,
) {
  const { color, rare } = loot;
  if (cache.Gadget && cache.Gadget > 0) {
    drawGadgetCase(c, x, y, cache.Gadget, now);
    return;
  }
  if (cache.Drop) {
    drawFieldPack(c, x, y, color, rare);
    return;
  }
  if (cache.Armor > 0) {
    const slot = f.ArmorShop[cache.Armor - 1]?.Slot ?? 1;
    drawArmorKit(c, x, y, slot, color, rare);
    return;
  }
  if (cache.Gear >= 0) {
    const kind = f.Tools[cache.Gear]?.Kind ?? "pulse";
    drawWeaponCase(c, x, y, kind, color, rare);
    return;
  }
  drawSupplyFootlocker(c, x, y, cache.Amber > 0, hasParts(cache.Parts));
}

function drawCache(c: Paint, cache: CacheItem, f: Frame, now: number) {
  const loot = cacheLoot(cache, f);
  const x = cache.X * scale;
  const y = cache.Y * scale;
  const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
  if (row?.[Math.floor(cache.X) - f.Origin.X] === "#") {
    drawBuriedVein(c, x, y, loot.color, now);
    return;
  }
  drawProp(c, cache, f, x, y, loot, now);
}

export function encounters(c: Paint, f: Frame, now: number) {
  c.save();
  for (const cache of f.Caches) {
    drawCache(c, cache, f, now);
  }
  for (const core of f.Cores) {
    drawCoreCanister(c, core.X * scale, core.Y * scale, now);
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
