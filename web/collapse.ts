// Render authoritative falling bodies with biome-tinted procedural silhouettes and material clouds.
import { scale } from "./art";
import { biomes, biomeAt, type BiomeID } from "./biomes";
import * as styles from "./debris_styles";
import {
  paintPlumes,
  paintShards,
  spawnBlast,
  spawnImpact,
  trailDust,
  type Plume,
  type Shard,
} from "./destruction";
import { conifer } from "./forest";
import { shakeScale } from "./settings";
import type { Frame, Point } from "./scene";

type Chunk = Point & { Age: number; Size: number; Kind: string; ID: number };
type MaterialBlast = Point & {
  Radius: number;
  Age: number;
  ID: number;
  Material?: string;
};
export type Fractures = {
  Chunks: Chunk[] | null;
  Pines: (Point & { Height: number })[] | null;
};
type Paint = CanvasRenderingContext2D;

function rockPoly(
  c: Paint,
  r: number,
  id: number,
  slab: boolean,
  tones: [string, string, string],
) {
  const pts: [number, number][] = [];
  for (let i = 0; i < 7; i++) {
    const a = (i / 7) * Math.PI * 2;
    const jitter = 0.68 + (((id * 37 + i * 53) % 100) / 100) * 0.44;
    pts.push([
      Math.cos(a) * r * jitter * (slab ? 1.25 : 1),
      Math.sin(a) * r * jitter * (slab ? 0.72 : 1),
    ]);
  }
  c.beginPath();
  pts.forEach(([x, y], i) => (i ? c.lineTo(x, y) : c.moveTo(x, y)));
  c.closePath();
  c.fillStyle = tones[0];
  c.fill();
  c.beginPath();
  c.moveTo(pts[0][0], pts[0][1]);
  c.lineTo(pts[1][0], pts[1][1]);
  c.lineTo(pts[2][0], pts[2][1]);
  c.lineTo(0, 0);
  c.closePath();
  c.fillStyle = tones[1];
  c.fill();
  c.strokeStyle = tones[2];
  c.lineWidth = 1.3;
  c.stroke();
  if (slab) {
    c.strokeStyle = "#222930";
    c.lineWidth = 1.4;
    c.beginPath();
    c.moveTo(-r * 1.4, -r * 0.15);
    c.lineTo(-r * 0.7, -r * 0.05);
    c.moveTo(r * 0.75, r * 0.12);
    c.lineTo(r * 1.45, r * 0.28);
    c.stroke();
  }
}

function beamShape(c: Paint, r: number) {
  const w = r * 1.85;
  const h = r * 0.42;
  c.fillStyle = "#232c35";
  c.fillRect(-w, -h, w * 2, h * 2);
  c.fillStyle = "#4c5a67";
  c.fillRect(-w, -h, w * 2, h * 0.45);
  c.fillStyle = "#141a20";
  c.fillRect(-w * 0.92, -h * 0.35, w * 1.84, h * 0.7);
  c.fillStyle = "#a86b3e";
  c.fillRect(-w * 0.5, -h * 0.25, w * 0.9, h * 0.5);
  c.fillStyle = "#9ab2c2";
  c.fillRect(-w, -h, w * 2, 1.4);
}

function panelShape(c: Paint, r: number) {
  const w = r * 1.5;
  const h = r * 0.52;
  c.fillStyle = "#2c3944";
  c.beginPath();
  c.moveTo(-w, -h);
  c.lineTo(w, -h * 0.85);
  c.lineTo(w * 0.88, h);
  c.lineTo(-w * 0.94, h * 0.9);
  c.closePath();
  c.fill();
  c.fillStyle = "#e07a3c";
  c.fillRect(-w * 0.9, -h * 0.25, w * 1.8, 2.2);
  c.fillStyle = "#c9dfe8";
  c.fillRect(-w * 0.85, -h, w * 1.7, 1.5);
}

function woodShape(c: Paint, r: number) {
  const w = r * 1.25;
  const h = r * 0.32;
  c.fillStyle = "#2b2018";
  c.beginPath();
  c.moveTo(-w, -h * 0.6);
  c.lineTo(-w * 0.72, -h);
  c.lineTo(w * 0.82, -h * 0.9);
  c.lineTo(w, 0);
  c.lineTo(w * 0.75, h);
  c.lineTo(-w * 0.8, h * 0.85);
  c.closePath();
  c.fill();
  c.fillStyle = "#5c4533";
  c.fillRect(-w * 0.68, -h * 0.25, w * 1.36, h * 0.46);
}

function drawChunkBody(c: Paint, b: Chunk, r: number, biome: BiomeID) {
  const s = biomes[biome];
  switch (b.Kind) {
    case "rock":
      rockPoly(c, r, b.ID, false, styles.rockTones(s.rock));
      return;
    case "slab":
      rockPoly(c, r, b.ID, true, [styles.hex6(s.brick), "#7d8d99", "#b0c0cc"]);
      return;
    case "brick":
      styles.drawBrickChunk(c, r, styles.hex6(s.brick), "#b4c1ca");
      return;
    case "snow":
      styles.drawClodChunk(c, r, b.ID, styles.snowTones(biome), true);
      return;
    case "sand":
      styles.drawClodChunk(c, r, b.ID, styles.sandTones(biome), false);
      return;
    case "ice":
      styles.drawIceChunk(c, r, b.ID);
      return;
    case "scrap":
      styles.drawScrapChunk(c, r, b.ID);
      return;
    case "beam":
      beamShape(c, r);
      return;
    case "wood":
      woodShape(c, r);
      return;
    default:
      panelShape(c, r);
  }
}

