// Terraria-style terrain depth cues driven by content/caves.json via f.Depth.
// Below CavernLine empty space shows a biome-tinted cave wall, rock darkens,
// surface rock gets a topsoil band, and buried ore glints inside rock.
import { height, width, scale } from "./art";
import { biomeAt } from "./biomes";
import { hasMagma } from "./survey_strata";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

export type DepthTone = {
  Soil: string;
  Mineral: string;
  Torch: string;
  Dark: string;
};

export type DepthLighting = {
  FadeRows: number;
  TintRows: number;
  DarkRows: number;
  MaxDarkness: number;
  WallShadowAlpha: number;
  RockTintAlpha: number;
  SoilDepth: number;
  SoilTopAlpha: number;
  SoilFadeAlpha: number;
  PilotLight: number;
  TorchLight: number;
  CoreLight: number;
  TorchGlowAlpha: number;
  TorchStem: string;
  FlickerSpeed: number;
  FlickerAmount: number;
};

export type DepthConfig = {
  CavernLine: number;
  Lighting: DepthLighting;
  Biomes: Record<string, DepthTone>;
};

export type DepthLayer = {
  Depth?: DepthConfig;
  Sky?: string;
  Torches?: Point[] | null;
};

export function alphaHex(value: number) {
  const byte = Math.round(Math.min(1, Math.max(0, value)) * 255);
  return byte.toString(16).padStart(2, "0");
}

export function toneFor(depth: DepthConfig, id: string): DepthTone | undefined {
  return depth.Biomes[id] ?? Object.values(depth.Biomes)[0];
}

// A biome-tinted darkened copy of the rock tile for walls behind tunnels.
export function wallTile(
  tile: HTMLCanvasElement,
  dark: string,
  shadowAlpha: number,
) {
  const canvas = document.createElement("canvas");
  canvas.width = tile.width;
  canvas.height = tile.height;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing wall context");
  }
  c.drawImage(tile, 0, 0);
  c.fillStyle = dark + alphaHex(Math.min(shadowAlpha, 0.56));
  c.fillRect(0, 0, canvas.width, canvas.height);
  return canvas;
}

// Paint before rock so tunnels read as caves rather than sky.
export function backdrop(c: Paint, f: Frame, wall: CanvasPattern) {
  const depth = f.Depth;
  if (!depth) {
    return;
  }
  const top = (depth.CavernLine - f.Origin.Y) * scale;
  if (top >= height) {
    return;
  }
  const from = Math.max(0, top);
  const fadePx = depth.Lighting.FadeRows * scale;
  c.save();
  c.fillStyle = wall;
  c.fillRect(0, from, width, height - from);
  const fade = c.createLinearGradient(0, top, 0, top + fadePx);
  fade.addColorStop(0, "#000f");
  fade.addColorStop(1, "#0000");
  c.globalCompositeOperation = "destination-out";
  c.fillStyle = fade;
  c.fillRect(0, top, width, fadePx);
  c.restore();
}

function stratumTints(c: Paint, f: Frame, tone: DepthTone) {
  const maxY = Math.max(450, f.Size.Y);
  const cuts =
    maxY >= 1100 ? [0, 300, 580, 880, maxY] : [0, 262, 490, 700, maxY];
  const magma = hasMagma(f);
  const bands: readonly [number, number, string][] = [
    [cuts[1], cuts[2], "#162b38" + alphaHex(0.14)],
    [cuts[2], cuts[3], "#0d1a28" + alphaHex(0.24)],
    [cuts[3], cuts[4], (magma ? "#2b1218" : "#070f1d") + alphaHex(0.32)],
  ];
  for (const [y0, y1, color] of bands) {
    const py0 = (y0 - f.Origin.Y) * scale;
    const py1 = (y1 - f.Origin.Y) * scale;
    if (py1 <= 0 || py0 >= height) {
      continue;
    }
    const drawY = Math.max(0, py0);
    c.fillStyle = color;
    c.fillRect(0, drawY, width, Math.min(height, py1) - drawY);
  }
  const top = (f.Depth!.CavernLine - f.Origin.Y) * scale;
  if (top < height) {
    const tintPx = f.Depth!.Lighting.TintRows * scale;
    const tint = c.createLinearGradient(0, top, 0, top + tintPx);
    tint.addColorStop(0, tone.Dark + "00");
    tint.addColorStop(1, tone.Dark + alphaHex(f.Depth!.Lighting.RockTintAlpha));
    c.fillStyle = tint;
    c.fillRect(0, Math.max(0, top), width, height);
  }
}

