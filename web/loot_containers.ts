// Grounded 1080p HD world container props and crisp overhead [F] prompt pills.
// Zero runtime imports so Node unit tests can import pure helpers directly.
import type { ContainerView } from "./catalog";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
type Layer = {
  eye: Point;
  kick: { x: number; y: number };
  sx: number;
  sy: number;
};

const DEFAULT_TILE_SCALE = 6;
export const CONTAINER_LOOT_RADIUS = 6.0;
const LABELS: Record<string, string> = {
  toolbox: "Toolbox",
  armory_case: "Armory Case",
  ore_seam: "Ore Seam",
  server_rack: "Server Rack",
  medical_pouch: "Medical Pouch",
  ammo_tin: "Ammo Tin",
  vault_safe: "Vault Safe",
  pilot_pack: "Pilot Pack",
};

export const containerLabel = (kind: string) => LABELS[kind] ?? "Container";

export function nearestContainer(
  f: Pick<Frame, "ID" | "Players" | "Containers">,
  maxDist = CONTAINER_LOOT_RADIUS,
): ContainerView | undefined {
  const me = f.Players[f.ID];
  if (!me || me.Status !== "live" || !f.Containers?.length) {
    return undefined;
  }
  let best: ContainerView | undefined;
  let bestDist = maxDist + 1e-9;
  for (const ct of f.Containers) {
    if (!ct.Items?.length) {
      continue;
    }
    const d = Math.hypot(ct.X - me.X, ct.Y - me.Y);
    if (d <= maxDist && d < bestDist) {
      best = ct;
      bestDist = d;
    }
  }
  return best;
}

const rect = (
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  fill: string,
) => {
  c.fillStyle = fill;
  c.fillRect(x, y, w, h);
};

function shadow(c: Paint, rx: number) {
  c.fillStyle = "rgba(4, 10, 16, 0.52)";
  c.beginPath();
  c.ellipse(0, 3.2, rx, 2.2, 0, 0, Math.PI * 2);
  c.fill();
}

function drawToolbox(c: Paint) {
  shadow(c, 8.5);
  rect(c, -7.5, -5.5, 15, 8.5, "#4b161b");
  rect(c, -7, -5, 14, 7.5, "#c9383e");
  rect(c, -7, -1.2, 14, 1.2, "#8a2228");
  rect(c, -4.2, -2, 1.6, 2.4, "#d9e4ea");
  rect(c, 2.6, -2, 1.6, 2.4, "#d9e4ea");
  c.strokeStyle = "#b8c9d4";
  c.lineWidth = 1.4;
  c.beginPath();
  c.moveTo(-3.2, -5.2);
  c.lineTo(-3.2, -7.2);
  c.lineTo(3.2, -7.2);
  c.lineTo(3.2, -5.2);
  c.stroke();
}

function drawArmoryCase(c: Paint) {
  shadow(c, 10.5);
  c.fillStyle = "#1b241f";
  c.beginPath();
  c.roundRect(-9.5, -5.2, 19, 8.2, 1.5);
  c.fill();
  rect(c, -8.8, -4.5, 17.6, 6.8, "#4c5b43");
  rect(c, -8.8, -1.4, 17.6, 1.1, "#2b3529");
  rect(c, -6.8, -4.1, 1.8, 2.2, "#6e8061");
  rect(c, 5, -4.1, 1.8, 2.2, "#6e8061");
  rect(c, -3.6, -2, 1.6, 2.3, "#c9b984");
  rect(c, 2, -2, 1.6, 2.3, "#c9b984");
}

function drawOreSeam(c: Paint, now: number, seed: number) {
  shadow(c, 9);
  c.fillStyle = "#1a222b";
  c.beginPath();
  c.moveTo(-8.5, 3);
  c.lineTo(-6, -3.5);
  c.lineTo(-1, -5.8);
  c.lineTo(5.5, -3);
  c.lineTo(8.5, 3);
  c.closePath();
  c.fill();
  c.fillStyle = "#364452";
  c.beginPath();
  c.moveTo(-5.8, 2.6);
  c.lineTo(-4.2, -2.5);
  c.lineTo(-0.5, -4.2);
  c.lineTo(3.8, -1.6);
  c.lineTo(2.4, 2.6);
  c.closePath();
  c.fill();
  const glint = 0.55 + 0.45 * Math.sin(now * 0.006 + seed);
  const col = `rgba(125, 240, 255, ${glint.toFixed(2)})`;
  rect(c, -3.5, -2.2, 2.2, 1.6, col);
  rect(c, 1.4, -3.2, 2.4, 1.8, col);
  rect(c, -0.2, 0.1, 2.1, 1.4, col);
}

