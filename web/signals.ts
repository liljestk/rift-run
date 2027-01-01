// Crisp native-DPI #overlay rendering for Quick Alliance Signals and off-screen edge arrows.
import { scale } from "./art";
import { project, type Paint } from "./marker_icons";
import type { RCLayer, SignalPing } from "./rc_hooks";
import type { Frame } from "./scene";

type SignalStyle = { label: string; color: string; bg: string };

const signalStyles: Record<number, SignalStyle> = {
  1: { label: "FRIENDLY", color: "#6ef6ff", bg: "rgba(7, 28, 38, 0.9)" },
  2: { label: "DANGER", color: "#ff4f7b", bg: "rgba(38, 10, 20, 0.92)" },
  3: { label: "HELP", color: "#ffd166", bg: "rgba(38, 28, 9, 0.92)" },
  4: { label: "EXTRACT", color: "#7dffcb", bg: "rgba(8, 34, 27, 0.92)" },
};

function drawSignalGlyph(c: Paint, kind: number, color: string) {
  c.save();
  c.strokeStyle = color;
  c.fillStyle = color;
  c.lineWidth = 1.8;
  c.lineCap = "round";
  c.lineJoin = "round";
  if (kind === 1) {
    // Friendly: shield-chevron wave emblem.
    c.beginPath();
    c.moveTo(-4.5, -2.5);
    c.lineTo(0, -5);
    c.lineTo(4.5, -2.5);
    c.lineTo(3.5, 3);
    c.lineTo(0, 5);
    c.lineTo(-3.5, 3);
    c.closePath();
    c.stroke();
    c.beginPath();
    c.arc(0, 0, 1.4, 0, Math.PI * 2);
    c.fill();
  } else if (kind === 2) {
    // Danger: warning triangle + exclamation mark.
    c.beginPath();
    c.moveTo(0, -5.2);
    c.lineTo(5.2, 4.2);
    c.lineTo(-5.2, 4.2);
    c.closePath();
    c.stroke();
    c.fillRect(-0.8, -2.2, 1.6, 3.4);
    c.fillRect(-0.8, 2.1, 1.6, 1.4);
  } else if (kind === 3) {
    // Help: bold cross beacon.
    c.fillRect(-1.4, -4.8, 2.8, 9.6);
    c.fillRect(-4.8, -1.4, 9.6, 2.8);
  } else {
    // Extract: double upward exit chevrons + threshold line.
    c.beginPath();
    c.moveTo(-4.2, 0.6);
    c.lineTo(0, -3.6);
    c.lineTo(4.2, 0.6);
    c.moveTo(-3.2, 3.8);
    c.lineTo(0, 0.6);
    c.lineTo(3.2, 3.8);
    c.stroke();
  }
  c.restore();
}

function drawWorldPing(
  c: Paint,
  sig: SignalPing,
  x: number,
  y: number,
  alpha: number,
  now: number,
) {
  const st = signalStyles[sig.Kind] ?? signalStyles[1];
  const rx = Math.round(x);
  const ry = Math.round(y);
  const wave = ((now * 0.036 + sig.Kind * 9) % 22) + 8;
  c.save();
  c.globalAlpha = alpha;
  c.strokeStyle = st.color;
  c.lineWidth = 1.6;
  c.globalAlpha = alpha * Math.max(0, 1 - wave / 30);
  c.beginPath();
  c.arc(rx, ry + 14, wave, 0, Math.PI * 2);
  c.stroke();
  c.globalAlpha = alpha;
  c.font = '700 11px "Space Grotesk", sans-serif';
  const labelW = Math.ceil(c.measureText(st.label).width);
  const w = 24 + labelW + 10;
  const h = 22;
  const left = Math.round(rx - w / 2);
  const top = Math.round(ry - h / 2);
  c.fillStyle = st.bg;
  c.beginPath();
  c.roundRect(left, top, w, h, 5);
  c.fill();
  c.strokeStyle = st.color;
  c.lineWidth = 1.3;
  c.stroke();
  c.save();
  c.translate(left + 12, top + h / 2);
  drawSignalGlyph(c, sig.Kind, st.color);
  c.restore();
  c.fillStyle = "#f4fbff";
  c.textAlign = "left";
  c.textBaseline = "middle";
  c.fillText(st.label, left + 22, top + h / 2 + 0.5);
  if (sig.Name) {
    c.font = '600 10px "IBM Plex Mono", monospace';
    c.textAlign = "center";
    c.fillStyle = st.color;
    c.fillText(sig.Name, rx, top - 6);
  }
  c.restore();
}

