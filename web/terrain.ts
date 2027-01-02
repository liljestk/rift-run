// Cache per-biome rock tiles and rasterize padded 32x32 terrain chunks.
import { interiors, materials } from "./district";
import { random, renderScale, scale } from "./art";
import { biomes, type BiomeStyle } from "./biomes";
import { contours } from "./contours";
import { backdrop, strata, wallTile, type DepthConfig } from "./depth";
import {
  CHUNK_SLICE,
  chunkBounds,
  createTerrainCache,
  type ChunkEntry,
} from "./terrain_cache";
import { rockTile } from "./terrain_scene";
import type { Frame } from "./scene";

type Paint = CanvasRenderingContext2D;
const shadowRange = 26;
const SLICE_PX = CHUNK_SLICE * scale;

function shadeWorld(
  f: Frame,
  rows: string[],
  x: number,
  y: number,
  ox: number,
  oy: number,
) {
  const wx = ox + x;
  const wy = oy + y;
  for (let d = 1; d < shadowRange; d++) {
    const sy = wy - d - f.Origin.Y;
    const sx = wx + Math.round(d * 1.3) - f.Origin.X;
    if (sy >= 0 && sy < f.Rows.length && sx >= 0 && sx < f.Rows[sy].length) {
      if (f.Rows[sy].charCodeAt(sx) === 35) {
        return 1 - d / shadowRange;
      }
      continue;
    }
    if (d <= y && rows[y - d]?.charCodeAt(x + Math.round(d * 1.3)) === 35) {
      return 1 - d / shadowRange;
    }
  }
  return 0;
}

function ledge(
  c: Paint,
  world: Frame,
  chunk: Frame,
  x: number,
  y: number,
  style: BiomeStyle,
) {
  const px = x * scale;
  const py = y * scale;
  const roll = random(
    Math.imul(x + chunk.Origin.X, 73856093) ^
      Math.imul(y + chunk.Origin.Y, 19349663) ^
      chunk.Seed,
  );
  const shadow = shadeWorld(
    world,
    chunk.Rows,
    x,
    y,
    chunk.Origin.X,
    chunk.Origin.Y,
  );
  const row = chunk.Rows[y];
  const up = chunk.Rows[y - 1];
  const down = chunk.Rows[y + 1];
  const solidAt = (r: string | undefined, i: number) => r?.charCodeAt(i) === 35;
  const colY = (i: number) =>
    solidAt(up, i) ? -1 : solidAt(row, i) ? 0 : solidAt(down, i) ? 1 : 0.6;
  const slope = Math.atan2(colY(x + 1) - colY(x - 1), 2);
  const [r1, r2, r3] = [
    1.8 + roll() * 2.2,
    1.5 + roll() * 0.9,
    0.65 + roll() * 0.55,
  ];
  const span = 5.4 / Math.max(0.62, Math.cos(slope));
  const [cx, cy] = slope ? [0, 0] : [px + 3, py];
  if (slope) {
    c.save();
    c.translate(px + 3, py);
    c.rotate(slope);
  }
  const cap = (fill: string, dy: number, rx: number, ry: number) => {
    c.fillStyle = fill;
    c.beginPath();
    c.ellipse(cx, cy + dy, rx, ry, 0, 0, Math.PI * 2);
    c.fill();
  };
  cap(style.ledgeShadow, 2.4, span * 0.85, r1);
  cap(shadow ? style.ledgeMid : style.ledgeLit, 0.6, span, r2);
  cap(shadow ? style.ledgeLit : style.ledgeTop, -0.6, span * 0.92, r3);
  if (slope) {
    c.restore();
  }
  if (style.icicle && Math.abs(slope) < 0.25 && roll() < 0.2) {
    c.fillStyle = style.icicle;
    c.fillRect(px + 1, py + 4, 1, roll() * 8);
  }
}

