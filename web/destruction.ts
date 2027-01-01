// Cached volumetric smoke, fire, dust, snow and mist plumes plus material-exact debris shards.
import { scale } from "./art";
import type { BiomeID } from "./biomes";
import * as styles from "./debris_styles";
import type { Frame, Point } from "./scene";

export const fireSprite = styles.fireSprite;
type PlumeKind = styles.PlumeKind;
type ShardShape = styles.ShardShape;
type DebrisRecipe = styles.DebrisRecipe;

type Paint = CanvasRenderingContext2D;
export type Plume = Point & {
  vx: number;
  vy: number;
  r: number;
  grow: number;
  age: number;
  life: number;
  kind: PlumeKind;
};
export type Shard = Point & {
  vx: number;
  vy: number;
  angle: number;
  spin: number;
  size: number;
  life: number;
  age: number;
  color: string;
  shape: ShardShape;
  spark: boolean;
};

const maxPlumes = 150;
const maxShards = 220;

function push<T>(list: T[], item: T, cap: number) {
  if (list.length >= cap) {
    list.shift();
  }
  list.push(item);
}

function blastPlumes(
  plumes: Plume[],
  at: Point,
  radius: number,
  id: number,
  style: DebrisRecipe,
  gust: boolean,
) {
  const big = radius >= 5;
  const mist = ["snow", "frost", "water"].includes(style.plume);
  const mul = gust ? 1.65 : mist ? 0.8 : big ? 1.35 : 0.85;
  const rise = mist ? 2.2 : big ? 4.8 : 2.6;
  const count = Math.min(14, 3 + Math.floor(radius * 1.4));
  for (let i = 0; i < count; i++) {
    const a = (id * 1.7 + i * 2.39) % (Math.PI * 2);
    const spd = (2.5 + (i % 4) * 2.1) * mul;
    const base = i % 3 === 0 ? style.secondaryPlume : style.plume;
    const kind: PlumeKind = style.flashFire && i < 2 ? "fire" : base;
    const p: Plume = {
      X: at.X + Math.cos(a) * radius * 0.28,
      Y: at.Y + Math.sin(a) * radius * 0.25,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd * 0.7 - rise,
      r: (big ? 10 : 6) + (i % 3) * 4,
      grow: big ? 18 : 11,
      age: 0,
      life: (big ? 1.55 : 0.9) + (i % 4) * 0.32,
      kind,
    };
    push(plumes, p, maxPlumes);
  }
}

function blastShards(
  shards: Shard[],
  at: Point,
  radius: number,
  id: number,
  style: DebrisRecipe,
) {
  const count = Math.min(24, 5 + radius * 2);
  for (let i = 0; i < count; i++) {
    const a = -Math.PI + ((id + i * 1.37) % Math.PI);
    const spd = 12 + ((id * 7 + i * 13) % 24) + radius * 1.6;
    const roll = ((id * 11 + i * 29) % 100) / 100;
    const spark = style.sparkRatio > 0 && roll < style.sparkRatio;
    const s: Shard = {
      X: at.X,
      Y: at.Y,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd - 8,
      angle: a,
      spin: (i % 2 ? 1 : -1) * (6 + (i % 7)) * 1.2,
      size: spark ? 2.4 : 2.5 + (i % 4) * 1.4,
      life: spark ? 0.55 + (i % 3) * 0.16 : 0.95 + (i % 4) * 0.25,
      age: 0,
      color: spark ? style.sparkColor : style.shards[i % 3],
      shape: style.shape,
      spark,
    };
    push(shards, s, maxShards);
  }
}

export function spawnBlast(
  plumes: Plume[],
  shards: Shard[],
  at: Point,
  radius: number,
  id: number,
  material?: string,
  biome: BiomeID = "alpine",
) {
  const style = styles.debrisStyle(material, biome);
  blastPlumes(plumes, at, radius, id, style, material === "barrel_gust");
  blastShards(shards, at, radius, id, style);
}

export function spawnImpact(
  plumes: Plume[],
  shards: Shard[],
  at: Point,
  size: number,
  kind: string,
  id: number,
  biome: BiomeID = "alpine",
) {
  const style = styles.debrisStyle(kind, biome);
  const dust = Math.min(6, 2 + Math.ceil(size));
  const pk: PlumeKind = style.plume === "fire" ? "smoke" : style.plume;
  for (let i = 0; i < dust; i++) {
    const spread = (i - (dust - 1) / 2) * 3.2;
    const p: Plume = {
      X: at.X + spread * 0.2,
      Y: at.Y,
      vx: spread * 1.5,
      vy: -2.2 - (i % 3) * 1.8,
      r: 5 + size * 4,
      grow: 13 + size * 3,
      age: 0,
      life: 0.95 + (i % 3) * 0.28,
      kind: pk,
    };
    push(plumes, p, maxPlumes);
  }
  for (let i = 0; i < 8; i++) {
    const a = -0.25 - ((id + i * 0.41) % 2.65);
    const spd = 9 + ((id + i * 5) % 16) + size * 3;
    const spark = i === 0 && style.sparkRatio > 0;
    const s: Shard = {
      X: at.X,
      Y: at.Y,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd - 4,
      angle: id + i,
      spin: (i % 2 ? 1 : -1) * (7 + i),
      size: 2.2 + (i % 3) * 1.3,
      life: 0.72 + (i % 3) * 0.2,
      age: 0,
      color: spark ? style.sparkColor : style.shards[i % 3],
      shape: style.shape,
      spark,
    };
    push(shards, s, maxShards);
  }
}

