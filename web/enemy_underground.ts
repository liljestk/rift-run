// Subterranean enemy renderers: skitter crawlers, Predator-cloak wraiths, and segmented Dune wyrms.
import { scale } from "./art";
import { light } from "./effects";
import { registerEnemyDraw, registerWorldDraw } from "./rc_hooks";
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import type { Frame } from "./scene";

type Paint = CanvasRenderingContext2D;

let thermalRevealActive = false;

export function isWraithStealthed(bot: Drone): boolean {
  return (
    bot.Kind === "wraith" && (bot.Cloak ?? 0) >= 50 && !thermalRevealActive
  );
}

function syncCloakReveal(_c: Paint, f: Frame) {
  const mods = (f as { WeaponMods?: string[] }).WeaponMods;
  thermalRevealActive = Boolean(
    (f.ScanUntil ?? 0) > 0 || mods?.includes("thermal_optic"),
  );
}

function drawSkitterHD(c: Paint, bot: Drone, pose: EnemyPose, now: number) {
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 0.65;
  const f = pose.facing || bot.Facing || 1;
  const phase = now * 0.032 + bot.ID;
  c.save();
  c.translate(x, y);
  c.scale(sz * f, sz);
  // 4 pairs of scuttling chitin legs
  c.strokeStyle = "#3a2548";
  c.lineWidth = 1.8;
  for (let i = -2; i <= 1; i++) {
    const swing = Math.sin(phase + i * 1.4) * 3.5;
    c.beginPath();
    c.moveTo(i * 2.8, 0);
    c.lineTo(i * 3.8 + swing, 6.5);
    c.stroke();
  }
  // Hunched armored carapace
  c.fillStyle = "#2b1c38";
  c.beginPath();
  c.ellipse(0, -1.5, 8.5, 5.2, -0.1, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = "#b85cff";
  c.lineWidth = 1.1;
  c.beginPath();
  c.arc(-1, -2.5, 5.5, Math.PI * 1.1, Math.PI * 1.85);
  c.stroke();
  // Mandibles & triple bioluminescent eyes
  c.fillStyle = "#e879ff";
  c.fillRect(5.2, -3.5, 2.2, 1.8);
  c.fillRect(6.5, -1.4, 1.8, 1.5);
  c.strokeStyle = "#d9c2e8";
  c.beginPath();
  c.moveTo(7, 0);
  c.lineTo(11, 2);
  c.moveTo(7, 1.5);
  c.lineTo(10.5, 4);
  c.stroke();
  c.restore();
}

function drawWraithCloakShimmer(
  c: Paint,
  bot: Drone,
  f: number,
  cloak: number,
  now: number,
) {
  const pulse = Math.sin(now * 0.015 + bot.ID);
  const alpha = Math.max(0.08, 1 - cloak / 105);
  c.save();
  c.globalAlpha = alpha;
  drawWraithBody(c, f);
  c.restore();
  // Refractive Predator ripple outline
  c.save();
  c.strokeStyle = "rgba(155, 238, 255, 0.28)";
  c.lineWidth = 1.1;
  c.setLineDash([4, 4]);
  c.beginPath();
  c.ellipse(pulse * 0.7, -3, 7.2, 11.5, 0, 0, Math.PI * 2);
  c.stroke();
  // Subtle Predator 3-dot triangular laser visor glint
  c.fillStyle = "rgba(255, 72, 110, 0.62)";
  c.fillRect(2.5 * f, -10.5, 1.4, 1.4);
  c.fillRect(4.5 * f, -10.5, 1.4, 1.4);
  c.fillRect(3.5 * f, -8.8, 1.4, 1.4);
  c.restore();
}

function drawWraithBody(c: Paint, f: number) {
  c.fillStyle = "#16202a";
  c.beginPath();
  c.moveTo(-4 * f, 8);
  c.lineTo(-5 * f, -6);
  c.lineTo(0, -13);
  c.lineTo(5 * f, -8);
  c.lineTo(4 * f, 8);
  c.closePath();
  c.fill();
  c.strokeStyle = "#4cd4e8";
  c.lineWidth = 1.1;
  c.stroke();
  // Wrist plasma blades
  c.strokeStyle = "#ff4d7d";
  c.lineWidth = 1.4;
  c.beginPath();
  c.moveTo(4 * f, -1);
  c.lineTo(11 * f, 3);
  c.stroke();
}

function drawWraithHD(c: Paint, bot: Drone, pose: EnemyPose, now: number) {
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 1.05;
  const f = pose.facing || bot.Facing || 1;
  const cloak = bot.Cloak ?? 0;
  c.save();
  c.translate(x, y);
  c.scale(sz, sz);
  if (cloak >= 50 && !thermalRevealActive) {
    drawWraithCloakShimmer(c, bot, f, cloak, now);
  } else {
    drawWraithBody(c, f);
    if (thermalRevealActive && cloak >= 50) {
      c.strokeStyle = "#ff9d3b";
      c.lineWidth = 1.6;
      c.strokeRect(-8, -15, 16, 25);
    } else if (cloak > 0) {
      c.strokeStyle = "#7cf2ffaa";
      c.lineWidth = 1.1;
      c.beginPath();
      c.arc(0, -3, 10 + Math.sin(now * 0.04) * 2, 0, Math.PI * 2);
      c.stroke();
    }
  }
  c.restore();
}

function drawWyrmHD(c: Paint, bot: Drone, _pose: EnemyPose, now: number) {
  const segs = bot.Segments?.length ? bot.Segments : [{ X: bot.X, Y: bot.Y }];
  const sz = bot.Scale || 2.3;
  // Draw tail-to-head so armored segments overlap naturally
  for (let i = segs.length - 1; i >= 0; i--) {
    const s = segs[i];
    const taper = 1 - (i / Math.max(1, segs.length)) * 0.45;
    const rad = 7.5 * sz * taper;
    const sx = s.X * scale;
    const sy = s.Y * scale;
    c.save();
    c.translate(sx, sy);
    c.fillStyle = i % 2 === 0 ? "#4a3326" : "#3a271d";
    c.beginPath();
    c.arc(0, 0, rad, 0, Math.PI * 2);
    c.fill();
    c.strokeStyle = "#d49a56";
    c.lineWidth = 1.6;
    c.stroke();
    if (i > 0 && i % 3 === 0) {
      c.fillStyle = "#ff9f43";
      c.beginPath();
      c.arc(0, 0, rad * 0.28, 0, Math.PI * 2);
      c.fill();
    }
    c.restore();
  }
  drawWyrmHead(c, bot, sz, now);
}

function drawWyrmHead(c: Paint, bot: Drone, sz: number, now: number) {
  const hx = bot.X * scale;
  const hy = bot.Y * scale;
  const ang = bot.Angle ?? 0;
  const open = bot.State === "windup" || bot.State === "breach";
  const rad = 8.4 * sz;
  if (open) {
    const tremor = 0.5 + 0.25 * Math.sin(now * 0.035);
    light(c, hx, hy, 38 * sz, "#ff9933", tremor);
    c.save();
    c.strokeStyle = `rgba(255, 190, 95, ${tremor.toFixed(2)})`;
    c.lineWidth = 1.6;
    c.setLineDash([6, 4]);
    c.beginPath();
    c.arc(hx, hy, rad * (1.35 + 0.25 * Math.sin(now * 0.04)), 0, Math.PI * 2);
    c.stroke();
    c.restore();
  }
  c.save();
  c.translate(hx, hy);
  c.rotate(ang);
  c.fillStyle = open ? "#ffae42" : "#22140f";
  c.beginPath();
  c.arc(rad * 0.35, 0, rad * 0.52, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = "#f2d2a9";
  c.lineWidth = 2.1;
  for (const dir of [-1, 1]) {
    const spread = open ? 0.65 : 0.25;
    c.beginPath();
    c.moveTo(rad * 0.2, dir * rad * 0.45);
    c.lineTo(rad * 1.15, dir * rad * spread);
    c.stroke();
  }
  c.restore();
}

registerWorldDraw(syncCloakReveal);
registerEnemyDraw("skitter", drawSkitterHD);
registerEnemyDraw("wraith", drawWraithHD);
registerEnemyDraw("wyrm", drawWyrmHD);
