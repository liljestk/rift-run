// Short-lived visual events in world pixels. Never modify gameplay or collision state.
import { scale, camWidth, camHeight } from "./art";
import { biomeAt, type BiomeID } from "./biomes";
import { flurries } from "./weather";
import { reducedFlashes } from "./settings";
import type { Frame, Point } from "./scene";
type Paint = CanvasRenderingContext2D;
const maxParticles = 420;
const maxFlashes = 24;
const gravity = 410;
const lifetimeMs = 180;
type Flash = { x: number; y: number; time: number; hit: boolean };
type Particle = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  age: number;
  life: number;
  kind: number;
  size: number;
};

// Prebaked radial sprites replace per-call gradients. Bounded: the whole cache resets past spriteLimit colors.
const spriteSize = 64;
const spriteLimit = 32;
const glowSprites = new Map<string, HTMLCanvasElement>();

export function radialSprite(stops: [number, string][]) {
  const sprite = document.createElement("canvas");
  sprite.width = sprite.height = spriteSize;
  const g = sprite.getContext("2d");
  if (!g) {
    throw Error("Sprite canvas unavailable");
  }
  const half = spriteSize / 2;
  const halo = g.createRadialGradient(half, half, 0, half, half, half);
  for (const [at, color] of stops) {
    halo.addColorStop(at, color);
  }
  g.fillStyle = halo;
  g.fillRect(0, 0, spriteSize, spriteSize);
  return sprite;
}

function glowFor(color: string) {
  let sprite = glowSprites.get(color);
  if (!sprite) {
    if (glowSprites.size >= spriteLimit) {
      glowSprites.clear();
    }
    sprite = radialSprite([
      [0, color],
      [0.28, color + "75"],
      [1, color + "00"],
    ]);
    glowSprites.set(color, sprite);
  }
  return sprite;
}

let smokeSprite: HTMLCanvasElement | undefined;

function smoke() {
  smokeSprite ??= radialSprite([
    [0, "#282a2cd1"],
    [0.52, "#494a49a0"],
    [1, "#706d6300"],
  ]);
  return smokeSprite;
}

export function light(
  c: Paint,
  x: number,
  y: number,
  r: number,
  color: string,
  power: number,
) {
  c.save();
  c.globalCompositeOperation = "lighter";
  c.globalAlpha = reducedFlashes() ? power * 0.35 : power;
  c.drawImage(glowFor(color), x - r, y - r, 2 * r, 2 * r);
  c.restore();
}

function burst(x: number, y: number, i: number): Particle {
  const angle = Math.random() * Math.PI * 2;
  const speed = 45 + Math.random() * 152;
  const smoke = i % 5 === 0;
  return {
    x,
    y,
    vx: smoke ? Math.random() * 24 - 5 : Math.cos(angle) * speed,
    vy: smoke ? -18 - Math.random() * 26 : Math.sin(angle) * speed - 62,
    age: 0,
    life: smoke ? 0.7 + Math.random() * 0.55 : 0.22 + Math.random() * 0.5,
    kind: smoke ? 0 : i % 3 === 0 ? 1 : 2,
    size: 1 + Math.random() * 3,
  };
}

function advance(p: Particle, dt: number, f: Frame) {
  p.age += dt;
  if (p.kind) {
    p.vy += gravity * dt;
  }
  p.x += p.vx * dt;
  p.y += p.vy * dt;
  const row = Math.floor(p.y / scale) - f.Origin.Y;
  const col = Math.floor(p.x / scale) - f.Origin.X;
  if (p.kind && p.vy > 0 && f.Rows[row]?.[col] === "#") {
    p.y -= p.vy * dt;
    p.vy *= -0.32;
    p.vx *= 0.68;
  }
}

function fragment(c: Paint, p: Particle) {
  const fade = 1 - p.age / p.life;
  c.globalAlpha = fade;
  if (p.kind === 0) {
    const r = p.size * 2 + p.age * 17;
    c.drawImage(smoke(), p.x - r, p.y - r, 2 * r, 2 * r);
  } else if (p.kind === 1) {
    c.strokeStyle = "#ffbd58";
    c.beginPath();
    c.moveTo(p.x, p.y);
    c.lineTo(p.x - p.vx * 0.046, p.y - p.vy * 0.046);
    c.stroke();
    c.fillStyle = "#fff6c1";
    c.fillRect(p.x, p.y, 2, 2);
  } else {
    c.fillStyle = p.size < 2 ? "#f3f8ff" : "#282a2b";
    c.fillRect(p.x, p.y, p.size, p.size * 0.76);
  }
}

function flash(c: Paint, v: Flash, now: number) {
  const quiet = reducedFlashes();
  const strength = (1 - (now - v.time) / lifetimeMs) * (quiet ? 0.25 : 1);
  const radius = v.hit ? (quiet ? 48 : 108) : 24;
  light(c, v.x, v.y, radius, "#ff6616", strength * 0.87);
  light(c, v.x, v.y, radius * 0.37, "#ffcf6a", strength);
  if (v.hit && !quiet) {
    c.globalAlpha = strength * 0.64;
    c.strokeStyle = "#ffeeb2";
    c.beginPath();
    c.arc(v.x, v.y, 4 + 31 * (1 - strength), 0, Math.PI * 2);
    c.stroke();
    c.globalAlpha = 1;
  }
}

