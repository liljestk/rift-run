// Realistic depth-shaded water, crusted lava, flames, ice and grounded industrial hazards.
import type { Frame, Point } from "./scene";
import { scale } from "./art";
import { light } from "./effects";
import { project, type Paint } from "./marker_icons";

type Strip = NonNullable<Frame["Fluids"]>[number];
type Prop = NonNullable<Frame["Sources"]>[number];
type Layer = Record<"x" | "y" | "sx" | "sy" | "w" | "h", number> & {
  eye: Point;
  kick: { x: number; y: number };
};
const bFill =
  ",#388cf2c2,#98eaff,#ff5925,#8cf5d8,#ff4520,#e6fdff99,#afeeff".split(",");
const bEdge =
  ",#a6f4ff,#e8fcff,#ffbe33,#b4ffeb,#ffdc54,#ffffff88,#ffffff".split(",");
const wTone =
  "#2876b09e,#1c5e98b3,#144880c4,#0e3668d4,#0a2854e0,#071e42eb".split(",");
const lTone = ["#e04610", "#c9380c", "#b02b09", "#942108"];
const drumGrad: Record<number, [string, string, string]> = {
  1: ["#2b3944", "#7b91a1", "#2a3742"],
  2: ["#3d5160", "#9db8c9", "#344552"],
  3: ["#521814", "#bf3728", "#471412"],
};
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
function drawWater(c: Paint, s: Strip, now: number, d: number) {
  const [x, y, len] = [s.X * scale, s.Y * scale, s.Width * scale];
  box(c, wTone[Math.min(5, d)], x, y, len, scale);
  if (d < 4) {
    c.fillStyle = `rgba(155,230,255,${(0.2 - d * 0.045).toFixed(3)})`;
    const drift = Math.sin(now * 0.0022 + s.Y * 0.9) * 2;
    for (let i = 2; i < len - 4; i += 14) {
      const sw = Math.sin(now * 0.003 + (s.X + i) * 0.17 + d) * 2.5;
      c.fillRect(x + i + drift + sw, y + 1.5, 5.5, 1.4);
    }
  }
  if (d > 0) {
    return;
  }
  box(c, "#0c2a526b", x, y + 1.4, len, 1.5);
  box(c, "#caf3ffdb", x, y, len, 1.4);
  c.fillStyle = "#ebfcffb8";
  for (let i = 2; i < len - 6; i += 12) {
    const bob = Math.sin(now * 0.0045 + i * 0.4 + s.X) * 0.9;
    c.fillRect(x + i, y - 0.5 + bob, 5, 1.1);
  }
  const foam = Math.min(4, len);
  box(c, "#e6f8ff85", x, y, foam, 2);
  c.fillRect(x + len - foam, y, foam, 2);
}
function drawLava(c: Paint, s: Strip, now: number, d: number) {
  const [x, y, len] = [s.X * scale, s.Y * scale, s.Width * scale];
  box(c, lTone[Math.min(3, d)], x, y, len, scale);
  c.fillStyle = "#ffc4446b";
  for (let i = 3; i < len - 4; i += 13) {
    const w = 5.5 + Math.sin(now * 0.004 + (s.X + i) * 0.25 + s.Y) * 1.5;
    c.fillRect(x + i, y + 1.5, w, 1.6);
  }
  if (d > 0) {
    return;
  }
  light(c, x + len / 2, y + 1, Math.min(72, len * 0.65 + 22), "#ff5514", 0.42);
  box(c, "#ffcf54", x, y, len, 1.6);
  for (let i = -((now * 0.006) % 18); i < len - 3; i += 18) {
    const cx = Math.max(x, x + i);
    const cw = Math.min(x + len, x + i + 10) - cx;
    if (cw > 2) {
      box(c, "#261c1f", cx, y - 0.5, cw, 2.4);
      box(c, "#473538", cx + 1, y - 0.5, cw - 2, 0.9);
    }
    const t = (now * 0.0008 + (s.X + i) * 0.13) % 1;
    const sx = x + Math.max(1, i + 12) + Math.sin(t * 9 + i) * 2.2;
    if (sx >= x && sx <= x + len) {
      box(c, t < 0.5 ? "#ffe580" : "#ff6b24aa", sx, y - 2 - t * 14, 1.4, 1.4);
    }
  }
}
function drawOther(c: Paint, s: Strip, now: number, d: number) {
  const [x, y, len] = [s.X * scale, s.Y * scale, s.Width * scale];
  if (s.Kind === 3) {
    if (d === 0) {
      light(c, x + len / 2, y - 3, Math.min(62, len + 18), "#ff6218", 0.45);
    }
    for (let i = 0; i < len; i += 5) {
      const fh = 6 + (0.5 + 0.5 * Math.sin(now * 0.015 + i * 0.9 + x)) * 8;
      box(c, "#e84a14cc", x + i, y + 3 - fh, 4, fh);
      box(c, "#ffa828", x + i + 0.8, y + 4 - fh * 0.65, 2.4, fh * 0.65);
      box(c, "#fff2a6", x + i + 1.3, y + 2, 1.4, 2.4);
    }
    return;
  }
  if (s.Kind === 6) {
    const cx = x + len / 2 + Math.sin(now * 0.005 + x) * 2.5;
    oval(c, "#daeef661", cx, y - (s.Life % 8), len * 0.58 + 3, 3.8);
    return;
  }
  box(c, s.Kind === 2 ? "#78d0e8d1" : "#b5efff", x, y, len, scale);
  if (s.Kind === 2) {
    c.fillStyle = s.Life < 60 ? "#24435c" : "#dffaff";
    for (let i = 1; i < len - 2; i += 7) {
      c.fillRect(x + i, y + 1.5, 3, 1);
      c.fillRect(x + i + 2, y + 2.5, 1.2, 2.2);
    }
  }
  if (d === 0) {
    box(c, "#eefcff", x, y, len, 1.3);
  }
}

