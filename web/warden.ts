// The Warden high-DPI industrial walker mech renderer, attack telegraphs and weak-point reticle.
import { scale } from "./art";
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import { project, type Paint } from "./marker_icons";
import type { RCLayer } from "./rc_hooks";
import type { Frame } from "./scene";

const ink = "#0c111d";
const hull = "#2c3849";
const armor = "#53687e";
const edge = "#bfd9e8";
const hazard = "#f2a93b";
const cyan = "#38f4ff";
const gold = "#ffd47a";
const danger = "#ff2b5c";
const legScale = 1.85;

function poly(c: Paint, fill: string, pts: readonly number[], width = 1.8) {
  c.beginPath();
  c.moveTo(pts[0], pts[1]);
  for (let i = 2; i < pts.length; i += 2) {
    c.lineTo(pts[i], pts[i + 1]);
  }
  c.closePath();
  c.fillStyle = fill;
  c.fill();
  if (width > 0) {
    c.strokeStyle = ink;
    c.lineWidth = width;
    c.stroke();
  }
}

function drawStrut(
  c: Paint,
  x1: number,
  y1: number,
  x2: number,
  y2: number,
  thickness: number,
  fill: string,
) {
  c.save();
  c.translate(x1, y1);
  c.rotate(Math.atan2(y2 - y1, x2 - x1));
  const len = Math.hypot(x2 - x1, y2 - y1);
  poly(
    c,
    fill,
    [0, -thickness, len, -thickness * 0.8, len, thickness * 0.8, 0, thickness],
    1.5,
  );
  c.fillStyle = edge;
  c.fillRect(2, -thickness * 0.6, Math.max(0, len - 5), thickness * 0.4);
  c.restore();
}

function drawArticulatedLeg(
  c: Paint,
  l: EnemyPose["frontLeg"],
  front: boolean,
  exposed: boolean,
  pulse: number,
) {
  const hx = l.hip.x * legScale;
  const hy = l.hip.y * legScale + 4;
  const kx = l.knee.x * legScale;
  const ky = l.knee.y * legScale + 2;
  const fx = l.foot.x * legScale;
  const fy = l.foot.y * legScale + 1;
  drawStrut(c, hx, hy, kx, ky, 4.2, front ? armor : hull);
  drawStrut(c, kx, ky, fx, fy, 3.6, front ? armor : hull);
  c.save();
  c.translate(kx, ky);
  poly(
    c,
    front ? hull : ink,
    [-5, -3.5, 0, -5, 5, -3.5, 5, 3.5, 0, 5, -5, 3.5],
  );
  c.fillStyle = exposed ? (pulse > 0 ? cyan : gold) : hazard;
  c.beginPath();
  c.arc(0, 0, exposed ? 3.2 + pulse * 0.8 : 2.1, 0, Math.PI * 2);
  c.fill();
  c.restore();
  c.save();
  c.translate(fx, fy);
  c.rotate(l.footAngle);
  poly(
    c,
    front ? armor : hull,
    [-7, 2.5, -5, -3.5, 5, -3.5, 8.5, 0.5, 8.5, 2.5],
  );
  c.fillStyle = hazard;
  c.fillRect(-4, -1.5, 8, 1.8);
  c.restore();
}

function drawThrusters(c: Paint, pulse: number) {
  for (const sx of [-14, 14]) {
    poly(c, hazard, [sx - 5, 8, sx + 5, 8, sx, 24 + pulse * 5], 0);
    poly(c, "#fff5cc", [sx - 2.5, 8, sx + 2.5, 8, sx, 17 + pulse * 3], 0);
  }
}

function drawTelegraph(c: Paint, bot: Drone, now: number) {
  const pulse = 0.5 + 0.5 * Math.sin(now * 0.02);
  if (bot.State === "windup" || bot.State === "fire") {
    const a = bot.Angle ?? 0;
    const len = 112;
    const spread = 0.17;
    c.save();
    c.rotate(a);
    c.fillStyle = `rgba(255, 43, 92, ${0.14 + pulse * 0.12})`;
    c.beginPath();
    c.moveTo(14, 0);
    c.lineTo(Math.cos(-spread) * len, Math.sin(-spread) * len);
    c.lineTo(Math.cos(spread) * len, Math.sin(spread) * len);
    c.closePath();
    c.fill();
    c.strokeStyle = bot.State === "fire" ? danger : gold;
    c.lineWidth = 1.6;
    c.setLineDash([7, 5]);
    c.stroke();
    c.restore();
    return;
  }
  if (bot.State === "stomp") {
    const r = 14 * scale;
    c.save();
    c.strokeStyle = danger;
    c.lineWidth = 2.4;
    c.setLineDash([9, 6]);
    c.beginPath();
    c.arc(0, 14, r * (0.45 + 0.55 * ((now % 450) / 450)), 0, Math.PI * 2);
    c.stroke();
    c.strokeStyle = `rgba(255, 212, 122, ${0.4 + pulse * 0.35})`;
    c.setLineDash([]);
    c.beginPath();
    c.arc(0, 14, r, 0, Math.PI * 2);
    c.stroke();
    c.restore();
    return;
  }
  if (bot.State === "barrage") {
    const a = bot.Angle ?? -Math.PI / 4;
    c.save();
    c.rotate(a);
    c.fillStyle = `rgba(242, 169, 59, ${0.16 + pulse * 0.12})`;
    c.beginPath();
    c.moveTo(0, -10);
    c.lineTo(86, -34);
    c.lineTo(86, 14);
    c.closePath();
    c.fill();
    c.strokeStyle = danger;
    c.lineWidth = 1.8;
    c.stroke();
    c.restore();
  }
}

