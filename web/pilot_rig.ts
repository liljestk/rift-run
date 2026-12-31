// Per-pilot animation state machine, landing spring, aim tracking and trails.
import type { Frame, Point } from "./scene";
import { scale as PX } from "./art";
import {
  buildLeg,
  clamp,
  solveLegIK,
  v2,
  type LegPose,
  type Vec2,
} from "./pilot_ik";

export type { LegPose, Vec2 } from "./pilot_ik";
export { probeGroundY, solveLegIK } from "./pilot_ik";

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

type PilotData = Frame["Players"][string];
type RigState = {
  pos: Vec2;
  vel: Vec2;
  phase: number;
  grounded: boolean;
  comp: number;
  compVel: number;
  lean: number;
  recoil: number;
  lastFired: number;
  lastTime: number;
  scarf: Vec2[];
  ghosts: GhostPose[];
  ghostTimer: number;
};

const SEG = 3.8;
// A gap longer than this (tab switch, long GC pause) says nothing about current speed, so velocity restarts at rest.
const HITCH_SEC = 0.5;
const THRUST: Record<PilotAnimState, number> = {
  idle: 0.16,
  walk: 0.22,
  run: 0.32,
  jump: 0.82,
  fall: 0.2,
  grapple: 0.55,
  dash: 1,
  extract: 0.14,
};

function makeRig(p: PilotData, now: number): RigState {
  const f = p.Facing || 1;
  const wx = p.X * PX;
  const wy = p.Y * PX - 7;
  return {
    pos: v2(p.X, p.Y),
    vel: v2(0, 0),
    phase: 0,
    grounded: p.Grounded,
    comp: 0,
    compVel: 0,
    lean: 0,
    recoil: 0,
    lastFired: p.Fired ?? 0,
    lastTime: now,
    scarf: [v2(wx, wy), v2(wx - f * SEG, wy + 1), v2(wx - f * 7.6, wy + 2)],
    ghosts: [],
    ghostTimer: 0,
  };
}

function classify(p: PilotData, vel: Vec2, real: boolean): PilotAnimState {
  if (p.Evade > 0) {
    return "dash";
  }
  if (p.Anchor && (!p.Tail || p.OnRope)) {
    return "grapple";
  }
  if (!p.Grounded) {
    return vel.y < (real ? -2.5 : -4) ? "jump" : "fall";
  }
  if (p.Hold > 0) {
    return "extract";
  }
  const s = Math.abs(vel.x);
  const runAt = real ? 10 : 36;
  const walkAt = real ? 1.2 : 2.2;
  return s >= runAt ? "run" : s >= walkAt ? "walk" : "idle";
}

function aimOf(p: PilotData, dir: number, aim: Point | null, vel: Vec2) {
  let dx = dir * 10;
  let dy = 0;
  if (aim) {
    dx = aim.X - p.X;
    dy = aim.Y - p.Y;
  } else if (p.Beam) {
    dx = p.Beam.X - p.X;
    dy = p.Beam.Y - p.Y;
  } else if (Math.hypot(vel.x, vel.y) > 12) {
    dx = vel.x;
    dy = vel.y * 0.35;
  }
  return clamp(Math.atan2(dy, Math.max(0.5, dx * dir)), -1.25, 1.25);
}

function goalLean(
  state: PilotAnimState,
  p: PilotData,
  vx: number,
  dir: number,
) {
  if (state === "dash") {
    return 0.42;
  }
  if (state === "grapple" && p.Anchor) {
    return clamp(
      Math.atan2((p.Anchor.X - p.X) * dir, p.Y - p.Anchor.Y) * 0.45,
      -0.45,
      0.45,
    );
  }
  return state === "extract" ? 0.24 : clamp((vx * dir) / 145, -0.22, 0.34);
}

function stepMotion(st: RigState, p: PilotData, now: number) {
  const raw = (now - st.lastTime) / 1000;
  const dt = raw > 0 ? clamp(raw, 0.008, 0.05) : 0.016;
  const prevVy = st.vel.y;
  if (raw > HITCH_SEC) {
    st.vel = v2(0, 0);
  } else if (raw > 0.001) {
    // Sample over the real elapsed time; the clamped dt only paces the springs.
    const k = 1 - Math.exp(-dt * 24);
    st.vel.x += ((p.X - st.pos.x) / raw - st.vel.x) * k;
    st.vel.y += ((p.Y - st.pos.y) / raw - st.vel.y) * k;
  }
  const hit = Math.max(prevVy, st.vel.y);
  if (!st.grounded && p.Grounded && hit > 4) {
    st.compVel += clamp(hit * 1.6, 28, 72);
  }
  st.compVel += (-150 * st.comp - 15 * st.compVel) * dt;
  st.comp = clamp(st.comp + st.compVel * dt, -1.2, 3.8);
  st.grounded = p.Grounded;
  st.pos = v2(p.X, p.Y);
  st.lastTime = now;
  return dt;
}

