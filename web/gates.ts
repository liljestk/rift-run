// Render weathered concrete extraction bunkers and reinforced gates with physics tilt and damage feedback.
import { scale } from "./art";
import { ratio as fraction, viewHalfH, viewHalfW } from "./constants";
import { light } from "./effects";
import { drawFinalBeacon, drawSealedShutter, drawSealTag } from "./gate_surge";
import type { Gate, Point, SurgeView } from "./scene";

type Paint = CanvasRenderingContext2D;

// Cull margins in tiles beyond the snapshot half extents, wide enough for a tilted gate frame.
const cullX = 15;
const cullY = 15;
const healthy = { frame: "#67ffda", glow: "#49ffb2", fill: "#50ffe440" };
const worn = { frame: "#ffd166", glow: "#ffae34", fill: "#ffbe4f38" };
const failing = { frame: "#ff6b6b", glow: "#ff3b5c", fill: "#ff5a7238" };
const sealedPal = { frame: "#ff4f6d", glow: "#ff2d52", fill: "#28141be6" };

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

function drawChevrons(c: Paint, x: number, y: number, w: number, h: number) {
  c.save();
  c.beginPath();
  c.rect(x, y, w, h);
  c.clip();
  c.fillStyle = "#d9a226";
  c.fillRect(x, y, w, h);
  c.fillStyle = "#141d24";
  for (let dx = -h; dx < w + h; dx += 7) {
    c.beginPath();
    c.moveTo(x + dx, y + h);
    c.lineTo(x + dx + 3.4, y + h);
    c.lineTo(x + dx + 3.4 + h * 0.7, y);
    c.lineTo(x + dx + h * 0.7, y);
    c.closePath();
    c.fill();
  }
  c.restore();
}

function drawButtress(c: Paint, dir: number, accent: string) {
  c.save();
  c.scale(dir, 1);
  // Poured concrete flanking buttress + vertical formwork seams
  c.fillStyle = "#4d5e69";
  c.fillRect(21, -26, 21, 49);
  c.fillStyle = "#31414c";
  c.fillRect(23, -24, 17, 45);
  c.fillStyle = "#798c96";
  c.fillRect(21, -26, 21, 2.2);
  // Armored louver grille & hydraulic door strut
  for (let y = -18; y < -2; y += 4) {
    c.fillStyle = "#0e1923";
    c.fillRect(26, y, 11, 2);
  }
  c.strokeStyle = "#8ea3ad";
  c.lineWidth = 2.4;
  c.beginPath();
  c.moveTo(22, -16);
  c.lineTo(17, -6);
  c.stroke();
  drawChevrons(c, 22, 14, 19, 6);
  // Overhead floodlight housing & beam cone
  c.fillStyle = "#18242e";
  c.fillRect(21, -33, 10, 4.5);
  c.fillStyle = accent;
  c.fillRect(22, -30.5, 8, 2.2);
  light(c, 26, -24, 22, accent, 0.25);
  c.restore();
}

function drawBlastDoors(c: Paint, accent: string, id: number) {
  c.fillStyle = "#0b151e";
  c.fillRect(-17, -26, 34, 49);
  for (const x of [-15, 1]) {
    c.fillStyle = "#31424f";
    c.fillRect(x, -23, 14, 44);
    c.fillStyle = "#5b6f7c";
    c.fillRect(x, -23, 14, 2);
    c.fillStyle = "#1c2832";
    c.fillRect(x + 2, -14, 10, 14);
    c.fillStyle = accent;
    c.fillRect(x + 3, -18, 8, 2.2);
  }
  // Stenciled bunker designation plate
  c.fillStyle = "#142029";
  c.fillRect(-13, -34, 26, 8);
  c.fillStyle = "#d6fff5";
  c.textAlign = "center";
  c.font = "bold 8px monospace";
  c.fillText("B" + String(id).padStart(2, "0"), 0, -27.5);
}

