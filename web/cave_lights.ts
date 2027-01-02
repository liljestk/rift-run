// Tile-blocked lightmap overlay (daylight, sunbeams, torches, flares, headlamp,
// lava and combat flashes) rendered over world actors before HUD cues.
import { scale } from "./art";
import { biomeAt } from "./biomes";
import { alphaHex, toneFor, type DepthLighting, type DepthTone } from "./depth";
import { radialSprite } from "./effects";
import {
  combineLight,
  createLightGrid,
  depthDarkness,
  sampleLight,
  solveLightGrid,
  type LightGrid,
} from "./light_grid";
import { collectLightInput, hexRGB } from "./light_sources";
import { project } from "./marker_icons";
import { reducedFlashes } from "./settings";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
type Kick = { x: number; y: number };
type Surface = {
  canvas: HTMLCanvasElement;
  ctx: CanvasRenderingContext2D;
  image: ImageData;
};

export type OverlayView = {
  eye: Point;
  kick: Kick;
  sx: number;
  sy: number;
  x: number;
  y: number;
  w: number;
  h: number;
};

export type LightSample = (worldX: number, worldY: number) => number;

const FULL_LIGHT: LightSample = () => 1;
const GLOW_ALPHA = 0.18;
const SHAFT_ALPHA = 0.14;
const grid = createLightGrid();
const torchSprites = new Map<string, HTMLCanvasElement>();
let shadowBuf: Surface | undefined;
let glowBuf: Surface | undefined;

function ensureSurface(
  cur: Surface | undefined,
  w: number,
  h: number,
): Surface {
  if (cur && cur.canvas.width === w && cur.canvas.height === h) {
    return cur;
  }
  const canvas = document.createElement("canvas");
  canvas.width = w;
  canvas.height = h;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw Error("Lighting canvas unavailable");
  }
  return { canvas, ctx, image: ctx.createImageData(w, h) };
}

function torchGlow(color: string, alpha: number) {
  const key = color + alphaHex(alpha);
  let sprite = torchSprites.get(key);
  if (!sprite) {
    if (torchSprites.size >= 16) {
      torchSprites.clear();
    }
    sprite = radialSprite([
      [0, key],
      [1, color + "00"],
    ]);
    torchSprites.set(key, sprite);
  }
  return sprite;
}

function fillLightBuffers(
  g: LightGrid,
  tone: DepthTone,
  maxDarkness: number,
  cavernLine: number,
  shadowData: Uint8ClampedArray,
  glowData: Uint8ClampedArray,
  glowScale: number,
) {
  const [dr, dg, db] = hexRGB(tone.Dark);
  const darkR = Math.round(dr * 255);
  const darkG = Math.round(dg * 255);
  const darkB = Math.round(db * 255);
  const shaftScale = (glowScale / GLOW_ALPHA) * SHAFT_ALPHA;
  const solidFloor = maxDarkness * 0.88;
  let anyDark = false;
  let anyGlow = false;
  for (let y = 0; y < g.h; y++) {
    const wy = g.originY + y;
    const deep = wy >= cavernLine;
    const rowDark = depthDarkness(wy, cavernLine, maxDarkness);
    const solidDark = Math.max(rowDark, solidFloor);
    const row = y * g.w;
    for (let x = 0; x < g.w; x++) {
      const i = row + x;
      const p = i * 4;
      const day = g.day[i];
      const art = Math.max(g.r[i], g.g[i], g.b[i]);
      const inv = 1 - combineLight(day, art);
      const tileDark = g.solid[i] ? solidDark : rowDark;
      const sa = Math.round(tileDark * Math.pow(inv, 1.4) * 255);
      shadowData[p] = darkR;
      shadowData[p + 1] = darkG;
      shadowData[p + 2] = darkB;
      shadowData[p + 3] = sa;
      anyDark = anyDark || sa > 0;
      const shaft = deep && !g.solid[i] && day > 0.12 ? day * shaftScale : 0;
      const artA =
        art > 0.04
          ? Math.min(1, art) * Math.max(0, 1 - day * 1.5) * glowScale
          : 0;
      const ga = Math.min(255, Math.round(Math.max(artA, shaft) * 255));
      glowData[p] = Math.min(
        255,
        Math.round(Math.min(1, g.r[i] + shaft * 3) * 255),
      );
      glowData[p + 1] = Math.min(
        255,
        Math.round(Math.min(1, g.g[i] + shaft * 3.5) * 255),
      );
      glowData[p + 2] = Math.min(
        255,
        Math.round(Math.min(1, g.b[i] + shaft * 4) * 255),
      );
      glowData[p + 3] = ga;
      anyGlow = anyGlow || ga > 0;
    }
  }
  return { anyDark, anyGlow };
}

