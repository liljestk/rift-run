// Grounded industrial cisterns, cryo tanks, fuel drums, and vent manifolds with cached gradients.
import { scale } from "./art";
import type { Paint } from "./marker_icons";
import type { Frame } from "./scene";

type Prop = NonNullable<Frame["Sources"]>[number];

const drumGrad: Record<number, [string, string, string]> = {
  1: ["#2b3944", "#7b91a1", "#2a3742"],
  2: ["#3d5160", "#9db8c9", "#344552"],
  3: ["#521814", "#bf3728", "#471412"],
};

const drumGrads = new WeakMap<Paint, Record<number, CanvasGradient>>();

function drumFill(c: Paint, k: number, hw: number) {
  let map = drumGrads.get(c);
  if (!map) {
    map = {};
    drumGrads.set(c, map);
  }
  if (!map[k]) {
    const g = c.createLinearGradient(-hw, 0, hw, 0);
    drumGrad[k].forEach((col, i) => g.addColorStop([0, 0.36, 1][i], col));
    map[k] = g;
  }
  return map[k];
}

function box(c: Paint, f: string, x: number, y: number, w: number, h: number) {
  c.fillStyle = f;
  c.fillRect(x, y, w, h);
}

function oval(c: Paint, f: string, x: number, y: number, a: number, b: number) {
  c.fillStyle = f;
  c.beginPath();
  c.ellipse(x, y, a, b, 0, 0, Math.PI * 2);
  c.fill();
}

function drawRupture(c: Paint, now: number, seed: number, pale: boolean) {
  c.fillStyle = "#11161c";
  c.strokeStyle = "#95a7b488";
  c.lineWidth = 0.8;
  c.beginPath();
  c.moveTo(-4, -8);
  c.lineTo(1, -11);
  c.lineTo(4, -5);
  c.lineTo(-2, -3);
  c.closePath();
  c.fill();
  c.stroke();
  const rgb = pale ? "205,232,245" : "145,152,160";
  for (let i = 0; i < 3; i++) {
    const t = (now * 0.001 + seed * 0.37 + i * 0.33) % 1;
    const r = 2 + t * 3.2;
    oval(
      c,
      `rgba(${rgb},${((1 - t) * 0.38).toFixed(3)})`,
      Math.sin(t * 6 + seed + i) * 3.5,
      -11 - t * 18,
      r,
      r,
    );
  }
}

function drawDrumTrim(c: Paint, s: Prop, now: number, seed: number) {
  if (s.Kind === 1) {
    box(c, "#1c2730", -7.5, -10.5, 15, 1.6);
    c.fillRect(-7.5, -2.5, 15, 1.6);
    box(c, "#9eb4c2", -5.5, -10.2, 1.2, 1);
    c.fillRect(4.5, -10.2, 1.2, 1);
    box(c, "#0e1922", 1.2, -12, 3.6, 11);
    if (!s.Wait) {
      box(c, "#2f9bf0", 1.9, -9.5, 2.2, 8);
      box(c, "#b8f2ff", 1.9, -9.8, 2.2, 1.2);
    }
    box(c, "#c99740", -2, -16.8, 4, 2.8);
    c.fillRect(-4.5, -17.3, 9, 1.4);
  } else if (s.Kind === 2) {
    oval(c, "#6e8b9c", 0, -14, 5.5, 3);
    box(c, "#183347", -5.5, -8.5, 11, 3.4);
    box(c, "#76e4ff", -5.5, -7.4, 11, 1.2);
    box(c, "#d7f8ffb8", -5.5, -14.2, 5, 2.6);
    c.fillRect(1, -2.5, 4.5, 3);
    oval(c, "#e6f2f7", 0, -17.6, 2.4, 2.4);
    box(c, "#1b2833", -0.4, -19, 0.9, 1.8);
    if (!s.Wait) {
      oval(c, "#baeeff57", Math.sin(now * 0.003 + seed) * 2.5, 1.5, 7, 2.1);
    }
  } else {
    box(c, "#330e0b", -7.2, -9.8, 14.4, 1.4);
    c.fillRect(-7.2, -3.4, 14.4, 1.4);
    box(c, "#e0a534", -6.5, -7.6, 13, 3);
    box(c, "#1a1714", -5, -7.6, 2, 3);
    c.fillRect(-1, -7.6, 2, 3);
    c.fillRect(3, -7.6, 2, 3);
    box(c, "#7e8a92", 2, -15.6, 3, 1.8);
  }
}

function drawDrum(c: Paint, s: Prop, now: number, seed: number) {
  const [k, oil, w] = [s.Kind, s.Kind === 3, s.Kind === 2 ? 12 : 14];
  const hw = w / 2;
  oval(c, oil ? "#0c0a0ead" : "#080e1485", 0, 3.2, oil ? 13 : hw + 3, 2.3);
  box(c, "#1c252d", -hw - 1.5, 1.2, w + 3, 2);
  c.fillStyle = drumFill(c, k, hw);
  c.fillRect(-hw, -14, w, 15.5);
  c.strokeStyle = "#0e151c";
  c.lineWidth = 1;
  c.strokeRect(-hw + 0.5, -13.5, w - 1, 15);
  if (s.Wait > 0) {
    box(c, "#0c0e126b", -hw, -14, w, 15.5);
  }
  drawDrumTrim(c, s, now, seed);
}

function drawManifold(c: Paint, dead: boolean, now: number, seed: number) {
  oval(c, "#080e1485", 0, 3.2, 10, 2.3);
  box(c, "#2b363e", -8.5, -14, 17, 17);
  c.strokeStyle = "#6e828f";
  c.lineWidth = 1;
  c.strokeRect(-8, -13.5, 16, 16);
  oval(c, "#0e161d", 0, -5.5, 5.8, 5.8);
  c.save();
  c.translate(0, -5.5);
  c.rotate(dead ? 0.5 : now * 0.008 + seed);
  c.strokeStyle = dead ? "#536069" : "#9cb4c2";
  c.lineWidth = 1.6;
  for (let i = 0; i < 4; i++) {
    c.rotate(Math.PI / 2);
    c.beginPath();
    c.moveTo(0, 0);
    c.lineTo(4.8, 1.1);
    c.stroke();
  }
  c.restore();
  box(c, "#485963aa", -6, -8.5, 12, 1);
  c.fillRect(-6, -3.5, 12, 1);
  box(c, dead ? "#59646b" : "#6ff2c8", 5, -12, 2, 2);
}

export function drawHazardSource(c: Paint, s: Prop, now: number) {
  const seed = s.X * 13 + s.Y * 7;
  c.save();
  c.translate(s.X * scale, s.Y * scale);
  if (s.Kind >= 1 && s.Kind <= 3) {
    drawDrum(c, s, now, seed);
  } else {
    drawManifold(c, s.Wait > 0, now, seed);
  }
  if (s.Wait > 0) {
    drawRupture(c, now, seed, s.Kind !== 3);
  }
  c.restore();
}
