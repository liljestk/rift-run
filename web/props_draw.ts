// Grounded realistic 2.5D military and industrial world props with contact shadows.
import { light } from "./effects";
import { drawWeaponSilhouette } from "./weapon_silhouettes";

export { drawBuriedVein, drawOreCluster } from "./rc_wp6_props";

type Paint = CanvasRenderingContext2D;

const rimDark = "#0d161d";
const slateBody = "#2c3942";
const slateTop = "#586b77";
const oliveBody = "#36453c";
const oliveTop = "#5b6e61";
const specLight = "#a6b8c2";

function box(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  color: string,
) {
  c.fillStyle = color;
  c.fillRect(x, y, w, h);
}

function shadow(c: Paint, x: number, y: number, rx: number, ry = 2.4) {
  c.fillStyle = "rgba(8, 15, 22, 0.56)";
  c.beginPath();
  c.ellipse(x, y + 6.2, rx, ry, 0, 0, Math.PI * 2);
  c.fill();
}

function bevel(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  fill: string,
  top: string,
) {
  box(c, x - 1, y - 1, w + 2, h + 2, rimDark);
  box(c, x, y, w, h, fill);
  box(c, x, y, w, Math.min(2, h), top);
}

export function drawWeaponCase(
  c: Paint,
  x: number,
  y: number,
  kind: string,
  accent: string,
  rare: boolean,
) {
  shadow(c, x, y, 15.5);
  bevel(c, x - 13, y - 10, 26, 5.5, "#222d2a", oliveTop);
  box(c, x - 11.5, y - 8.5, 23, 3.5, "#141d22");
  bevel(c, x - 14, y - 4.5, 28, 10.5, oliveBody, oliveTop);
  box(c, x - 12.2, y - 3.6, 24.4, 7.0, "#121a20");
  box(c, x - 14, y - 4.5, 3, 10.5, "#1c262d");
  box(c, x + 11, y - 4.5, 3, 10.5, "#1c262d");
  box(c, x - 8, y + 3.2, 3.2, 2.5, slateTop);
  box(c, x + 4.8, y + 3.2, 3.2, 2.5, slateTop);
  box(c, x - 3.2, y + 4.0, 6.4, 1.5, accent);
  c.save();
  c.translate(x, y - 0.8);
  drawWeaponSilhouette(c, kind, accent);
  c.restore();
  light(c, x, y + 1, rare ? 22 : 12, accent, rare ? 0.28 : 0.14);
}

function drawHelmet(c: Paint, x: number, y: number, accent: string) {
  c.fillStyle = rimDark;
  c.beginPath();
  c.arc(x, y - 1.5, 6.6, Math.PI, 0);
  c.lineTo(x + 6.6, y + 2.5);
  c.lineTo(x - 6.6, y + 2.5);
  c.closePath();
  c.fill();
  c.fillStyle = slateTop;
  c.beginPath();
  c.arc(x, y - 1.5, 5.5, Math.PI, 0);
  c.fill();
  box(c, x - 3.2, y - 6.2, 5.0, 1.2, specLight);
  box(c, x - 4.5, y - 1.6, 9.0, 2.8, "#111a22");
  box(c, x - 3.4, y - 1.0, 6.8, 1.3, accent);
}

function drawArmorPiece(
  c: Paint,
  x: number,
  y: number,
  slot: number,
  accent: string,
) {
  if (slot === 0) {
    drawHelmet(c, x, y, accent);
    return;
  }
  if (slot === 2) {
    for (const dx of [-4.4, 1.2]) {
      bevel(c, x + dx, y - 6.2, 3.6, 8.6, slateBody, specLight);
      box(c, x + dx + 0.4, y - 4.8, 2.8, 2.6, slateTop);
      box(c, x + dx + 0.5, y - 1.4, 2.6, 1.2, accent);
    }
    return;
  }
  bevel(c, x - 5.8, y - 6.4, 11.6, 8.8, oliveBody, oliveTop);
  box(c, x - 2.2, y - 7.4, 4.4, 1.8, rimDark);
  box(c, x - 4.5, y - 4.4, 9.0, 4.2, slateTop);
  box(c, x - 4.0, y - 4.4, 8.0, 0.9, specLight);
  box(c, x - 2.6, y - 2.8, 5.2, 1.5, accent);
}

