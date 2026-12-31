// Per-NPC procedural IK, terrain foot-snapping, landing spring, recoil and kinematic trails.
import type { Frame } from "./scene";
import type { Drone } from "./enemies";
import { scale as PX } from "./art";
import {
  clamp,
  probeGroundY,
  solveLegIK,
  v2,
  type LegPose,
  type Vec2,
} from "./pilot_ik";

export type EnemyPose = {
  facing: number;
  lean: number;
  pelvisY: number;
  aimAngle: number;
  recoil: number;
  crouch: number;
  backLeg: EnemyLeg;
  frontLeg: EnemyLeg;
  cloak: readonly Vec2[];
  trail: readonly Vec2[];
};

type RigState = {
  pos: Vec2;
  vel: Vec2;
  phase: number;
  grounded: boolean;
  comp: number;
  compVel: number;
  lean: number;
  recoil: number;
  wasWindup: boolean;
  lastTime: number;
  cloak: Vec2[];
  trail: Vec2[];
};

const CLOAK_SEG = 3.6;
const TRAIL_SEG = 5.2;

function legDims(kind: string) {
  if (kind === "colossus") {
    return { hipY: 1, footY: 13.5, l1: 7.4, l2: 7.6, stride: 4.8, bend: 1 };
  }
  if (kind === "sniper") {
    return { hipY: -1, footY: 9.5, l1: 6.0, l2: 6.0, stride: 3.4, bend: 1 };
  }
  if (kind === "leaper") {
    return { hipY: -1, footY: 8.2, l1: 5.2, l2: 5.5, stride: 4.5, bend: -1 };
  }
  return { hipY: -0.5, footY: 9.2, l1: 5.4, l2: 5.6, stride: 3.8, bend: 1 };
}

function makeRig(bot: Drone, now: number, hz: number): RigState {
  const f = bot.Facing || 1;
  const wx = bot.X * PX;
  const wy = bot.Y * PX;
  const cloak = [
    v2(wx, wy - 7),
    v2(wx - f * CLOAK_SEG, wy - 5.5),
    v2(wx - f * CLOAK_SEG * 2, wy - 3.5),
  ];
  const a = bot.Angle ?? 0;
  const trail = Array.from({ length: 5 }, (_, i) =>
    v2(wx - Math.cos(a) * i * TRAIL_SEG, wy - Math.sin(a) * i * TRAIL_SEG),
  );
  return {
    pos: v2(bot.X, bot.Y),
    vel: v2((bot.VX ?? 0) * hz, (bot.VY ?? 0) * hz),
    phase: bot.ID * 0.7,
    grounded: bot.Grounded ?? true,
    comp: 0,
    compVel: 0,
    lean: 0,
    recoil: 0,
    wasWindup: false,
    lastTime: now,
    cloak,
    trail,
  };
}

// The server measures to the bottom of the tread. IK targets the ankle.
type EnemyLeg = LegPose & { planted: boolean };
const soleDepth = 1.4;

// Check the toe and heel too, so a boot crossing a step clears its upper lip.
function bootSurface(f: Frame, wx: number, base: number, unit: number) {
  let top = Infinity;
  for (const x of [wx - 1.9 * unit, wx, wx + 2.8 * unit]) {
    const y = probeGroundY(f.Rows, f.Origin.X, f.Origin.Y, x, base + 0.001);
    if (y !== null && y >= base - 1.01 && y <= base + 0.5) {
      top = Math.min(top, y);
    }
  }
  return Number.isFinite(top) ? top : null;
}

function buildEnemyLeg(
  f: Frame,
  bot: Drone,
  hip: Vec2,
  ph: number,
  spd: number,
  grounded: boolean,
  front: boolean,
): EnemyLeg {
  const d = legDims(bot.Kind);
  const side = front ? 1 : -1;
  const stance = bot.Kind === "colossus" ? 4.8 : 3.1;
  const swing = Math.max(0, -Math.cos(ph));
  const stride = d.stride * Math.min(1, spd * 1.6);
  const sx = grounded ? side * stance - stride * Math.sin(ph) : side * 3.4;
  const lift = grounded ? swing * stride * 0.72 : front ? 2.4 : 1.1;
  let fy = d.footY;
  let planted = false;
  if (grounded) {
    const unit = (bot.Scale || 1) / PX;
    const wx = bot.X + sx * (bot.Facing || 1) * unit;
    const base = bot.Y + (d.footY + soleDepth) * unit;
    const width = bot.Kind === "colossus" ? 1.5 : 1;
    const gy = bootSurface(f, wx, base, unit * width * (bot.Facing || 1));
    if (gy !== null) {
      planted = lift < 0.1;
      fy += (gy - base) / unit;
    }
  }
  const foot = v2(sx, fy - lift);
  const root = v2(side * stance * 0.42, hip.y);
  return {
    planted,
    hip: root,
    knee: solveLegIK(root, foot, d.l1, d.l2, d.bend),
    foot,
    footAngle: grounded ? -0.22 * swing * Math.sin(ph) * spd : -side * 0.26,
  };
}

