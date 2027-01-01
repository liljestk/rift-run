// Dynamic event world props, native-DPI beacons, off-screen edge arrows and HUD banner.
import { scale } from "./art";
import { light } from "./effects";
import { project, type Paint } from "./marker_icons";
import type { DynamicEventView, RCLayer } from "./rc_hooks";
import type { Frame, Point } from "./scene";

type EventStyle = { tag: string; color: string; bg: string };

const eventStyles: Record<string, EventStyle> = {
  supply_drop: { tag: "SUPPLY DROP", color: "#ffd36e", bg: "rgba(32,23,8,.9)" },
  exposed_vault: {
    tag: "EXPOSED VAULT",
    color: "#e2a2ff",
    bg: "rgba(26,12,38,.9)",
  },
  escaped_elite: {
    tag: "ESCAPED ELITE",
    color: "#ff4b78",
    bg: "rgba(38,10,22,.92)",
  },
};

function styleFor(kind: string): EventStyle {
  return eventStyles[kind] ?? eventStyles.supply_drop;
}

function drawEventGlyph(c: Paint, kind: string, color: string) {
  c.save();
  c.strokeStyle = color;
  c.fillStyle = color;
  c.lineWidth = 1.7;
  c.lineJoin = "round";
  if (kind === "supply_drop") {
    c.strokeRect(-4, -2, 8, 6.5);
    c.beginPath();
    c.moveTo(-4, -2);
    c.lineTo(0, -5.5);
    c.lineTo(4, -2);
    c.stroke();
  } else if (kind === "exposed_vault") {
    c.beginPath();
    c.moveTo(0, -5.5);
    c.lineTo(5, 0);
    c.lineTo(0, 5.5);
    c.lineTo(-5, 0);
    c.closePath();
    c.stroke();
    c.beginPath();
    c.arc(0, 0, 1.8, 0, Math.PI * 2);
    c.fill();
  } else {
    c.beginPath();
    c.arc(0, 0, 4.5, 0, Math.PI * 2);
    c.moveTo(-6, 0);
    c.lineTo(-2.5, 0);
    c.moveTo(2.5, 0);
    c.lineTo(6, 0);
    c.moveTo(0, -6);
    c.lineTo(0, -2.5);
    c.moveTo(0, 2.5);
    c.lineTo(0, 6);
    c.stroke();
  }
  c.restore();
}

export function drawEventsWorldFX(
  c: Paint,
  f: Frame,
  _eye: Point,
  now: number,
) {
  const list = f.Events;
  if (!list?.length) {
    return;
  }
  const pulse = 0.65 + 0.35 * Math.sin(now * 0.007);
  for (const ev of list) {
    if (ev.State !== "active") {
      continue;
    }
    const x = ev.X * scale;
    const y = ev.Y * scale;
    const st = styleFor(ev.Kind);
    light(c, x, y - 4, 48, st.color, 0.35 * pulse);
    if (ev.Kind === "supply_drop") {
      c.save();
      c.translate(x, y);
      c.fillStyle = "#192634";
      c.strokeStyle = "#081018";
      c.lineWidth = 2;
      c.beginPath();
      c.roundRect(-14, -10, 28, 12, 3);
      c.fill();
      c.stroke();
      c.fillStyle = st.color;
      c.fillRect(-10, -7, 20, 2.5);
      c.restore();
    }
  }
}

function drawBadge(
  c: Paint,
  kind: string,
  text: string,
  left: number,
  top: number,
  bw: number,
) {
  const st = styleFor(kind);
  c.fillStyle = st.bg;
  c.beginPath();
  c.roundRect(left, top, bw, 22, 5);
  c.fill();
  c.strokeStyle = st.color;
  c.lineWidth = 1.3;
  c.stroke();
  c.save();
  c.translate(left + 12, top + 11);
  drawEventGlyph(c, kind, st.color);
  c.restore();
  c.fillStyle = "#f4fbff";
  c.textAlign = "left";
  c.textBaseline = "middle";
  c.fillText(text, left + 22, top + 11.5);
}

