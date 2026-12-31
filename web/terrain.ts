// Cache per-biome rock tiles, then clip to exposed runs and shade their edges against nearby cliffs.
import { interiors, materials } from "./district";
import { height, width, scale, random } from "./art";
import { biomes, biomeAt, type BiomeStyle } from "./biomes";
import { contours } from "./contours";
import { backdrop, strata, wallTile, type DepthConfig } from "./depth";

import type { Frame } from "./scene";
type Paint = CanvasRenderingContext2D;
const size = 512;
const shadowRange = 26;
function buildRockField() {
  const roll = random(143);
  const field = new Float32Array(size * size);
  for (let pitch = 64; pitch >= 2; pitch /= 2) {
    const n = size / pitch;
    const grid = Float32Array.from({ length: n * n }, () => roll() - 0.5);
    for (let y = 0; y < size; y++) {
      const v = Math.floor(y / pitch);
      const fy = y / pitch - v;
      for (let x = 0; x < size; x++) {
        const u = Math.floor(x / pitch);
        const fx = x / pitch - u;
        const next = (u + 1) % n;
        const a = grid[v * n + u] * (1 - fx) + grid[v * n + next] * fx;
        const b =
          grid[((v + 1) % n) * n + u] * (1 - fx) +
          grid[((v + 1) % n) * n + next] * fx;
        field[y * size + x] += (a * (1 - fy) + b * fy) * Math.sqrt(pitch);
      }
    }
  }
  return field;
}

const baseField = buildRockField();

// FNV-1a over UTF-16 units. Distinct biome ids get distinct seeds (cavern and canyon share a first letter).
function hashId(id: string) {
  let h = 0x811c9dc5;
  for (let i = 0; i < id.length; i++) {
    h = Math.imul(h ^ id.charCodeAt(i), 0x01000193);
  }
  return h >>> 0;
}

function rockTile(style: BiomeStyle) {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing texture context");
  }
  const roll = random(143 + hashId(style.id));
  const raw = c.createImageData(size, size);
  const data = raw.data;
  const [br, bg, bb] = style.rock;
  for (let i = 0; i < baseField.length; i++) {
    const slope = baseField[i] - baseField[(i + size - 1) % baseField.length];
    const line = Math.sin(baseField[i] * 2 + (i >> 9) * style.strata);
    const delta = baseField[i] * 4 + slope * 24 + line * 7 + roll() * 13;
    // Uint8ClampedArray rounds and clamps each channel exactly like the previous data.set call.
    const o = i * 4;
    data[o] = br + delta;
    data[o + 1] = bg + delta;
    data[o + 2] = bb + delta;
    data[o + 3] = 255;
  }
  c.putImageData(raw, 0, 0);
  return canvas;
}

function shade(rows: string[], x: number, y: number) {
  for (let d = 1; d < shadowRange && d <= y; d++) {
    if (rows[y - d][x + Math.round(d * 1.3)] === "#") {
      return 1 - d / shadowRange;
    }
  }
  return 0;
}

function ledge(c: Paint, f: Frame, x: number, y: number, style: BiomeStyle) {
  const px = x * scale;
  const py = y * scale;
  const roll = random(
    Math.imul(x + f.Origin.X, 73856093) ^
      Math.imul(y + f.Origin.Y, 19349663) ^
      f.Seed,
  );
  const shadow = shade(f.Rows, x, y);
  const row = f.Rows[y];
  const slope =
    (Number(row.charCodeAt(x - 1) === 35) -
      Number(row.charCodeAt(x + 1) === 35)) *
    0.44;
  const r1 = 2 + roll() * 3;
  const r2 = 2 + roll();
  const r3 = 0.75 + roll() * 0.65;
  const cx = slope ? 0 : px + 3;
  const cy = slope ? 0 : py;
  if (slope) {
    c.save();
    c.translate(px + 3, py);
    c.rotate(slope);
  }
  c.fillStyle = style.ledgeShadow;
  c.beginPath();
  c.ellipse(cx, cy + 3, 4, r1, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = shadow ? style.ledgeMid : style.ledgeLit;
  c.beginPath();
  c.ellipse(cx, cy + 0.8, 4.6, r2, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = shadow ? style.ledgeLit : style.ledgeTop;
  c.beginPath();
  c.ellipse(cx, cy - 0.8, 4.4, r3, 0, 0, Math.PI * 2);
  c.fill();
  if (slope) {
    c.restore();
  }
  if (style.icicle && roll() < 0.24) {
    c.fillStyle = style.icicle;
    c.fillRect(px + 1, py + 4, 1, roll() * 9);
  }
}

function relief(c: Paint, f: Frame, covered: Uint8Array, style: BiomeStyle) {
  const worldW = f.Size.X;
  for (let y = 0; y < f.Rows.length; y++) {
    const row = f.Rows[y];
    const above = f.Rows[y - 1];
    const mat = f.Materials[y];
    const rowBase = (f.Origin.Y + y) * worldW + f.Origin.X;
    for (let x = 0; x < row.length; x++) {
      if (row.charCodeAt(x) !== 35) {
        continue;
      }
      const key = rowBase + x;
      const top = above ? above.charCodeAt(x) : 0;
      if (top === 35) {
        covered[key] = 1;
      } else if (top === 46 && !covered[key] && mat.charCodeAt(x) === 115) {
        ledge(c, f, x, y, style);
      }
    }
  }
}

// Build each biome's rock tile once; the cave wall pattern darkens that same tile instead of rebuilding it.
function patternCache(c: Paint) {
  const cache = new Map<string, CanvasPattern>();
  const tiles = new Map<string, HTMLCanvasElement>();
  return (style: BiomeStyle, wall: boolean, depth?: DepthConfig) => {
    const key = style.id + (wall ? ":wall" : "");
    let pat = cache.get(key);
    if (!pat) {
      let tile = tiles.get(style.id);
      if (!tile) {
        tile = rockTile(style);
        tiles.set(style.id, tile);
      }
      const tone = depth?.Biomes[style.id];
      const source =
        wall && depth && tone
          ? wallTile(tile, tone.Dark, depth.Lighting.WallShadowAlpha)
          : tile;
      pat = c.createPattern(source, "repeat") ?? undefined;
      if (!pat) {
        throw Error("Missing rock tile");
      }
      cache.set(key, pat);
    }
    return pat;
  };
}

export function terrainPainter(c: Paint) {
  let seed = -1;
  let covered = new Uint8Array();
  const patternFor = patternCache(c);
  return (f: Frame) => {
    c.clearRect(0, 0, width, height);
    if (seed !== f.Seed) {
      seed = f.Seed;
      covered = new Uint8Array(f.Size.X * f.Size.Y);
    }
    const style = biomes[biomeAt(f)];
    const texture = patternFor(style, false, f.Depth);
    const wall = patternFor(style, true, f.Depth);
    const shift = new DOMMatrix().translate(
      -f.Origin.X * scale,
      -f.Origin.Y * scale,
    );
    wall.setTransform(shift);
    backdrop(c, f, wall);
    interiors(c, f);
    const path = contours(f.Rows, f.Origin.X, f.Origin.Y);
    texture.setTransform(shift);
    c.fillStyle = texture;
    c.fill(path);
    c.save();
    c.clip(path);
    materials(c, f);
    strata(c, f);
    c.lineJoin = "round";
    c.lineWidth = 7;
    c.strokeStyle = style.outline;
    c.stroke(path);
    c.translate(-2.2, 2);
    c.strokeStyle = style.rim;
    c.lineWidth = 2.2;
    c.stroke(path);
    c.restore();
    relief(c, f, covered, style);
  };
}
