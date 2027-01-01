// Prebaked seamless 256x256 procedural PBR-style material patterns per biome.
import { random } from "./art";
import type { BiomeID, BiomeStyle } from "./biomes";
import { vaultTile } from "./vault_texture";

type Paint = CanvasRenderingContext2D;

export type MaterialPatterns = {
  brick: CanvasPattern;
  cap: CanvasPattern;
  sand: CanvasPattern;
  vault: CanvasPattern;
};

type TileBundle = {
  brick: HTMLCanvasElement;
  cap: HTMLCanvasElement;
  sand: HTMLCanvasElement;
  vault: HTMLCanvasElement;
};

const size = 256;
const mask = size - 1;
const tileCache = new Map<BiomeID, TileBundle>();
const patternCache = new WeakMap<Paint, Map<BiomeID, MaterialPatterns>>();

function parseHex(hex: string): [number, number, number] {
  const clean = hex.startsWith("#") ? hex.slice(1) : hex;
  const r = parseInt(clean.slice(0, 2), 16) || 0;
  const g = parseInt(clean.slice(2, 4), 16) || 0;
  const b = parseInt(clean.slice(4, 6), 16) || 0;
  return [r, g, b];
}

function hashId(id: string) {
  let h = 0x811c9dc5;
  for (let i = 0; i < id.length; i++) {
    h = Math.imul(h ^ id.charCodeAt(i), 0x01000193);
  }
  return h >>> 0;
}

function hashCell(a: number, b: number, seed: number) {
  let h = Math.imul(a + 37, 73856093) ^ Math.imul(b + 17, 19349663) ^ seed;
  h = Math.imul(h ^ (h >>> 15), 0x2c1b3c6d);
  return ((h ^ (h >>> 12)) >>> 0) / 4294967296;
}

function makeSurface() {
  const canvas = document.createElement("canvas");
  canvas.width = size;
  canvas.height = size;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing material texture context");
  }
  return { canvas, c };
}

function seamlessField(seed: number) {
  const roll = random(seed);
  const field = new Float32Array(size * size);
  for (let pitch = 32; pitch >= 2; pitch /= 2) {
    const n = size / pitch;
    const grid = Float32Array.from({ length: n * n }, () => roll() - 0.5);
    const amp = Math.sqrt(pitch) * 0.65;
    for (let y = 0; y < size; y++) {
      const v = Math.floor(y / pitch);
      const fy = y / pitch - v;
      const v1 = (v + 1) % n;
      for (let x = 0; x < size; x++) {
        const u = Math.floor(x / pitch);
        const fx = x / pitch - u;
        const u1 = (u + 1) % n;
        const top = grid[v * n + u] * (1 - fx) + grid[v * n + u1] * fx;
        const bot = grid[v1 * n + u] * (1 - fx) + grid[v1 * n + u1] * fx;
        field[y * size + x] += (top * (1 - fy) + bot * fy) * amp;
      }
    }
  }
  return field;
}

const sharedField = seamlessField(9173);

function brickTile(style: BiomeStyle) {
  const { canvas, c } = makeSurface();
  const seed = 311 + hashId(style.id);
  const roll = random(seed);
  const [br, bg, bb] = parseHex(style.brick);
  const raw = c.createImageData(size, size);
  const data = raw.data;
  for (let y = 0; y < size; y++) {
    const course = y >> 3;
    const ly = y & 7;
    const stagger = (course & 1) * 10;
    for (let x = 0; x < size; x++) {
      const sx = (x + stagger) & mask;
      const block = sx >> 4;
      const lx = sx & 15;
      const idx = y * size + x;
      const left = y * size + ((x - 1) & mask);
      const slope = (sharedField[idx] - sharedField[left]) * 18;
      const tone = (hashCell(block, course, seed) - 0.5) * 26;
      const mortar = ly === 0 || lx === 0;
      const bevel = !mortar && (ly === 1 || lx === 1) ? 13 : 0;
      const under = !mortar && ly === 7 ? -12 : 0;
      const pit = (roll() - 0.5) * 11 + sharedField[idx] * 6 + slope;
      const delta = mortar
        ? -42 + (roll() - 0.5) * 8
        : tone + bevel + under + pit;
      const o = idx * 4;
      data[o] = br + delta;
      data[o + 1] = bg + delta;
      data[o + 2] = bb + delta;
      data[o + 3] = 255;
    }
  }
  c.putImageData(raw, 0, 0);
  paintBrickCracks(c, seed);
  return canvas;
}

function paintBrickCracks(c: Paint, seed: number) {
  const roll = random(seed + 71);
  c.strokeStyle = "rgba(8, 12, 16, 0.28)";
  c.lineWidth = 1;
  for (let i = 0; i < 24; i++) {
    const x = roll() * size;
    const y = roll() * size;
    const dx = (roll() - 0.5) * 14;
    const dy = 4 + roll() * 10;
    for (const ox of [-size, 0, size]) {
      for (const oy of [-size, 0, size]) {
        c.beginPath();
        c.moveTo(x + ox, y + oy);
        c.lineTo(x + ox + dx * 0.5, y + oy + dy * 0.45);
        c.lineTo(x + ox + dx, y + oy + dy);
        c.stroke();
      }
    }
  }
}