export function drawEventsWorld(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  const list = f.Events;
  if (!list?.length) {
    return;
  }
  const pulse = 0.72 + 0.28 * Math.sin(now * 0.008);
  for (const ev of list) {
    if (ev.State !== "active") {
      continue;
    }
    const pt = project(
      ev.X,
      ev.Y - 6,
      layer.eye,
      layer.kick,
      layer.sx,
      layer.sy,
      scale,
    );
    if (
      pt.x < -60 ||
      pt.x > layer.w + 60 ||
      pt.y < -60 ||
      pt.y > layer.h + 60
    ) {
      continue;
    }
    const st = styleFor(ev.Kind);
    const rx = Math.round(pt.x);
    const ry = Math.round(pt.y);
    c.save();
    c.strokeStyle = st.color;
    c.globalAlpha = 0.4 * pulse;
    c.setLineDash([4, 4]);
    c.lineWidth = 1.6;
    c.beginPath();
    c.moveTo(rx, ry + 12);
    c.lineTo(rx, Math.max(0, ry - 72));
    c.stroke();
    c.setLineDash([]);
    c.globalAlpha = 1;
    c.font = '700 11px "Space Grotesk", sans-serif';
    const bw = 34 + Math.ceil(c.measureText(st.tag).width);
    drawBadge(
      c,
      ev.Kind,
      st.tag,
      Math.round(rx - bw / 2),
      Math.round(ry - 11),
      bw,
    );
    c.restore();
  }
}

function drawEventPointer(
  c: Paint,
  ev: DynamicEventView,
  dx: number,
  dy: number,
  w: number,
  h: number,
  inset: number,
  now: number,
) {
  const st = styleFor(ev.Kind);
  const dist = Math.hypot(dx, dy) || 1;
  const ux = dx / dist;
  const uy = dy / dist;
  const usableW = Math.max(160, w - 2 * inset);
  const px = Math.round(inset + usableW * 0.5 + ux * usableW * 0.44);
  const py = Math.round(h * 0.5 + uy * h * 0.37);
  c.save();
  c.globalAlpha = 0.78 + 0.2 * Math.sin(now * 0.008);
  c.translate(px, py);
  c.save();
  c.rotate(Math.atan2(dy, dx));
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
  c.translate(Math.round(-ux * 12), Math.round(-uy * 12));
  c.fillStyle = st.bg;
  c.beginPath();
  c.arc(0, 0, 9.5, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = st.color;
  c.lineWidth = 1.4;
  c.stroke();
  drawEventGlyph(c, ev.Kind, st.color);
  c.font = '600 10px "IBM Plex Mono", monospace';
  c.textAlign = "center";
  c.textBaseline = "top";
  c.lineWidth = 2.6;
  c.strokeStyle = "rgba(7, 16, 24, 0.9)";
  const label = `${Math.round(dist)}t`;
  c.strokeText(label, 0, 12);
  c.fillStyle = st.color;
  c.fillText(label, 0, 12);
  c.restore();
}

function formatTimer(ticks: number, hz: number) {
  const sec = Math.max(0, Math.ceil(ticks / Math.max(1, hz)));
  return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, "0")}`;
}

export function drawEventsHud(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  touch: boolean,
  now: number,
) {
  const active = (f.Events ?? []).filter((ev) => ev.State === "active");
  if (!active.length) {
    return;
  }
  const me = f.Players[f.ID];
  const inset = touch && h < 390 ? 105 : 0;
  let bannerY = touch ? 46 : 54;
  for (const ev of active) {
    const dx = ev.X - me.X;
    const dy = ev.Y - me.Y;
    if (Math.abs(dx) > 64 || Math.abs(dy) > 36) {
      drawEventPointer(c, ev, dx, dy, w, h, inset, now);
    }
    const dist = Math.round(Math.hypot(dx, dy));
    const timer = ev.Timer > 0 ? ` · ${formatTimer(ev.Timer, f.Hz)}` : "";
    const text = `${ev.Title.toUpperCase()} · ${dist}t${timer}`;
    c.save();
    c.font = '700 11px "Space Grotesk", sans-serif';
    const bw = 34 + Math.ceil(c.measureText(text).width);
    drawBadge(
      c,
      ev.Kind,
      text,
      Math.round(w - bw - (touch ? 10 : 16)),
      bannerY,
      bw,
    );
    c.restore();
    bannerY += 26;
  }
}
