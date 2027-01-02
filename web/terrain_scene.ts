// Pure terrain scene-equality check and per-biome 512x512 procedural rock tile synthesis.
import { random } from "./art";
import type { BiomeStyle } from "./biomes";
import type { Frame, Point } from "./scene";

const size = 512;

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

// FNV-1a over UTF-16 units so distinct biome IDs get distinct rock seeds.
function hashId(id: string) {
  let h = 0x811c9dc5;
  for (let i = 0; i < id.length; i++) {
    h = Math.imul(h ^ id.charCodeAt(i), 0x01000193);
  }
  return h >>> 0;
}

export function rockTile(style: BiomeStyle) {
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
    const o = i * 4;
    data[o] = br + delta;
    data[o + 1] = bg + delta;
    data[o + 2] = bb + delta;
    data[o + 3] = 255;
  }
  c.putImageData(raw, 0, 0);
  return canvas;
}

const samePts = (a?: readonly Point[] | null, b?: readonly Point[] | null) =>
  a === b ||
  (!!a &&
    !!b &&
    a.length === b.length &&
    a.every((p, i) => p.X === b[i].X && p.Y === b[i].Y));

export function sameTerrainScene(a: Frame | undefined, b: Frame) {
  return (
    !!a &&
    a.Origin.X === b.Origin.X &&
    a.Origin.Y === b.Origin.Y &&
    a.FallenSites === b.FallenSites &&
    samePts(a.Ore, b.Ore) &&
    samePts(a.Sites, b.Sites) &&
    (a.Materials === b.Materials ||
      (a.Materials.length === b.Materials.length &&
        a.Materials.every((r, i) => r === b.Materials[i])))
  );
}
