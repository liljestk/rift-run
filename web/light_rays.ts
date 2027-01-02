// Directional sunbeam, radial LOS, cone flashlight and night-vision ray passes.
import type {
  ConeLight,
  LightGrid,
  LightInput,
  PointLight,
  RGB,
} from "./light_grid";

const SUN_PRIMARY_DX = -0.38;
const SUN_SECONDARY_DX = 0.28;
const SUN_STEP_DECAY = 0.008;

export function findAirCell(grid: LightGrid, fx: number, fy: number) {
  const { w, h, solid } = grid;
  const cx = Math.floor(fx);
  const cy = Math.floor(fy);
  const offsets: readonly [number, number][] = [
    [0, 0],
    [0, -1],
    [0, 1],
    [-1, 0],
    [1, 0],
  ];
  for (const [dx, dy] of offsets) {
    const nx = cx + dx;
    const ny = cy + dy;
    if (nx >= 0 && ny >= 0 && nx < w && ny < h && !solid[ny * w + nx]) {
      return ny * w + nx;
    }
  }
  return -1;
}

export function depositRGB(
  grid: LightGrid,
  idx: number,
  color: RGB,
  intensity: number,
) {
  const rv = intensity * color[0];
  const gv = intensity * color[1];
  const bv = intensity * color[2];
  if (rv > grid.r[idx]) {
    grid.r[idx] = rv;
  }
  if (gv > grid.g[idx]) {
    grid.g[idx] = gv;
  }
  if (bv > grid.b[idx]) {
    grid.b[idx] = bv;
  }
}

function traceSunRay(
  grid: LightGrid,
  startX: number,
  startY: number,
  dx: number,
  strength: number,
) {
  const { w, h, solid, day } = grid;
  let x = startX;
  let power = strength;
  for (let y = startY; y < h && power > 0.05; y++) {
    const ix = Math.round(x);
    if (ix < 0 || ix >= w) {
      break;
    }
    const idx = y * w + ix;
    if (solid[idx]) {
      break;
    }
    if (power > day[idx]) {
      day[idx] = power;
    }
    x += dx;
    power -= SUN_STEP_DECAY;
  }
}

export function castSunbeams(grid: LightGrid) {
  const { w, h, sky } = grid;
  for (let x = 0; x < w; x++) {
    if (!sky[x]) {
      continue;
    }
    traceSunRay(grid, x, 0, SUN_PRIMARY_DX, 0.96);
    traceSunRay(grid, x, 0, SUN_SECONDARY_DX, 0.68);
  }
  if (w > 1 && sky[w - 1]) {
    for (let y = 1; y < h; y++) {
      if (!sky[y * w + (w - 1)]) {
        break;
      }
      traceSunRay(grid, w - 1, y, SUN_PRIMARY_DX, 0.96);
    }
  }
  if (w > 1 && sky[0]) {
    for (let y = 1; y < h; y++) {
      if (!sky[y * w]) {
        break;
      }
      traceSunRay(grid, 0, y, SUN_SECONDARY_DX, 0.68);
    }
  }
}

function depositTmpRGB(
  grid: LightGrid,
  idx: number,
  color: RGB,
  intensity: number,
) {
  const rv = intensity * color[0];
  const gv = intensity * color[1];
  const bv = intensity * color[2];
  if (rv > grid.tmpR[idx]) {
    grid.tmpR[idx] = rv;
  }
  if (gv > grid.tmpG[idx]) {
    grid.tmpG[idx] = gv;
  }
  if (bv > grid.tmpB[idx]) {
    grid.tmpB[idx] = bv;
  }
}

function castRay(
  grid: LightGrid,
  ox: number,
  oy: number,
  cosA: number,
  sinA: number,
  range: number,
  color: RGB,
  strength: number,
  bounceScale = 0,
) {
  const { w, h, solid } = grid;
  const steps = Math.ceil(range * 2);
  let lastIdx = -1;
  for (let s = 0; s <= steps; s++) {
    const dist = s * 0.5;
    if (dist > range) {
      break;
    }
    const ix = Math.floor(ox + cosA * dist);
    const iy = Math.floor(oy + sinA * dist);
    if (ix < 0 || iy < 0 || ix >= w || iy >= h) {
      break;
    }
    const idx = iy * w + ix;
    if (solid[idx]) {
      if (bounceScale > 0 && lastIdx >= 0) {
        const t = dist / range;
        depositTmpRGB(
          grid,
          lastIdx,
          color,
          strength * (1 - t * t) * bounceScale,
        );
      }
      break;
    }
    if (idx !== lastIdx) {
      lastIdx = idx;
      const t = dist / range;
      depositRGB(grid, idx, color, strength * (1 - t * t));
    }
  }
}

export function castRadialLight(grid: LightGrid, p: PointLight) {
  if (p.radius <= 0 || p.strength <= 0) {
    return;
  }
  const start = findAirCell(grid, p.x, p.y);
  if (start < 0) {
    return;
  }
  const ox = (start % grid.w) + 0.5;
  const oy = Math.floor(start / grid.w) + 0.5;
  depositRGB(grid, start, p.color, p.strength);
  const rays = Math.max(28, Math.ceil(p.radius * 7));
  const step = (Math.PI * 2) / rays;
  for (let i = 0; i < rays; i++) {
    const a = i * step;
    castRay(
      grid,
      ox,
      oy,
      Math.cos(a),
      Math.sin(a),
      p.radius,
      p.color,
      p.strength,
    );
  }
}

export function castConeLight(
  grid: LightGrid,
  cone: ConeLight,
  bounceScale = 0,
) {
  if (cone.range <= 0 || cone.strength <= 0 || cone.halfAngle <= 0) {
    return;
  }
  const start = findAirCell(grid, cone.x, cone.y);
  if (start < 0) {
    return;
  }
  const ox = (start % grid.w) + 0.5;
  const oy = Math.floor(start / grid.w) + 0.5;
  const rays = Math.max(20, Math.ceil(cone.range * cone.halfAngle * 4));
  for (let i = 0; i <= rays; i++) {
    const u = (i / rays) * 2 - 1;
    const a = cone.angle + u * cone.halfAngle;
    const edge = Math.cos(u * Math.PI * 0.5);
    const power = cone.strength * (0.35 + 0.65 * edge);
    castRay(
      grid,
      ox,
      oy,
      Math.cos(a),
      Math.sin(a),
      cone.range,
      cone.color,
      power,
      bounceScale,
    );
  }
}

export function applyNightVision(
  grid: LightGrid,
  nv: NonNullable<LightInput["nightVision"]>,
) {
  const { w, h, solid } = grid;
  const r2 = nv.radius * nv.radius;
  const x0 = Math.max(0, Math.floor(nv.x - nv.radius));
  const x1 = Math.min(w - 1, Math.ceil(nv.x + nv.radius));
  const y0 = Math.max(0, Math.floor(nv.y - nv.radius));
  const y1 = Math.min(h - 1, Math.ceil(nv.y + nv.radius));
  const tint: RGB = [0.6, 1, 0.85];
  for (let y = y0; y <= y1; y++) {
    const dy = y + 0.5 - nv.y;
    const row = y * w;
    for (let x = x0; x <= x1; x++) {
      const idx = row + x;
      if (solid[idx]) {
        continue;
      }
      const dx = x + 0.5 - nv.x;
      const d2 = dx * dx + dy * dy;
      if (d2 < r2) {
        depositRGB(grid, idx, tint, nv.floor * (1 - Math.sqrt(d2) / nv.radius));
      }
    }
  }
}