// Call inside the rock clip: deeper rock darkens, topsoil and ore glints.
export function strata(c: Paint, f: Frame, world?: Frame) {
  const depth = f.Depth;
  if (!depth) {
    return;
  }
  const tone = toneFor(depth, biomeAt(f));
  if (!tone) {
    return;
  }
  stratumTints(c, f, tone);
  topsoil(c, f, depth, tone, world);
  glints(c, f, tone);
}

function isSoil(row: string, above: string, mat: string, x: number) {
  return (
    x >= 0 &&
    x < row.length &&
    row[x] === "#" &&
    above[x] === "." &&
    mat[x] !== "a" &&
    mat[x] !== "b"
  );
}

function soilRuns(f: Frame, limit: number, world?: Frame, extraUp = 0) {
  const runs: [number, number, number][] = [];
  const src = world ?? f;
  const dx = f.Origin.X - src.Origin.X;
  const dy = f.Origin.Y - src.Origin.Y;
  const wLen = f.Rows[0]?.length ?? 0;
  for (let y = -extraUp; y < limit; y++) {
    const sy = y + dy;
    const row = src.Rows[sy];
    const above = src.Rows[sy - 1];
    const mat = src.Materials[sy];
    if (!row || !above || !mat) {
      continue;
    }
    for (let x = 0; x < wLen;) {
      if (!isSoil(row, above, mat, x + dx)) {
        x++;
        continue;
      }
      const start = x;
      while (x < wLen && isSoil(row, above, mat, x + dx)) {
        x++;
      }
      runs.push([start * scale, (y + 1) * scale, (x - start) * scale]);
    }
  }
  return runs;
}

function topsoil(
  c: Paint,
  f: Frame,
  depth: DepthConfig,
  tone: DepthTone,
  world?: Frame,
) {
  const rows = depth.Lighting.SoilDepth;
  if (rows <= 0) {
    return;
  }
  const upper = Math.ceil(rows / 2);
  const lower = rows - upper;
  const runs = soilRuns(
    f,
    Math.min(f.Rows.length, depth.CavernLine - f.Origin.Y),
    world,
    world ? rows : 0,
  );
  if (!runs.length) {
    return;
  }
  c.fillStyle = tone.Soil + alphaHex(depth.Lighting.SoilTopAlpha);
  c.beginPath();
  for (const [rx, ry, rw] of runs) {
    c.rect(rx, ry, rw, upper * scale);
  }
  c.fill();
  if (lower > 0) {
    c.fillStyle = tone.Soil + alphaHex(depth.Lighting.SoilFadeAlpha);
    c.beginPath();
    for (const [rx, ry, rw] of runs) {
      c.rect(rx, ry + upper * scale, rw, lower * scale);
    }
    c.fill();
  }
}

function glints(c: Paint, f: Frame, tone: DepthTone) {
  c.fillStyle = tone.Mineral;
  for (const ore of f.Ore) {
    const x = Math.floor(ore.X) - f.Origin.X;
    const y = Math.floor(ore.Y) - f.Origin.Y;
    if (f.Rows[y]?.[x] !== "#") {
      continue;
    }
    const px = (ore.X - f.Origin.X) * scale;
    const py = (ore.Y - f.Origin.Y) * scale;
    for (const [dx, dy, s] of [
      [0, 0, 2],
      [-5, 3, 1.2],
      [4, -4, 1.2],
      [6, 4, 1],
    ]) {
      c.fillRect(px + dx - s / 2, py + dy - s * 1.5, s, s * 3);
      c.fillRect(px + dx - s * 1.5, py + dy - s / 2, s * 3, s);
    }
  }
}