// Weathered poured-concrete extraction bunker painted behind the working blast door.
function bunker(c: Paint, accent: string, id: number) {
  // Grounded concrete apron, rubble base footings & ambient shadow
  c.fillStyle = "rgba(7, 13, 19, 0.58)";
  c.beginPath();
  c.ellipse(0, 26, 58, 5, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#26333d";
  c.fillRect(-55, 21, 110, 5);
  c.fillStyle = "#485863";
  c.fillRect(-52, 19, 14, 4);
  c.fillRect(38, 19, 14, 4);
  // Sloped monolithic poured-concrete bunker shell
  c.fillStyle = "#17232d";
  c.beginPath();
  c.moveTo(-54, 24);
  c.lineTo(-45, -26);
  c.lineTo(-32, -39);
  c.lineTo(32, -39);
  c.lineTo(45, -26);
  c.lineTo(54, 24);
  c.closePath();
  c.fill();
  c.fillStyle = "#3c4d58";
  c.beginPath();
  c.moveTo(-48, 22);
  c.lineTo(-41, -24);
  c.lineTo(-29, -35);
  c.lineTo(29, -35);
  c.lineTo(41, -24);
  c.lineTo(48, 22);
  c.closePath();
  c.fill();
  // Overhanging concrete roof slab & formwork bevel
  c.fillStyle = "#9ab0b9";
  c.fillRect(-31, -39, 62, 3.2);
  c.fillStyle = "#212f3a";
  c.fillRect(-29, -35.8, 58, 2.4);
  for (const dir of [-1, 1]) {
    drawButtress(c, dir, accent);
  }
  drawBlastDoors(c, accent, id);
}

function drawDamage(c: Paint, ratio: number, frameColor: string) {
  if (ratio < 0.75) {
    c.strokeStyle = "#111a22";
    c.lineWidth = 1.6;
    c.beginPath();
    c.moveTo(-19, -11);
    c.lineTo(-14, -4);
    c.lineTo(-19, 3);
    if (ratio < 0.45) {
      c.moveTo(19, -15);
      c.lineTo(14, -6);
      c.lineTo(19, 4);
    }
    c.stroke();
  }
  if (ratio < 1) {
    c.fillStyle = "#081219d6";
    c.fillRect(-19, -33, 38, 4.2);
    c.fillStyle = frameColor;
    c.fillRect(-18, -32, 36 * ratio, 2.2);
  }
}

function drawGate(
  c: Paint,
  g: Gate,
  real: boolean,
  isFinal: boolean,
  now: number,
) {
  const x = g.X * scale;
  const y = g.Y * scale;
  const ratio = gateHealth(g);
  const sealing = !g.Sealed && (g.SealSec ?? 0) > 0;
  const palette = g.Sealed ? sealedPal : sealing ? worn : gatePalette(ratio);
  c.save();
  c.translate(x, y);
  c.rotate(g.Angle || 0);
  if (isFinal && !g.Sealed) {
    drawFinalBeacon(c, now);
  }
  if (real && !g.Kind) {
    bunker(c, palette.frame, g.ID);
  } else {
    c.fillStyle = "rgba(7, 13, 19, 0.5)";
    c.beginPath();
    c.ellipse(0, 24, 25, 3.6, 0, 0, Math.PI * 2);
    c.fill();
  }
  light(
    c,
    0,
    0,
    g.Sealed ? 48 : 76,
    palette.glow,
    g.Sealed ? 0.25 : 0.4 + 0.12 * ratio,
  );
  if (g.Sealed) {
    drawSealedShutter(c);
  } else {
    c.fillStyle = palette.fill;
    c.fillRect(-16, -25, 32, 47);
  }
  // Beveled steel doorframe jambs, top header & grounded sill
  c.fillStyle = "#18242e";
  c.fillRect(-20, -28, 40, 4);
  c.fillRect(-20, 20, 40, 5);
  for (const dx of [-20, 15]) {
    c.fillStyle = "#293844";
    c.fillRect(dx, -26, 5, 48);
    c.fillStyle = palette.frame;
    c.fillRect(dx + 1.4, -24, 2.2, 43);
  }
  c.fillStyle = palette.frame;
  c.fillRect(-16, -27, 32, 2);
  c.fillRect(-18, 21.2, 36, 2);
  if (sealing) {
    drawSealTag(c, g.SealSec!);
  }
  drawDamage(c, ratio, palette.frame);
  c.restore();
}

export function drawGates(
  c: Paint,
  gates: Gate[],
  eye: Point,
  real: boolean,
  surge?: SurgeView,
  now = 0,
) {
  const finals = new Set(surge?.Phase === 3 ? (surge.Final ?? []) : []);
  for (const g of gates) {
    if (gateNearView(g, eye)) {
      drawGate(c, g, real, finals.has(g.ID), now);
    }
  }
}
