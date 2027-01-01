// World-aligned 32x32 terrain chunk cache with 2-tile overlap padding and bounded LRU.
import * as art from "./art";
import { biomeAt, type BiomeID } from "./biomes";
import { viewTilesW as vw, viewTilesH as vh } from "./constants";
import type { Frame, Point } from "./scene";

export const CHUNK_TILES = 32;
export const CHUNK_PAD = 2;
export const CHUNK_SLICE = CHUNK_TILES + CHUNK_PAD * 2;
export const CHUNK_CACHE_CAP = 56;
const STAGE_MARGIN = 2;
const CHUNK_PX = CHUNK_TILES * art.scale;
const PAD_PX = CHUNK_PAD * art.scale;
const SLICE_PX = CHUNK_SLICE * art.scale;

type Paint = CanvasRenderingContext2D;
type Rect = { x: number; y: number; w: number; h: number };
export type ChunkCoord = { cx: number; cy: number };
export type ChunkEntry = {
  key: string;
  cx: number;
  cy: number;
  biome: BiomeID;
  bytes: Uint8Array;
  extraHash: number;
  dirty: boolean;
  ctx?: Paint;
};
type SliceFn = (sc: Paint, e: ChunkEntry, f: Frame, cov: Uint8Array) => void;

export function chunkBounds(cx: number, cy: number) {
  const [x, y] = [cx * CHUNK_TILES, cy * CHUNK_TILES];
  const [padX, padY] = [x - CHUNK_PAD, y - CHUNK_PAD];
  return { cx, cy, x, y, padX, padY, size: CHUNK_TILES, padSize: CHUNK_SLICE };
}

export function chunkCoordsForView(ox: number, oy: number, w = vw, h = vh) {
  const out: ChunkCoord[] = [];
  const x1 = Math.floor((ox + w - 1) / CHUNK_TILES);
  const y1 = Math.floor((oy + h - 1) / CHUNK_TILES);
  for (let cy = Math.floor(oy / CHUNK_TILES); cy <= y1; cy++) {
    for (let cx = Math.floor(ox / CHUNK_TILES); cx <= x1; cx++) {
      out.push({ cx, cy });
    }
  }
  return out;
}

const fnv = (h: number, v: number) => Math.imul(h ^ (v | 0), 0x01000193) >>> 0;
const fnvPt = (h: number, p: Point, tag = 0) =>
  fnv(fnv(fnv(h, Math.round(p.X * 4)), Math.round(p.Y * 4)), tag);
const inBox = (p: Point, x0: number, x1: number, y0: number, y1: number) =>
  p.X >= x0 && p.X <= x1 && p.Y >= y0 && p.Y <= y1;

function readTile(f: Frame, row: string, wx: number, wy: number) {
  const sx = wx - f.Origin.X;
  if (row && sx >= 0 && sx < row.length) {
    return row.charCodeAt(sx);
  }
  return wx < 0 || wy < 0 || wx >= f.Size.X || wy >= f.Size.Y ? 46 : 0;
}

function fillBytes(
  f: Frame,
  e: { cx: number; cy: number; bytes: Uint8Array },
  st: Rect,
) {
  const padX = e.cx * CHUNK_TILES - CHUNK_PAD;
  const padY = e.cy * CHUNK_TILES - CHUNK_PAD;
  let changed = false;
  let visible = false;
  for (let ly = 0; ly < CHUNK_SLICE; ly++) {
    const wy = padY + ly;
    const row = f.Materials[wy - f.Origin.Y] ?? "";
    const inY = wy >= st.y && wy < st.y + st.h;
    const base = ly * CHUNK_SLICE;
    for (let lx = 0; lx < CHUNK_SLICE; lx++) {
      const wx = padX + lx;
      const ch = readTile(f, row, wx, wy);
      const old = e.bytes[base + lx];
      if (!ch || old === ch) {
        continue;
      }
      e.bytes[base + lx] = ch;
      changed = true;
      visible ||= old !== 0 || (inY && wx >= st.x && wx < st.x + st.w);
    }
  }
  return { changed, visible };
}

