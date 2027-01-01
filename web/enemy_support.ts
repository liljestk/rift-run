// High-DPI renderers and world-space barrier/beam FX for Shield Carrier and Repair Drone.
import { scale } from "./art";
import { ratio } from "./constants";
import { light } from "./effects";
import {
  dark,
  edge,
  leg,
  lens,
  plate,
  shadow,
  steel,
  type Paint,
} from "./enemy_armor";
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import type { Frame, Point } from "./scene";

const shieldHalfArc = Math.PI / 3;

function shieldAccent(bot: Drone) {
  const frac = ratio(bot.ShieldHP ?? 0, bot.ShieldMax ?? 1);
  if (frac <= 0) {
    return "#ff476c";
  }
  return frac > 0.45 ? "#4df3ff" : "#ffad42";
}

function drawShieldMeter(
  c: Paint,
  bot: Drone,
  x: number,
  y: number,
  sz: number,
) {
  if (!bot.ShieldMax) {
    return;
  }
  const w = 18 * sz;
  const top = y - 25 * sz;
  const frac = ratio(bot.ShieldHP ?? 0, bot.ShieldMax);
  c.fillStyle = "rgba(8,15,22,0.85)";
  c.fillRect(x - w / 2 - 0.5, top - 0.5, w + 1, 2.8);
  c.fillStyle = shieldAccent(bot);
  c.fillRect(x - w / 2, top, w * frac, 1.8);
}

export function drawShieldCarrierHD(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) {
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 1;
  const accent = shieldAccent(bot);
  c.save();
  c.translate(x, y);
  c.scale(sz, sz);
  c.scale(pose.facing, 1);
  for (const foot of [pose.backLeg, pose.frontLeg]) {
    if (foot.planted) {
      shadow(c, foot);
    }
  }
  leg(c, pose.backLeg, false, accent, 1.18);
  c.save();
  c.translate(0, pose.pelvisY);
  c.rotate(pose.lean * 0.5);
  // Heavy hunched phalanx carapace and backpack capacitor.
  plate(c, "M-8 -2V-11L-5 -13H1L3 -9V0H-6Z", dark, 1);
  plate(c, "M-7 -10L-4 -12H0V-9H-7Z", steel);
  plate(c, "M-6 -11H-1V-10H-6Z", edge);
  plate(c, "M-3 -10L0 -13H6L8 -9V-2L5 1H-3Z", steel, 0.95);
  plate(c, "M-2 -10L1 -12H5L7 -9H1Z", edge);
  // Helmet visor.
  plate(c, "M0 -13L2 -15.5H6L8 -13V-10L5 -9H0Z", dark, 0.9);
  plate(c, "M2 -13H8V-11.4H3Z", accent);
  lens(c, 5.5, -12.2, 1.35, accent);
  // Front tower-shield emitter arm.
  const pulse = 0.85 + 0.15 * Math.sin(now * 0.012 + bot.ID);
  plate(c, "M5 -12L9 -13L11 -9V3L8 6L5 3Z", dark, 1);
  plate(c, "M6 -11L8.5 -12L10 -8V2L7.5 4.5L6 2Z", steel);
  plate(c, "M7.5 -9H9.5V1H7.5Z", accent);
  lens(c, 9.2, -4, 1.9 * pulse, accent);
  c.restore();
  leg(c, pose.frontLeg, true, accent, 1.18);
  c.restore();
  drawShieldMeter(c, bot, x, y, sz);
}

export function drawRepairDroneHD(
  c: Paint,
  bot: Drone,
  _pose: EnemyPose,
  now: number,
) {
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 1;
  const bob = Math.sin(now * 0.009 + bot.ID) * 1.4;
  const tilt = Math.max(-0.26, Math.min(0.26, (bot.VX ?? 0) * 0.85));
  const healing = Boolean(bot.RepairTarget);
  const accent = healing ? "#5affab" : "#3de09a";
  c.save();
  c.translate(x, y + bob);
  c.scale(sz, sz);
  c.rotate(tilt);
  // Dual stabilizer pods and thrusters.
  for (const sign of [-1, 1]) {
    c.save();
    c.scale(sign, 1);
    plate(c, "M5 -2L10 -5L11 1L7 4Z", dark, 0.9);
    plate(c, "M6 -2L9.5 -4L10 -1H6Z", edge);
    lens(c, 8.5, 4.2, healing ? 1.7 : 1.2, "#7affce");
    c.restore();
  }
  // Hexagonal medical drone chassis.
  plate(c, "M-7 -3L-4 -7H4L7 -3L6 3L2 6H-2L-6 3Z", dark, 1);
  plate(c, "M-6 -3L-3.5 -6H3.5L6 -3L4 0H-4Z", steel);
  plate(c, "M-4 -5H4L5 -3.5H-5Z", edge);
  // Emerald cross emblem and emitter prongs.
  c.fillStyle = accent;
  c.fillRect(-1.1, -4.6, 2.2, 5.2);
  c.fillRect(-2.6, -3.1, 5.2, 2.2);
  const spread = healing ? 2.6 : 1.6;
  plate(
    c,
    `M-${spread + 2} 5L-${spread} 9H-${spread - 1}L-${spread + 0.4} 5Z`,
    steel,
    0.7,
  );
  plate(
    c,
    `M${spread + 2} 5L${spread} 9H${spread - 1}L${spread + 0.4} 5Z`,
    steel,
    0.7,
  );
  lens(c, 0, 2.6, healing ? 2.9 : 1.9, accent);
  c.restore();
}

