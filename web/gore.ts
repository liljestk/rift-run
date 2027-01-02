// Client-side arterial blood spray, crimson mist clouds, kill shockwaves and splattered hit vignette.
import { scale, camWidth as width, camHeight as height } from "./art";
import { radialSprite } from "./effects";
import { spawnGibs, stepGibs, type Gib } from "./gibs";
import type { Frame, Point } from "./scene";
import * as cfg from "./settings";
import { addStain, paintStains, solidCell, type Stain } from "./splatter";

type Paint = CanvasRenderingContext2D;

export type GoreEvent = Point & {
  VX: number;
  VY: number;
  Amount: number;
  ID: number;
  Age: number;
  Fatal: boolean;
  VictimID?: string;
};

type Drop = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  size: number;
  age: number;
  life: number;
  color: string;
};

type Mist = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  grow: number;
  age: number;
  life: number;
};

type Pop = { x: number; y: number; r: number; age: number; life: number };

const maxDrops = 420;
const maxMist = 48;
const maxPops = 12;
const bloodPalette = ["#3d050b", "#5c0811", "#780d17", "#2e0308", "#8f131f"];
let mistSprite: HTMLCanvasElement | undefined;
const bloodMist = () =>
  (mistSprite ??= radialSprite([
    [0, "rgba(170,12,26,0.52)"],
    [0.55, "rgba(115,6,16,0.28)"],
    [1, "rgba(80,0,8,0)"],
  ]));

function emitMist(mists: Mist[], ev: GoreEvent, baseAngle: number) {
  const mistCount = cfg.goreCount(ev.Fatal ? 8 : 3);
  for (let i = 0; i < mistCount; i++) {
    if (mists.length >= maxMist) {
      mists.shift();
    }
    const a = ev.Fatal
      ? Math.random() * Math.PI * 2
      : baseAngle + (Math.random() - 0.5);
    mists.push({
      x: ev.X,
      y: ev.Y,
      vx: Math.cos(a) * (2 + Math.random() * 4) + ev.VX * 1.4,
      vy: Math.sin(a) * (2 + Math.random() * 4) - 1.5,
      r: ev.Fatal ? 8 + Math.random() * 7 : 5 + Math.random() * 4,
      grow: ev.Fatal ? 26 : 14,
      age: 0,
      life: ev.Fatal ? 0.85 : 0.45,
    });
  }
}

function emitEvent(
  drops: Drop[],
  mists: Mist[],
  gibs: Gib[],
  pops: Pop[],
  ev: GoreEvent,
  visor: string,
) {
  if (!cfg.goreScale()) {
    return;
  }
  const count = cfg.goreCount(ev.Fatal ? 86 : Math.min(40, 16 + ev.Amount));
  const baseAngle = Math.atan2(ev.VY, ev.VX);
  const bias = Math.hypot(ev.VX, ev.VY) > 0.25 ? 0.65 : 0;
  for (let i = 0; i < count; i++) {
    if (drops.length >= maxDrops) {
      drops.shift();
    }
    const angle = ev.Fatal
      ? Math.random() * Math.PI * 2
      : baseAngle + (Math.random() - 0.5) * 1.65;
    const speed = (ev.Fatal ? 10 : 8) + Math.random() * (ev.Fatal ? 30 : 22);
    drops.push({
      x: ev.X + (Math.random() - 0.5) * 0.6,
      y: ev.Y + (Math.random() - 0.5) * 0.8,
      vx: Math.cos(angle) * speed + ev.VX * bias * 6,
      vy: Math.sin(angle) * speed - (ev.Fatal ? 12 : 5) + ev.VY * bias * 4,
      size: 1.3 + Math.random() * (ev.Fatal ? 3.2 : 2.3),
      age: 0,
      life: 0.5 + Math.random() * 0.9,
      color: bloodPalette[i % bloodPalette.length],
    });
  }
  emitMist(mists, ev, baseAngle);
  if (!ev.Fatal) {
    return;
  }
  if (pops.length >= maxPops) {
    pops.shift();
  }
  pops.push({ x: ev.X, y: ev.Y, r: 28, age: 0, life: 0.22 });
  const before = gibs.length;
  spawnGibs(gibs, ev.X, ev.Y, ev.VX, ev.VY, visor);
  gibs.length = cfg.goreEnd(before, gibs.length);
}

function stepMistAndPops(c: Paint, mists: Mist[], pops: Pop[], dt: number) {
  c.save();
  for (let i = mists.length - 1; i >= 0; i--) {
    const m = mists[i];
    m.age += dt;
    if (m.age >= m.life) {
      mists.splice(i, 1);
      continue;
    }
    const t = m.age / m.life;
    m.x += m.vx * dt;
    m.y += m.vy * dt;
    m.vx *= 1 - Math.min(0.8, dt * 2.5);
    m.vy *= 1 - Math.min(0.8, dt * 2.5);
    const r = m.r + m.grow * Math.sqrt(t);
    const px = m.x * scale;
    const py = m.y * scale;
    c.globalAlpha = 1 - t;
    c.drawImage(bloodMist(), px - r, py - r, r * 2, r * 2);
  }
  for (let i = pops.length - 1; i >= 0; i--) {
    const p = pops[i];
    p.age += dt;
    if (p.age >= p.life) {
      pops.splice(i, 1);
      continue;
    }
    const t = p.age / p.life;
    c.globalAlpha = (1 - t) * 0.85;
    c.strokeStyle = "#ff4d5e";
    c.lineWidth = 3.2 * (1 - t) + 0.6;
    c.beginPath();
    c.arc(p.x * scale, p.y * scale, 4 + p.r * Math.sqrt(t), 0, Math.PI * 2);
    c.stroke();
  }
  c.restore();
}