export function drawArmorKit(
  c: Paint,
  x: number,
  y: number,
  slot: number,
  accent: string,
  rare: boolean,
) {
  shadow(c, x, y, 13);
  bevel(c, x - 11.5, y - 0.5, 23, 6.5, slateBody, slateTop);
  box(c, x - 11.5, y + 2.4, 23, 1.2, "#18222a");
  box(c, x - 9.5, y + 0.6, 1.6, 1.6, specLight);
  box(c, x + 7.9, y + 0.6, 1.6, 1.6, specLight);
  box(c, x - 3.5, y + 3.8, 7.0, 1.4, accent);
  drawArmorPiece(c, x, y - 2.4, slot, accent);
  light(c, x, y - 2, rare ? 22 : 12, accent, rare ? 0.28 : 0.14);
}

export function drawSupplyFootlocker(
  c: Paint,
  x: number,
  y: number,
  hasAmber: boolean,
  hasParts: boolean,
) {
  shadow(c, x, y, 13.8);
  bevel(c, x - 12.2, y - 8.4, 24.4, 4.0, "#243038", slateTop);
  if (hasParts) {
    box(c, x - 9.5, y - 7.0, 7.2, 3.0, "#2b6e5f");
    box(c, x - 8.4, y - 6.2, 4.8, 1.0, "#7cf2c6");
    box(c, x + 2.2, y - 7.2, 6.8, 3.0, "#8799a3");
  }
  if (hasAmber) {
    c.fillStyle = "#ea921c";
    c.beginPath();
    c.moveTo(x - 2.5, y - 4.2);
    c.lineTo(x + 0.4, y - 9.2);
    c.lineTo(x + 3.4, y - 4.2);
    c.closePath();
    c.fill();
    box(c, x - 0.3, y - 7.6, 1.2, 2.8, "#ffe58a");
  }
  bevel(c, x - 13, y - 4.6, 26, 10.6, slateBody, slateTop);
  box(c, x - 13, y - 1.2, 26, 1.4, "#18222a");
  box(c, x - 13, y - 4.6, 2.8, 10.6, "#18222a");
  box(c, x + 10.2, y - 4.6, 2.8, 10.6, "#18222a");
  box(c, x - 7.5, y - 2.4, 2.6, 3.8, specLight);
  box(c, x + 4.9, y - 2.4, 2.6, 3.8, specLight);
  box(c, x - 3.0, y + 1.8, 6.0, 1.6, "#d99d36");
  if (hasAmber) {
    light(c, x, y - 4, 15, "#ffae2b", 0.22);
  }
}

