// Recognizable tumbling pilot gibs (cracked helmet, limbs, bone shards, viscera) with trails and pooling.
import { scale } from "./art";
import type { Frame } from "./scene";
import { addStain, solidCell, type Stain } from "./splatter";

type Paint = CanvasRenderingContext2D;

export type GibKind = "helmet" | "limb" | "bone" | "viscera";

export type Gib = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  angle: number;
  spin: number;
  size: number;
  age: number;
  life: number;
  kind: GibKind;
  visor: string;
  pooled: boolean;
};

const maxGibs = 64;
const kinds: GibKind[] = [
  "helmet",
  "limb",
  "limb",
  "bone",
  "bone",
  "viscera",
  "viscera",
  "viscera",
];

export function spawnGibs(
  gibs: Gib[],
  x: number,
  y: number,
  vx: number,
  vy: number,
  visor: string,
) {
  for (let i = 0; i < 16; i++) {
    if (gibs.length >= maxGibs) {
      gibs.shift();
    }
    const a = -Math.PI + Math.random() * Math.PI * 1.2;
    const spd = 9 + Math.random() * 22;
    gibs.push({
      x: x + (Math.random() - 0.5) * 0.6,
      y: y + (Math.random() - 0.5) * 0.9,
      vx: Math.cos(a) * spd + vx * 3.4,
      vy: Math.sin(a) * spd - 11 + vy * 1.5,
      angle: Math.random() * Math.PI * 2,
      spin: (Math.random() - 0.5) * 26,
      size: 2.6 + Math.random() * 2.4,
      age: 0,
      life: 2.6 + Math.random() * 1.6,
      kind: kinds[i % kinds.length],
      visor,
      pooled: false,
    });
  }
}

function drawGibShape(c: Paint, g: Gib) {
  const s = g.size;
  if (g.kind === "helmet") {
    c.fillStyle = "#172630";
    c.beginPath();
    c.arc(0, 0, s * 1.15, 0, Math.PI * 2);
    c.fill();
    c.fillStyle = "#8a9696";
    c.beginPath();
    c.arc(-0.5, -s * 0.35, s * 0.95, Math.PI, 0);
    c.fill();
    c.fillStyle = g.visor;
    c.fillRect(0, -s * 0.3, s * 0.95, s * 0.55);
    c.fillStyle = "#9e0a1a";
    c.fillRect(-s * 0.9, s * 0.25, s * 1.3, s * 0.65);
    return;
  }
  if (g.kind === "limb") {
    c.fillStyle = "#263136";
    c.fillRect(-s * 1.3, -s * 0.45, s * 2.2, s * 0.9);
    c.fillStyle = "#b50d1e";
    c.beginPath();
    c.arc(-s * 1.25, 0, s * 0.52, 0, Math.PI * 2);
    c.fill();
    c.fillStyle = "#f2e7dc";
    c.fillRect(-s * 1.55, -s * 0.16, s * 0.45, s * 0.32);
    return;
  }
  if (g.kind === "bone") {
    c.fillStyle = "#7a0814";
    c.beginPath();
    c.ellipse(0, 0, s * 1.15, s * 0.72, 0, 0, Math.PI * 2);
    c.fill();
    c.fillStyle = "#ebe0d0";
    c.fillRect(-s * 0.85, -s * 0.22, s * 1.65, s * 0.44);
    c.fillStyle = "#d91628";
    c.fillRect(-s * 0.3, -s * 0.5, s * 0.65, s * 0.95);
    return;
  }
  c.fillStyle = "#6e0610";
  c.beginPath();
  c.moveTo(-s, -s * 0.45);
  c.lineTo(s * 0.7, -s * 0.85);
  c.lineTo(s * 1.1, s * 0.35);
  c.lineTo(-s * 0.3, s * 0.85);
  c.closePath();
  c.fill();
  c.fillStyle = "#cf192b";
  c.beginPath();
  c.arc(s * 0.1, -s * 0.1, s * 0.48, 0, Math.PI * 2);
  c.fill();
}

export function stepGibs(
  c: Paint,
  f: Frame,
  gibs: Gib[],
  stains: Stain[],
  dt: number,
  emitTrail: (x: number, y: number, vx: number, vy: number) => void,
) {
  c.save();
  for (let i = gibs.length - 1; i >= 0; i--) {
    const g = gibs[i];
    g.age += dt;
    if (g.age >= g.life) {
      gibs.splice(i, 1);
      continue;
    }
    g.vy += 72 * dt;
    const nx = g.x + g.vx * dt;
    const ny = g.y + g.vy * dt;
    if (solidCell(f, nx, ny)) {
      const spd = Math.hypot(g.vx, g.vy);
      if (spd > 2.2) {
        addStain(stains, f, nx, ny, 3.4, "#8f0614");
      } else if (!g.pooled) {
        addStain(stains, f, nx, ny, 5.2, "#6b030c");
        g.pooled = true;
      }
      g.vy *= -0.34;
      g.vx *= 0.56;
      g.spin *= 0.48;
    } else {
      g.x = nx;
      g.y = ny;
    }
    g.angle += g.spin * dt;
    if (Math.hypot(g.vx, g.vy) > 4.5 && Math.random() < 0.55) {
      emitTrail(g.x, g.y, g.vx * 0.28, g.vy * 0.28 - 1.2);
    }
    c.save();
    c.globalAlpha = Math.min(1, (1 - g.age / g.life) * 2.8);
    c.translate(g.x * scale, g.y * scale);
    c.rotate(g.angle);
    drawGibShape(c, g);
    c.restore();
  }
  c.restore();
}
