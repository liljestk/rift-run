// Short-lived visual events in world pixels. Never modify gameplay or collision state.
import { scale, camWidth, camHeight } from "./art";
import { beamStyle, impactChips, type BeamStyle } from "./beam_fx";
import { biomeAt, type BiomeID } from "./biomes";
import { flurries } from "./weather";
import { reducedFlashes } from "./settings";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
const maxParticles = 420;
const maxFlashes = 24;
const gravity = 410;
const lifetimeMs = 155;
type Flash = { x: number; y: number; at: number; hit: boolean; st: BeamStyle };
type Particle = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  age: number;
  life: number;
  kind: number;
  size: number;
  fill: string;
};
type Pool = { particles: Particle[]; flashes: Flash[] };

const spriteSize = 64;
const spriteLimit = 32;
const glowSprites = new Map<string, HTMLCanvasElement>();
const hexColor = /^#([0-9a-f]{3})[0-9a-f]?$|^#([0-9a-f]{6})[0-9a-f]{0,2}$/i;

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
  let s = glowSprites.get(color);
  if (s) {
    return s;
  }
  if (glowSprites.size >= spriteLimit) {
    glowSprites.clear();
  }
  const m = hexColor.exec(color);
  const base = m ? "#" + (m[2] ?? m[1].replace(/./g, "$&$&")) : "#ffffff";
  s = radialSprite([
    [0, m ? color : base],
    [0.28, base + "75"],
    [1, base + "00"],
  ]);
  glowSprites.set(color, s);
  return s;
}

let smokeSprite: HTMLCanvasElement | undefined;
const smoke = () =>
  (smokeSprite ??= radialSprite([
    [0, "#282a2cd1"],
    [0.52, "#494a49a0"],
    [1, "#706d6300"],
  ]));

export function light(
  c: Paint,
  x: number,
  y: number,
  r: number,
  color: string,
  power: number,
) {
  const sprite = glowFor(color);
  c.save();
  c.globalCompositeOperation = "lighter";
  c.globalAlpha = reducedFlashes() ? power * 0.35 : power;
  c.drawImage(sprite, x - r, y - r, 2 * r, 2 * r);
  c.restore();
}

