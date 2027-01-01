// Native-DPI vector icons, proximity keycaps and crisp labels for world markers.
import { scale } from "./art";
import type { Point } from "./scene";

export type Paint = CanvasRenderingContext2D;
export type CacheKind = "weapon" | "armor" | "amber" | "pack";
export type PointerKind = "exit" | "core" | "target";

export function project(
  worldX: number,
  worldY: number,
  eye: Point,
  kick: { x: number; y: number },
  scaleX: number,
  scaleY: number,
  tileScale = scale,
) {
  const cx = (worldX - eye.X) * tileScale;
  const cy = (worldY - eye.Y) * tileScale;
  return {
    x: (cx - kick.x) * scaleX,
    y: (cy + kick.y) * scaleY,
  };
}

function diamond(c: Paint, x: number, y: number, r: number) {
  c.beginPath();
  c.moveTo(x, y - r);
  c.lineTo(x + r, y);
  c.lineTo(x, y + r);
  c.lineTo(x - r, y);
  c.closePath();
}

export function drawCoreMarker(c: Paint, x: number, y: number, now: number) {
  const rx = Math.round(x);
  const ry = Math.round(y);
  const pulse = 1 + 0.12 * Math.sin(now * 0.006);
  const r = 13 * pulse;
  c.save();
  diamond(c, rx, ry, r);
  c.strokeStyle = "rgba(10, 14, 24, 0.8)";
  c.lineWidth = 3.2;
  c.stroke();
  c.strokeStyle = "#f1bcff";
  c.lineWidth = 1.6;
  c.stroke();
  diamond(c, rx, ry - r - 6, 3.5);
  c.fillStyle = "#f7d4ff";
  c.fill();
  c.restore();
}

function drawPipShape(
  c: Paint,
  x: number,
  y: number,
  kind: CacheKind,
  rare: boolean,
) {
  c.beginPath();
  if (kind === "amber") {
    diamond(c, x, y, 4.5);
    c.fill();
    return;
  }
  if (kind === "armor") {
    c.moveTo(x, y - 5);
    c.lineTo(x + 4.5, y - 3);
    c.lineTo(x + 3.5, y + 2);
    c.lineTo(x, y + 5);
    c.lineTo(x - 3.5, y + 2);
    c.lineTo(x - 4.5, y - 3);
    c.closePath();
    c.fill();
    return;
  }
  if (kind === "pack") {
    c.roundRect(x - 4.5, y - 3.5, 9, 7, 2);
    c.fill();
    return;
  }
  c.moveTo(x - 5, y + 2);
  c.lineTo(x, y - 3);
  c.lineTo(x + 5, y + 2);
  if (rare) {
    c.moveTo(x - 4, y + 5.5);
    c.lineTo(x, y + 1.5);
    c.lineTo(x + 4, y + 5.5);
  }
  c.stroke();
}