function drawRupture(c: Paint, now: number, seed: number, pale: boolean) {
  c.fillStyle = "#11161c";
  c.beginPath();
  c.moveTo(-4, -8);
  c.lineTo(1, -11);
  c.lineTo(4, -5);
  c.lineTo(-2, -3);
  c.closePath();
  c.fill();
  c.strokeStyle = "#95a7b488";
  c.lineWidth = 0.8;
  c.stroke();
  const rgb = pale ? "205,232,245" : "145,152,160";
  for (let i = 0; i < 3; i++) {
    const t = (now * 0.001 + seed * 0.37 + i * 0.33) % 1;
    const r = 2 + t * 3.2;
    const col = `rgba(${rgb},${((1 - t) * 0.38).toFixed(3)})`;
    oval(c, col, Math.sin(t * 6 + seed + i) * 3.5, -11 - t * 18, r, r);
  }
}

function drawDrum(c: Paint, s: Prop, now: number, seed: number) {
  const [k, oil, w] = [s.Kind, s.Kind === 3, s.Kind === 2 ? 12 : 14];
  const hw = w / 2;
  oval(c, oil ? "#0c0a0ead" : "#080e1485", 0, 3.2, oil ? 13 : hw + 3, 2.3);
  box(c, "#1c252d", -hw - 1.5, 1.2, w + 3, 2);
  const g = c.createLinearGradient(-hw, 0, hw, 0);
  g.addColorStop(0, drumGrad[k][0]);
  g.addColorStop(0.36, drumGrad[k][1]);
  g.addColorStop(1, drumGrad[k][2]);
  c.fillStyle = g;
  c.fillRect(-hw, -14, w, 15.5);
  c.strokeStyle = "#0e151c";
  c.lineWidth = 1;
  c.strokeRect(-hw + 0.5, -13.5, w - 1, 15);
  if (s.Wait > 0) {
    box(c, "#0c0e126b", -hw, -14, w, 15.5);
  }
  drawDrumTrim(c, s, now, seed);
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
function drawSource(c: Paint, s: Prop, now: number) {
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
export function materials(c: Paint, f: Frame, now: number) {
  const stride = f.Size.X;
  const depths = new Map<number, number>();
  for (const s of f.Fluids ?? []) {
    const mid = s.X + (s.Width >> 1);
    const up = (s.Y - 1) * stride;
    const above = depths.get(up + mid) ?? depths.get(up + s.X);
    const ceil = f.Rows[s.Y - 1 - f.Origin.Y]?.charCodeAt(mid - f.Origin.X);
    const d = above !== undefined ? above + 1 : ceil === 35 ? 1 : 0;
    if (s.Kind === 1) {
      drawWater(c, s, now, d);
    } else if (s.Kind === 5) {
      drawLava(c, s, now, d);
    } else {
      drawOther(c, s, now, d);
    }
    if (s.Kind === 1 || s.Kind === 2 || s.Kind === 5) {
      for (let i = 0; i < s.Width; i++) {
        depths.set(s.Y * stride + s.X + i, d);
      }
    }
  }
  for (const s of f.Sources ?? []) {
    drawSource(c, s, now);
  }
}
export function casePing(c: Paint, f: Frame, l: Layer) {
  const v = f.Case;
  if (!v || v.Carrier === f.ID || "paid,saving,expired".includes(v.State)) {
    return;
  }
  const pin = project(v.X, v.Y, l.eye, l.kick, l.sx, l.sy);
  const [x, y] = [pin.x + l.x, pin.y + l.y];
  const left = Math.max(36, Math.min(l.w - 36, x));
  const edge = x < 36 || x > l.w - 36;
  const top = Math.max(86, Math.min(l.h - 66, edge ? l.h * 0.35 : y - 32));
  c.save();
  c.translate(left, top);
  const color = v.Carrier ? "#ff95ac" : "#ffd263";
  c.fillStyle = "#112033";
  c.beginPath();
  c.roundRect(-15, -12, 30, 25, 6);
  c.fill();
  box(c, color, -10, -5, 20, 13);
  c.fillRect(-5, -9, 10, 5);
  box(c, "#192838", -3, -8, 6, 3);
  c.fillRect(-10, 0, 20, 2);
  box(c, "#ffffff", -1, -1, 3, 4);
  c.rotate(Math.atan2(y - top, x - left));
  c.fillStyle = color;
  c.beginPath();
  c.moveTo(23, 0);
  c.lineTo(16, 5);
  c.lineTo(16, -5);
  c.fill();
  c.restore();
}
export function bolt(c: Paint, k: number) {
  light(c, 0, 0, 25, bFill[k], 0.8);
  c.fillStyle = bFill[k];
  c.beginPath();
  c.moveTo(-16, -3);
  c.lineTo(6, 0);
  c.lineTo(-16, 3);
  c.fill();
  oval(c, bEdge[k], 0, 0, 4, 4);
  box(c, "white", -1, -2, 3, 2);
}