export function drawSignalsWorld(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  const list = f.Signals;
  if (!list?.length) {
    return;
  }
  const fadeTicks = Math.max(1, f.Hz * 0.5);
  for (const sig of list) {
    const pt = project(
      sig.X,
      sig.Y - 4.6,
      layer.eye,
      layer.kick,
      layer.sx,
      layer.sy,
      scale,
    );
    if (
      pt.x < -36 ||
      pt.x > layer.w + 36 ||
      pt.y < -36 ||
      pt.y > layer.h + 36
    ) {
      continue;
    }
    const alpha = Math.min(1, sig.Ticks / fadeTicks);
    drawWorldPing(c, sig, pt.x, pt.y, alpha, now);
  }
}

function drawOffscreenSignal(
  c: Paint,
  sig: SignalPing,
  dx: number,
  dy: number,
  alpha: number,
  w: number,
  h: number,
  inset: number,
) {
  const st = signalStyles[sig.Kind] ?? signalStyles[1];
  const dist = Math.hypot(dx, dy) || 1;
  const ux = dx / dist;
  const uy = dy / dist;
  const usableW = Math.max(160, w - 2 * inset);
  const px = Math.round(inset + usableW * 0.5 + ux * usableW * 0.43);
  const py = Math.round(h * 0.5 + uy * h * 0.4);
  const angle = Math.atan2(dy, dx);
  c.save();
  c.globalAlpha = alpha;
  c.translate(px, py);
  c.save();
  c.rotate(angle);
  c.beginPath();
  c.moveTo(15, 0);
  c.lineTo(4, -6.5);
  c.lineTo(7, 0);
  c.lineTo(4, 6.5);
  c.closePath();
  c.strokeStyle = "rgba(8, 16, 24, 0.85)";
  c.lineWidth = 2.2;
  c.stroke();
  c.fillStyle = st.color;
  c.fill();
  c.restore();
  c.translate(Math.round(-ux * 11), Math.round(-uy * 11));
  c.fillStyle = st.bg;
  c.beginPath();
  c.arc(0, 0, 9.5, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = st.color;
  c.lineWidth = 1.4;
  c.stroke();
  drawSignalGlyph(c, sig.Kind, st.color);
  c.font = '700 10px "Space Grotesk", sans-serif';
  c.textAlign = "center";
  c.textBaseline = "top";
  c.lineWidth = 2.6;
  c.strokeStyle = "rgba(7, 16, 24, 0.9)";
  c.strokeText(st.label, 0, 12);
  c.fillStyle = st.color;
  c.fillText(st.label, 0, 12);
  c.restore();
}

export function drawSignalsHud(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  touch: boolean,
) {
  const list = f.Signals;
  if (!list?.length) {
    return;
  }
  const me = f.Players[f.ID];
  const inset = touch && h < 390 ? 105 : 0;
  const fadeTicks = Math.max(1, f.Hz * 0.5);
  for (const sig of list) {
    const dx = sig.X - me.X;
    const dy = sig.Y - me.Y;
    if (Math.abs(dx) <= 64 && Math.abs(dy) <= 36) {
      continue;
    }
    const alpha = Math.min(1, sig.Ticks / fadeTicks);
    drawOffscreenSignal(c, sig, dx, dy, alpha, w, h, inset);
  }
}