function drawServerRack(c: Paint, now: number, seed: number) {
  shadow(c, 7.5);
  rect(c, -6, -13, 12, 16, "#121c26");
  rect(c, -5.2, -12.2, 10.4, 14.4, "#253445");
  for (let row = 0; row < 4; row++) {
    const ry = -11 + row * 3.4;
    rect(c, -4.2, ry, 8.4, 2.2, "#0e1720");
    const on = Math.sin(now * 0.008 + seed + row * 1.9) > 0;
    const led = on ? (row % 2 === 0 ? "#5ef5c8" : "#5ccfff") : "#1c4a52";
    rect(c, -3.4, ry + 0.6, 1.3, 1, led);
    rect(c, -1.4, ry + 0.6, 0.9, 1, "#ffbf5e");
  }
}

function drawMedicalPouch(c: Paint) {
  shadow(c, 7.5);
  c.fillStyle = "#b9c4cc";
  c.beginPath();
  c.roundRect(-6.5, -4.8, 13, 7.8, 1.6);
  c.fill();
  rect(c, -5.8, -4.1, 11.6, 6.4, "#f2f6f8");
  rect(c, -1.1, -3.2, 2.2, 4.6, "#d93246");
  rect(c, -2.3, -2, 4.6, 2.2, "#d93246");
  rect(c, -2.8, -5.8, 5.6, 1.1, "#485662");
}

function drawAmmoTin(c: Paint) {
  shadow(c, 8);
  rect(c, -7, -4.6, 14, 7.6, "#24301f");
  rect(c, -6.3, -3.9, 12.6, 6.2, "#526341");
  rect(c, -6.3, -1.6, 12.6, 1.5, "#e2c35a");
  rect(c, -5.2, -5.5, 10.4, 1.1, "#8a9978");
}

function drawVaultSafe(c: Paint, locked: boolean, now: number) {
  shadow(c, 9.5);
  c.fillStyle = "#263038";
  c.beginPath();
  c.roundRect(-8.5, -10.5, 17, 13.5, 1.5);
  c.fill();
  rect(c, -7.4, -9.4, 14.8, 11.3, "#526270");
  rect(c, -6.2, -8.2, 12.4, 8.9, "#2f3a44");
  c.strokeStyle = "#b7c9d6";
  c.lineWidth = 1.3;
  c.beginPath();
  c.arc(0, -3.8, 2.7, 0, Math.PI * 2);
  c.stroke();
  const pulse = 0.6 + 0.4 * Math.sin(now * 0.01);
  c.fillStyle = locked ? `rgba(255,72,110,${pulse.toFixed(2)})` : "#5effb8";
  c.beginPath();
  c.arc(4.2, -7, 1.5, 0, Math.PI * 2);
  c.fill();
}

function drawPilotPack(c: Paint, corpse: boolean, now: number) {
  shadow(c, 8);
  c.fillStyle = "#2b323b";
  c.beginPath();
  c.roundRect(-6.5, -7.2, 13, 10.2, 2.6);
  c.fill();
  rect(c, -5.2, -5.8, 10.4, 7.6, "#5c6d7a");
  rect(c, -4.6, -1.6, 9.2, 2.6, "#3a4652");
  rect(c, -4.8, -5.6, 1.5, 3.6, "#e8a848");
  rect(c, 3.3, -5.6, 1.5, 3.6, "#e8a848");
  if (corpse) {
    const pulse = 0.35 + 0.45 * Math.sin(now * 0.008);
    c.strokeStyle = `rgba(255, 210, 99, ${pulse.toFixed(2)})`;
    c.lineWidth = 1.3;
    c.beginPath();
    c.arc(0, -2.5, 9 + pulse * 3, 0, Math.PI * 2);
    c.stroke();
  }
}