function capTile(style: BiomeStyle) {
  const { canvas, c } = makeSurface();
  const seed = 617 + hashId(style.id);
  const roll = random(seed);
  const [cr, cg, cb] = parseHex(style.cap);
  const [sr, sg, sb] = parseHex(style.ledgeShadow);
  const [lr, lg, lb] = parseHex(style.ledgeTop);
  const raw = c.createImageData(size, size);
  const data = raw.data;
  const twoPi = Math.PI * 2;
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const idx = y * size + x;
      const ul = ((y - 1) & mask) * size + ((x - 1) & mask);
      const slope = (sharedField[idx] - sharedField[ul]) * 26;
      const wave = Math.sin(
        ((x * 2 + y * 5) / size) * twoPi + sharedField[idx] * 1.4,
      );
      const shade = wave * 0.35 + slope * 0.04 + sharedField[idx] * 0.12;
      const t = Math.max(-1, Math.min(1, shade));
      const grain = (roll() - 0.5) * 14;
      const glint = roll() > 0.992 ? 24 : 0;
      const mix = t < 0 ? -t * 0.38 : t * 0.32;
      const tr = t < 0 ? sr : lr;
      const tg = t < 0 ? sg : lg;
      const tb = t < 0 ? sb : lb;
      const o = idx * 4;
      data[o] = cr + (tr - cr) * mix + grain + glint;
      data[o + 1] = cg + (tg - cg) * mix + grain + glint;
      data[o + 2] = cb + (tb - cb) * mix + grain + glint;
      data[o + 3] = 255;
    }
  }
  c.putImageData(raw, 0, 0);
  return canvas;
}

function sandTile(style: BiomeStyle) {
  const { canvas, c } = makeSurface();
  const seed = 941 + hashId(style.id);
  const roll = random(seed);
  const [ar, ag, ab] = parseHex(style.sand);
  const raw = c.createImageData(size, size);
  const data = raw.data;
  const twoPi = Math.PI * 2;
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const idx = y * size + x;
      const f = sharedField[idx];
      const strata =
        Math.sin((y / size) * twoPi * 11 + f * 1.6) * 10 +
        Math.sin((y / size) * twoPi * 4 - f * 0.9) * 6;
      const grit = (roll() - 0.5) * 20;
      const warm = (roll() - 0.5) * 6;
      const delta = strata + f * 5 + grit;
      const o = idx * 4;
      data[o] = ar + delta + warm;
      data[o + 1] = ag + delta;
      data[o + 2] = ab + delta - warm;
      data[o + 3] = 255;
    }
  }
  c.putImageData(raw, 0, 0);
  paintPebbles(c, seed, ar, ag, ab);
  return canvas;
}

function paintPebbles(
  c: Paint,
  seed: number,
  ar: number,
  ag: number,
  ab: number,
) {
  const roll = random(seed + 137);
  for (let i = 0; i < 96; i++) {
    const x = roll() * size;
    const y = roll() * size;
    const rx = 1 + roll() * 1.7;
    const ry = 0.7 + roll() * 1.1;
    const shift = (roll() - 0.5) * 52;
    const r = Math.max(0, Math.min(255, Math.round(ar + shift)));
    const g = Math.max(0, Math.min(255, Math.round(ag + shift)));
    const b = Math.max(0, Math.min(255, Math.round(ab + shift)));
    for (const ox of [-size, 0, size]) {
      for (const oy of [-size, 0, size]) {
        const px = x + ox;
        const py = y + oy;
        if (px < -4 || px > size + 4 || py < -4 || py > size + 4) {
          continue;
        }
        c.fillStyle = "rgba(12, 10, 8, 0.25)";
        c.beginPath();
        c.ellipse(px, py + 0.7, rx, ry, 0, 0, Math.PI * 2);
        c.fill();
        c.fillStyle = `rgb(${r},${g},${b})`;
        c.beginPath();
        c.ellipse(px, py, rx, ry, 0, 0, Math.PI * 2);
        c.fill();
      }
    }
  }
}

let sharedVaultTile: HTMLCanvasElement | undefined;

function tilesFor(style: BiomeStyle): TileBundle {
  let bundle = tileCache.get(style.id);
  if (!bundle) {
    sharedVaultTile ??= vaultTile(size);
    bundle = {
      brick: brickTile(style),
      cap: capTile(style),
      sand: sandTile(style),
      vault: sharedVaultTile,
    };
    tileCache.set(style.id, bundle);
  }
  return bundle;
}

export function materialPatterns(
  c: Paint,
  style: BiomeStyle,
): MaterialPatterns {
  let byBiome = patternCache.get(c);
  if (!byBiome) {
    byBiome = new Map<BiomeID, MaterialPatterns>();
    patternCache.set(c, byBiome);
  }
  let set = byBiome.get(style.id);
  if (!set) {
    const tiles = tilesFor(style);
    const [brick, cap, sand, vault] = [
      c.createPattern(tiles.brick, "repeat"),
      c.createPattern(tiles.cap, "repeat"),
      c.createPattern(tiles.sand, "repeat"),
      c.createPattern(tiles.vault, "repeat"),
    ];
    if (!brick || !cap || !sand || !vault) {
      throw Error("Missing material pattern");
    }
    set = { brick, cap, sand, vault };
    byBiome.set(style.id, set);
  }
  return set;
}