export function trailDust(
  plumes: Plume[],
  at: Point,
  size: number,
  id: number,
  kind?: string,
  biome: BiomeID = "alpine",
) {
  const p = styles.debrisStyle(kind, biome).plume;
  const item: Plume = {
    X: at.X + ((id % 3) - 1) * 0.25,
    Y: at.Y,
    vx: ((id % 5) - 2) * 0.5,
    vy: -1.1,
    r: 3.5 + size * 2.2,
    grow: 7.5,
    age: 0,
    life: 0.52,
    kind: p === "fire" ? "smoke" : p,
  };
  push(plumes, item, maxPlumes);
}

export function paintPlumes(c: Paint, plumes: Plume[], dt: number) {
  c.save();
  for (let i = plumes.length - 1; i >= 0; i--) {
    const p = plumes[i];
    p.age += dt;
    if (p.age >= p.life) {
      plumes.splice(i, 1);
      continue;
    }
    p.vx *= 1 - Math.min(0.9, dt * 1.4);
    const lift = p.kind === "snow" || p.kind === "water" ? 1.1 : 2.4;
    p.vy = p.vy * (1 - Math.min(0.9, dt * 1.1)) - lift * dt;
    p.X += p.vx * dt;
    p.Y += p.vy * dt;
    const t = p.age / p.life;
    const r = p.r + p.grow * Math.sqrt(t);
    const fire = p.kind === "fire";
    const a = fire ? (1 - t) * (1 - t) * 0.92 : Math.sin((1 - t) * 1.57) * 0.62;
    c.globalAlpha = Math.max(0, a);
    c.globalCompositeOperation = fire ? "lighter" : "source-over";
    const img = styles.plumeSprite(p.kind);
    c.drawImage(img, p.X * scale - r, p.Y * scale - r, r * 2, r * 2);
  }
  c.restore();
}

const shardQuads: Record<Exclude<ShardShape, "clod">, number[]> = {
  rock: [-1, -0.4, 0.9, -0.6, 0.6, 0.65, -0.7, 0.45],
  splinter: [-1.55, -0.24, 1.55, -0.14, 1.25, 0.28, -1.35, 0.22],
  crystal: [0, -1, 0.7, 0, 0, 0.95, -0.65, 0],
  metal: [-1.15, -0.55, 0.95, -0.4, 0.6, 0.6, -0.85, 0.35],
};

function drawShard(c: Paint, s: Shard) {
  const n = s.size;
  c.fillStyle = s.color;
  if (s.shape === "clod") {
    c.beginPath();
    c.ellipse(0, 0, n * 0.95, n * 0.72, 0, 0, Math.PI * 2);
    c.fill();
    return;
  }
  const q = shardQuads[s.shape];
  c.beginPath();
  c.moveTo(q[0] * n, q[1] * n);
  c.lineTo(q[2] * n, q[3] * n);
  c.lineTo(q[4] * n, q[5] * n);
  c.lineTo(q[6] * n, q[7] * n);
  c.closePath();
  c.fill();
  if (s.shape === "crystal") {
    c.strokeStyle = "#ffffffaa";
    c.lineWidth = 0.8;
    c.stroke();
  } else if (s.shape === "metal") {
    c.fillStyle = "#c8d9e6aa";
    c.fillRect(-n * 0.9, -n * 0.5, n * 1.4, 0.9);
  }
}

export function paintShards(c: Paint, f: Frame, shards: Shard[], dt: number) {
  c.save();
  for (let i = shards.length - 1; i >= 0; i--) {
    const s = shards[i];
    s.age += dt;
    if (s.age >= s.life) {
      shards.splice(i, 1);
      continue;
    }
    s.vy += 76 * dt;
    s.vx *= 1 - Math.min(0.5, dt * 0.45);
    const nx = s.X + s.vx * dt;
    const ny = s.Y + s.vy * dt;
    const row = f.Rows[Math.floor(ny) - f.Origin.Y];
    if (row?.[Math.floor(nx) - f.Origin.X] === "#") {
      s.vy *= -0.38;
      s.vx *= 0.62;
      s.spin *= 0.55;
    } else {
      s.X = nx;
      s.Y = ny;
    }
    s.angle += s.spin * dt;
    c.globalAlpha = Math.min(1, (1 - s.age / s.life) * 2.2);
    if (s.spark) {
      c.strokeStyle = s.color;
      c.lineWidth = 1.6;
      c.beginPath();
      c.moveTo(s.X * scale, s.Y * scale);
      c.lineTo((s.X - s.vx * 0.032) * scale, (s.Y - s.vy * 0.032) * scale);
      c.stroke();
      continue;
    }
    c.save();
    c.translate(s.X * scale, s.Y * scale);
    c.rotate(s.angle);
    drawShard(c, s);
    c.restore();
  }
  c.restore();
}
