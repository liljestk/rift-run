// High-DPI silhouettes for Rift Surge enemies: Sweeper (fast interceptor) and Stalker (ambush hunter).
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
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

const surgePink = "#ff3d8c";
const surgeAmber = "#ff9d42";

function jetFlame(c: Paint, x: number, y: number, len: number, w: number) {
  c.fillStyle = surgePink;
  c.beginPath();
  c.moveTo(x - w, y);
  c.lineTo(x + w, y);
  c.lineTo(x, y + len);
  c.closePath();
  c.fill();
  c.fillStyle = "#ffe8f3";
  c.beginPath();
  c.moveTo(x - w * 0.45, y);
  c.lineTo(x + w * 0.45, y);
  c.lineTo(x, y + len * 0.52);
  c.closePath();
  c.fill();
}

export function drawSweeperHD(c: Paint, bot: Drone, now: number) {
  const tilt = Math.max(-0.42, Math.min(0.42, (bot.VX ?? 0) * 1.1));
  c.rotate(tilt);
  const burn = 5.4 + Math.sin(now * 0.06 + bot.ID) * 1.8;
  // Twin swept razor wings and afterburners.
  for (const sign of [-1, 1]) {
    jetFlame(c, sign * 6.5, 2.2, burn, 1.5);
    c.save();
    c.scale(sign, 1);
    plate(c, "M4 -2L15 -8L13 -1L8 3L4 2Z", dark, 1);
    plate(c, "M6 -2L13 -6.5L11.5 -2L7 1Z", steel);
    plate(c, "M7 -3.5L13 -6.5L11.8 -4.5Z", edge);
    plate(c, "M8 -1L11.5 -2.5L11 -0.8L7.5 0.6Z", surgePink);
    c.restore();
  }
  // Forward delta fuselage with amber surge chevrons.
  plate(c, "M0 -8L6 -2L5 4L0 7L-5 4L-6 -2Z", dark, 1);
  plate(c, "M0 -6.8L4.6 -1.8L2.8 1H-2.8L-4.6 -1.8Z", steel);
  plate(c, "M0 -6L3 -2H-3Z", edge);
  plate(c, "M-3.5 1.5H3.5L2.4 3.5H-2.4Z", surgeAmber);
  // Underslung rotary pulse cannon & hot crimson-pink visor.
  plate(c, "M-1.6 4.5H1.6V8.5H-1.6Z", "#10161e", 0.7);
  lens(c, 0, -0.5, bot.State === "windup" ? 3.2 : 2.3, surgePink);
}

export function drawStalkerHD(c: Paint, bot: Drone, p: EnemyPose, now: number) {
  const pulse = 0.8 + 0.2 * Math.sin(now * 0.02 + bot.ID);
  c.scale(p.facing, 1);
  for (const foot of [p.backLeg, p.frontLeg]) {
    if (foot.planted) {
      shadow(c, foot);
    }
  }
  leg(c, p.backLeg, false, surgePink, 0.9);
  c.save();
  c.translate(0, p.pelvisY);
  c.rotate(p.lean * 0.9 + 0.14);
  // Jagged obsidian dorsal fins and hunched predator spine.
  plate(c, "M-9 -5L-6 -12L-3 -8L0 -13L3 -8L6 -4L4 0L-6 0Z", "#1c1324", 1);
  plate(c, "M-7 -6L-5 -10L-3.2 -7Z M-1 -7.5L0 -11.2L2 -7Z", "#ff4da6");
  // Sleek forward carapace and shoulder blade.
  plate(c, "M-6 -2L-4 -7H3L7 -3L5 1H-4Z", "#2b1d35", 0.95);
  plate(c, "M-4 -6H2.5L5 -3.8H-3Z", "#6c487c");
  // Predator visor head with glowing slit.
  plate(c, "M2 -6L5 -8.5L10 -6L9 -2.5L4 -2Z", dark, 0.9);
  plate(c, "M4.5 -5.8H9.2V-4.2H5Z", surgePink);
  lens(c, 7.6, -5, (bot.State === "windup" ? 2.6 : 1.7) * pulse, surgePink);
  // Lunging mantis-claw forearm.
  plate(c, "M4 -2L10 -1L13 3L9 2.2L6.5 4.2L4.2 1Z", steel, 0.85);
  plate(c, "M8.8 0L12.6 2.7L9.5 1.7Z", edge);
  c.restore();
  leg(c, p.frontLeg, true, surgePink, 0.9);
}
