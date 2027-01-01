// Grounded mineral cluster and rock-fissure renderers, plus WP6 ore-hook registration.
import { scale } from "./art";
import { light } from "./effects";
import { registerOreDraw } from "./rc_hooks";
import type { Point } from "./scene";

type Paint = CanvasRenderingContext2D;

export function drawBuriedVein(
  c: Paint,
  x: number,
  y: number,
  color: string,
  now: number,
) {
  const pulse = 0.24 + 0.22 * Math.sin(now * 0.005 + x);
  light(c, x, y, 16, color, pulse);
  c.strokeStyle = "#0a1218";
  c.lineWidth = 2;
  c.beginPath();
  c.moveTo(x - 7, y - 3);
  c.lineTo(x - 1, y - 0.5);
  c.lineTo(x + 7, y - 2.5);
  c.moveTo(x - 1, y - 0.5);
  c.lineTo(x - 3, y + 5.5);
  c.moveTo(x + 1.5, y - 1);
  c.lineTo(x + 4.5, y + 4.5);
  c.stroke();
  c.fillStyle = color;
  c.globalAlpha = 0.55 + pulse;
  c.beginPath();
  c.moveTo(x - 3.2, y - 0.5);
  c.lineTo(x + 0.4, y - 2.6);
  c.lineTo(x + 3.4, y + 0.2);
  c.lineTo(x - 0.4, y + 2.2);
  c.closePath();
  c.fill();
  c.globalAlpha = 1;
}

function drawSpire(c: Paint, dx: number, tipY: number, rot: number) {
  c.save();
  c.translate(dx, 3.2);
  c.rotate(rot);
  c.fillStyle = "#9c400b";
  c.beginPath();
  c.moveTo(-2.6, 0);
  c.lineTo(0, tipY);
  c.lineTo(2.8, 0);
  c.closePath();
  c.fill();
  c.fillStyle = "#f29a22";
  c.beginPath();
  c.moveTo(-2.2, 0);
  c.lineTo(0, tipY);
  c.lineTo(0.8, 0);
  c.closePath();
  c.fill();
  c.fillStyle = "#fff5b8";
  c.beginPath();
  c.moveTo(-0.8, -1.2);
  c.lineTo(0, tipY + 0.6);
  c.lineTo(0.3, -1.2);
  c.closePath();
  c.fill();
  c.restore();
}

export function drawOreCluster(c: Paint, ore: Point, now: number) {
  const x = ore.X * scale;
  const y = ore.Y * scale;
  light(c, x, y - 1, 24, "#ffa024", 0.42 + 0.1 * Math.sin(now * 0.004 + x));
  c.save();
  c.translate(x, y);
  // Embedded dark host-rock matrix base
  c.fillStyle = "#18222a";
  c.beginPath();
  c.ellipse(0, 4.2, 6.8, 2.8, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#31404a";
  c.beginPath();
  c.ellipse(-1, 3.6, 5.2, 1.8, -0.08, 0, Math.PI * 2);
  c.fill();
  drawSpire(c, -3.6, -4.6, -0.34);
  drawSpire(c, 3.4, -5.2, 0.3);
  drawSpire(c, 0, -8.2, 0.06);
  c.restore();
}

registerOreDraw(drawOreCluster);