export function drawGadgetCase(
  c: Paint,
  x: number,
  y: number,
  gadgetId: number,
  now: number,
) {
  shadow(c, x, y, 11.5);
  const pulse = 0.5 + 0.5 * Math.sin(now * 0.01);
  if (gadgetId === 1) {
    bevel(c, x - 9, y - 4.5, 18, 10.5, "#cfd9df", "#ffffff");
    box(c, x - 1.4, y - 2.2, 2.8, 6.4, "#d93848");
    box(c, x - 3.2, y - 0.4, 6.4, 2.8, "#d93848");
    box(c, x + 4.5, y - 2.6, 2.6, 6.6, "#48f0c8");
    light(c, x + 5.5, y, 12, "#48f0c8", 0.22);
    return;
  }
  if (gadgetId === 2) {
    c.strokeStyle = slateTop;
    c.lineWidth = 1.8;
    c.beginPath();
    c.moveTo(x - 6, y + 5.8);
    c.lineTo(x, y - 1);
    c.lineTo(x + 6, y + 5.8);
    c.stroke();
    bevel(c, x - 6, y - 7.5, 12, 8.2, slateBody, specLight);
    c.fillStyle = "#5eeeff";
    c.globalAlpha = 0.55 + pulse * 0.45;
    c.beginPath();
    c.arc(x, y - 3.5, 2.4, 0, Math.PI * 2);
    c.fill();
    c.globalAlpha = 1;
    light(c, x, y - 3.5, 15, "#5eeeff", 0.28 + pulse * 0.14);
    return;
  }
  bevel(c, x - 9.5, y - 4.0, 19, 10.0, oliveBody, oliveTop);
  box(c, x - 8.5, y - 2.6, 17, 2.0, "#e0a52d");
  for (let dx = -7; dx <= 6; dx += 4.2) {
    box(c, x + dx, y - 2.6, 1.8, 2.0, "#161d22");
  }
  c.fillStyle = pulse > 0.45 ? "#ff3b6b" : "#5e1526";
  c.beginPath();
  c.arc(x + 4.8, y + 2.2, 1.8, 0, Math.PI * 2);
  c.fill();
  light(c, x + 4.8, y + 2.2, 12, "#ff3b6b", 0.2 + pulse * 0.25);
}

export function drawFieldPack(
  c: Paint,
  x: number,
  y: number,
  accent: string,
  rare: boolean,
) {
  shadow(c, x, y, 12);
  bevel(c, x - 11.2, y - 2.5, 3.6, 7.8, "#29352f", oliveTop);
  bevel(c, x + 7.6, y - 2.5, 3.6, 7.8, "#29352f", oliveTop);
  c.fillStyle = rimDark;
  c.beginPath();
  c.roundRect(x - 8.8, y - 7.4, 17.6, 13.6, 3.5);
  c.fill();
  c.fillStyle = oliveBody;
  c.beginPath();
  c.roundRect(x - 7.8, y - 6.4, 15.6, 11.6, 2.8);
  c.fill();
  box(c, x - 6.8, y - 6.2, 13.6, 3.6, oliveTop);
  box(c, x - 4.8, y - 6.4, 2.0, 11.6, "#192227");
  box(c, x + 2.8, y - 6.4, 2.0, 11.6, "#192227");
  box(c, x - 5.0, y - 1.2, 2.4, 1.6, specLight);
  box(c, x + 2.6, y - 1.2, 2.4, 1.6, specLight);
  box(c, x - 1.8, y - 1.5, 3.6, 2.8, accent);
  light(c, x, y - 1, rare ? 20 : 11, accent, rare ? 0.26 : 0.14);
}

export function drawCoreCanister(c: Paint, x: number, y: number, now: number) {
  const pulse = 0.72 + 0.24 * Math.sin(now * 0.006);
  shadow(c, x, y, 10.5);
  light(c, x, y - 3, 34, "#a624ff", 0.78 * pulse);
  bevel(c, x - 8.5, y + 1.8, 17, 4.2, slateBody, specLight);
  bevel(c, x - 8.0, y - 11.5, 16, 4.0, slateBody, specLight);
  c.strokeStyle = slateTop;
  c.lineWidth = 1.5;
  c.strokeRect(x - 4.2, y - 14.0, 8.4, 2.5);
  box(c, x - 6.2, y - 7.5, 12.4, 9.3, "#160e26");
  light(c, x, y - 2.8, 12, "#ff9eff", pulse);
  c.fillStyle = "#d96bff";
  c.beginPath();
  c.arc(x, y - 2.8, 3.7 + pulse * 0.5, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#fff0ff";
  c.beginPath();
  c.arc(x, y - 2.8, 1.9, 0, Math.PI * 2);
  c.fill();
  box(c, x - 4.2, y - 6.8, 1.2, 7.8, "rgba(255,255,255,0.45)");
  box(c, x - 6.8, y - 7.8, 1.8, 9.8, "#1c262e");
  box(c, x + 5.2, y - 7.8, 1.8, 9.8, "#1c262e");
}