export function createEffects() {
  const particles: Particle[] = [];
  const flashes: Flash[] = [];
  let lastMs = 0;
  let tick = -1;
  let seed = -1;
  function emit(p: Point, beam: Point, now: number, reach: number) {
    const x = beam.X * scale;
    const y = beam.Y * scale;
    const hit = Math.hypot(p.X - beam.X, p.Y - beam.Y) < reach - 0.01;
    if (flashes.length >= maxFlashes) {
      flashes.shift();
    }
    flashes.push({ x, y, time: now, hit });
    if (!hit) {
      return;
    }
    for (let i = 0; i < 34 && particles.length < maxParticles; i++) {
      particles.push(burst(x, y, i));
    }
  }
  return (c: Paint, f: Frame, now: number) => {
    const dt = Math.min(0.05, (now - lastMs) / 1000);
    if (seed !== f.Seed || now - lastMs > 500) {
      seed = f.Seed;
      particles.length = 0;
      flashes.length = 0;
      tick = -1;
    }
    lastMs = now;
    if (tick !== f.Ticks) {
      tick = f.Ticks;
      for (const p of Object.values(f.Players)) {
        const tool = f.Tools[p.Gear];
        if (p.Beam && tool && p.Status === "live") {
          emit(p, p.Beam, now, tool.Reach);
        }
      }
    }
    c.save();
    for (let i = particles.length - 1; i >= 0; i--) {
      const p = particles[i];
      advance(p, dt, f);
      if (p.age >= p.life) {
        particles.splice(i, 1);
      } else {
        fragment(c, p);
      }
    }
    c.restore();
    while (flashes.length && now - flashes[0].time >= lifetimeMs) {
      flashes.shift();
    }
    for (const v of flashes) {
      flash(c, v, now);
    }
  };
}

const weatherPalette: Record<Exclude<BiomeID, "ruins">, [string, string]> = {
  alpine: ["#ffffffba", "#f2fcff80"],
  cavern: ["#7fffe0b0", "#45c9a866"],
  canyon: ["#ffdfa894", "#d99b5d5e"],
  volcanic: ["#ff8c38d4", "#ff4f1f88"],
};
const rainPalette = ["#8aa8be66", "#b6d2e49a"];
const flakeCount = 220;
// Reused by every flake each frame instead of allocating a point per particle.
const drift = { x: 0, y: 0, depth: 0 };

// Deterministic per-index flake position wrapped inside the camera, with depth parallax. False when inside rock.
function place(
  f: Frame,
  eye: Point,
  i: number,
  sx: number,
  sy: number,
  t: number,
) {
  const d = drift.depth;
  const rx = ((i * 2654435761) >>> 0) % camWidth;
  const ry = ((i * 1597334677) >>> 0) % camHeight;
  drift.x =
    (camWidth * 100 + rx + t * sx + 7 * Math.sin(i + t) - eye.X * scale * d) %
    camWidth;
  drift.y = (camHeight * 100 + ry + t * sy - eye.Y * scale * d) % camHeight;
  const col = Math.floor(eye.X + drift.x / scale) - f.Origin.X;
  const row = Math.floor(eye.Y + drift.y / scale) - f.Origin.Y;
  return f.Rows[row]?.charCodeAt(col) !== 35;
}

function drawRain(c: Paint, f: Frame, eye: Point, t: number) {
  c.save();
  c.lineWidth = 1;
  for (let bright = 0; bright < 2; bright++) {
    c.strokeStyle = rainPalette[bright];
    c.beginPath();
    for (let i = 1; i <= flakeCount; i++) {
      const depth = ((i * 73) % 101) / 101;
      drift.depth = depth;
      const sx = -28 + depth * 15;
      const sy = 96 + depth * 33;
      if (depth > 0.7 !== Boolean(bright) || !place(f, eye, i, sx, sy, t)) {
        continue;
      }
      c.moveTo(drift.x, drift.y);
      c.lineTo(drift.x - 3, drift.y + 7 + depth * 5);
    }
    c.stroke();
  }
  c.restore();
}

export function snowfall(c: Paint, f: Frame, eye: Point, now: number) {
  if (f.Condition === "blizzard") {
    flurries(c, f, eye, now);
    return;
  }
  const biome = biomeAt(f);
  const t = now * 0.001;
  if (biome === "ruins") {
    drawRain(c, f, eye, t);
    return;
  }
  const vx = biome === "canyon" ? 42 : 9;
  const vy = biome === "volcanic" ? -26 : biome === "cavern" ? 4 : 18;
  const [bright, soft] = weatherPalette[biome];
  for (let pass = 0; pass < 2; pass++) {
    c.fillStyle = pass ? bright : soft;
    for (let i = 1; i <= flakeCount; i++) {
      const depth = ((i * 73) % 101) / 101;
      drift.depth = depth;
      const sx = vx + depth * 15;
      const sy = vy + depth * (vy < 0 ? -18 : 33);
      if (depth > 0.72 !== Boolean(pass) || !place(f, eye, i, sx, sy, t)) {
        continue;
      }
      const d = 0.8 + depth * 1.9;
      c.fillRect(drift.x - d * 0.5, drift.y - d * 0.5, d, d);
    }
  }
}
