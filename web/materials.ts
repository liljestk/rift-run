import type { Frame, Point } from "./scene";
import { scale } from "./art";
import { light } from "./effects";
import { project, type Paint } from "./marker_icons";

const fills = [
  "",
  "#337ff7b3",
  "#98eaff",
  "#ff5925",
  "#92ffdb",
  "#ff4520",
  "#e6fdff99",
  "#afeeff",
];
const edge = [
  "",
  "#99f4ff",
  "#e8fcff",
  "#ffbe33",
  "#96ffe2",
  "#ffdc54",
  "#ffffff88",
  "#fff",
];

function material(
  c: Paint,
  s: NonNullable<Frame["Fluids"]>[number],
  now: number,
  surface: boolean,
) {
  const x = s.X * scale,
    y = s.Y * scale,
    len = s.Width * scale;
  const k = s.Kind;
  const flicker = Math.sin(now * 0.009 + x);
  c.fillStyle = fills[k];
  c.fillRect(x, y, len, scale);
  if (!surface && k !== 2) {
    return;
  }
  c.fillStyle = edge[k];
  c.fillRect(x, y, len, k === 5 ? 2 : 1);
  switch (k) {
    case 1:
      for (let i = 0; i < len - 5; i += 11) {
        c.fillRect(x + i, y + Math.sin(i + now * 0.004) * 1.5, 5, 1.4);
      }
      break;
    case 2:
      c.fillStyle = s.Life < 60 ? "#294969" : "#e6fbff";
      for (let i = 0; i < len; i += 8) {
        c.fillRect(x + i, y + 2, 3, 1);
        c.fillRect(x + i + 2, y + 3, 1, 2);
      }
      break;
    case 3:
    case 5:
      light(c, x + len / 2, y, Math.min(72, len + 19), "#ff6218", 0.55);
      for (let i = 0; i < len; i += 5) {
        const wave = Math.sin(now * 0.016 + i + x);
        const h = k === 5 ? 3 : 12;
        c.fillStyle = k === 5 ? "#ffab29" : "#ff6626";
        c.fillRect(
          x + i,
          y - h * (0.6 + wave * 0.4),
          4,
          h * (0.6 + wave * 0.4) + 1,
        );
        c.fillStyle = "#ffef82";
        c.fillRect(x + i, y - 1, 2, 3);
        c.fillRect(x + i + flicker * 2, y - h - 5 - wave * 5, 1.4, 1.4);
      }
      break;
    case 6:
      c.fillStyle = "#dcfaff86";
      c.fillRect(x + flicker * 2, y - 10 + (s.Life % 9), len, 4);
      break;
  }
}
export function materials(c: Paint, f: Frame, now: number) {
  const rows = new Set<number>();
  for (const s of f.Fluids ?? []) {
    material(c, s, now, !rows.has((s.Y - 1) * f.Size.X + s.X));
    for (let i = 0; i < s.Width; i++) {
      rows.add(s.Y * f.Size.X + s.X + i);
    }
  }
  for (const source of f.Sources ?? []) {
    const x = source.X * scale,
      y = source.Y * scale;
    c.save();
    c.translate(x, y);
    c.fillStyle = "#13273c";
    c.fillRect(-10, -10, 20, 22);
    c.fillStyle = source.Wait ? "#98a8b7" : edge[source.Kind];
    c.fillRect(-8, 7, 16, 3);
    c.fillRect(-8, -9, 16, 2);
    c.font = "bold 13px sans-serif";
    c.textAlign = "center";
    c.fillText(["", "≈", "❄", "▲", "»"][source.Kind], 0, 5);
    c.restore();
  }
}
type Layer = {
  x: number;
  y: number;
  eye: Point;
  kick: { x: number; y: number };
  sx: number;
  sy: number;
  w: number;
  h: number;
};
export function casePing(c: Paint, f: Frame, l: Layer) {
  const v = f.Case;
  if (
    !v ||
    v.State === "paid" ||
    v.State === "saving" ||
    v.State === "expired" ||
    v.Carrier === f.ID
  ) {
    return;
  }
  const pin = project(v.X, v.Y, l.eye, l.kick, l.sx, l.sy);
  const x = pin.x + l.x,
    y = pin.y + l.y;
  const left = Math.max(36, Math.min(l.w - 36, x));
  const top = Math.max(
    86,
    Math.min(l.h - 66, x < 36 || x > l.w - 36 ? l.h * 0.35 : y - 32),
  );
  c.save();
  c.translate(left, top);
  const color = v.Carrier ? "#ff95ac" : "#ffd263";
  c.fillStyle = "#112033";
  c.beginPath();
  c.roundRect(-15, -12, 30, 25, 6);
  c.fill();
  c.fillStyle = color;
  c.fillRect(-10, -5, 20, 13);
  c.fillRect(-5, -9, 10, 5);
  c.fillStyle = "#192838";
  c.fillRect(-3, -8, 6, 3);
  c.fillRect(-10, 0, 20, 2);
  c.fillStyle = "#fff";
  c.fillRect(-1, -1, 3, 4);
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
  light(c, 0, 0, 25, fills[k], 0.8);
  c.fillStyle = fills[k];
  c.beginPath();
  c.moveTo(-16, -3);
  c.lineTo(6, 0);
  c.lineTo(-16, 3);
  c.fill();
  c.fillStyle = edge[k];
  c.beginPath();
  c.arc(0, 0, 4, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "white";
  c.fillRect(-1, -2, 3, 2);
}