function relief(
  c: Paint,
  world: Frame,
  chunk: Frame,
  covered: Uint8Array,
  style: BiomeStyle,
) {
  const worldW = world.Size.X;
  const limY = Math.min(world.Size.Y, world.Depth?.CavernLine ?? world.Size.Y);
  for (let y = 0; y < chunk.Rows.length; y++) {
    const wy = chunk.Origin.Y + y;
    if (wy < 0 || wy >= limY) {
      continue;
    }
    const row = chunk.Rows[y];
    const above = chunk.Rows[y - 1];
    const mat = chunk.Materials[y];
    const rowBase = wy * worldW;
    for (let x = 0; x < row.length; x++) {
      const wx = chunk.Origin.X + x;
      if (wx < 0 || wx >= worldW || row.charCodeAt(x) !== 35) {
        continue;
      }
      const key = rowBase + wx;
      const top = above ? above.charCodeAt(x) : 0;
      if (top === 35) {
        covered[key] = 1;
      } else if (top === 46 && !covered[key] && mat.charCodeAt(x) === 115) {
        ledge(c, world, chunk, x, y, style);
      }
    }
  }
}

// Build each biome's rock tile once; the cave wall pattern darkens that same tile instead of rebuilding it.
function patternCache(c: Paint) {
  const cache = new Map<string, CanvasPattern>();
  const tiles = new Map<string, HTMLCanvasElement>();
  return {
    get(style: BiomeStyle, wall: boolean, depth?: DepthConfig) {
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
    },
    warmOne(f: Frame) {
      for (const id of f.Biomes ?? []) {
        const style = biomes[id as keyof typeof biomes];
        if (!style || tiles.has(style.id)) {
          continue;
        }
        const tile = rockTile(style);
        tiles.set(style.id, tile);
        cache.set(style.id, c.createPattern(tile, "repeat")!);
        return;
      }
    },
  };
}

export function decodeChunkRows(bytes: Uint8Array) {
  const mats: string[] = new Array(CHUNK_SLICE);
  const mc = new Array<number>(CHUNK_SLICE);
  for (let y = 0; y < CHUNK_SLICE; y++) {
    const base = y * CHUNK_SLICE;
    let last = bytes.subarray(base, base + CHUNK_SLICE).find(Boolean) || 46;
    for (let x = 0; x < CHUNK_SLICE; x++) {
      last = bytes[base + x] || last;
      mc[x] = last;
    }
    mats[y] = String.fromCharCode(...mc);
  }
  return { mats, rows: mats.map((m) => m.replace(/[asbv]/g, "#")) };
}

function paintChunkSlice(
  sc: Paint,
  entry: ChunkEntry,
  world: Frame,
  covered: Uint8Array,
  patternFor: ReturnType<typeof patternCache>,
) {
  const b = chunkBounds(entry.cx, entry.cy);
  const { mats, rows } = decodeChunkRows(entry.bytes);
  const chunk: Frame = {
    ...world,
    Origin: { X: b.padX, Y: b.padY },
    Rows: rows,
    Materials: mats,
    Biomes: [entry.biome],
  };
  const style = biomes[entry.biome];
  const texture = patternFor.get(style, false, world.Depth);
  const wall = patternFor.get(style, true, world.Depth);
  const texScale = 1 / renderScale;
  const shift = new DOMMatrix()
    .translate(-b.padX * scale, -b.padY * scale)
    .scale(texScale, texScale);
  sc.clearRect(0, 0, SLICE_PX, SLICE_PX);
  wall.setTransform(shift);
  backdrop(sc, chunk, wall);
  interiors(sc, chunk);
  const path = contours(rows, b.padX, b.padY);
  texture.setTransform(shift);
  sc.fillStyle = texture;
  sc.fill(path);
  sc.save();
  sc.clip(path);
  materials(sc, chunk);
  strata(sc, chunk, world);
  sc.lineJoin = "round";
  sc.lineWidth = 4.6;
  sc.strokeStyle = style.outline;
  sc.stroke(path);
  const deep = world.Depth && b.y >= world.Depth.CavernLine;
  sc.translate(-1.5, 1.4);
  sc.strokeStyle = style.rim;
  sc.globalAlpha = deep ? 0.28 : 0.72;
  sc.lineWidth = 1.5;
  sc.stroke(path);
  sc.restore();
  relief(sc, world, chunk, covered, style);
}

export function terrainPainter(c: Paint) {
  let patternFor: ReturnType<typeof patternCache> | undefined;
  const cache = createTerrainCache(
    c,
    (sc, entry, world, covered) => {
      patternFor ??= patternCache(sc);
      paintChunkSlice(sc, entry, world, covered, patternFor);
    },
    (f) => patternFor?.warmOne(f),
  );
  return cache.paint;
}
