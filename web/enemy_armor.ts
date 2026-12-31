// Reuse local-space plate outlines at every zoom level.
import type { LegPose, Vec2 } from "./pilot_ik";
import { radialSprite } from "./effects";
export type Paint = CanvasRenderingContext2D;
const shapes = new Map<string, Path2D>();
export const ink = "#090f1c";
export const steel = "#536a80";
export const edge = "#c5e1ec";
export const dark = "#233044";

export function plate(c: Paint, shape: string, color: string, outline = 0) {
  let path = shapes.get(shape);
  if (!path) {
    path = new Path2D(shape);
    shapes.set(shape, path);
  }
  c.fillStyle = color;
  c.fill(path);
  if (outline) {
    c.strokeStyle = ink;
    c.lineJoin = "round";
    c.lineWidth = outline;
    c.stroke(path);
  }
}

// Lens glows are prebaked per color. The cache resets past lensLimit colors, so it stays bounded.
const lensLimit = 16;
const lenses = new Map<string, HTMLCanvasElement>();

export function lens(c: Paint, x: number, y: number, r: number, color: string) {
  let sprite = lenses.get(color);
  if (!sprite) {
    if (lenses.size >= lensLimit) {
      lenses.clear();
    }
    sprite = radialSprite([
      [0, "#fffaff"],
      [0.21, "#fff5dc"],
      [0.34, color],
      [0.36, color + "99"],
      [1, color + "00"],
    ]);
    lenses.set(color, sprite);
  }
  c.drawImage(sprite, x - 3 * r, y - 3 * r, 6 * r, 6 * r);
}

function piston(c: Paint, a: Vec2, b: Vec2, w: number, front: boolean) {
  c.save();
  c.translate(a.x, a.y);
  c.rotate(Math.atan2(b.y - a.y, b.x - a.x));
  c.scale(Math.hypot(b.x - a.x, b.y - a.y) / 7, w);
  plate(c, "M0 -1.5H4L5 -.95H7V.95H5L4 1.6H0Z", front ? steel : dark, 0.8);
  plate(c, "M0 -.9H4L3.4 -.15H0Z M4.7 -.55H7V.15H4.7Z", front ? edge : steel);
  plate(c, "M0 .6H4L3.5 1.2H0Z", dark);
  c.restore();
}

export function leg(
  c: Paint,
  l: LegPose,
  front: boolean,
  accent: string,
  w = 1,
) {
  piston(c, l.hip, l.knee, w, front);
  piston(c, l.knee, l.foot, w * 0.82, front);
  c.save();
  c.translate(l.knee.x, l.knee.y);
  c.scale(w, w);
  plate(c, "M-1.6 -1L0 -2L1.8 -1V1L0 2L-1.6 1Z", front ? steel : dark, 0.7);
  plate(c, "M-.8 -.7H.9V.6H-.8Z", front ? accent : steel);
  c.restore();
  c.save();
  c.translate(l.foot.x, l.foot.y);
  c.rotate(l.footAngle);
  c.scale(w, 1);
  plate(c, "M-2 1.4V-1L-.8 -1.8H1L3 .2V1.4Z", ink);
  plate(c, "M-1.4 .45V-.7L0 -1.2L2.3 .45Z", front ? steel : dark);
  plate(c, "M.1 -1L1 -.9L2.4 .25H1Z", front ? edge : steel);
  c.restore();
}

export function shadow(c: Paint, l: LegPose) {
  c.fillStyle = "#05081790";
  c.beginPath();
  c.ellipse(l.foot.x, l.foot.y + 1.4, 4, 0.72, 0, 0, Math.PI * 2);
  c.fill();
}
