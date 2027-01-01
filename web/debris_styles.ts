// Biome-aware material debris palettes, cached plume sprites and material chunk painters.
import { biomes, type BiomeID } from "./biomes";

type Paint = CanvasRenderingContext2D;
export type PlumeKind =
  "smoke" | "dust" | "fire" | "snow" | "frost" | "water" | "sand";
export type ShardShape = "rock" | "clod" | "splinter" | "crystal" | "metal";
export type DebrisRecipe = {
  shards: [string, string, string];
  plume: PlumeKind;
  secondaryPlume: PlumeKind;
  shape: ShardShape;
  sparkRatio: number;
  sparkColor: string;
  flashFire: boolean;
};

const hb = (n: number) =>
  Math.max(0, Math.min(255, Math.round(n)))
    .toString(16)
    .padStart(2, "0");

export function rockTones(
  rgb: [number, number, number],
): [string, string, string] {
  const [r, g, b] = rgb;
  return [
    `#${hb(r * 0.72)}${hb(g * 0.72)}${hb(b * 0.74)}`,
    `#${hb(r * 1.18 + 12)}${hb(g * 1.18 + 12)}${hb(b * 1.2 + 12)}`,
    `#${hb(r * 1.6 + 26)}${hb(g * 1.6 + 26)}${hb(b * 1.62 + 28)}`,
  ];
}

export function hex6(color: string): string {
  return color.startsWith("#") && color.length >= 7 ? color.slice(0, 7) : color;
}

export function snowTones(biome: BiomeID): [string, string, string] {
  if (biome === "alpine") {
    return ["#9eb6c9", "#dce8f2", "#f5faff"];
  }
  const s = biomes[biome];
  return [hex6(s.ledgeMid), hex6(s.ledgeLit), "#eef6fc"];
}

export function sandTones(biome: BiomeID): [string, string, string] {
  const s = biomes[biome];
  return [hex6(s.sand), hex6(s.sandEdge), "#e6c38d"];
}

function rec(
  shards: [string, string, string],
  plume: PlumeKind,
  secondaryPlume: PlumeKind,
  shape: ShardShape,
  sparkRatio = 0,
  sparkColor = "#ffcb6b",
  flashFire = false,
): DebrisRecipe {
  return {
    shards,
    plume,
    secondaryPlume,
    shape,
    sparkRatio,
    sparkColor,
    flashFire,
  };
}

const metalRec = rec(
  ["#202830", "#465461", "#7e8f9e"],
  "smoke",
  "smoke",
  "metal",
  0.42,
  "#ffdd78",
  true,
);

const fixed: Record<string, DebrisRecipe> = {
  wood: rec(["#4f311d", "#8c5730", "#c98b52"], "sand", "dust", "splinter"),
  ice: rec(["#6bc9e8", "#b8efff", "#f0fcff"], "frost", "snow", "crystal"),
  metal: metalRec,
  scrap: metalRec,
  beam: metalRec,
  panel: metalRec,
  barrel_water: rec(
    ["#2a3a46", "#4b697d", "#74c8f5"],
    "water",
    "water",
    "metal",
    0.1,
    "#9ae2ff",
  ),
  barrel_frost: rec(
    ["#2c3e4d", "#6ec5e6", "#d9f7ff"],
    "frost",
    "snow",
    "crystal",
    0.12,
    "#b8f4ff",
  ),
  barrel_fire: rec(
    ["#302320", "#8a3222", "#d45a28"],
    "fire",
    "smoke",
    "metal",
    0.48,
    "#ffaa38",
    true,
  ),
  barrel_gust: rec(
    ["#2b3540", "#6a7d8c", "#d0e4f0"],
    "dust",
    "snow",
    "metal",
    0.18,
    "#e2f4ff",
  ),
};

export function debrisStyle(
  material: string | undefined,
  biome: BiomeID,
): DebrisRecipe {
  if (material && material in fixed) {
    return fixed[material];
  }
  const s = biomes[biome];
  if (material === "snow") {
    return rec(snowTones(biome), "snow", "snow", "clod");
  }
  if (material === "sand") {
    return rec(sandTones(biome), "sand", "sand", "clod");
  }
  if (material === "brick" || material === "slab") {
    return rec(
      [hex6(s.brick), "#8a96a0", "#b8c2ca"],
      "dust",
      "smoke",
      "rock",
      0.06,
      "#ffcb6b",
      true,
    );
  }
  const hot = biome === "volcanic";
  return rec(
    rockTones(s.rock),
    biome === "canyon" ? "sand" : "dust",
    "smoke",
    "rock",
    hot ? 0.34 : 0.08,
    hot ? "#ff7726" : "#ffd27a",
    true,
  );
}

const plumeColors: Record<PlumeKind, [string, string, string, string]> = {
  smoke: ["#181c20e8", "#32373ca8", "#52585e40", "#52585e00"],
  dust: ["#c6cfd6d8", "#87949e96", "#626e7834", "#626e7800"],
  fire: ["#fff9dcff", "#ffba42ee", "#eb4d18a8", "#70170600"],
  snow: ["#ffffffea", "#e2effab8", "#b8d2e848", "#b8d2e800"],
  frost: ["#e8fcffe6", "#8be2f7b0", "#4ab8d842", "#4ab8d800"],
  water: ["#e2f7ffdc", "#6cc7f0a6", "#2f95d43c", "#2f95d400"],
  sand: ["#e5c792dc", "#bf94589c", "#8f6a3b38", "#8f6a3b00"],
};

