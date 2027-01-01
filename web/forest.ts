// Prebaked per-biome flora and surface props: conifers, fungi, cacti, basalt spires and masts.
import { random } from "./art";
import type { BiomeID } from "./biomes";

type Paint = CanvasRenderingContext2D;

function makeCanvas() {
  const canvas = document.createElement("canvas");
  canvas.width = 96;
  canvas.height = 196;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing flora texture");
  }
  c.translate(48, 192);
  return { canvas, c };
}

function oval(c: Paint, f: string, x: number, y: number, a: number, b: number) {
  c.fillStyle = f;
  c.beginPath();
  c.ellipse(x, y, a, b, 0, 0, Math.PI * 2);
  c.fill();
}

function alpineTree(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  oval(c, "rgba(8,14,20,0.42)", 0, 1, 16, 3.2);
  c.fillStyle = "#392d24";
  c.fillRect(-2, -186, 4, 186);
  for (let i = 0; i < 80; i++) {
    const y = -18 - i * 2.08;
    const side = i % 2 ? 1 : -1;
    const length = (185 + y) * 0.23 * (0.58 + roll() * 0.57) + 3;
    const drop = 4 + length * (0.15 + roll() * 0.55);
    for (let j = 0; j < length; j++) {
      const t = j / length;
      const x = side * j;
      const h = y + drop * (1 - (1 - t) ** 2) - t * 4;
      c.strokeStyle = side > 0 ? "#364342" : "#182729";
      c.lineWidth = 2.3;
      c.beginPath();
      c.moveTo(x, h);
      c.lineTo(x + side * 2, h + roll() * 8);
      c.stroke();
      c.fillStyle = side > 0 ? "#e1e9ea" : "#93a7b3";
      c.beginPath();
      c.ellipse(x, h - 1, roll() * 3, roll() * 2, 0.32 * side, 0, Math.PI * 2);
      c.fill();
    }
  }
  return canvas;
}

function cap(
  c: Paint,
  cx: number,
  cy: number,
  rx: number,
  ry: number,
  r: () => number,
) {
  oval(c, "#0e2426", cx, cy + 1, rx * 0.96, ry * 0.34);
  c.strokeStyle = "#2b6c6866";
  c.lineWidth = 1;
  c.beginPath();
  for (let x = -rx * 0.72; x <= rx * 0.72; x += 4.5) {
    c.moveTo(cx + x * 0.25, cy + 1);
    c.lineTo(cx + x, cy + ry * 0.2);
  }
  c.stroke();
  const dome = c.createLinearGradient(cx - rx, cy - ry, cx + rx, cy);
  dome.addColorStop(0, "#10282c");
  dome.addColorStop(0.55, "#235452");
  dome.addColorStop(1, "#3d7a72");
  c.fillStyle = dome;
  c.beginPath();
  c.ellipse(cx, cy, rx, ry, 0, Math.PI, 0);
  c.closePath();
  c.fill();
  for (let i = 0; i < 6; i++) {
    const sx = cx + (r() - 0.45) * rx * 1.15;
    const sy = cy - ry * (0.28 + r() * 0.55);
    oval(c, i % 2 ? "#6af5d499" : "#a8ffea66", sx, sy, 2 + r() * 3, 1.2 + r());
  }
}

function cavernFungus(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 112 + roll() * 58;
  const bend = (roll() - 0.5) * 20;
  const rx = 25 + roll() * 13;
  const ry = 14 + roll() * 7;
  oval(c, "rgba(8,14,20,0.45)", 0, 1, 18, 3.2);
  c.lineCap = "round";
  c.strokeStyle = "#122b2d";
  c.lineWidth = 10;
  c.beginPath();
  c.moveTo(0, 0);
  c.quadraticCurveTo(bend, -h * 0.52, 0, -h);
  c.stroke();
  c.strokeStyle = "#31635f";
  c.lineWidth = 4.6;
  c.beginPath();
  c.moveTo(1.8, -2);
  c.quadraticCurveTo(bend + 2.2, -h * 0.52, 1.6, -h);
  c.stroke();
  cap(c, 0, -h, rx, ry, roll);
  const side = roll() > 0.5 ? 1 : -1;
  c.strokeStyle = "#1c4040";
  c.lineWidth = 4;
  c.beginPath();
  c.moveTo(side * 4, 0);
  c.quadraticCurveTo(side * 12, -h * 0.24, side * 14, -h * 0.42);
  c.stroke();
  cap(c, side * 14, -h * 0.42, rx * 0.46, ry * 0.48, roll);
  return canvas;
}

function cactusLimb(c: Paint, y0: number, x1: number, y1: number, w: number) {
  c.lineCap = "round";
  c.lineJoin = "round";
  c.beginPath();
  c.moveTo(0, y0);
  c.lineTo(x1, y0);
  c.lineTo(x1, y1);
  c.strokeStyle = "#1e331b";
  c.lineWidth = w + 2.4;
  c.stroke();
  c.strokeStyle = "#486e3b";
  c.lineWidth = w;
  c.stroke();
  c.strokeStyle = "#769959aa";
  c.lineWidth = w * 0.34;
  c.beginPath();
  c.moveTo(x1 + w * 0.2, y0 - 2);
  c.lineTo(x1 + w * 0.2, y1 + 1);
  c.stroke();
  c.strokeStyle = "#2b472599";
  c.lineWidth = 1.2;
  c.beginPath();
  c.moveTo(x1 - w * 0.16, y0 - 2);
  c.lineTo(x1 - w * 0.16, y1 + 2);
  c.stroke();
}

