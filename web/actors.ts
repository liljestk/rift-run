// Small silhouettes, contact shadows and local illumination in world space.
import { scale } from "./art";
import { createBeamFx } from "./beam_fx";
import { light } from "./effects";
import { drawEnemyGlow, drawEnemyHD } from "./enemies";
import { createEnemyRig } from "./enemy_rig";
import { drawPilot } from "./pilot_draw";
import { createPilotRig } from "./pilot_rig";
import { runOreDraw } from "./rc_hooks";
import { contactVisorColor, type ContactView } from "./standing_calc";
import type { Frame, Point } from "./scene";
type Paint = CanvasRenderingContext2D;
const rig = createPilotRig();
const enemyRig = createEnemyRig();
const beamFx = createBeamFx();

function contact(c: Paint, f: Frame, p: Point, mult = 1) {
  const x = Math.floor(p.X) - f.Origin.X;
  const y = Math.floor(p.Y) - f.Origin.Y;
  for (let d = 1; d < 18; d++) {
    const col = x - Math.floor(d * 0.52);
    if (f.Rows[y + d]?.[col] !== "#") {
      continue;
    }
    c.fillStyle = "rgba(13,25,38," + (18 - d) / 22 + ")";
    c.beginPath();
    c.ellipse(
      (col + f.Origin.X) * scale,
      (y + d + f.Origin.Y) * scale + 1,
      (12 + d * 0.35) * mult,
      2.4 * Math.min(1.6, mult),
      0.04,
      0,
      Math.PI * 2,
    );
    c.fill();
    return;
  }
}

function oval(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  angle: number,
  color: string,
) {
  c.fillStyle = color;
  c.beginPath();
  c.ellipse(x, y, w, h, angle, 0, Math.PI * 2);
  c.fill();
}

function armorPalette(
  f: Frame,
  p: Frame["Players"][string],
): [string, string, string] {
  const pick = (slot: number) => {
    const id = p.Armor?.[slot] ?? 0;
    const hp = p.Plates?.[slot] ?? 0;
    return id > 0 && hp > 0 ? (f.ArmorShop[id - 1]?.Color ?? "") : "";
  };
  return [pick(0), pick(1), pick(2)];
}

function coreAura(c: Paint, p: Frame["Players"][string], now: number) {
  if (!p.Cores) {
    return;
  }
  const x = p.X * scale;
  const y = p.Y * scale;
  const pulse = 0.68 + 0.22 * Math.sin(now * 0.008);
  light(c, x, y - 2, 46, "#c23dff", pulse);
  light(c, x, y - 2, 18, "#ffd4ff", 0.75);
  c.save();
  c.strokeStyle = "#e68cff";
  c.lineWidth = 1.6;
  c.globalAlpha = 0.65;
  c.beginPath();
  c.arc(
    x,
    y - 2,
    15 + Math.sin(now * 0.006) * 2.5,
    now * 0.004,
    now * 0.004 + 4.4,
  );
  c.stroke();
  c.restore();
}

function rope(c: Paint, p: Frame["Players"][string], sx: number, sy: number) {
  const a = p.Anchor ?? p.Throw;
  if (!a) {
    return;
  }
  const slack = p.Throw
    ? 0
    : Math.max(0, p.Length - Math.hypot(a.X - p.X, a.Y - p.Y));
  c.beginPath();
  if (p.Tail) {
    c.moveTo(a.X * scale, a.Y * scale);
    c.lineTo(p.Tail.X * scale, a.Y * scale);
    c.lineTo(p.Tail.X * scale, p.Tail.Y * scale);
  } else {
    c.moveTo(sx, sy);
    c.quadraticCurveTo(
      (a.X * scale + sx) / 2,
      (a.Y * scale + sy) / 2 + Math.min(14, slack) * scale,
      a.X * scale,
      a.Y * scale,
    );
  }
  c.lineWidth = 2.8;
  c.strokeStyle = "#102029cf";
  c.stroke();
  c.lineWidth = 1.1;
  c.strokeStyle = "#d6edf0";
  c.stroke();
  oval(c, a.X * scale, a.Y * scale, 3, 3, 0, "#fe9029");
  light(c, a.X * scale, a.Y * scale, 14, "#ff9742", 0.7);
}

function killerRing(c: Paint, p: Point, now: number) {
  c.save();
  c.strokeStyle = "#ff923f";
  c.lineWidth = 2;
  c.beginPath();
  c.arc(
    p.X * scale,
    p.Y * scale - 2,
    18 + Math.sin(now * 0.012) * 2.5,
    0,
    Math.PI * 2,
  );
  c.stroke();
  c.restore();
}