function drawTorso(c: Paint, rage: boolean, vent: boolean, pulse: number) {
  poly(
    c,
    hull,
    [-22, -14, -14, -22, 14, -22, 22, -14, 18, 8, 8, 12, -8, 12, -18, 8],
  );
  poly(c, armor, [-19, -13, -11, -20, 11, -20, 19, -13, 14, -2, -14, -2]);
  poly(c, edge, [-15, -15, -10, -19, 10, -19, 15, -15, 11, -13, -11, -13], 0);
  poly(c, hazard, [-16, 1, -7, 1, -9, 6, -15, 6], 1.2);
  poly(c, hazard, [7, 1, 16, 1, 15, 6, 9, 6], 1.2);
  // Armored head sensor block.
  poly(c, hull, [-9, -22, -6, -27, 7, -27, 10, -22]);
  c.fillStyle = rage ? danger : "#ff5a7e";
  c.fillRect(-5, -25.2, 12, 2.4);
  // Central chest reactor housing.
  poly(c, ink, [-8, -6, 8, -6, 10, 0, 8, 6, -8, 6, -10, 0], 1.5);
  c.fillStyle = vent ? cyan : rage ? danger : "#ff8f3a";
  c.beginPath();
  c.arc(0, 0, vent ? 6.2 + pulse * 1.4 : 4.2, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = vent ? "#e9ffff" : gold;
  c.beginPath();
  c.arc(0, 0, vent ? 3.2 : 1.8, 0, Math.PI * 2);
  c.fill();
}

function drawShoulderCannons(
  c: Paint,
  bot: Drone,
  recoil: number,
  rage: boolean,
) {
  const angle = bot.Angle ?? (bot.Facing && bot.Facing < 0 ? Math.PI : 0);
  for (const sy of [-15, -8]) {
    c.save();
    c.translate(0, sy);
    c.rotate(angle);
    c.translate(-recoil * 3, 0);
    poly(c, hull, [-8, -4.5, 16, -3.5, 16, 3.5, -8, 4.5], 1.6);
    c.fillStyle = armor;
    c.fillRect(-4, -2.5, 15, 2.4);
    c.fillStyle = rage ? danger : hazard;
    c.fillRect(13, -3, 3, 6);
    c.restore();
  }
}

export function drawWarden(c: Paint, bot: Drone, pose: EnemyPose, now: number) {
  const rage = bot.HP * 2 < bot.MaxHP;
  const vent = bot.State === "vent";
  const legsExposed = !rage && (bot.State === "windup" || bot.State === "fire");
  const pulse = Math.sin(now * 0.016);
  c.save();
  c.translate(bot.X * scale, bot.Y * scale);
  c.lineJoin = "round";
  drawTelegraph(c, bot, now);
  c.save();
  c.scale(pose.facing, 1);
  if (!bot.Grounded) {
    drawThrusters(c, pulse);
  }
  drawArticulatedLeg(c, pose.backLeg, false, legsExposed, pulse);
  c.save();
  c.translate(0, pose.pelvisY);
  c.rotate(pose.lean * 0.45);
  drawTorso(c, rage, vent, pulse);
  c.restore();
  drawArticulatedLeg(c, pose.frontLeg, true, legsExposed, pulse);
  c.restore();
  drawShoulderCannons(c, bot, pose.recoil, rage);
  c.restore();
}

export function drawWardenWeakPoint(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  const boss = f.Boss;
  if (!boss || boss.Kind !== "warden" || !boss.WeakPoint || !boss.WeakKind) {
    return;
  }
  const pt = project(
    boss.WeakPoint.X,
    boss.WeakPoint.Y,
    layer.eye,
    layer.kick,
    layer.sx,
    layer.sy,
    scale,
  );
  if (pt.x < -48 || pt.x > layer.w + 48 || pt.y < -48 || pt.y > layer.h + 48) {
    return;
  }
  const pulse = 0.5 + 0.5 * Math.sin(now * 0.018);
  const r = (boss.WeakKind === "reactor" ? 17 : 15) + pulse * 4;
  c.save();
  c.translate(pt.x, pt.y);
  c.strokeStyle = cyan;
  c.lineWidth = 2.4;
  c.beginPath();
  c.arc(0, 0, r, 0, Math.PI * 2);
  c.stroke();
  c.rotate(now * 0.004);
  c.strokeStyle = gold;
  c.lineWidth = 1.8;
  c.setLineDash([7, 5]);
  c.beginPath();
  c.arc(0, 0, r + 5, 0, Math.PI * 2);
  c.stroke();
  c.restore();
}