function paintProp(c: Paint, ct: ContainerView, now: number) {
  const draw: Record<string, () => void> = {
    toolbox: () => drawToolbox(c),
    armory_case: () => drawArmoryCase(c),
    ore_seam: () => drawOreSeam(c, now, ct.ID),
    server_rack: () => drawServerRack(c, now, ct.ID),
    medical_pouch: () => drawMedicalPouch(c),
    ammo_tin: () => drawAmmoTin(c),
    vault_safe: () => drawVaultSafe(c, ct.Locked, now),
  };
  (draw[ct.Kind] ?? (() => drawPilotPack(c, ct.Corpse, now)))();
}

export function drawContainers(
  c: Paint,
  f: Frame,
  _eye: Point,
  now: number,
  tileScale = DEFAULT_TILE_SCALE,
) {
  if (!f.Containers?.length) {
    return;
  }
  const active = nearestContainer(f, CONTAINER_LOOT_RADIUS);
  for (const ct of f.Containers) {
    if (!ct.Items?.length) {
      continue;
    }
    c.save();
    c.translate(ct.X * tileScale, ct.Y * tileScale);
    if (active?.ID === ct.ID) {
      c.strokeStyle = ct.Locked ? "#ff5e82bb" : "#7cf5ffaa";
      c.lineWidth = 1.2;
      c.beginPath();
      c.ellipse(0, 2.2, 11.5, 3.6, 0, 0, Math.PI * 2);
      c.stroke();
    }
    paintProp(c, ct, now);
    c.restore();
  }
}

export function containerPromptSpec(ct: ContainerView, touch: boolean) {
  if (touch) {
    return undefined;
  }
  const text = ct.Locked ? "Locked · Keycard" : containerLabel(ct.Kind);
  const accent = ct.Locked ? "#ff5e82" : ct.Corpse ? "#ffd263" : "#78f2ff";
  return { key: "F", text, accent };
}

export function drawContainersOverlay(
  c: Paint,
  f: Frame,
  layer: Layer,
  _now: number,
  tileScale = DEFAULT_TILE_SCALE,
) {
  const ct = nearestContainer(f, CONTAINER_LOOT_RADIUS);
  const touch =
    typeof document !== "undefined" &&
    document.body.classList.contains("touch");
  const prompt = ct ? containerPromptSpec(ct, touch) : undefined;
  if (!ct || !prompt) {
    return;
  }
  const x = ((ct.X - layer.eye.X) * tileScale - layer.kick.x) * layer.sx;
  const y =
    ((ct.Y - layer.eye.Y) * tileScale + layer.kick.y) * layer.sy -
    20 * layer.sy;
  c.save();
  c.font = '700 11px "Space Grotesk", sans-serif';
  const totalW = 42 + Math.ceil(c.measureText(prompt.text).width);
  const [left, top] = [Math.round(x - totalW / 2), Math.round(y - 11)];
  c.fillStyle = "rgba(7, 18, 26, 0.92)";
  c.beginPath();
  c.roundRect(left, top, totalW, 22, 4);
  c.fill();
  rect(c, left, top + 2, 2.5, 18, prompt.accent);
  c.fillStyle = "rgba(255,255,255,0.14)";
  c.strokeStyle = "rgba(220,235,242,0.45)";
  c.lineWidth = 1;
  c.beginPath();
  c.roundRect(left + 6, top + 3, 18, 16, 3);
  c.fill();
  c.stroke();
  c.font = '600 11px "IBM Plex Mono", monospace';
  c.fillStyle = "#fff";
  c.textAlign = "center";
  c.textBaseline = "middle";
  c.fillText(prompt.key, left + 15, top + 11.5);
  c.font = '700 11px "Space Grotesk", sans-serif';
  c.fillStyle = "#f2f7f8";
  c.textAlign = "left";
  c.fillText(prompt.text, left + 30, top + 11.5);
  c.restore();
}