function canyonCactus(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 114 + roll() * 62;
  const armR = -h * (0.36 + roll() * 0.22);
  const armL = armR - 10 - roll() * 14;
  oval(c, "rgba(28,16,10,0.44)", 0, 1, 15, 3.2);
  cactusLimb(c, armR, 17, armR - 32 - roll() * 20, 8.5);
  cactusLimb(c, armL, -16, armL - 34 - roll() * 18, 8);
  cactusLimb(c, 0, 0, -h, 11.5);
  c.fillStyle = "#d9c98f88";
  for (let y = -12; y > -h + 6; y -= 11) {
    c.fillRect(-6.8, y, 2, 0.9);
    c.fillRect(4.8, y - 3, 2, 0.9);
  }
  oval(c, "#e5be65", 0, -h - 4.5, 2.2, 2.2);
  return canvas;
}

function column(c: Paint, bx: number, w: number, h: number, lean: number) {
  const tipX = bx + lean;
  c.fillStyle = "#161117";
  c.beginPath();
  c.moveTo(bx - w, 0);
  c.lineTo(tipX - w * 0.22, -h);
  c.lineTo(tipX, -h - 4);
  c.lineTo(bx + w * 0.1, 0);
  c.closePath();
  c.fill();
  c.fillStyle = "#31282f";
  c.beginPath();
  c.moveTo(bx + w * 0.05, 0);
  c.lineTo(tipX, -h - 4);
  c.lineTo(tipX + w * 0.3, -h * 0.86);
  c.lineTo(bx + w, 0);
  c.closePath();
  c.fill();
  c.strokeStyle = "#62535a88";
  c.lineWidth = 1.2;
  c.beginPath();
  c.moveTo(tipX, -h - 4);
  c.lineTo(bx + w * 0.12, -2);
  c.stroke();
}

function volcanicSpire(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 118 + roll() * 58;
  oval(c, "rgba(10,6,8,0.48)", 0, 1, 20, 3.2);
  column(c, -11, 8, h * (0.48 + roll() * 0.15), -3);
  column(c, 10, 8.5, h * (0.55 + roll() * 0.18), 4);
  column(c, 0, 12, h, (roll() - 0.5) * 6);
  c.beginPath();
  c.moveTo(-2, -10);
  c.lineTo(2, -h * 0.36);
  c.lineTo(-1.5, -h * 0.62);
  c.lineTo(1.5, -h * 0.8);
  c.strokeStyle = "#ff5a1888";
  c.lineWidth = 3.5;
  c.stroke();
  c.strokeStyle = "#ffd166dd";
  c.lineWidth = 1.2;
  c.stroke();
  return canvas;
}

function ruinsMast(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 124 + roll() * 56;
  oval(c, "rgba(8,14,20,0.45)", 0, 1, 16, 3.2);
  c.fillStyle = "#3f4b53";
  c.fillRect(-10, -8, 20, 8);
  c.fillStyle = "#798a9666";
  c.fillRect(-10, -8, 20, 1.5);
  c.strokeStyle = "#37444d";
  c.lineWidth = 2.2;
  c.beginPath();
  c.moveTo(-7.5, -8);
  c.lineTo(-2.5, -h);
  c.moveTo(7.5, -8);
  c.lineTo(2.5, -h);
  c.stroke();
  c.strokeStyle = "#7c919e88";
  c.lineWidth = 1;
  c.beginPath();
  c.moveTo(7.5, -8);
  c.lineTo(2.5, -h);
  c.stroke();
  c.strokeStyle = "#485863";
  c.lineWidth = 1.3;
  c.beginPath();
  for (let y = -16; y > -h + 12; y -= 16) {
    const hw = 7.5 - (-y / h) * 5;
    const nhw = 7.5 - (-(y - 16) / h) * 5;
    c.moveTo(-hw, y);
    c.lineTo(nhw, y - 16);
    c.moveTo(hw, y);
    c.lineTo(-nhw, y - 16);
  }
  c.stroke();
  c.fillStyle = "#2d3942";
  c.fillRect(-13, -h + 18, 26, 3);
  c.fillRect(-9, -h + 38, 18, 2.5);
  oval(c, "#6a7b87", 10, -h + 36, 3.5, 4.5);
  oval(c, "#ff683044", 0, -h - 2, 9, 9);
  oval(c, "#ff8f42", 0, -h - 2, 3, 3);
  c.fillStyle = "#ffe8b8";
  c.fillRect(-1, -h - 3, 2, 2);
  return canvas;
}

const builders: Record<BiomeID, (seed: number) => HTMLCanvasElement> = {
  alpine: alpineTree,
  cavern: cavernFungus,
  canyon: canyonCactus,
  volcanic: volcanicSpire,
  ruins: ruinsMast,
};
const cache = new Map<BiomeID, HTMLCanvasElement[]>();

function spritesFor(biome: BiomeID) {
  let list = cache.get(biome);
  if (!list) {
    const make = builders[biome];
    list = Array.from({ length: 6 }, (_, i) => make(i * 7321 + 19));
    cache.set(biome, list);
  }
  return list;
}

// variant picks a stable prebaked sprite, e.g. from the tree's world column.
export function conifer(
  c: Paint,
  x: number,
  y: number,
  h: number,
  biome: BiomeID = "alpine",
  variant = 0,
) {
  const list = spritesFor(biome);
  const index = Math.abs(Math.floor(variant)) % list.length;
  c.drawImage(list[index], x - h / 4, y - h, h / 2, h);
}