function hashSigns(h: number, f: Frame, x: number, y: number) {
  const fallen = f.FallenSites ?? 0;
  for (const area of f.Chart ?? []) {
    for (const s of area.Sites) {
      const down = (fallen & s.Bit) !== 0;
      const p = down && s.Backup ? s.Backup : (s.Panel ?? s);
      if (inBox(p, x - 22, x + 54, y - 4, y + 48)) {
        h = fnvPt(h, p, down ? 1 : 0);
      }
    }
  }
  return h;
}

function hashExtras(f: Frame, cx: number, cy: number, biome: BiomeID) {
  const [x, y] = [cx * CHUNK_TILES, cy * CHUNK_TILES];
  let h = fnv(0x811c9dc5, f.Seed);
  for (let i = 0; i < biome.length; i++) {
    h = fnv(h, biome.charCodeAt(i));
  }
  for (const s of f.Sites ?? []) {
    if (inBox(s, x - 26, x + 58, y - 2, y + 54)) {
      h = fnvPt(h, s, s.Base ? 1 : 0);
    }
  }
  h = hashSigns(h, f, x, y);
  for (const o of f.Ore ?? []) {
    if (inBox(o, x - CHUNK_PAD, x + 33.99, y - CHUNK_PAD, y + 33.99)) {
      h = fnvPt(h, o);
    }
  }
  return h >>> 0;
}

export function hashChunkMaterials(
  f: Frame,
  cx: number,
  cy: number,
  prior?: Uint8Array,
) {
  const bytes = prior ?? new Uint8Array(CHUNK_SLICE * CHUNK_SLICE);
  const st = { x: f.Origin.X, y: f.Origin.Y, w: vw, h: vh };
  fillBytes(f, { cx, cy, bytes }, st);
  let h = hashExtras(f, cx, cy, biomeAt(f, cx * CHUNK_TILES + CHUNK_TILES / 2));
  for (let i = 0; i < bytes.length; i++) {
    h = fnv(h, bytes[i]);
  }
  return h >>> 0;
}

const near = (p: number, c: number, s: number, v: number, lim: number) =>
  (p < s + STAGE_MARGIN && s > 0) ||
  (p + c > s + v - STAGE_MARGIN && s + v < lim);

export function needsRestage(sx: number, sy: number, eye: Point, f: Frame) {
  const [cw, ch] = [art.camTilesW, art.camTilesH];
  if (
    eye.X < sx ||
    eye.X + cw > sx + vw ||
    eye.Y < sy ||
    eye.Y + ch > sy + vh
  ) {
    return sx !== f.Origin.X || sy !== f.Origin.Y;
  }
  return (
    (sx !== f.Origin.X && near(eye.X, cw, sx, vw, f.Size.X)) ||
    (sy !== f.Origin.Y && near(eye.Y, ch, sy, vh, f.Size.Y))
  );
}

function syncEntry(
  cache: Map<string, ChunkEntry>,
  f: Frame,
  c: ChunkCoord,
  st: Rect & { full: boolean },
) {
  const key = c.cx + "," + c.cy;
  const biome = biomeAt(f, c.cx * CHUNK_TILES + CHUNK_TILES / 2);
  const extraHash = hashExtras(f, c.cx, c.cy, biome);
  const old = cache.get(key);
  const e: ChunkEntry = old ?? {
    key,
    cx: c.cx,
    cy: c.cy,
    biome,
    bytes: new Uint8Array(CHUNK_SLICE * CHUNK_SLICE),
    extraHash,
    dirty: true,
  };
  const diff = fillBytes(f, e, st);
  const meta = !old || e.biome !== biome || e.extraHash !== extraHash;
  e.biome = biome;
  e.extraHash = extraHash;
  e.dirty ||= diff.changed || meta;
  return { e, render: meta || diff.visible || (st.full && e.dirty) };
}

