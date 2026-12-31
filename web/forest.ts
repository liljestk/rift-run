// Prebaked per-biome flora and surface props: conifers, fungi, cacti, basalt spires and masts.
import { random } from "./art";
import type { BiomeID } from "./biomes";

function makeCanvas() {
  const canvas = document.createElement("canvas");
  canvas.width = 96;
  canvas.height = 196;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing flora texture");
  }
  c.translate(48, 193);
  return { canvas, c };
}

function alpineTree(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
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

function cavernFungus(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 115 + roll() * 62;
  c.strokeStyle = "#295452";
  c.lineWidth = 7;
  c.beginPath();
  c.moveTo(0, 0);
  c.quadraticCurveTo((roll() - 0.5) * 18, -h * 0.5, 0, -h);
  c.stroke();
  c.fillStyle = "#194a48";
  c.beginPath();
  c.ellipse(0, -h, 28 + roll() * 14, 14 + roll() * 6, 0, Math.PI, 0);
  c.fill();
  c.fillStyle = "#5ef2cfcc";
  c.beginPath();
  c.ellipse(0, -h - 3, 22 + roll() * 10, 7, 0, Math.PI, 0);
  c.fill();
  return canvas;
}

function canyonCactus(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 115 + roll() * 64;
  c.strokeStyle = "#4b7544";
  c.lineCap = "round";
  c.lineWidth = 10;
  c.beginPath();
  c.moveTo(0, 0);
  c.lineTo(0, -h);
  const armY = -h * (0.35 + roll() * 0.25);
  c.moveTo(0, armY);
  c.lineTo(18, armY);
  c.lineTo(18, armY - 34 - roll() * 18);
  c.moveTo(0, armY - 12);
  c.lineTo(-16, armY - 12);
  c.lineTo(-16, armY - 40 - roll() * 16);
  c.stroke();
  return canvas;
}

function volcanicSpire(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 120 + roll() * 60;
  c.fillStyle = "#261c22";
  c.beginPath();
  c.moveTo(-10, 0);
  c.lineTo(-2, -h);
  c.lineTo(10, 0);
  c.closePath();
  c.fill();
  c.strokeStyle = "#ff6a2baa";
  c.lineWidth = 2;
  c.beginPath();
  c.moveTo(-2, -16);
  c.lineTo(2, -h * 0.72);
  c.stroke();
  return canvas;
}

function ruinsMast(seed: number) {
  const roll = random(seed);
  const { canvas, c } = makeCanvas();
  const h = 125 + roll() * 58;
  c.strokeStyle = "#54636d";
  c.lineWidth = 4;
  c.beginPath();
  c.moveTo(0, 0);
  c.lineTo(0, -h);
  c.moveTo(-14, -h + 18);
  c.lineTo(14, -h + 18);
  c.moveTo(-9, -h + 38);
  c.lineTo(9, -h + 38);
  c.stroke();
  c.fillStyle = "#ff8f42cc";
  c.beginPath();
  c.arc(0, -h, 3.5, 0, Math.PI * 2);
  c.fill();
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
  c: CanvasRenderingContext2D,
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
