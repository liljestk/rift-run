// Cached volumetric smoke, fire, dust plumes and jagged debris shards for Battlefield-style destruction.
import { scale } from "./art";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
type Plume = Point & {
  vx: number;
  vy: number;
  r: number;
  grow: number;
  age: number;
  life: number;
  kind: 0 | 1 | 2;
};
type Shard = Point & {
  vx: number;
  vy: number;
  angle: number;
  spin: number;
  size: number;
  life: number;
  age: number;
  kind: 0 | 1 | 2 | 3;
};

const maxPlumes = 150;
const maxShards = 220;
const shardColors = ["#4b5b69", "#8c9aa4", "#9e6b43", "#ffb94e"];

function sprite(stops: [number, string][]): HTMLCanvasElement {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 64;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing sprite context");
  }
  const g = c.createRadialGradient(32, 32, 1, 32, 32, 32);
  for (const [at, color] of stops) {
    g.addColorStop(at, color);
  }
  c.fillStyle = g;
  c.fillRect(0, 0, 64, 64);
  return canvas;
}

const sprites = {
  smoke: sprite([
    [0, "#1c2024e6"],
    [0.42, "#35393da8"],
    [0.78, "#565a5c44"],
    [1, "#565a5c00"],
  ]),
  dust: sprite([
    [0, "#c8d4dce0"],
    [0.45, "#8b9aa69e"],
    [0.8, "#6a778238"],
    [1, "#6a778200"],
  ]),
  fire: sprite([
    [0, "#fff9dcff"],
    [0.25, "#ffba42ee"],
    [0.6, "#eb4d18a8"],
    [1, "#70170600"],
  ]),
};

export function fireSprite() {
  return sprites.fire;
}

function addPlume(plumes: Plume[], p: Plume) {
  if (plumes.length >= maxPlumes) {
    plumes.shift();
  }
  plumes.push(p);
}

function addShard(shards: Shard[], s: Shard) {
  if (shards.length >= maxShards) {
    shards.shift();
  }
  shards.push(s);
}

export function spawnBlast(
  plumes: Plume[],
  shards: Shard[],
  x: number,
  y: number,
  radius: number,
  id: number,
) {
  const big = radius >= 5;
  const smokeCount = Math.min(14, 3 + Math.floor(radius * 1.4));
  for (let i = 0; i < smokeCount; i++) {
    const a = (id * 1.7 + i * 2.39) % (Math.PI * 2);
    const spd = (2.5 + (i % 4) * 2.1) * (big ? 1.35 : 0.85);
    addPlume(plumes, {
      X: x + Math.cos(a) * radius * 0.28,
      Y: y + Math.sin(a) * radius * 0.25,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd * 0.7 - (big ? 4.8 : 2.6),
      r: (big ? 10 : 6) + (i % 3) * 4,
      grow: big ? 18 : 11,
      age: 0,
      life: (big ? 1.55 : 0.9) + (i % 4) * 0.32,
      kind: i < 2 ? 2 : i % 3 === 0 ? 1 : 0,
    });
  }
  const shardCount = Math.min(24, 5 + radius * 2);
  for (let i = 0; i < shardCount; i++) {
    const a = -Math.PI + ((id + i * 1.37) % Math.PI);
    const spd = 12 + ((id * 7 + i * 13) % 24) + radius * 1.6;
    const spark = i % 3 === 0;
    addShard(shards, {
      X: x,
      Y: y,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd - 8,
      angle: a,
      spin: (i % 2 ? 1 : -1) * (6 + (i % 7)) * 1.2,
      size: spark ? 2.4 : 2.5 + (i % 4) * 1.4,
      life: spark ? 0.55 + (i % 3) * 0.16 : 0.95 + (i % 4) * 0.25,
      age: 0,
      kind: spark ? 3 : ((i % 3) as 0 | 1 | 2),
    });
  }
}

export function spawnImpact(
  plumes: Plume[],
  shards: Shard[],
  x: number,
  y: number,
  size: number,
  kind: string,
  id: number,
) {
  const dustCount = Math.min(6, 2 + Math.ceil(size));
  for (let i = 0; i < dustCount; i++) {
    const spread = (i - (dustCount - 1) / 2) * 3.2;
    addPlume(plumes, {
      X: x + spread * 0.2,
      Y: y,
      vx: spread * 1.5,
      vy: -2.2 - (i % 3) * 1.8,
      r: 5 + size * 4,
      grow: 13 + size * 3,
      age: 0,
      life: 0.95 + (i % 3) * 0.28,
      kind: kind === "panel" || kind === "beam" ? 0 : 1,
    });
  }
  const mat: 0 | 1 | 2 = kind === "wood" ? 2 : kind === "slab" ? 1 : 0;
  for (let i = 0; i < 8; i++) {
    const a = -0.25 - ((id + i * 0.41) % 2.65);
    const spd = 9 + ((id + i * 5) % 16) + size * 3;
    addShard(shards, {
      X: x,
      Y: y,
      vx: Math.cos(a) * spd,
      vy: Math.sin(a) * spd - 4,
      angle: id + i,
      spin: (i % 2 ? 1 : -1) * (7 + i),
      size: 2.2 + (i % 3) * 1.3,
      life: 0.72 + (i % 3) * 0.2,
      age: 0,
      kind: i === 0 && kind !== "wood" ? 3 : mat,
    });
  }
}

export function trailDust(
  plumes: Plume[],
  x: number,
  y: number,
  size: number,
  id: number,
) {
  addPlume(plumes, {
    X: x + ((id % 3) - 1) * 0.25,
    Y: y,
    vx: ((id % 5) - 2) * 0.5,
    vy: -1.1,
    r: 3.5 + size * 2.2,
    grow: 7.5,
    age: 0,
    life: 0.52,
    kind: 1,
  });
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
    p.vy = p.vy * (1 - Math.min(0.9, dt * 1.1)) - 2.4 * dt;
    p.X += p.vx * dt;
    p.Y += p.vy * dt;
    const t = p.age / p.life;
    const r = p.r + p.grow * Math.sqrt(t);
    const alpha =
      p.kind === 2
        ? (1 - t) * (1 - t) * 0.92
        : Math.sin((1 - t) * Math.PI * 0.5) * 0.62;
    c.globalAlpha = Math.max(0, alpha);
    c.globalCompositeOperation = p.kind === 2 ? "lighter" : "source-over";
    const img =
      p.kind === 2 ? sprites.fire : p.kind === 1 ? sprites.dust : sprites.smoke;
    c.drawImage(img, p.X * scale - r, p.Y * scale - r, r * 2, r * 2);
  }
  c.restore();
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
    if (
      f.Rows[Math.floor(ny) - f.Origin.Y]?.[Math.floor(nx) - f.Origin.X] === "#"
    ) {
      s.vy *= -0.38;
      s.vx *= 0.62;
      s.spin *= 0.55;
    } else {
      s.X = nx;
      s.Y = ny;
    }
    s.angle += s.spin * dt;
    const fade = 1 - s.age / s.life;
    c.globalAlpha = Math.min(1, fade * 2.2);
    if (s.kind === 3) {
      c.strokeStyle = "#ffcb6b";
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
    c.fillStyle = shardColors[s.kind];
    c.beginPath();
    c.moveTo(-s.size, -s.size * 0.4);
    c.lineTo(s.size * 0.9, -s.size * 0.6);
    c.lineTo(s.size * 0.6, s.size * 0.65);
    c.lineTo(-s.size * 0.7, s.size * 0.45);
    c.closePath();
    c.fill();
    c.restore();
  }
  c.restore();
}

export type { Plume, Shard };
