// Cache per-biome rock tiles, then clip to exposed runs and shade their edges against nearby cliffs.
import { interiors, materials } from "./district";
import { height, width, scale, random } from "./art";
import { biomes, biomeAt, type BiomeID, type BiomeStyle } from "./biomes";
import { contours } from "./contours";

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

function rockTile(style: BiomeStyle) {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing texture context");
  }
  const roll = random(143 + style.id.charCodeAt(0) * 31);
  const raw = c.createImageData(size, size);
  const [br, bg, bb] = style.rock;
  for (let i = 0; i < baseField.length; i++) {
    const slope = baseField[i] - baseField[(i + size - 1) % baseField.length];
    const line = Math.sin(baseField[i] * 2 + (i >> 9) * style.strata);
    const delta = baseField[i] * 4 + slope * 24 + line * 7 + roll() * 13;
    raw.data.set([br + delta, bg + delta, bb + delta, 255], i * 4);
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

  const slope =
    (Number(f.Rows[y]?.[x - 1] === "#") - Number(f.Rows[y]?.[x + 1] === "#")) *
    0.44;
  c.save();
  c.translate(px + 3, py);
  c.rotate(slope);
  c.fillStyle = style.ledgeShadow;
  c.beginPath();
  c.ellipse(0, 3, 4, 2 + roll() * 3, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = shadow ? style.ledgeMid : style.ledgeLit;
  c.beginPath();
  c.ellipse(0, 0.8, 4.6, 2 + roll(), 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = shadow ? style.ledgeLit : style.ledgeTop;
  c.beginPath();
  c.ellipse(0, -0.8, 4.4, 0.75 + roll() * 0.65, 0, 0, Math.PI * 2);
  c.fill();
  c.restore();
  if (style.icicle && roll() < 0.24) {
    c.fillStyle = style.icicle;
    c.fillRect(px + 1, py + 4, 1, roll() * 9);
  }
}

function relief(c: Paint, f: Frame, covered: Uint8Array, style: BiomeStyle) {
  f.Rows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) {
      if (row[x] !== "#") {
        continue;
      }
      const key = (f.Origin.Y + y) * f.Size.X + f.Origin.X + x;
      if (f.Rows[y - 1]?.[x] === "#") {
        covered[key] = 1;
      }
      if (
        f.Rows[y - 1]?.[x] === "." &&
        !covered[key] &&
        f.Materials[y][x] === "s"
      ) {
        ledge(c, f, x, y, style);
      }
    }
  });
}

export function terrainPainter(c: Paint) {
  let seed = -1;
  let covered = new Uint8Array();
  const patterns = new Map<BiomeID, CanvasPattern>();
  function patternFor(style: BiomeStyle) {
    let pat = patterns.get(style.id);
    if (!pat) {
      pat = c.createPattern(rockTile(style), "repeat") ?? undefined;
      if (!pat) {
        throw Error("Missing rock tile");
      }
      patterns.set(style.id, pat);
    }
    return pat;
  }
  return (f: Frame) => {
    c.clearRect(0, 0, width, height);
    if (seed !== f.Seed) {
      seed = f.Seed;
      covered = new Uint8Array(f.Size.X * f.Size.Y);
    }
    const style = biomes[biomeAt(f)];
    const texture = patternFor(style);
    interiors(c, f);
    const path = contours(f.Rows, f.Origin.X, f.Origin.Y);
    texture.setTransform(
      new DOMMatrix().translate(-f.Origin.X * scale, -f.Origin.Y * scale),
    );
    c.fillStyle = texture;
    c.fill(path);
    c.save();
    c.clip(path);
    materials(c, f);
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