export function canSeePilotLabel(
  f: Frame,
  id: string,
  p: Frame["Players"][string],
  lightAt: LightSample,
) {
  if (id === f.ID || p.Cores > 0 || f.Pact?.Members?.includes(id)) {
    return true;
  }
  return lightAt(p.X, p.Y) >= 0.12;
}

export function caveLights(
  c: Paint,
  f: Frame,
  view: OverlayView,
  now: number,
  aim: Point,
): LightSample {
  const depth = f.Depth;
  if (!depth || f.Compact || !f.Rows.length || !f.Rows[0]?.length) {
    return FULL_LIGHT;
  }
  const tone = toneFor(depth, biomeAt(f));
  if (!tone) {
    return FULL_LIGHT;
  }
  const reduced = reducedFlashes();
  const input = collectLightInput(f, tone, view.eye, aim, now, reduced);
  solveLightGrid(grid, input);
  shadowBuf = ensureSurface(shadowBuf, grid.w, grid.h);
  glowBuf = ensureSurface(glowBuf, grid.w, grid.h);
  const { anyDark, anyGlow } = fillLightBuffers(
    grid,
    tone,
    depth.Lighting.MaxDarkness,
    depth.CavernLine,
    shadowBuf.image.data,
    glowBuf.image.data,
    reduced ? GLOW_ALPHA * 0.55 : GLOW_ALPHA,
  );
  const pt = project(
    f.Origin.X,
    f.Origin.Y,
    view.eye,
    view.kick,
    view.sx,
    view.sy,
    scale,
  );
  const dw = grid.w * scale * view.sx;
  const dh = grid.h * scale * view.sy;
  if (anyDark || anyGlow) {
    c.save();
    c.imageSmoothingEnabled = true;
    if (anyDark) {
      shadowBuf.ctx.putImageData(shadowBuf.image, 0, 0);
      c.drawImage(shadowBuf.canvas, pt.x, pt.y, dw, dh);
    }
    if (anyGlow) {
      glowBuf.ctx.putImageData(glowBuf.image, 0, 0);
      c.globalCompositeOperation = "lighter";
      c.drawImage(glowBuf.canvas, pt.x, pt.y, dw, dh);
    }
    c.restore();
  }
  for (const t of f.Torches ?? []) {
    const pos = project(t.X, t.Y, view.eye, view.kick, view.sx, view.sy, scale);
    torch(c, pos, t.X, tone, depth.Lighting, view.sx, now);
  }
  return (wx, wy) => sampleLight(grid, wx, wy);
}

// The flicker phase follows the torch's world column, so camera pans and shake
// do not strobe it.
function torch(
  c: Paint,
  pt: { x: number; y: number },
  worldX: number,
  tone: DepthTone,
  light: DepthLighting,
  sx: number,
  now: number,
) {
  const wave = Math.sin(now * light.FlickerSpeed + worldX);
  const flicker = 1 - light.FlickerAmount + light.FlickerAmount * wave;
  const r = light.TorchLight * scale * sx * 0.45 * flicker;
  if (r <= 1) {
    return;
  }
  c.save();
  c.globalCompositeOperation = "lighter";
  c.drawImage(
    torchGlow(tone.Torch, light.TorchGlowAlpha),
    pt.x - r,
    pt.y - r,
    2 * r,
    2 * r,
  );
  c.restore();
  c.fillStyle = light.TorchStem;
  c.fillRect(pt.x - 1, pt.y, 2, 6 * sx);
  c.fillStyle = tone.Torch;
  c.beginPath();
  c.moveTo(pt.x - 2.5 * sx, pt.y);
  c.quadraticCurveTo(pt.x, pt.y - 9 * sx * flicker, pt.x + 2.5 * sx, pt.y);
  c.fill();
}
