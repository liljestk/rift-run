// Render reinforced extraction gates with physics tilt and damage feedback.
import { scale } from "./art";
import { ratio as fraction, viewHalfH, viewHalfW } from "./constants";
import { light } from "./effects";
import type { Gate, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

// Cull margins in tiles beyond the snapshot half extents, wide enough for a tilted gate frame.
const cullX = 15;
const cullY = 15;
const healthy = { frame: "#67ffda", glow: "#49ffb2", fill: "#50ffe440" };
const worn = { frame: "#ffd166", glow: "#ffae34", fill: "#ffbe4f38" };
const failing = { frame: "#ff6b6b", glow: "#ff3b5c", fill: "#ff5a7238" };

// Remaining structure in [0, 1]. Gates without MaxHP read as intact.
export function gateHealth(g: Gate) {
  return fraction(g.HP, g.MaxHP, 1);
}

// Shared by the world gate and its overlay beacon so both change color together.
export function gatePalette(health: number) {
  if (health > 0.65) {
    return healthy;
  }
  if (health > 0.3) {
    return worn;
  }
  return failing;
}

// True when the gate lies near the snapshot window whose top-left tile is `eye`.
export function gateNearView(g: Gate, eye: Point) {
  return (
    Math.abs(g.X - eye.X - viewHalfW) < viewHalfW + cullX &&
    Math.abs(g.Y - eye.Y - viewHalfH) < viewHalfH + cullY
  );
}

// Painted behind the working door. Only the central frame is a physical gate.
function bunker(c: Paint, accent: string, id: number) {
  c.fillStyle = "#182430";
  c.beginPath();
  c.moveTo(-52, 24);
  c.lineTo(-43, -25);
  c.lineTo(-30, -37);
  c.lineTo(30, -37);
  c.lineTo(43, -25);
  c.lineTo(52, 24);
  c.closePath();
  c.fill();
  for (const dir of [-1, 1]) {
    c.save();
    c.scale(dir, 1);
    c.fillStyle = "#637985";
    c.fillRect(22, -24, 19, 47);
    c.fillStyle = "#344957";
    c.fillRect(23, -22, 16, 43);
    for (let y = -16; y < 0; y += 4) {
      c.fillStyle = "#0e1926";
      c.fillRect(26, y, 10, 2);
    }
    c.fillStyle = accent;
    c.fillRect(23, 5, 16, 3);
    c.fillRect(22, -30, 10, 3);
    c.restore();
  }
  c.fillStyle = "#aac2c9";
  c.fillRect(-28, -38, 56, 3);
  c.fillStyle = "#0c1720";
  c.fillRect(-16, -25, 32, 49);
  for (const x of [-14, 1]) {
    c.fillStyle = "#35485a";
    c.fillRect(x, -22, 13, 43);
    c.fillStyle = accent;
    c.fillRect(x + 2, -15, 9, 3);
  }
  c.fillStyle = "#d6fff5";
  c.textAlign = "center";
  c.font = "bold 8px monospace";
  c.fillText("B" + String(id).padStart(2, "0"), 0, -27);
}

function drawGate(c: Paint, g: Gate, real: boolean) {
  const x = g.X * scale;
  const y = g.Y * scale;
  const ratio = gateHealth(g);
  const palette = gatePalette(ratio);
  c.save();
  c.translate(x, y);
  c.rotate(g.Angle || 0);
  if (real && !g.Kind) {
    bunker(c, palette.frame, g.ID);
  }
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

export function drawGates(c: Paint, gates: Gate[], eye: Point, real: boolean) {
  for (const g of gates) {
    if (gateNearView(g, eye)) {
      drawGate(c, g, real);
    }
  }
}
