// High-DPI aerial hostile and ambient drifter NPC renderers.
import type { Drone } from "./enemies";

import { plate, lens, ink, dark, steel, edge, type Paint } from "./enemy_armor";

function dot(c: Paint, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
}

function flame(
  c: Paint,
  x: number,
  y: number,
  len: number,
  w: number,
  color: string,
) {
  c.fillStyle = color;
  c.beginPath();
  c.moveTo(x - w, y);
  c.lineTo(x + w, y);
  c.lineTo(x, y + len);
  c.closePath();
  c.fill();
  c.fillStyle = "#fff4d6";
  c.beginPath();
  c.moveTo(x - w * 0.45, y);
  c.lineTo(x + w * 0.45, y);
  c.lineTo(x, y + len * 0.52);
  c.closePath();
  c.fill();
}

export function drawMiteHD(c: Paint, bot: Drone, now: number) {
  const buzz = Math.sin(now * 0.09 + bot.ID) * 0.7;
  for (const sign of [-1, 1]) {
    c.save();
    c.translate(sign * 4.2, -2.2);
    c.rotate(sign * (0.45 + buzz));
    c.fillStyle = "rgba(186,222,235,0.55)";
    c.beginPath();
    c.ellipse(0, 0, 4.4, 1.2, 0, 0, Math.PI * 2);
    c.fill();
    c.restore();
  }
  c.fillStyle = "#091016";
  c.beginPath();
  c.ellipse(0, 0, 5.4, 3.8, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#251a26";
  c.beginPath();
  c.ellipse(0, 0, 4.5, 3.0, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#91536d";
  c.beginPath();
  c.ellipse(0, -1.2, 3.2, 1.2, 0, 0, Math.PI * 2);
  c.fill();
  const dir = bot.Facing || 1;
  lens(c, dir * 1.9, 0.2, 1.6, "#ff295c");
  dot(c, dir * 2.2, 0, 0.55, "#ffe6ef");
}

export function drawScoutHD(c: Paint, bot: Drone, now: number) {
  const tilt = Math.max(-0.36, Math.min(0.36, (bot.VX ?? 0) * 0.95));
  c.rotate(tilt);
  const jet = 4.2 + Math.sin(now * 0.05 + bot.ID) * 1.4;
  for (const sign of [-1, 1]) {
    flame(c, sign * 9.8, -1.2, jet, 1.4, "#ff6829");
    c.save();
    c.scale(sign, 1);
    plate(c, "M4 0L13 -6L11 -1L6 2Z", steel, 0.9);
    plate(c, "M6 -.5L12 -5L11 -3Z", edge);
    c.restore();
  }
  plate(c, "M-7 -1L-4 -5H4L7 -1L3 5H-3Z", dark, 1);
  plate(c, "M-6 -1L-4 -4H4L6 -1L0 -2Z", steel);
  plate(c, "M-4 -3L-3 -4H3L4 -3Z", edge);
  plate(c, "M-5 0L0 -1L5 0L0 4Z", ink);
  lens(c, 0, 0.9, 2.3, "#ff204d");
}

export function drawSentryHD(c: Paint, bot: Drone, now: number) {
  const spin = now * 0.0045 + bot.ID;
  for (let i = 0; i < 3; i++) {
    const a = spin + (i * Math.PI * 2) / 3;
    c.save();
    c.translate(Math.cos(a) * 10.5, Math.sin(a) * 5.6);
    c.rotate(a);
    c.fillStyle = "#091016";
    c.fillRect(-3.2, -1.8, 6.4, 3.6);
    c.fillStyle = "#7a8e99";
    c.fillRect(-2.4, -1.1, 4.8, 2.2);
    c.restore();
  }
  plate(c, "M-10 -2L-4 -6L0 -8L4 -6L10 -2L8 4L3 5L0 8L-3 5L-8 4Z", dark, 1);
  for (const side of [-1, 1]) {
    c.save();
    c.scale(side, 1);
    plate(c, "M1 -7L9 -2L7 3L4 4L6 -1Z", steel);
    plate(c, "M2 -6L9 -2L7 -2Z", edge);
    plate(c, "M1 7L4 2L8 1L7 3L4 4Z", "#eb3859");
    c.restore();
  }
  dot(c, 0, 0, 5, ink);
  dot(c, 0, 0, 3.8, "#721934");
  lens(c, 0, 0, 3, "#ff244e");
}

export function drawStrikerHD(c: Paint, bot: Drone, now: number) {
  const tilt = Math.max(-0.24, Math.min(0.24, (bot.VX ?? 0) * 0.75));
  c.rotate(tilt);
  const jet = 6.0 + Math.sin(now * 0.04 + bot.ID) * 1.8;
  for (const sign of [-1, 1]) {
    flame(c, sign * 9.5, 2.5, jet, 2.1, "#ff7224");
    c.save();
    c.scale(sign, 1);
    plate(c, "M6 -3L11 -5L14 -2L13 3H7Z", dark, 1);
    plate(c, "M7 -2L11 -4L13 -2Z", edge);
    plate(c, "M8 1H12V2H8Z", "#ff8942");
    c.restore();
  }
  plate(c, "M-10 -2L-6 -6H6L10 -2L7 5L3 7H-3L-7 5Z", dark, 1);
  plate(c, "M-9 -2L-6 -5H6L9 -2L5 1L3 -2H-3L-5 1Z", steel);
  plate(c, "M-7 -4L-5 -5H5L7 -4Z", edge);
  plate(c, "M-5 1L-3 -2H3L5 1L3 5H-3Z", ink);
  lens(c, 0, 1, bot.State === "windup" ? 4 : 2.7, "#ff482a");
}

export function drawDrifterHD(c: Paint, bot: Drone, now: number) {
  const bob = Math.sin(now * 0.006 + bot.ID) * 1.5;
  const accent = bot.State === "flee" ? "#ffae2b" : "#38e8d4";
  c.translate(0, bob);
  if (bot.State === "scan") {
    c.fillStyle = "rgba(56, 232, 212, 0.16)";
    c.beginPath();
    c.moveTo(-2, 4);
    c.lineTo(2, 4);
    c.lineTo(13, 28);
    c.lineTo(-13, 28);
    c.closePath();
    c.fill();
  }
  c.strokeStyle = "#091016";
  c.lineWidth = 2.6;
  c.beginPath();
  c.moveTo(-3.2, 3.5);
  c.lineTo(-5.0, 9.2);
  c.moveTo(3.2, 3.5);
  c.lineTo(5.0, 9.2);
  c.stroke();
  c.strokeStyle = "#6e8691";
  c.lineWidth = 1.4;
  c.stroke();
  c.fillStyle = "#091016";
  c.beginPath();
  c.ellipse(0, -1, 8.2, 5.8, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#24343d";
  c.beginPath();
  c.ellipse(0, -1, 7.2, 4.9, 0, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#98b0b8";
  c.beginPath();
  c.ellipse(0, -3.4, 5.8, 2.1, 0, 0, Math.PI * 2);
  c.fill();
  c.strokeStyle = accent;
  c.lineWidth = 1.3;
  c.beginPath();
  c.ellipse(0, 0.8, 9.4, 2.3, 0, 0, Math.PI * 2);
  c.stroke();
  lens(c, 0, 0, 2.4, accent);
  dot(c, 0.5, -0.4, 0.9, "#f0fffd");
}
