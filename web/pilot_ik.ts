// Two-bone analytical leg IK and terrain foot-height probing.
import type { Frame } from "./scene";
import { scale as PX } from "./art";
import { clamp } from "./constants";

export { clamp };

export type Vec2 = { x: number; y: number };
export type LegPose = { hip: Vec2; knee: Vec2; foot: Vec2; footAngle: number };
export type PilotAnimState =
  "idle" | "walk" | "run" | "jump" | "fall" | "grapple" | "dash" | "extract";
export type GhostPose = {
  x: number;
  y: number;
  facing: number;
  lean: number;
  alpha: number;
};
export type PilotPose = {
  state: PilotAnimState;
  facing: number;
  lean: number;
  pelvisY: number;
  aimAngle: number;
  recoil: number;
  thruster: number;
  backLeg: LegPose;
  frontLeg: LegPose;
  shoulder: Vec2;
  frontElbow: Vec2;
  frontHand: Vec2;
  backHand: Vec2;
  head: Vec2;
  headAngle: number;
  scarf: Vec2[];
  ghosts: GhostPose[];
};

const LIMB = 5.4;
const FOOT_Y = 9;
const AIR: Record<string, [number, number, number, number, number, number]> = {
  jump: [2.8, 4.8, -2.4, 7.4, -0.2, 0.35],
  dash: [-3.2, 6.4, -5.4, 5.2, 0.5, 0.5],
  grapple: [1.8, 6.2, -2.8, 7.5, 0.25, 0.25],
};

export const v2 = (x: number, y: number): Vec2 => ({ x, y });

export function solveLegIK(
  hip: Vec2,
  tgt: Vec2,
  l1: number,
  l2: number,
  bend: number,
): Vec2 {
  const dx = tgt.x - hip.x;
  const dy = tgt.y - hip.y;
  const raw = Math.hypot(dx, dy);
  const d = clamp(raw, Math.abs(l1 - l2) + 0.05, (l1 + l2) * 0.995);
  const ux = raw > 0.001 ? dx / raw : 0;
  const uy = raw > 0.001 ? dy / raw : 1;
  const a = (l1 * l1 - l2 * l2 + d * d) / (2 * d);
  const h = Math.sqrt(Math.max(0, l1 * l1 - a * a)) * (bend >= 0 ? 1 : -1);
  return v2(hip.x + ux * a + uy * h, hip.y + uy * a - ux * h);
}

export function probeGroundY(
  rows: string[],
  ox: number,
  oy: number,
  wx: number,
  wy: number,
): number | null {
  const col = Math.floor(wx) - ox;
  if (col < 0 || !rows.length || col >= rows[0].length) {
    return null;
  }
  const base = Math.floor(wy) - oy;
  for (let r = base - 1; r <= base + 2; r++) {
    const ok =
      rows[r]?.[col] === "#" && (r === 0 || rows[r - 1]?.[col] !== "#");
    if (r >= 0 && r < rows.length && ok) {
      return oy + r;
    }
  }
  return null;
}

function snapFootToTerrain(
  f: Frame,
  p: Frame["Players"][string],
  sx: number,
  fy: number,
  ang: number,
) {
  const dir = p.Facing || 1;
  const wx = p.X + (sx * dir) / PX;
  const gy = probeGroundY(f.Rows, f.Origin.X, f.Origin.Y, wx, p.Y + 1.5);
  if (gy === null) {
    return { fy, ang };
  }
  const ly = (gy - p.Y) * PX;
  const nextFy = ly >= FOOT_Y - 6 && ly <= FOOT_Y + 6 ? ly : fy;
  const nx = probeGroundY(
    f.Rows,
    f.Origin.X,
    f.Origin.Y,
    wx + 0.5 * dir,
    p.Y + 1.5,
  );
  const nextAng =
    nx !== null ? clamp(Math.atan2((nx - gy) * 0.5, 0.5), -0.45, 0.45) : ang;
  return { fy: nextFy, ang: nextAng };
}

function groundedFoot(
  f: Frame,
  p: Frame["Players"][string],
  state: string,
  ph: number,
  spd: number,
  front: boolean,
) {
  if (state === "extract") {
    return { foot: v2(front ? 3.2 : -3.2, FOOT_Y), ang: 0 };
  }
  const sx = (1.6 + spd * 4.2) * Math.sin(ph);
  const lift = Math.max(0, -Math.cos(ph)) * (1.2 + spd * 3.1);
  const fy = FOOT_Y - lift;
  const ang = lift > 0.6 ? -0.25 * Math.sin(ph) : 0;
  if (lift >= 1.1) {
    return { foot: v2(sx, fy), ang };
  }
  const snapped = snapFootToTerrain(f, p, sx, fy, ang);
  return { foot: v2(sx, snapped.fy), ang: snapped.ang };
}

export function buildLeg(
  f: Frame,
  p: Frame["Players"][string],
  state: string,
  hip: Vec2,
  ph: number,
  spd: number,
  front: boolean,
): LegPose {
  if (p.Grounded && state !== "dash") {
    const g = groundedFoot(f, p, state, ph, spd, front);
    return {
      hip,
      knee: solveLegIK(hip, g.foot, LIMB, LIMB, 1),
      foot: g.foot,
      footAngle: g.ang,
    };
  }
  const [fx, fy, bx, by, fa, ba] = AIR[state] ?? [
    2.2, 6.8, -2.2, 8.1, 0.18, 0.18,
  ];
  const foot = front ? v2(fx, fy) : v2(bx, by);
  return {
    hip,
    knee: solveLegIK(hip, foot, LIMB, LIMB, 1),
    foot,
    footAngle: front ? fa : ba,
  };
}