function stepTrails(
  st: RigState,
  state: PilotAnimState,
  p: PilotData,
  sh: Vec2,
  dt: number,
) {
  const dir = p.Facing || 1;
  st.scarf[0] = v2(p.X * PX + (sh.x - 1.5) * dir, p.Y * PX + sh.y + 0.5);
  const dx0 = (-st.vel.x * PX * 0.08 - dir * 14) * dt;
  const dy0 = (26 - st.vel.y * PX * 0.04) * dt;
  for (let i = 1; i < st.scarf.length; i++) {
    const prev = st.scarf[i - 1];
    const dx = st.scarf[i].x + dx0 - prev.x;
    const dy = st.scarf[i].y + dy0 - prev.y;
    const d = Math.hypot(dx, dy) || 0.001;
    st.scarf[i] = v2(prev.x + (dx / d) * SEG, prev.y + (dy / d) * SEG);
  }
  st.ghosts = st.ghosts
    .map((g) => ({ ...g, alpha: g.alpha - dt * 4.5 }))
    .filter((g) => g.alpha > 0.04);
  st.ghostTimer -= dt;
  if (state === "dash" && st.ghostTimer <= 0) {
    st.ghosts = [
      ...st.ghosts.slice(-2),
      { x: p.X * PX, y: p.Y * PX, facing: dir, lean: st.lean, alpha: 0.52 },
    ];
    st.ghostTimer = 0.032;
  }
}

function buildPose(
  f: Frame,
  st: RigState,
  p: PilotData,
  now: number,
  dt: number,
  aim: Point | null,
): PilotPose {
  const dir = p.Facing || 1;
  const state = classify(p, st.vel, Boolean(f.Real));
  const spd = clamp(Math.abs(st.vel.x) / (f.Real ? 16 : 50), 0, 1.25);
  const moving = state === "walk" || state === "run";
  const cadence = f.Real ? 1.15 : 0.42;
  st.phase = moving
    ? st.phase + st.vel.x * dir * dt * cadence
    : st.phase * Math.exp(-dt * 10);
  st.lean +=
    (goalLean(state, p, st.vel.x, dir) - st.lean) * (1 - Math.exp(-dt * 16));
  const fired = p.Fired ?? 0;
  st.recoil =
    fired > st.lastFired || p.Beam ? 1 : Math.max(0, st.recoil - dt * 9);
  st.lastFired = fired;
  const bob = moving
    ? -Math.abs(Math.sin(st.phase)) * (0.9 + spd * 0.7)
    : Math.sin(now * 0.005) * 0.35;
  const pelvisY = st.comp + bob + (state === "extract" ? 2.4 : 0);
  const hip = v2(0, -0.5 + pelvisY);
  const sh = v2(Math.sin(st.lean) * 6.2, hip.y - Math.cos(st.lean) * 6.2);
  const aimAngle = aimOf(p, dir, aim, st.vel);
  const r = 5.4 - st.recoil * 1.4;
  const fHand = v2(
    sh.x + Math.cos(aimAngle) * r,
    sh.y + Math.sin(aimAngle) * r,
  );
  stepTrails(st, state, p, sh, dt);
  return {
    state,
    facing: dir,
    lean: st.lean,
    pelvisY,
    aimAngle,
    recoil: st.recoil,
    thruster: THRUST[state],
    backLeg: buildLeg(f, p, state, hip, st.phase + Math.PI, spd, false),
    frontLeg: buildLeg(f, p, state, hip, st.phase, spd, true),
    shoulder: sh,
    frontElbow: solveLegIK(sh, fHand, 3.2, 3.2, -1),
    frontHand: fHand,
    backHand: v2(
      sh.x + Math.cos(aimAngle) * (r + 1.8),
      sh.y + Math.sin(aimAngle) * (r + 1.8) + 0.8,
    ),
    head: v2(sh.x + Math.sin(st.lean) * 3.8, sh.y - 3.8),
    headAngle: clamp(aimAngle * 0.38, -0.45, 0.45),
    scarf: st.scarf.map((n) => v2(n.x, n.y)),
    ghosts: st.ghosts,
  };
}

export function createPilotRig() {
  const states = new Map<string, RigState>();
  let lastSeed = -1;
  return {
    prune(f: Frame) {
      if (f.Seed !== lastSeed) {
        states.clear();
        lastSeed = f.Seed;
        return;
      }
      for (const id of states.keys()) {
        if (f.Players[id]?.Status !== "live") {
          states.delete(id);
        }
      }
    },
    update(f: Frame, id: string, p: PilotData, now: number, aim: Point | null) {
      if (f.Seed !== lastSeed) {
        states.clear();
        lastSeed = f.Seed;
      }
      let st = states.get(id);
      if (!st || Math.hypot(p.X - st.pos.x, p.Y - st.pos.y) > 8) {
        st = makeRig(p, now);
        states.set(id, st);
      }
      return buildPose(f, st, p, now, stepMotion(st, p, now), aim);
    },
  };
}