export function createChunkStore(cap = CHUNK_CACHE_CAP) {
  const cache = new Map<string, ChunkEntry>();
  const pool: Paint[] = [];
  return {
    reset() {
      for (const e of cache.values()) {
        if (e.ctx) {
          pool.push(e.ctx);
        }
      }
      cache.clear();
    },
    takeRecycled: () => pool.pop(),
    size: () => cache.size,
    syncRegion(f: Frame, x: number, y: number, full = false) {
      const st = { x, y, w: vw, h: vh, full };
      const entries: ChunkEntry[] = [];
      const dirty: ChunkEntry[] = [];
      for (const c of chunkCoordsForView(x, y)) {
        const { e, render } = syncEntry(cache, f, c, st);
        cache.delete(e.key);
        cache.set(e.key, e);
        if (cache.size > cap) {
          const k = cache.keys().next().value!;
          const ev = cache.get(k);
          cache.delete(k);
          if (ev?.ctx) {
            pool.push(ev.ctx);
          }
        }
        entries.push(e);
        if (render) {
          dirty.push(e);
        }
      }
      return { entries, dirty };
    },
    markClean: (list: ChunkEntry[]) => list.forEach((e) => (e.dirty = false)),
  };
}

function blitStage(c: Paint, list: ChunkEntry[], st: Point, full: boolean) {
  if (full) {
    c.clearRect(0, 0, art.terrainWidth, art.terrainHeight);
  }
  for (const e of list) {
    if (!e.ctx) {
      continue;
    }
    const dx = (e.cx * CHUNK_TILES - st.X) * art.scale;
    const dy = (e.cy * CHUNK_TILES - st.Y) * art.scale;
    if (!full) {
      c.clearRect(dx, dy, CHUNK_PX, CHUNK_PX);
    }
    c.drawImage(e.ctx.canvas, dx, dy);
  }
  return full || list.length > 0;
}

export function createTerrainCache(c: Paint, paintSlice: SliceFn) {
  const scratch = art.surface(SLICE_PX, SLICE_PX);
  const store = createChunkStore();
  let worldKey = "";
  let cov = new Uint8Array();
  let st = { ok: false, X: 0, Y: 0 };
  let prev: Frame | undefined;
  return {
    scratch,
    paint(f: Frame, eye: Point) {
      const nextKey = `${f.Seed}:${f.Size.X}x${f.Size.Y}:${f.Real ? 1 : 0}`;
      if (worldKey !== nextKey) {
        worldKey = nextKey;
        cov = new Uint8Array(f.Size.X * f.Size.Y);
        store.reset();
        st = { ok: false, X: 0, Y: 0 };
        prev = undefined;
      }
      const full = !st.ok || needsRestage(st.X, st.Y, eye, f);
      const same =
        prev &&
        f.Materials === prev.Materials &&
        f.Ore === prev.Ore &&
        f.Sites === prev.Sites &&
        f.FallenSites === prev.FallenSites;
      if (!full && same) {
        return { stageX: st.X, stageY: st.Y, uploaded: false };
      }
      prev = f;
      if (full) {
        st = { ok: true, X: f.Origin.X, Y: f.Origin.Y };
      }
      const { entries, dirty } = store.syncRegion(f, st.X, st.Y, full);
      for (const e of dirty) {
        paintSlice(scratch, e, f, cov);
        e.ctx ??= store.takeRecycled() ?? art.surface(CHUNK_PX, CHUNK_PX);
        e.ctx.clearRect(0, 0, CHUNK_PX, CHUNK_PX);
        e.ctx.drawImage(scratch.canvas, -PAD_PX, -PAD_PX);
      }
      store.markClean(dirty);
      const list = full ? entries : dirty;
      const uploaded = blitStage(c, list, st, full);
      return { stageX: st.X, stageY: st.Y, uploaded };
    },
  };
}
