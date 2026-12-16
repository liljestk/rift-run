// High-DPI subterranean digger worm and floor/ceiling-mounted turret renderers.
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";

import { plate, lens, ink, dark, steel, edge, type Paint } from "./enemy_armor";

function dot(c: Paint, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
}

export function drawDiggerWorld(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) {
  const pts = pose.trail;
  for (let i = pts.length - 1; i >= 1; i--) {
    const p = pts[i];
    const r = (4.8 - i * 0.5) * (bot.Scale || 1);
    dot(c, p.x, p.y, r + 1.1, "#091016");
    dot(c, p.x, p.y, r, "#272d33");
    c.fillStyle = "#7d6956";
    c.beginPath();
    c.ellipse(p.x, p.y - r * 0.3, r * 0.72, r * 0.35, 0, 0, Math.PI * 2);
    c.fill();
    lens(c, p.x, p.y + r * 0.15, 1.3, "#ff7c24");
  }
  const head = pts[0];
  const spin = Math.sin(now * 0.05 + bot.ID) * 1.4;
  c.save();
  c.translate(head.x, head.y);
  c.scale(bot.Scale || 1, bot.Scale || 1);
  c.rotate(bot.Angle || 0);
  dot(c, 0, 0, 5.4, "#091016");
  dot(c, 0, 0, 4.4, "#2d353c");
  c.fillStyle = "#091016";
  c.beginPath();
  c.moveTo(4.0, -5.2);
  c.lineTo(14.5, spin * 0.35);
  c.lineTo(4.0, 5.2);
  c.closePath();
  c.fill();
  c.fillStyle = "#c8d6de";
  c.beginPath();
  c.moveTo(4.5, -4.1);
  c.lineTo(13.2, spin * 0.35);
  c.lineTo(4.5, 4.1);
  c.closePath();
  c.fill();
  c.strokeStyle = "#5c6c75";
  c.lineWidth = 1.2;
  c.beginPath();
  c.moveTo(6.5, -3.1);
  c.lineTo(8.5, 3.1);
  c.moveTo(9.2, -2.0);
  c.lineTo(10.8, 2.0);
  c.stroke();
  lens(c, 2.2, 0, 1.8, "#ff8c2b");
  dot(c, 2.6, 0, 0.8, "#fff2cc");
  c.restore();
}

export function drawTurretHD(c: Paint, bot: Drone, pose: EnemyPose) {
  const accent = bot.State === "windup" ? "#ff1f47" : "#ff4262";
  const flip = bot.Ceiling ? -1 : 1;
  c.save();
  c.scale(1, flip);
  plate(c, "M-10 7.7V5L-6 0H6L10 5V7.7Z", ink);
  plate(c, "M-9 5L-6 1H6L9 5V6.6H-9Z", steel);
  plate(c, "M-9 5L-6 1H6L7 2H-5L-7 5Z", edge);
  plate(c, "M-6 7L-4 3H4L6 7Z", dark);
  for (let i = -3; i <= 3; i += 2) {
    c.fillStyle = ink;
    c.fillRect(i - 0.5, 4, 1, 2.3);
  }
  plate(c, "M-6 -5L-3 -9H3L6 -5V0L3 3H-3L-6 0Z", steel, 1);
  plate(c, "M-5 -5L-3 -8H3L4 -6H-2L-4 -4Z", edge);
  c.restore();
  c.save();
  c.translate(0, -2.8 * flip);
  c.rotate(bot.Angle ?? 0);
  c.translate(-pose.recoil * 2.4, 0);
  for (const sign of [-1, 1]) {
    c.save();
    c.scale(1, sign);
    plate(c, "M2 1H14V4H10L9 3H2Z", steel, 0.9);
    plate(c, "M4 1.5H10V2H4Z", edge);
    plate(c, "M11 1.4H13V3.5H11Z", accent);
    c.restore();
  }
  c.restore();
  dot(c, 0, -2.8 * flip, 4.2, ink);
  lens(c, 0, -2.8 * flip, 2.6, accent);
}
