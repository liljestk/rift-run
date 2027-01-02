// Tile-grid 2D lighting solver coordinating sky exposure, rays, bounce and wall bleed.
import {
  ART_DECAY,
  applyConesWithBounce,
  bleedSolidWalls,
  propagate,
  propagateDay,
} from "./light_propagate";
import {
  applyNightVision,
  castRadialLight,
  castSunbeams,
  depositRGB,
  findAirCell,
} from "./light_rays";

export type RGB = readonly [number, number, number];

export type PointLight = {
  x: number;
  y: number;
  radius: number;
  color: RGB;
  strength: number;
  raycast?: boolean;
};

export type ConeLight = {
  x: number;
  y: number;
  angle: number;
  halfAngle: number;
  range: number;
  color: RGB;
  strength: number;
};

export type LightInput = {
  rows: string[];
  originX: number;
  originY: number;
  sky?: string;
  cavernLine: number;
  points: PointLight[];
  cones: ConeLight[];
  nightVision?: { x: number; y: number; radius: number; floor: number };
};

export type LightGrid = {
  w: number;
  h: number;
  originX: number;
  originY: number;
  solid: Uint8Array;
  sky: Uint8Array;
  day: Float32Array;
  r: Float32Array;
  g: Float32Array;
  b: Float32Array;
  tmpDay: Float32Array;
  tmpR: Float32Array;
  tmpG: Float32Array;
  tmpB: Float32Array;
  rowDecay: Float32Array;
};

export function createLightGrid(maxW = 176, maxH = 104): LightGrid {
  const n = maxW * maxH;
  return {
    w: 0,
    h: 0,
    originX: 0,
    originY: 0,
    solid: new Uint8Array(n),
    sky: new Uint8Array(n),
    day: new Float32Array(n),
    r: new Float32Array(n),
    g: new Float32Array(n),
    b: new Float32Array(n),
    tmpDay: new Float32Array(n),
    tmpR: new Float32Array(n),
    tmpG: new Float32Array(n),
    tmpB: new Float32Array(n),
    rowDecay: new Float32Array(maxH),
  };
}

export function combineLight(day: number, art: number) {
  const d = day > 1 ? 1 : day < 0 ? 0 : day;
  const a = art > 1 ? 1 : art < 0 ? 0 : art;
  return 1 - (1 - d) * (1 - a);
}

// Surface shade stays lighter (atmospheric bounce); deep caves reach full maxDarkness.
export function depthDarkness(
  worldY: number,
  cavernLine: number,
  maxDarkness: number,
) {
  const t = Math.min(1, Math.max(0, (worldY - (cavernLine - 65)) / 125));
  const surfaceMax = maxDarkness * 0.62;
  return surfaceMax + (maxDarkness - surfaceMax) * t;
}

export function sampleLight(grid: LightGrid, worldX: number, worldY: number) {
  const x = Math.floor(worldX) - grid.originX;
  const y = Math.floor(worldY) - grid.originY;
  if (x < 0 || y < 0 || x >= grid.w || y >= grid.h) {
    return 1;
  }
  const idx = y * grid.w + x;
  const art = Math.max(grid.r[idx], grid.g[idx], grid.b[idx]);
  return combineLight(grid.day[idx], art);
}

function ensureCapacity(grid: LightGrid, w: number, h: number) {
  const n = w * h;
  if (grid.solid.length < n) {
    grid.solid = new Uint8Array(n);
    grid.sky = new Uint8Array(n);
    grid.day = new Float32Array(n);
    grid.r = new Float32Array(n);
    grid.g = new Float32Array(n);
    grid.b = new Float32Array(n);
    grid.tmpDay = new Float32Array(n);
    grid.tmpR = new Float32Array(n);
    grid.tmpG = new Float32Array(n);
    grid.tmpB = new Float32Array(n);
  }
  if (grid.rowDecay.length < h) {
    grid.rowDecay = new Float32Array(h);
  }
}

function fillSolidAndSky(grid: LightGrid, input: LightInput): boolean {
  const { w, h, solid, sky, day, r, g, b } = grid;
  const count = w * h;
  sky.fill(0, 0, count);
  day.fill(0, 0, count);
  r.fill(0, 0, count);
  g.fill(0, 0, count);
  b.fill(0, 0, count);
  for (let y = 0; y < h; y++) {
    const row = input.rows[y];
    const base = y * w;
    for (let x = 0; x < w; x++) {
      solid[base + x] = row.charCodeAt(x) === 46 ? 0 : 1;
    }
  }
  const skyMask = input.sky;
  const fallbackOpen = input.originY < input.cavernLine;
  let anySky = false;
  for (let x = 0; x < w; x++) {
    const open =
      skyMask && skyMask.length > x
        ? skyMask.charCodeAt(x) === 49
        : fallbackOpen;
    if (!open) {
      continue;
    }
    for (let y = 0; y < h; y++) {
      const idx = y * w + x;
      if (solid[idx]) {
        break;
      }
      sky[idx] = 1;
      day[idx] = 1;
      anySky = true;
    }
  }
  return anySky;
}

function seedPointLight(grid: LightGrid, p: PointLight): boolean {
  if (p.radius <= 0 || p.strength <= 0) {
    return false;
  }
  const idx = findAirCell(grid, p.x, p.y);
  if (idx < 0) {
    return false;
  }
  const reachEnergy = Math.min(2.0, p.radius * ART_DECAY * 1.18);
  const energy = Math.max(p.strength, reachEnergy * Math.max(0.72, p.strength));
  depositRGB(grid, idx, p.color, energy);
  return true;
}

export function solveLightGrid(grid: LightGrid, input: LightInput) {
  const h = input.rows.length;
  const w = h > 0 ? input.rows[0].length : 0;
  grid.w = w;
  grid.h = h;
  grid.originX = input.originX;
  grid.originY = input.originY;
  if (w === 0 || h === 0) {
    return;
  }
  ensureCapacity(grid, w, h);
  if (fillSolidAndSky(grid, input)) {
    castSunbeams(grid);
    propagateDay(grid, input.cavernLine);
  }
  let anyArt = false;
  for (const p of input.points) {
    if (!p.raycast && seedPointLight(grid, p)) {
      anyArt = true;
    }
  }
  if (anyArt) {
    const artDecay = () => ART_DECAY;
    propagate(grid.r, grid.solid, w, h, artDecay, 2);
    propagate(grid.g, grid.solid, w, h, artDecay, 2);
    propagate(grid.b, grid.solid, w, h, artDecay, 2);
  }
  for (const p of input.points) {
    if (p.raycast) {
      castRadialLight(grid, p);
    }
  }
  if (input.cones.length > 0) {
    applyConesWithBounce(grid, input.cones);
  }
  if (input.nightVision) {
    applyNightVision(grid, input.nightVision);
  }
  bleedSolidWalls(grid);
}