export function drawCachePip(
  c: Paint,
  x: number,
  y: number,
  kind: CacheKind,
  color: string,
  rare: boolean,
) {
  const rx = Math.round(x);
  const ry = Math.round(y);
  c.save();
  c.fillStyle = "rgba(7, 17, 24, 0.78)";
  c.beginPath();
  c.arc(rx, ry, rare ? 9 : 7.5, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = color;
  c.lineWidth = 1.4;
  c.globalAlpha = rare ? 0.9 : 0.65;
  c.stroke();
  c.globalAlpha = 1;
  c.fillStyle = color;
  c.strokeStyle = color;
  c.lineWidth = 1.8;
  c.lineCap = "round";
  c.lineJoin = "round";
  drawPipShape(c, rx, ry, kind, rare);
  c.restore();
}

export function drawKeyPrompt(
  c: Paint,
  x: number,
  y: number,
  key: string,
  text: string,
  accent: string,
) {
  c.save();
  c.font = '700 12px "Space Grotesk", sans-serif';
  const label = text.toUpperCase();
  const labelW = label ? Math.ceil(c.measureText(label).width) : 0;
  c.font = '600 11px "IBM Plex Mono", monospace';
  const keyW = Math.max(18, Math.ceil(c.measureText(key).width) + 8);
  const h = 22;
  const padL = 6;
  const gap = label ? 6 : 0;
  const totalW = padL + keyW + gap + labelW + (label ? 8 : 5);
  const left = Math.round(x - totalW / 2);
  const top = Math.round(y - h / 2);
  c.fillStyle = "rgba(7, 18, 26, 0.9)";
  c.beginPath();
  c.roundRect(left, top, totalW, h, 4);
  c.fill();
  c.fillStyle = accent;
  c.fillRect(left, top + 2, 2.5, h - 4);
  const kx = left + padL;
  c.fillStyle = "rgba(255, 255, 255, 0.12)";
  c.strokeStyle = "rgba(220, 235, 242, 0.45)";
  c.lineWidth = 1;
  c.beginPath();
  c.roundRect(kx, top + 3, keyW, 16, 3);
  c.fill();
  c.stroke();
  c.font = '600 11px "IBM Plex Mono", monospace';
  c.fillStyle = "#ffffff";
  c.textAlign = "center";
  c.textBaseline = "middle";
  c.fillText(key, kx + keyW / 2, top + h / 2 + 0.5);
  if (label) {
    c.font = '700 12px "Space Grotesk", sans-serif';
    c.fillStyle = "#f2f7f8";
    c.textAlign = "left";
    c.fillText(label, kx + keyW + gap, top + h / 2 + 0.5);
  }
  c.restore();
}

export function drawGateBeacon(
  c: Paint,
  x: number,
  y: number,
  color: string,
  prompt: boolean,
  key = "E",
) {
  const rx = Math.round(x);
  const ry = Math.round(y);
  c.save();
  c.lineCap = "round";
  c.lineJoin = "round";
  c.beginPath();
  c.moveTo(rx - 6, ry + 3);
  c.lineTo(rx, ry - 3);
  c.lineTo(rx + 6, ry + 3);
  c.moveTo(rx - 4, ry + 8);
  c.lineTo(rx, ry + 4);
  c.lineTo(rx + 4, ry + 8);
  c.strokeStyle = "rgba(8, 18, 25, 0.85)";
  c.lineWidth = 4;
  c.stroke();
  c.strokeStyle = color;
  c.lineWidth = 1.9;
  c.stroke();
  c.restore();
  if (prompt) {
    drawKeyPrompt(c, rx, ry - 18, key, "", color);
  }
}

function drawPointerGlyph(c: Paint, kind: PointerKind, color: string) {
  c.fillStyle = color;
  c.strokeStyle = color;
  c.lineWidth = 1.6;
  if (kind === "core") {
    diamond(c, 0, 0, 4.5);
    c.fill();
    return;
  }
  if (kind === "exit") {
    c.beginPath();
    c.moveTo(-4, 3);
    c.lineTo(-4, -3);
    c.lineTo(4, -3);
    c.lineTo(4, 3);
    c.stroke();
    return;
  }
  c.beginPath();
  c.arc(0, 0, 3.8, 0, Math.PI * 2);
  c.stroke();
  c.beginPath();
  c.arc(0, 0, 1.3, 0, Math.PI * 2);
  c.fill();
}

export function drawEdgePointer(
  c: Paint,
  me: Point,
  target: Point,
  color: string,
  kind: PointerKind,
  alpha: number,
  minDist: number,
  cssW: number,
  cssH: number,
) {
  const dx = target.X - me.X;
  const dy = target.Y - me.Y;
  const dist = Math.hypot(dx, dy);
  if (dist < minDist) {
    return;
  }
  const ux = dx / dist;
  const uy = dy / dist;
  const px = Math.round(cssW * 0.5 + ux * cssW * 0.42);
  const py = Math.round(cssH * 0.5 + uy * cssH * 0.39);
  const angle = Math.atan2(dy, dx);
  c.save();
  c.globalAlpha = alpha;
  c.translate(px, py);
  c.save();
  c.rotate(angle);
  c.beginPath();
  c.moveTo(13, 0);
  c.lineTo(2, -6.5);
  c.lineTo(5, 0);
  c.lineTo(2, 6.5);
  c.closePath();
  c.strokeStyle = "rgba(8, 16, 24, 0.85)";
  c.lineWidth = 2.4;
  c.stroke();
  c.fillStyle = color;
  c.fill();
  c.restore();
  c.translate(Math.round(-ux * 10), Math.round(-uy * 10));
  c.fillStyle = "rgba(8, 16, 24, 0.78)";
  c.beginPath();
  c.arc(0, 0, 7.5, 0, Math.PI * 2);
  c.fill();
  drawPointerGlyph(c, kind, color);
  c.restore();
}

export function drawCallsign(
  c: Paint,
  x: number,
  y: number,
  name: string,
  self: boolean,
) {
  const rx = Math.round(x);
  const ry = Math.round(y);
  c.save();
  c.font = '600 11px "IBM Plex Mono", monospace';
  c.textAlign = "center";
  c.textBaseline = "bottom";
  c.lineJoin = "round";
  c.lineWidth = 3.2;
  c.strokeStyle = "rgba(8, 16, 24, 0.9)";
  c.strokeText(name, rx, ry);
  c.fillStyle = self ? "#a6faff" : "#ffdbe6";
  c.fillText(name, rx, ry);
  c.restore();
}