function stepDrops(
  c: Paint,
  f: Frame,
  drops: Drop[],
  stains: Stain[],
  dt: number,
) {
  c.save();
  c.lineCap = "round";
  for (let i = drops.length - 1; i >= 0; i--) {
    const d = drops[i];
    d.age += dt;
    if (d.age >= d.life) {
      drops.splice(i, 1);
      continue;
    }
    d.vy += 66 * dt;
    d.vx *= 1 - Math.min(0.4, dt * 0.45);
    const nx = d.x + d.vx * dt;
    const ny = d.y + d.vy * dt;
    if (solidCell(f, nx, ny)) {
      addStain(stains, f, nx, ny, d.size * 1.25, d.color);
      drops.splice(i, 1);
      continue;
    }
    d.x = nx;
    d.y = ny;
    c.globalAlpha = Math.min(1, (1 - d.age / d.life) * 2.3);
    c.strokeStyle = d.color;
    c.lineWidth = d.size;
    c.beginPath();
    c.moveTo(d.x * scale, d.y * scale);
    c.lineTo((d.x - d.vx * 0.032) * scale, (d.y - d.vy * 0.032) * scale);
    c.stroke();
  }
  c.restore();
}

function paintOverlay(
  c: Paint,
  now: number,
  flashUntil: number,
  flashPower: number,
) {
  const alpha = cfg.vignetteAlpha(flashPower);
  if (now >= flashUntil || alpha <= 0) {
    return;
  }
  const left = Math.min(1, (flashUntil - now) / 360);
  c.save();
  const grad = c.createRadialGradient(
    width / 2,
    height / 2,
    height * 0.22,
    width / 2,
    height / 2,
    width * 0.62,
  );
  grad.addColorStop(0, "rgba(180, 10, 24, 0)");
  grad.addColorStop(1, `rgba(175, 8, 22, ${left * alpha})`);
  c.fillStyle = grad;
  c.fillRect(0, 0, width, height);
  c.fillStyle = `rgba(145, 6, 18, ${left * alpha * 0.9})`;
  for (let i = 0; cfg.showSplatter() && i < 12; i++) {
    const a = (i / 12) * Math.PI * 2 + 0.3;
    const sx = width / 2 + Math.cos(a) * (width * 0.44);
    const sy = height / 2 + Math.sin(a) * (height * 0.42);
    c.beginPath();
    c.ellipse(sx, sy, 6 + (i % 4) * 4, 4 + (i % 3) * 3, a, 0, Math.PI * 2);
    c.fill();
  }
  c.restore();
}

function pushDrop(
  drops: Drop[],
  x: number,
  y: number,
  vx: number,
  vy: number,
  color: string,
) {
  if (drops.length >= maxDrops) {
    drops.shift();
  }
  drops.push({ x, y, vx, vy, size: 1.6, age: 0, life: 0.45, color });
}

export function createGore() {
  const drops: Drop[] = [];
  const mists: Mist[] = [];
  const gibs: Gib[] = [];
  const pops: Pop[] = [];
  const stains: Stain[] = [];
  let seed = -1;
  let lastID = 0;
  let lastMs = 0;
  let flashUntil = 0;
  let flashPower = 0;
  return {
    world(c: Paint, f: Frame, now: number) {
      const dt = Math.min(0.05, Math.max(0.001, (now - lastMs) / 1000));
      if (seed !== f.Seed || !cfg.goreScale()) {
        if (seed !== f.Seed) {
          seed = f.Seed;
          lastID = 0;
        }
        [drops, mists, gibs, pops, stains].forEach((list) => (list.length = 0));
      }
      lastMs = now;
      for (const ev of f.Gore ?? []) {
        if (ev.ID <= lastID) {
          continue;
        }
        lastID = ev.ID;
        const isSelf = ev.VictimID === f.ID;
        emitEvent(drops, mists, gibs, pops, ev, isSelf ? "#38f4ff" : "#ff4078");
        if (isSelf) {
          flashUntil = now + (ev.Fatal ? 760 : 320);
          flashPower = ev.Fatal
            ? 0.58
            : Math.min(0.38, 0.16 + ev.Amount * 0.01);
        }
      }
      paintStains(c, f, stains, dt, (wx, wy, col) =>
        pushDrop(drops, wx, wy, 0, 2.5, col),
      );
      stepMistAndPops(c, mists, pops, dt);
      stepDrops(c, f, drops, stains, dt);
      stepGibs(c, f, gibs, stains, dt, (x, y, vx, vy) =>
        pushDrop(drops, x, y, vx, vy, "#b80d1d"),
      );
    },
    overlay(c: Paint, now: number) {
      paintOverlay(c, now, flashUntil, flashPower);
    },
  };
}
