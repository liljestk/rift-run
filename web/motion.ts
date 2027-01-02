// Adaptive jitter-buffered snapshot interpolation with continuous sub-tile camera tracking.
import { camTilesH, camTilesW } from "./art";
import {
  createCamStep,
  dampGroundedEye,
  resetCamStep,
  type CamStepState,
} from "./camera_step";
import { clamp, viewTilesH, viewTilesW } from "./constants";
import type { Frame, Point } from "./scene";

const MAX_BUFFER = 8;
const BASE_DELAY_TICKS = 1.15;
const MAX_DELAY_TICKS = 3.0;
const MAX_GAP_TICKS = 6;

function mix(a: Point, b: Point, t: number) {
  return { X: a.X + (b.X - a.X) * t, Y: a.Y + (b.Y - a.Y) * t };
}

function activeStatus(status?: string) {
  return status === "live" || status === "spectating";
}

function contiguous(a: Frame, b: Frame) {
  if (
    a.Seed !== b.Seed ||
    a.Ticks <= b.Ticks ||
    a.Ticks - b.Ticks > MAX_GAP_TICKS
  ) {
    return false;
  }
  const prevMe = a.Players[b.ID];
  const currMe = b.Players[b.ID];
  if (!activeStatus(currMe?.Status) || prevMe?.Status !== currMe?.Status) {
    return false;
  }
  if (prevMe?.WatchID !== currMe?.WatchID) {
    return false;
  }
  return Math.hypot(a.Origin.X - b.Origin.X, a.Origin.Y - b.Origin.Y) <= 28;
}

// Track the interpolated focus continuously inside the snapshot's overscan margin.
export function smoothEye(f: Frame): Point {
  const me = f.Players[f.ID];
  if (!me || !activeStatus(me.Status)) {
    return f.Origin;
  }
  const focus =
    me.Status === "spectating" && me.WatchID && f.Players[me.WatchID]
      ? f.Players[me.WatchID]
      : me;
  const maxX = Math.max(0, f.Size.X - camTilesW);
  const maxY = Math.max(0, f.Size.Y - camTilesH);
  const rawX = clamp(focus.X - camTilesW / 2, 0, maxX);
  const rawY = clamp(focus.Y - camTilesH / 2, 0, maxY);
  return {
    X: clamp(rawX, f.Origin.X, f.Origin.X + viewTilesW - camTilesW),
    Y: clamp(rawY, f.Origin.Y, f.Origin.Y + viewTilesH - camTilesH),
  };
}

function interpolateDrones(a: Frame, b: Frame, t: number, gap: number) {
  const prevDrones = new Map(a.Drones.map((d) => [d.ID, d]));
  const maxJump = 4 * gap;
  return b.Drones.map((bot) => {
    const old = prevDrones.get(bot.ID);
    if (!old || Math.hypot(old.X - bot.X, old.Y - bot.Y) > maxJump) {
      return bot;
    }
    const a0 = old.Angle ?? 0;
    const a1 = bot.Angle ?? 0;
    const diff = ((a1 - a0 + Math.PI * 3) % (Math.PI * 2)) - Math.PI;
    return { ...bot, ...mix(old, bot, t), Angle: a0 + diff * t };
  });
}

function interpolateGates(a: Frame, b: Frame, t: number) {
  const prior = new Map(a.Gates.map((g) => [g.ID, g]));
  return b.Gates.map((g) => {
    const before = prior.get(g.ID);
    if (!before) {
      return g;
    }
    return {
      ...g,
      ...mix(before, g, t),
      Angle: before.Angle + (g.Angle - before.Angle) * t,
    };
  });
}

function fragments(a: Frame, b: Frame, t: number) {
  const prior = new Map(a.Chunks?.map((v) => [v.ID, v]));
  return (
    b.Chunks?.map((v) => {
      const before = prior.get(v.ID);
      return before ? { ...v, ...mix(before, v, t) } : v;
    }) ?? null
  );
}

function blendFrames(a: Frame, b: Frame, t: number) {
  const gap = Math.max(1, a.Ticks - b.Ticks);
  const players = { ...b.Players };
  for (const [id, p] of Object.entries(players)) {
    const old = a.Players[id];
    if (old?.Status === "live" && p.Status === "live") {
      players[id] = { ...p, ...mix(old, p, t) };
    }
  }
  const drones = interpolateDrones(a, b, t, gap);
  const chunks = fragments(a, b, t);
  const gates = interpolateGates(a, b, t);
  const exit = gates.find((g) => g.ID === b.Exit.ID) ?? b.Exit;
  const past = new Map(a.Shots?.map((s) => [s.ID, s]));
  const shots =
    b.Shots?.map((s) => {
      const old = past.get(s.ID);
      return old ? { ...s, ...mix(old, s, t) } : s;
    }) ?? null;
  const frame: Frame = {
    ...b,
    Players: players,
    Drones: drones,
    Chunks: chunks,
    Gates: gates,
    Exit: exit,
    Shots: shots,
  };
  return { frame, eye: smoothEye(frame) };
}