// Velocities arrive in tiles per tick; hz converts them to tiles per second.
function stepKinematics(st: RigState, bot: Drone, now: number, hz: number) {
  const raw = (now - st.lastTime) / 1000;
  const dt = raw > 0 ? clamp(raw, 0.008, 0.05) : 0.016;
  const prevVy = st.vel.y;
  const vx = (bot.VX ?? 0) * hz;
  const vy = (bot.VY ?? 0) * hz;
  const k = 1 - Math.exp(-dt * 20);
  st.vel.x += (vx - st.vel.x) * k;
  st.vel.y += (vy - st.vel.y) * k;
  const grounded = bot.Grounded ?? Math.abs(vy) < 1.5;
  if (!st.grounded && grounded && Math.max(prevVy, st.vel.y) > 4) {
    st.compVel += clamp(Math.max(prevVy, st.vel.y) * 1.5, 22, 62);
  }
  st.compVel += (-145 * st.comp - 15 * st.compVel) * dt;
  st.comp = clamp(st.comp + st.compVel * dt, -1.2, 3.6);
  st.grounded = grounded;
  st.pos = v2(bot.X, bot.Y);
  st.lastTime = now;
  return dt;
}

function stepCloak(st: RigState, bot: Drone, dt: number) {
  const dir = bot.Facing || 1;
  st.cloak[0] = v2(bot.X * PX - dir * 2, bot.Y * PX - 9);
  const cdx = (-st.vel.x * PX * 0.06 - dir * 12) * dt;
  const cdy = (28 - st.vel.y * PX * 0.03) * dt;
  for (let i = 1; i < st.cloak.length; i++) {
    const p = st.cloak[i - 1];
    const dx = st.cloak[i].x + cdx - p.x;
    const dy = st.cloak[i].y + cdy - p.y;
    const d = Math.hypot(dx, dy) || 0.001;
    st.cloak[i] = v2(p.x + (dx / d) * CLOAK_SEG, p.y + (dy / d) * CLOAK_SEG);
  }
}

function stepTrail(st: RigState, bot: Drone) {
  st.trail[0] = v2(bot.X * PX, bot.Y * PX);
  for (let i = 1; i < st.trail.length; i++) {
    const p = st.trail[i - 1];
    const dx = st.trail[i].x - p.x;
    const dy = st.trail[i].y - p.y;
    const d = Math.hypot(dx, dy) || 0.001;
    st.trail[i] = v2(p.x + (dx / d) * TRAIL_SEG, p.y + (dy / d) * TRAIL_SEG);
  }
}

// Only snipers render a cloak and only diggers render a trail; other kinds get a shared empty chain.
// Poses expose the live chain arrays read-only; renderers consume them within the same frame.
const noChain: readonly Vec2[] = Object.freeze([]);

function stepChains(st: RigState, bot: Drone, dt: number) {
  const cloaked = bot.Kind === "sniper";
  const burrowing = bot.Kind === "digger";
  if (cloaked) {
    stepCloak(st, bot, dt);
  }
  if (burrowing) {
    stepTrail(st, bot);
  }
  return {
    cloak: cloaked ? st.cloak : noChain,
    trail: burrowing ? st.trail : noChain,
  };
}

function buildEnemyPose(
  f: Frame,
  st: RigState,
  bot: Drone,
  now: number,
  dt: number,
): EnemyPose {
  const dir = bot.Facing || 1;
  const spd = clamp(Math.abs(st.vel.x) / 8, 0, 1.25);
  st.phase =
    st.grounded && spd > 0.08
      ? st.phase + st.vel.x * dir * dt * 1.05
      : st.phase;
  const goalL = clamp((st.vel.x * dir) / 28, -0.25, 0.32);
  st.lean += (goalL - st.lean) * (1 - Math.exp(-dt * 14));
  const windup = bot.State === "windup";
  st.recoil = st.wasWindup && !windup ? 1 : Math.max(0, st.recoil - dt * 7);
  st.wasWindup = windup;
  const chains = stepChains(st, bot, dt);
  const crouch = windup && bot.Kind === "leaper" ? 2.8 : 0;
  const d = legDims(bot.Kind);
  const bob =
    st.grounded && spd > 0.08
      ? -Math.abs(Math.sin(st.phase)) * (0.6 + spd * 0.7)
      : Math.sin(now * 0.005 + bot.ID) * 0.3;
  const pelvisY = st.comp + bob + crouch;
  const hip = v2(0, d.hipY + pelvisY);
  const rawA =
    bot.State === "patrol" ? (dir < 0 ? Math.PI : 0) : (bot.Angle ?? 0);
  const aim = dir < 0 ? Math.PI - rawA : rawA;
  return {
    facing: dir,
    lean: st.lean,
    pelvisY,
    aimAngle: clamp(
      ((aim + Math.PI * 3) % (Math.PI * 2)) - Math.PI,
      -1.35,
      1.35,
    ),
    recoil: st.recoil,
    crouch,
    backLeg: buildEnemyLeg(
      f,
      bot,
      hip,
      st.phase + Math.PI,
      spd,
      st.grounded,
      false,
    ),
    frontLeg: buildEnemyLeg(f, bot, hip, st.phase, spd, st.grounded, true),
    ...chains,
  };
}

export function createEnemyRig() {
  const states = new Map<number, RigState>();
  let lastSeed = -1;
  return {
    prune(f: Frame) {
      if (f.Seed !== lastSeed) {
        states.clear();
        lastSeed = f.Seed;
        return;
      }
      const live = new Set(f.Drones.map((d) => d.ID));
      for (const id of states.keys()) {
        if (!live.has(id)) {
          states.delete(id);
        }
      }
    },
    update(f: Frame, bot: Drone, now: number): EnemyPose {
      if (f.Seed !== lastSeed) {
        states.clear();
        lastSeed = f.Seed;
      }
      let st = states.get(bot.ID);
      if (!st || Math.hypot(bot.X - st.pos.x, bot.Y - st.pos.y) > 8) {
        st = makeRig(bot, now, f.Hz);
        states.set(bot.ID, st);
      }
      return buildEnemyPose(
        f,
        st,
        bot,
        now,
        stepKinematics(st, bot, now, f.Hz),
      );
    },
  };
}
