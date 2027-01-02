// Air-only multi-pass light propagation, cone bounce, and solid wall surface bleed.
import type { ConeLight, LightGrid } from "./light_grid";
import { castConeLight } from "./light_rays";

export const ART_DECAY = 0.058;
const SURFACE_DAY_DECAY = 0.018;
const DEEP_DAY_DECAY = 0.068;
const CONE_BOUNCE_DECAY = 0.055;
const CONE_BOUNCE_SCALE = 0.72;
const RING_FACTORS = [0.96, 0.68, 0.56, 0.42] as const;

function diagOpen(solid: Uint8Array, a: number, b: number) {
  return solid[a] === 0 || solid[b] === 0;
}

function sweepForward(
  arr: Float32Array,
  solid: Uint8Array,
  w: number,
  h: number,
  decayFor: (y: number) => number,
) {
  for (let y = 0; y < h; y++) {
    const decay = decayFor(y);
    const diag = decay * Math.SQRT2;
    const row = y * w;
    for (let x = 0; x < w; x++) {
      const idx = row + x;
      if (solid[idx]) {
        continue;
      }
      let v = arr[idx];
      if (x > 0) {
        v = Math.max(v, arr[idx - 1] - decay);
      }
      if (y > 0) {
        v = Math.max(v, arr[idx - w] - decay);
        if (x > 0 && diagOpen(solid, idx - 1, idx - w)) {
          v = Math.max(v, arr[idx - w - 1] - diag);
        }
        if (x + 1 < w && diagOpen(solid, idx + 1, idx - w)) {
          v = Math.max(v, arr[idx - w + 1] - diag);
        }
      }
      arr[idx] = v;
    }
  }
}

function sweepBackward(
  arr: Float32Array,
  solid: Uint8Array,
  w: number,
  h: number,
  decayFor: (y: number) => number,
) {
  for (let y = h - 1; y >= 0; y--) {
    const decay = decayFor(y);
    const diag = decay * Math.SQRT2;
    const row = y * w;
    for (let x = w - 1; x >= 0; x--) {
      const idx = row + x;
      if (solid[idx]) {
        continue;
      }
      let v = arr[idx];
      if (x + 1 < w) {
        v = Math.max(v, arr[idx + 1] - decay);
      }
      if (y + 1 < h) {
        v = Math.max(v, arr[idx + w] - decay);
        if (x + 1 < w && diagOpen(solid, idx + 1, idx + w)) {
          v = Math.max(v, arr[idx + w + 1] - diag);
        }
        if (x > 0 && diagOpen(solid, idx - 1, idx + w)) {
          v = Math.max(v, arr[idx + w - 1] - diag);
        }
      }
      arr[idx] = v;
    }
  }
}

export function propagate(
  arr: Float32Array,
  solid: Uint8Array,
  w: number,
  h: number,
  decayFor: (y: number) => number,
  passes = 2,
) {
  for (let p = 0; p < passes; p++) {
    sweepForward(arr, solid, w, h, decayFor);
    sweepBackward(arr, solid, w, h, decayFor);
  }
}

export function propagateDay(grid: LightGrid, cavernLine: number) {
  const { w, h, originY, rowDecay, solid, day } = grid;
  for (let y = 0; y < h; y++) {
    const t = Math.min(1, Math.max(0, (originY + y - (cavernLine - 44)) / 90));
    rowDecay[y] = SURFACE_DAY_DECAY + t * (DEEP_DAY_DECAY - SURFACE_DAY_DECAY);
  }
  propagate(day, solid, w, h, (y) => rowDecay[y], 2);
}

export function applyConesWithBounce(grid: LightGrid, cones: ConeLight[]) {
  const { w, h, solid, r, g, b, tmpR, tmpG, tmpB } = grid;
  const count = w * h;
  tmpR.fill(0, 0, count);
  tmpG.fill(0, 0, count);
  tmpB.fill(0, 0, count);
  for (const cone of cones) {
    castConeLight(grid, cone, CONE_BOUNCE_SCALE);
  }
  const bounceDecay = () => CONE_BOUNCE_DECAY;
  propagate(tmpR, solid, w, h, bounceDecay, 1);
  propagate(tmpG, solid, w, h, bounceDecay, 1);
  propagate(tmpB, solid, w, h, bounceDecay, 1);
  for (let i = 0; i < count; i++) {
    if (tmpR[i] > r[i]) {
      r[i] = tmpR[i];
    }
    if (tmpG[i] > g[i]) {
      g[i] = tmpG[i];
    }
    if (tmpB[i] > b[i]) {
      b[i] = tmpB[i];
    }
  }
}

function maxNeighbor(
  src: Float32Array,
  x: number,
  y: number,
  w: number,
  h: number,
) {
  const idx = y * w + x;
  let best = 0;
  if (x > 0 && src[idx - 1] > best) {
    best = src[idx - 1];
  }
  if (x + 1 < w && src[idx + 1] > best) {
    best = src[idx + 1];
  }
  if (y > 0 && src[idx - w] > best) {
    best = src[idx - w];
  }
  if (y + 1 < h && src[idx + w] > best) {
    best = src[idx + w];
  }
  return best;
}

export function bleedSolidWalls(grid: LightGrid) {
  const { w, h, solid, day, r, g, b, tmpDay, tmpR, tmpG, tmpB } = grid;
  const count = w * h;
  for (const mul of RING_FACTORS) {
    tmpDay.set(day.subarray(0, count));
    tmpR.set(r.subarray(0, count));
    tmpG.set(g.subarray(0, count));
    tmpB.set(b.subarray(0, count));
    for (let y = 0; y < h; y++) {
      const row = y * w;
      for (let x = 0; x < w; x++) {
        const idx = row + x;
        if (!solid[idx]) {
          continue;
        }
        day[idx] = Math.max(day[idx], maxNeighbor(tmpDay, x, y, w, h) * mul);
        r[idx] = Math.max(r[idx], maxNeighbor(tmpR, x, y, w, h) * mul);
        g[idx] = Math.max(g[idx], maxNeighbor(tmpG, x, y, w, h) * mul);
        b[idx] = Math.max(b[idx], maxNeighbor(tmpB, x, y, w, h) * mul);
      }
    }
  }
}
