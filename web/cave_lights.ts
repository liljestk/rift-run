// Overlay darkness and flickering torches driven by content/caves.json via
// f.Depth. Runs before markers so critical HUD cues always stay legible.
import { scale } from "./art";
import { biomeAt } from "./biomes";
import { alphaHex, toneFor, type DepthLighting, type DepthTone } from "./depth";
import { radialSprite } from "./effects";
import { project } from "./marker_icons";
import type { Frame, Point } from "./scene";

let holeSprite: HTMLCanvasElement | undefined;
const torchSprites = new Map<string, HTMLCanvasElement>();

function darknessHole() {
  return (holeSprite ??= radialSprite([
    [0, "#000f"],
    [0.2, "#000f"],
    [1, "#0000"],
  ]));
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

type Paint = CanvasRenderingContext2D;
type Kick = { x: number; y: number };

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

function lights(f: Frame, light: DepthLighting) {
  const out: [Point, number][] = [];
  for (const [id, p] of Object.entries(f.Players)) {
    if (p.Status === "live") {
      let range = light.PilotLight;
      if (id === f.ID) {
        if (f.Pack?.Headlamp) {
          range *= 1.45;
        }
        if (f.Pack?.LowLightOptic) {
          range *= 1.2;
        }
      }
      out.push([p, range]);
    }
  }
  for (const t of f.Torches ?? []) {
    out.push([t, light.TorchLight]);
  }
  for (const fl of f.Flares ?? []) {
    if (fl.Ticks > 0) {
      out.push([fl, 14]);
    }
  }
  for (const core of f.Cores) {
    out.push([core, light.CoreLight]);
  }
  return out;
}

export function caveLights(c: Paint, f: Frame, view: OverlayView, now: number) {
  const depth = f.Depth;
  if (!depth) {
    return;
  }
  const tone = toneFor(depth, biomeAt(f));
  if (!tone) {
    return;
  }
  const { eye, kick, sx, sy } = view;
  const light = depth.Lighting;
  const centerY = eye.Y + (view.h / 2 - view.y) / (sy * scale);
  const ratio = Math.min(
    1,
    Math.max(0, (centerY - depth.CavernLine) / Math.max(1, light.DarkRows)),
  );
  if (ratio > 0) {
    c.save();
    c.fillStyle = tone.Dark + alphaHex(light.MaxDarkness * ratio);
    c.fillRect(-view.x, -view.y, view.w, view.h);
    c.globalCompositeOperation = "destination-out";
    const hole = darknessHole();
    for (const [at, tiles] of lights(f, light)) {
      const pt = project(at.X, at.Y, eye, kick, sx, sy, scale);
      const r = tiles * scale * sx;
      if (r <= 0) {
        continue;
      }
      c.drawImage(hole, pt.x - r, pt.y - r, 2 * r, 2 * r);
    }
    c.restore();
  }
  for (const t of f.Torches ?? []) {
    const pt = project(t.X, t.Y, eye, kick, sx, sy, scale);
    torch(c, pt, t.X, tone, light, sx, now);
  }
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
  const r = light.TorchLight * scale * sx * 0.6 * flicker;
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