function downedRing(c: Paint, p: Point, now: number) {
  const pulse = 0.55 + 0.45 * Math.sin(now * 0.014);
  c.save();
  c.strokeStyle = `rgba(255, 56, 92, ${pulse.toFixed(2)})`;
  c.lineWidth = 2.2;
  c.setLineDash([5, 4]);
  c.beginPath();
  c.arc(p.X * scale, p.Y * scale + 2, 16 + pulse * 3, 0, Math.PI * 2);
  c.stroke();
  c.restore();
}

function contactMap(f: Frame): Map<string, ContactView> | undefined {
  if (!f.Contacts?.length) {
    return undefined;
  }
  const map = new Map<string, ContactView>();
  for (const ct of f.Contacts) {
    map.set(ct.ID, ct);
  }
  return map;
}
function drawOre(c: Paint, ore: Point, now: number) {
  const x = ore.X * scale;
  const y = ore.Y * scale;
  light(c, x, y, 23, "#ffa123", 0.42 + 0.1 * Math.sin(now * 0.004 + x));
  c.save();
  c.translate(x, y);
  c.rotate(0.32);
  c.fillStyle = "#ad4e10";
  c.beginPath();
  c.moveTo(0, -8);
  c.lineTo(5, -2);
  c.lineTo(3, 5);
  c.lineTo(-2, 7);
  c.lineTo(-5, 0);
  c.closePath();
  c.fill();
  c.fillStyle = "#ffae24";
  c.beginPath();
  c.moveTo(0, -8);
  c.lineTo(4, -2);
  c.lineTo(-1, 6);
  c.lineTo(-4, -1);
  c.fill();
  oval(c, -1, -2, 1.25, 4, 0.23, "#fff5b4");
  c.restore();
}

export function actors(c: Paint, f: Frame, now: number) {
  for (const ore of f.Ore) {
    if (!runOreDraw(c, ore, now)) {
      drawOre(c, ore, now);
    }
  }
  for (const bot of f.Drones) {
    contact(c, f, bot, bot.Scale || 1);
    drawEnemyGlow(c, bot, now);
  }
  const contacts = contactMap(f);
  for (const [id, p] of Object.entries(f.Players)) {
    if (p.Status !== "live") {
      continue;
    }
    const accent =
      id === f.ID
        ? "#38f4ff"
        : contactVisorColor(contacts?.get(id), f.Real, Boolean(f.Compact));
    contact(c, f, p);
    light(c, p.X * scale, p.Y * scale, 28, accent, 0.22);
    coreAura(c, p, now);
    if (f.HighlightID && id === f.HighlightID) {
      killerRing(c, p, now);
    }
  }
}

export function drawPilotsOverlay(
  c: Paint,
  f: Frame,
  eye: Point,
  kick: { x: number; y: number },
  sx: number,
  sy: number,
  now: number,
  aim: Point,
) {
  rig.prune(f);
  enemyRig.prune(f);
  beamFx.prune(f, now);
  c.save();
  c.scale(sx, sy);
  c.translate(-eye.X * scale - kick.x, -eye.Y * scale + kick.y);
  for (const bot of f.Drones) {
    const pose = enemyRig.update(f, bot, now);
    drawEnemyHD(c, bot, pose, now);
  }
  const contacts = contactMap(f);
  for (const [id, p] of Object.entries(f.Players)) {
    if (p.Status !== "live") {
      continue;
    }
    const self = id === f.ID;
    const ct = self ? undefined : contacts?.get(id);
    const downed = Boolean(ct?.Downed || (self && f.Downed));
    const aimWorld = self ? { X: eye.X + aim.X, Y: eye.Y + aim.Y } : null;
    const pose = rig.update(f, id, p, now, aimWorld);
    const accent = self
      ? "#38f4ff"
      : contactVisorColor(ct, f.Real, Boolean(f.Compact));
    const toolColor = f.Tools[p.Gear]?.Color ?? accent;
    if (downed) {
      downedRing(c, p, now);
    }
    rope(
      c,
      p,
      p.X * scale + pose.shoulder.x * pose.facing,
      p.Y * scale + pose.shoulder.y,
    );
    c.save();
    if (downed) {
      c.translate(0, 4.5);
    }
    drawPilot(c, p, pose, accent, toolColor, armorPalette(f, p), now);
    c.restore();
    beamFx.syncPilot(f, id, p, pose, now);
  }
  beamFx.draw(c, now);
  c.restore();
}