const spriteCache: Partial<Record<PlumeKind, HTMLCanvasElement>> = {};

export function plumeSprite(kind: PlumeKind): HTMLCanvasElement {
  const hit = spriteCache[kind];
  if (hit) {
    return hit;
  }
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 64;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing sprite context");
  }
  const g = c.createRadialGradient(32, 32, 1, 32, 32, 32);
  const stops = kind === "fire" ? [0, 0.25, 0.6, 1] : [0, 0.44, 0.8, 1];
  plumeColors[kind].forEach((col, i) => g.addColorStop(stops[i], col));
  c.fillStyle = g;
  c.fillRect(0, 0, 64, 64);
  spriteCache[kind] = canvas;
  return canvas;
}

export function fireSprite(): HTMLCanvasElement {
  return plumeSprite("fire");
}

function poly(c: Paint, w: number, h: number, pts: number[]) {
  c.beginPath();
  for (let i = 0; i < pts.length; i += 2) {
    if (i === 0) {
      c.moveTo(pts[i] * w, pts[i + 1] * h);
    } else {
      c.lineTo(pts[i] * w, pts[i + 1] * h);
    }
  }
  c.closePath();
}

const brickPts = [-1, -1, 0.85, -1, 1, -0.2, 0.9, 1, -0.92, 1];
const icePts = [-1, -0.15, -0.35, -1, 0.6, -0.75, 1, 0.2, 0.2, 1, -0.7, 0.7];
const iceFacet = [-0.35, -1, 0.6, -0.75, 0, 0, -1, -0.15];
const scrapPts = [
  -1, -0.7, 0.35, -1, 1, -0.25, 0.7, 0.85, -0.15, 0.45, -0.85, 1,
];

export function drawClodChunk(
  c: Paint,
  r: number,
  id: number,
  tones: [string, string, string],
  snow: boolean,
) {
  const lobes: [number, number, number, number, number][] = [
    [0, 0.08, 1.05, 0.78, (id % 5) * 0.25],
    [-0.14, -0.12, 0.85, 0.62, -0.2],
    [-0.26, -0.28, 0.42, 0.26, -0.3],
  ];
  lobes.forEach(([x, y, rx, ry, rot], i) => {
    c.fillStyle = tones[i];
    c.beginPath();
    c.ellipse(r * x, r * y, r * rx, r * ry, rot, 0, Math.PI * 2);
    c.fill();
  });
  if (!snow) {
    c.fillStyle = "#4d3822aa";
    c.fillRect(-r * 0.3, r * 0.1, 1.8, 1.8);
    c.fillRect(r * 0.22, -r * 0.08, 1.6, 1.6);
  }
}

export function drawBrickChunk(c: Paint, r: number, base: string, lit: string) {
  const w = r * 1.15;
  const h = r * 0.68;
  c.fillStyle = base;
  poly(c, w, h, brickPts);
  c.fill();
  c.strokeStyle = "#1b2228aa";
  c.lineWidth = 1.4;
  c.beginPath();
  c.moveTo(-w * 0.95, 0);
  c.lineTo(w * 0.92, 0);
  c.moveTo(0, -h);
  c.lineTo(0, 0);
  c.stroke();
  c.fillStyle = lit;
  c.fillRect(-w * 0.94, -h, w * 1.75, 1.8);
}

export function drawIceChunk(c: Paint, r: number, id: number) {
  const w = r * (0.95 + (id % 3) * 0.12);
  const h = r * 0.72;
  c.fillStyle = "#4bb8d9cc";
  poly(c, w, h, icePts);
  c.fill();
  c.fillStyle = "#c9f4ffdd";
  poly(c, w, h, iceFacet);
  c.fill();
  c.strokeStyle = "#effcff";
  c.lineWidth = 1.3;
  c.stroke();
}

export function drawScrapChunk(c: Paint, r: number, id: number) {
  const w = r * 1.38;
  const h = r * 0.66;
  c.fillStyle = "#1d242b";
  poly(c, w, h, scrapPts);
  c.fill();
  c.fillStyle = "#3b4854";
  c.fillRect(-w * 0.72, -h * 0.52, w * 1.15, h * 0.72);
  c.strokeStyle = "#9fb4c4";
  c.lineWidth = 1.2;
  c.beginPath();
  c.moveTo(-w * 0.78, -h * 0.6);
  c.lineTo(w * 0.3, -h * 0.88);
  c.stroke();
  c.fillStyle = id % 2 === 0 ? "#d97736" : "#7e92a3";
  c.fillRect(-w * 0.55, -h * 0.3, 2, 2);
  c.fillRect(w * 0.12, -h * 0.3, 2, 2);
  c.fillRect(-w * 0.18, h * 0.05, 2, 2);
}
