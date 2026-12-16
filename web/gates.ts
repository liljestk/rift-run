// Render reinforced extraction gates with physics tilt and damage feedback.
import { scale } from "./art";
import { light } from "./effects";
import type { Gate, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

function gateColor(ratio: number) {
  if (ratio > 0.65) {
    return { frame: "#67ffda", glow: "#49ffb2", fill: "#50ffe440" };
  }
  if (ratio > 0.3) {
    return { frame: "#ffd166", glow: "#ffae34", fill: "#ffbe4f38" };
  }
  return { frame: "#ff6b6b", glow: "#ff3b5c", fill: "#ff5a7238" };
}

function drawGate(c: Paint, g: Gate) {
  const x = g.X * scale;
  const y = g.Y * scale;
  const ratio = g.MaxHP > 0 ? Math.max(0, Math.min(1, g.HP / g.MaxHP)) : 1;
  const palette = gateColor(ratio);
  c.save();
  c.translate(x, y);
  c.rotate(g.Angle || 0);
  light(c, 0, 0, 80, palette.glow, 0.45 + 0.12 * ratio);
  c.fillStyle = palette.fill;
  c.fillRect(-16, -26, 32, 49);
  c.fillStyle = palette.frame;
  c.shadowColor = palette.glow;
  c.shadowBlur = 10;
  for (const dx of [-19, 15]) {
    c.fillRect(dx, -27, 4, 50);
  }
  c.fillRect(-19, 20, 38, 4);
  if (ratio < 0.75) {
    c.shadowBlur = 0;
    c.strokeStyle = "#162028";
    c.lineWidth = 1.5;
    c.beginPath();
    c.moveTo(-18, -10);
    c.lineTo(-14, -4);
    c.lineTo(-18, 2);
    if (ratio < 0.45) {
      c.moveTo(18, -14);
      c.lineTo(14, -6);
      c.lineTo(18, 3);
    }
    c.stroke();
  }
  if (ratio < 1) {
    c.shadowBlur = 0;
    c.fillStyle = "#081219cc";
    c.fillRect(-19, -32, 38, 4);
    c.fillStyle = palette.frame;
    c.fillRect(-18, -31, 36 * ratio, 2);
  }
  c.restore();
}

export function drawGates(c: Paint, gates: Gate[], eye: Point) {
  for (const g of gates) {
    if (Math.abs(g.X - eye.X - 80) < 95 && Math.abs(g.Y - eye.Y - 45) < 60) {
      drawGate(c, g);
    }
  }
}