function debris(c: Paint, b: Chunk, biome: BiomeID) {
  c.save();
  c.translate(b.X * scale, b.Y * scale);
  c.rotate(b.ID * 0.7 + b.Age * (b.ID % 2 ? 0.11 : -0.135));
  drawChunkBody(c, b, b.Size * scale, biome);
  c.restore();
}

function drawPines(c: Paint, f: Frame, now: number) {
  for (const tree of f.Pines ?? []) {
    c.save();
    c.translate(tree.X * scale, tree.Y * scale + 1);
    c.rotate(
      0.05 * Math.sin(now * 0.0018 + tree.X * 0.08) +
        0.022 * Math.sin(now * 0.003 + tree.X),
    );
    conifer(c, 0, 0, tree.Height * scale, biomeAt(f, tree.X), tree.X);
    c.restore();
  }
}

function syncChunks(
  c: Paint,
  f: Frame,
  active: Map<number, Chunk>,
  plumes: Plume[],
  shards: Shard[],
) {
  const current = new Set<number>();
  for (const b of f.Chunks ?? []) {
    const biome = biomeAt(f, b.X);
    current.add(b.ID);
    if (!active.has(b.ID) && b.Age < 5) {
      spawnImpact(plumes, shards, b, b.Size * 0.65, b.Kind, b.ID, biome);
    } else if (b.Size >= 1.3 && (b.Age + b.ID) % 3 === 0) {
      trailDust(plumes, b, b.Size, b.ID + b.Age, b.Kind, biome);
    }
    active.set(b.ID, b);
    debris(c, b, biome);
  }
  for (const [id, p] of active) {
    if (!current.has(id)) {
      spawnImpact(plumes, shards, p, p.Size, p.Kind, id, biomeAt(f, p.X));
      active.delete(id);
    }
  }
}

function triggerBlast(
  plumes: Plume[],
  shards: Shard[],
  b: MaterialBlast,
  f: Frame,
) {
  spawnBlast(plumes, shards, b, b.Radius, b.ID, b.Material, biomeAt(f, b.X));
}

export function collapse() {
  const plumes: Plume[] = [];
  const shards: Shard[] = [];
  const active = new Map<number, Chunk>();
  const seenBlasts = new Set<number>();
  let last = 0;
  let seed = -1;
  return (c: Paint, f: Frame, now: number) => {
    if (f.Seed !== seed || now - last > 500) {
      plumes.length = 0;
      shards.length = 0;
      active.clear();
      seenBlasts.clear();
      seed = f.Seed;
    }
    const dt = Math.min(0.045, Math.max(0.001, (now - last) / 1000));
    last = now;
    drawPines(c, f, now);
    syncChunks(c, f, active, plumes, shards);
    for (const b of f.Blasts ?? []) {
      if (!seenBlasts.has(b.ID)) {
        seenBlasts.add(b.ID);
        if (seenBlasts.size > 140) {
          seenBlasts.clear();
          seenBlasts.add(b.ID);
        }
        triggerBlast(plumes, shards, b, f);
      }
    }
    paintPlumes(c, plumes, dt);
    paintShards(c, f, shards, dt);
  };
}

export function createShake() {
  const seen = new Set<number>();
  let trauma = 0;
  let last = 0;
  let seed = -1;
  return (f: Frame, now: number) => {
    if (f.Seed !== seed || now - last > 500) {
      seen.clear();
      trauma = 0;
      seed = f.Seed;
    }
    const dt = Math.min(0.05, Math.max(0.001, (now - last) / 1000));
    last = now;
    const me = f.Players[f.ID];
    for (const b of f.Blasts ?? []) {
      if (b.Radius < 3 || seen.has(b.ID)) {
        continue;
      }
      seen.add(b.ID);
      if (seen.size > 140) {
        seen.clear();
        seen.add(b.ID);
      }
      const dist = Math.hypot(b.X - me.X, b.Y - me.Y);
      const reach = 28 + b.Radius * 9;
      if (dist < reach) {
        const hit = (1 - dist / reach) * Math.min(1, b.Radius / 8);
        trauma = Math.min(1, trauma + hit * (b.Radius >= 7 ? 1 : 0.72));
      }
    }
    trauma = Math.max(0, trauma - dt * 2.2);
    const quake = Math.max(0, -(f.Tremor ?? 0) / f.Hz);
    const power = Math.max(trauma * trauma * 7.5, quake * 3.2) * shakeScale();
    return {
      x: Math.sin(now * 0.091) * power,
      y: Math.cos(now * 0.113) * power,
    };
  };
}
