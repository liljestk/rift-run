import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import {
  leg,
  shadow,
  plate,
  lens,
  ink,
  steel,
  dark,
  edge,
  type Paint,
} from "./enemy_armor";

const red = "#ff325d";

function chassis(c: Paint, p: EnemyPose, w: number) {
  c.scale(p.facing, 1);
  for (const foot of [p.backLeg, p.frontLeg]) {
    if (foot.planted) {
      shadow(c, foot);
    }
  }
  leg(c, p.backLeg, false, red, w);
  c.save();
  c.translate(0, p.pelvisY);
  c.rotate(p.lean * 0.6);
}

function barrel(c: Paint, p: EnemyPose, long: boolean, heavy = false) {
  c.save();
  c.translate(heavy ? 3 : 0, p.pelvisY - (heavy ? 4 : 5.7));
  c.rotate(p.aimAngle);
  c.translate(-p.recoil * 2, 0);
  if (heavy) {
    c.scale(1.48, 1.58);
  }
  if (long) {
    plate(c, "M0 -1.1H13L14 -1.7H16V1.5H13V.8H0Z", steel, 0.9);
    plate(c, "M7 -.8H14V-.2H7Z M-1 -3H4V-2H-1Z", edge);
    lens(c, 15, 0, 1.1, red);
  }
  plate(c, "M-2 -2H5L6 -1.4H9V1.5H4L3 2.4H-1L-2 1Z", dark, 0.85);
  plate(c, "M-1.6 -1.6H4.6L6 -.5H2L1 .8H-1Z", steel);
  plate(c, "M-1 -1.5H4.5L5 -.95H-.6Z", edge);
  plate(c, "M2 0H5V1H2Z M6 -1.4H7V1.4H6Z", ink);
  plate(c, "M7.5 -1H8.5V1H7.5Z", heavy ? "#ff8b38" : red);
  if (heavy) {
    plate(c, "M-3 -2L-1 -3H1L2 0L1 2H-2L-3 1Z", steel, 0.7);
    plate(c, "M-2 -1.8H.5L1 -.6H-2Z", edge);
    lens(c, -0.6, 0.4, 0.85, red);
  }
  c.restore();
}

function trooper(c: Paint, p: EnemyPose, long: boolean) {
  chassis(c, p, 1);
  plate(c, "M-5 0L-6 -8L-4 -10L2 -9L4 -6L2 0Z", dark, 0.95);
  plate(c, "M-5 -8L-4 -9L-3 -7V-2H-5Z", steel);
  plate(c, "M-2 -8H3L3.6 -6L1 -3H-2Z", edge);
  plate(c, "M-3 -.5L-2 -3H2L3 0Z", steel, 0.7);
  if (long) {
    plate(c, "M-3 -9L-5 -18L-4.5 -18L-2 -10Z", edge);
    lens(c, -4.8, -18, 0.9, red);
    plate(c, "M-5 -11L-3 -14L1 -15L4 -12L-1 -8L-7 -4Z", "#79405c", 0.8);
  }
  plate(c, "M-3 -12L-1 -14.6H2L4 -12V-9L2 -8H-2Z", steel, 0.9);
  plate(c, "M-2.6 -12L-1 -14H2L3 -13H0L-1 -12Z", edge);
  plate(c, "M-1 -12H4V-10H2L1 -8L-1 -9Z", ink);
  plate(c, "M0 -11.6H4V-10.5H1Z", red);
  lens(c, 2.7, -11, 1.1, red);
  if (long) {
    plate(c, "M-5 -9L1 -8L3 -9L2 -7L-4 -6Z", "#e35467");
  }
  c.restore();
  leg(c, p.frontLeg, true, red);
  barrel(c, p, long);
}

export function drawWalkerHD(c: Paint, p: EnemyPose) {
  trooper(c, p, false);
}
export function drawSniperHD(c: Paint, p: EnemyPose) {
  trooper(c, p, true);
}

export function drawLeaperHD(c: Paint, b: Drone, p: EnemyPose) {
  chassis(c, p, 0.92);
  plate(c, "M-11 -7L-5 -5L-2 -8L5 -7L9 -4L6 0L4 -2L-3 1L-7 -2Z", "#46223e", 1);
  plate(c, "M-8 -5L-4 -4L-2 -7L1 -7L-2 -1L-5 -2Z", "#b65e80");
  plate(c, "M-3 -5L-2 -7H1L0 -6Z M1 -4L3 -7L6 -6L8 -4Z", "#ffb6ad");
  plate(c, "M-4 -2L-2 -5L-3 -2Z M0 -2L2 -6L1 -2Z", red);
  plate(c, "M3 -4H8L6 -2H3Z", ink);
  lens(c, 5.6, -3, b.State === "windup" ? 2.4 : 1.3, red);
  c.restore();
  leg(c, p.frontLeg, true, red, 0.92);
}

export function drawColossusHD(c: Paint, b: Drone, p: EnemyPose) {
  chassis(c, p, 1.5);
  // Rear heat exchangers and counterweight.
  plate(c, "M-11 -4V-14L-9 -16H-4L-2 -12V0H-8Z", dark, 1);
  plate(c, "M-11 -13L-9 -15H-5V-12H-11Z", "#e16b32");
  plate(c, "M-10 -13L-9 -15H-6L-7 -14Z", "#ffcf88");
  for (let i = 0; i < 4; i++) {
    c.fillStyle = i === 0 ? "#ff693b" : ink;
    c.fillRect(-10, -11 + i * 1.6, 4, 0.86);
  }
  // Recessed waist, sloped glacis and articulated shoulder.
  plate(c, "M-6 -10L-3 -13H5L9 -9V-3L5 1H-5L-8 -4Z", dark, 1.1);
  plate(c, "M-6 -5L4 -4L7 -2L4 0H-4Z", ink);
  plate(c, "M-5 -3H3L2 -1H-4Z", "#e78037");
  plate(c, "M-7 -10L-4 -13H1L3 -10L1 -5H-5L-8 -7Z", steel, 0.85);
  plate(c, "M-7 -10L-4 -13H1L2 -11H-4L-6 -9Z", edge);
  plate(c, "M-7 -8L-5 -6H1L0 -5H-5Z", dark);
  plate(c, "M-5 -7L-4 -9H-3L-4 -7Z M-3 -7L-2 -9H-1L-2 -7Z", "#ffb45c");
  plate(c, "M0 -12L2 -16H6L9 -13V-9L5 -7L1 -9Z", steel, 1);
  plate(c, "M1 -12L2 -15H6L8 -13H4Z", edge);
  plate(c, "M2 -12H9L8 -10L4 -9Z", ink);
  plate(c, "M3 -11.7H9L8 -10.6H4Z", red);
  lens(c, 6.7, -11, b.State === "windup" ? 2.6 : 1.55, red);
  c.restore();
  leg(c, p.frontLeg, true, "#ff833c", 1.5);
  barrel(c, p, false, true);
}