function burst(pt: Point, i: number, chips: string[], spark: string): Particle {
  const a = Math.random() * Math.PI * 2;
  const v = 42 + Math.random() * 140;
  const kind = i % 5 === 0 ? 0 : i % 3 === 0 ? 1 : 2;
  return {
    x: pt.X,
    y: pt.Y,
    vx: kind ? Math.cos(a) * v : Math.random() * 22 - 5,
    vy: kind ? Math.sin(a) * v - 56 : -16 - Math.random() * 24,
    age: 0,
    life: kind ? 0.2 + Math.random() * 0.42 : 0.62 + Math.random() * 0.45,
    kind,
    size: 1 + Math.random() * 2.4,
    fill: kind === 1 ? spark : chips[i % 3],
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
  c.globalAlpha = 1 - p.age / p.life;
  if (p.kind === 0) {
    const r = p.size * 1.9 + p.age * 15;
    c.drawImage(smoke(), p.x - r, p.y - r, 2 * r, 2 * r);
  } else if (p.kind === 1) {
    c.strokeStyle = p.fill;
    c.beginPath();
    c.moveTo(p.x, p.y);
    c.lineTo(p.x - p.vx * 0.04, p.y - p.vy * 0.04);
    c.stroke();
    c.fillStyle = "#ffffff";
    c.fillRect(p.x, p.y, 1.8, 1.8);
  } else {
    c.fillStyle = p.fill;
    c.fillRect(p.x, p.y, p.size, p.size * 0.78);
  }
}

function flash(c: Paint, v: Flash, now: number) {
  const quiet = reducedFlashes();
  const s = (1 - (now - v.at) / lifetimeMs) * (quiet ? 0.25 : 1);
  const r = v.hit ? v.st.flashRadius * (quiet ? 0.55 : 1) : 14;
  light(c, v.x, v.y, r, v.st.color, s * 0.78);
  light(c, v.x, v.y, r * 0.36, "#ffffff", s * 0.9);
  if (v.hit && !quiet) {
    c.globalAlpha = s * 0.58;
    c.strokeStyle = v.st.color;
    c.beginPath();
    c.arc(v.x, v.y, 3 + v.st.flashRing * (1 - s), 0, Math.PI * 2);
    c.stroke();
    c.globalAlpha = 1;
  }
}

function emitBeam(
  pool: Pool,
  f: Frame,
  p: Frame["Players"][string],
  now: number,
) {
  const tool = f.Tools[p.Gear];
  if (!p.Beam || !tool || p.Status !== "live") {
    return;
  }
  const pt = { X: p.Beam.X * scale, Y: p.Beam.Y * scale };
  const hit = Math.hypot(p.X - p.Beam.X, p.Y - p.Beam.Y) < tool.Reach - 0.01;
  const st = beamStyle(tool);
  if (pool.flashes.length >= maxFlashes) {
    pool.flashes.shift();
  }
  pool.flashes.push({ x: pt.X, y: pt.Y, at: now, hit, st });
  if (!hit) {
    return;
  }
  const chips = impactChips(f, p.Beam);
  const n = Math.min(st.particles, maxParticles - pool.particles.length);
  for (let i = 0; i < n; i++) {
    pool.particles.push(burst(pt, i, chips, st.color));
  }
}

export function createEffects() {
  const pool: Pool = { particles: [], flashes: [] };
  let lastMs = 0;
  let tick = -1;
  let seed = -1;
  return (c: Paint, f: Frame, now: number) => {
    const dt = Math.min(0.05, (now - lastMs) / 1000);
    if (seed !== f.Seed || now - lastMs > 500) {
      seed = f.Seed;
      pool.particles.length = 0;
      pool.flashes.length = 0;
      tick = -1;
    }
    lastMs = now;
    if (tick !== f.Ticks) {
      tick = f.Ticks;
      for (const p of Object.values(f.Players)) {
        emitBeam(pool, f, p, now);
      }
    }
    c.save();
    for (let i = pool.particles.length - 1; i >= 0; i--) {
      const p = pool.particles[i];
      advance(p, dt, f);
      if (p.age >= p.life) {
        pool.particles.splice(i, 1);
      } else {
        fragment(c, p);
      }
    }
    c.restore();
    while (pool.flashes.length && now - pool.flashes[0].at >= lifetimeMs) {
      pool.flashes.shift();
    }
    for (const v of pool.flashes) {
      flash(c, v, now);
    }
  };
}

type WeatherTuple = [number, number, number, string, string, boolean?];
const weatherCfg: Record<BiomeID, WeatherTuple> = {
  alpine: [9, 18, 0.72, "#f2fcff80", "#ffffffba"],
  cavern: [9, 4, 0.72, "#45c9a866", "#7fffe0b0"],
  canyon: [42, 18, 0.72, "#d99b5d5e", "#ffdfa894"],
  volcanic: [9, -26, 0.72, "#ff4f1f88", "#ff8c38d4"],
  ruins: [-28, 96, 0.7, "#8aa8be66", "#b6d2e49a", true],
};
const flakeCount = 220;
const drift = { x: 0, y: 0, d: 0 };

function place(
  f: Frame,
  eye: Point,
  i: number,
  sx: number,
  sy: number,
  t: number,
) {
  const rx = ((i * 2654435761) >>> 0) % camWidth;
  const ry = ((i * 1597334677) >>> 0) % camHeight;
  const dx = rx + t * sx + 7 * Math.sin(i + t) - eye.X * scale * drift.d;
  drift.x = (camWidth * 100 + dx) % camWidth;
  drift.y =
    (camHeight * 100 + ry + t * sy - eye.Y * scale * drift.d) % camHeight;
  const wy = eye.Y + drift.y / scale;
  const line = f.Depth?.CavernLine;
  if (line !== undefined && wy > line) {
    return false;
  }
  const col = Math.floor(eye.X + drift.x / scale) - f.Origin.X;
  const row = Math.floor(wy) - f.Origin.Y;
  return f.Rows[row]?.charCodeAt(col) !== 35;
}

export function snowfall(c: Paint, f: Frame, eye: Point, now: number) {
  if (f.Condition === "blizzard") {
    flurries(c, f, eye, now);
    return;
  }
  const [vx, vy, split, soft, bright, rain] = weatherCfg[biomeAt(f)];
  const t = now * 0.001;
  const ys = vy < 0 ? -18 : 33;
  c.save();
  c.lineWidth = 1;
  for (let pass = 0; pass < 2; pass++) {
    c.fillStyle = c.strokeStyle = pass ? bright : soft;
    if (rain) {
      c.beginPath();
    }
    for (let i = 1; i <= flakeCount; i++) {
      const d = ((i * 73) % 101) / 101;
      drift.d = d;
      if (
        d > split !== Boolean(pass) ||
        !place(f, eye, i, vx + d * 15, vy + d * ys, t)
      ) {
        continue;
      }
      if (rain) {
        c.moveTo(drift.x, drift.y);
        c.lineTo(drift.x - 3, drift.y + 7 + d * 5);
      } else {
        const r = 0.8 + d * 1.9;
        c.fillRect(drift.x - r * 0.5, drift.y - r * 0.5, r, r);
      }
    }
    if (rain) {
      c.stroke();
    }
  }
  c.restore();
}