export function sample(a: Frame | undefined, b: Frame, elapsedMs: number) {
  if (!a || !contiguous(a, b)) {
    return { frame: b, eye: smoothEye(b) };
  }
  const spanTicks = a.Ticks - b.Ticks;
  const t = clamp((elapsedMs * b.Hz) / (1000 * spanTicks), 0, 1);
  if (t >= 1) {
    return { frame: b, eye: smoothEye(b) };
  }
  return blendFrames(a, b, t);
}

type Entry = { frame: Frame; step: number };

const specialTiles = /[asbv]/;

export function solidRows(materials: string[], prev?: Frame) {
  const prevMat = prev?.Materials;
  const prevRows = prev?.Rows;
  return materials.map((row, i) =>
    prevMat && prevRows && prevMat[i] === row
      ? prevRows[i]
      : specialTiles.test(row)
        ? row.replace(/[asbv]/g, "#")
        : row,
  );
}

type TimelineState = {
  buffer: Entry[];
  headStep: number;
  headAt: number;
  renderStep: number;
  lastSample: number;
  jitterMs: number;
  cam: CamStepState;
};

function resetTimeline(st: TimelineState, frame: Frame, now: number) {
  const step = -frame.Ticks;
  st.buffer = [{ frame, step }];
  st.headStep = step;
  st.headAt = now;
  st.renderStep = step;
  st.lastSample = now;
  st.jitterMs = 0;
  resetCamStep(st.cam, frame.Seed);
}

function advanceTimeline(st: TimelineState, now: number, hz: number) {
  const dtSec = clamp((now - st.lastSample) / 1000, 0, 0.05);
  st.lastSample = now;
  const delay = clamp(
    BASE_DELAY_TICKS + (st.jitterMs * hz * 1.35) / 1000,
    BASE_DELAY_TICKS,
    MAX_DELAY_TICKS,
  );
  const estHead = st.headStep + clamp(((now - st.headAt) * hz) / 1000, 0, 3);
  const target = estHead - delay;
  const lead = target - st.renderStep;
  if (Math.abs(lead) > 4) {
    st.renderStep = target;
  } else {
    const rate = 1 + clamp(lead * 0.22, -0.15, 0.2);
    st.renderStep += dtSec * hz * rate;
  }
  const oldest = st.buffer[0].step;
  const newest = st.buffer[st.buffer.length - 1].step;
  st.renderStep = clamp(st.renderStep, oldest, newest);
}

function sampleTimeline(st: TimelineState, now: number) {
  const newest = st.buffer.at(-1);
  if (!newest) {
    return undefined;
  }
  const me = newest.frame.Players[newest.frame.ID];
  if (st.buffer.length < 2 || !activeStatus(me?.Status)) {
    st.lastSample = now;
    return { frame: newest.frame, eye: smoothEye(newest.frame) };
  }
  const camDt = clamp((now - st.lastSample) / 1000, 0, 0.5);
  advanceTimeline(st, now, newest.frame.Hz);
  let idx = st.buffer.length - 2;
  while (idx > 0 && st.buffer[idx].step > st.renderStep) {
    idx--;
  }
  const a = st.buffer[idx];
  const b = st.buffer[idx + 1];
  const span = b.step - a.step;
  const t = span > 0 ? clamp((st.renderStep - a.step) / span, 0, 1) : 1;
  const raw =
    t >= 1
      ? { frame: b.frame, eye: smoothEye(b.frame) }
      : blendFrames(a.frame, b.frame, t);
  return {
    frame: raw.frame,
    eye: dampGroundedEye(st.cam, raw.frame, raw.eye, camDt),
  };
}

export function createTimeline() {
  const st: TimelineState = {
    buffer: [],
    headStep: 0,
    headAt: 0,
    renderStep: 0,
    lastSample: 0,
    jitterMs: 0,
    cam: createCamStep(),
  };
  return {
    push(frame: Frame, now: number) {
      const prev = st.buffer.at(-1);
      if (!prev || !contiguous(prev.frame, frame)) {
        resetTimeline(st, frame, now);
        return;
      }
      const dtTicks = prev.frame.Ticks - frame.Ticks;
      const expectedMs = (dtTicks * 1000) / frame.Hz;
      const err = Math.abs(now - st.headAt - expectedMs);
      st.jitterMs = st.jitterMs * 0.85 + Math.min(120, err) * 0.15;
      const step = -frame.Ticks;
      st.headStep = step;
      st.headAt = now;
      st.buffer.push({ frame, step });
      if (st.buffer.length > MAX_BUFFER) {
        st.buffer.shift();
      }
    },
    at(now: number) {
      return sampleTimeline(st, now);
    },
    clear() {
      st.buffer = [];
      st.jitterMs = 0;
      resetCamStep(st.cam);
    },
  };
}