function drawBarrierArc(c: Paint, bot: Drone, now: number) {
  const hp = bot.ShieldHP ?? 0;
  const maxHP = bot.ShieldMax ?? 0;
  if (hp <= 0 || maxHP <= 0) {
    return;
  }
  const frac = ratio(hp, maxHP);
  const x = bot.X * scale;
  const y = bot.Y * scale - 2;
  const r = 21 * (bot.Scale || 1);
  const aim = bot.ShieldAngle ?? ((bot.Facing ?? 1) < 0 ? Math.PI : 0);
  const col = frac > 0.45 ? "#4df3ff" : "#ffad42";
  const fill =
    frac > 0.45
      ? `rgba(77, 243, 255, ${(0.09 + 0.12 * frac).toFixed(2)})`
      : `rgba(255, 173, 66, ${(0.1 + 0.12 * frac).toFixed(2)})`;
  light(
    c,
    x + Math.cos(aim) * r * 0.75,
    y + Math.sin(aim) * r * 0.75,
    30 + 10 * frac,
    col,
    0.26 + 0.24 * frac,
  );
  c.save();
  c.beginPath();
  c.moveTo(x, y);
  c.arc(x, y, r, aim - shieldHalfArc, aim + shieldHalfArc);
  c.closePath();
  c.fillStyle = fill;
  c.fill();
  c.beginPath();
  c.arc(x, y, r, aim - shieldHalfArc, aim + shieldHalfArc);
  c.strokeStyle = col;
  c.lineWidth = 2.4 + 2.4 * frac;
  c.lineCap = "round";
  c.stroke();
  c.beginPath();
  c.arc(x, y, r - 2.6, aim - shieldHalfArc * 0.85, aim + shieldHalfArc * 0.85);
  c.strokeStyle = `rgba(235, 252, 255, ${(0.45 + 0.35 * Math.sin(now * 0.01 + bot.ID)).toFixed(2)})`;
  c.lineWidth = 1.1;
  c.stroke();
  c.restore();
}

function drawRepairBeam(c: Paint, bot: Drone, ally: Drone, now: number) {
  const x1 = bot.X * scale;
  const y1 = bot.Y * scale + 3;
  const x2 = ally.X * scale;
  const y2 = ally.Y * scale;
  const pulse = 0.75 + 0.25 * Math.sin(now * 0.016 + bot.ID);
  light(c, x2, y2, 26, "#4dff9e", 0.36 * pulse);
  c.save();
  c.lineCap = "round";
  c.beginPath();
  c.moveTo(x1, y1);
  c.lineTo(x2, y2);
  c.strokeStyle = `rgba(74, 255, 160, ${(0.34 + 0.2 * pulse).toFixed(2)})`;
  c.lineWidth = 5.4 * pulse;
  c.stroke();
  c.strokeStyle = "#dcffed";
  c.lineWidth = 1.7;
  c.stroke();
  // Animated healing beads traveling from drone to ally.
  for (let i = 0; i < 3; i++) {
    const t = (((now * 0.0024 + i / 3) % 1) + 1) % 1;
    const bx = x1 + (x2 - x1) * t;
    const by = y1 + (y2 - y1) * t;
    c.fillStyle = "#b8ffdb";
    c.beginPath();
    c.arc(bx, by, 2.3, 0, Math.PI * 2);
    c.fill();
  }
  c.restore();
}

export function drawSupportWorldFX(
  c: Paint,
  f: Frame,
  _eye: Point,
  now: number,
) {
  let byID: Map<number, Drone> | undefined;
  for (const bot of f.Drones) {
    if (bot.Kind === "shield_carrier") {
      drawBarrierArc(c, bot, now);
    } else if (bot.Kind === "repair_drone" && bot.RepairTarget) {
      if (!byID) {
        byID = new Map(f.Drones.map((d) => [d.ID, d]));
      }
      const ally = byID.get(bot.RepairTarget);
      if (ally) {
        drawRepairBeam(c, bot, ally, now);
      }
    }
  }
}
