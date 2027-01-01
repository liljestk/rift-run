// Milestone 4 Outpost Turret canvas renderer and world-space contact prompts.
import { scale } from "./art";
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import { project, type Paint } from "./marker_icons";
import type { RCLayer } from "./rc_hooks";
import type { Frame } from "./scene";
import type { ContactView } from "./standing_calc";

const TRUCE_HINT_RANGE = 26;

function drawRoundedPill(
  c: Paint,
  x: number,
  y: number,
  text: string,
  fg: string,
  stroke: string,
  bg: string,
) {
  c.save();
  c.font = '700 10px "IBM Plex Mono", monospace';
  const w = Math.ceil(c.measureText(text).width) + 12;
  const h = 18;
  const left = Math.round(x - w / 2);
  const top = Math.round(y - h / 2);
  c.fillStyle = bg;
  c.beginPath();
  c.roundRect(left, top, w, h, 4);
  c.fill();
  c.strokeStyle = stroke;
  c.lineWidth = 1.2;
  c.stroke();
  c.fillStyle = fg;
  c.textAlign = "center";
  c.textBaseline = "middle";
  c.fillText(text, Math.round(x), Math.round(y + 0.5));
  c.restore();
}

function drawTurretHead(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  beacon: string,
  attacking: boolean,
  pulse: number,
) {
  c.save();
  c.translate(0, -4.5);
  c.fillStyle = "#101920";
  c.beginPath();
  c.roundRect(-6.5, -5.5, 13, 9.5, 2.5);
  c.fill();
  c.fillStyle = "#3c4d59";
  c.beginPath();
  c.roundRect(-5.3, -4.3, 10.6, 7.2, 1.8);
  c.fill();
  c.fillStyle = "#b5cbd8";
  c.fillRect(-4.2, -3.5, 8.4, 1.5);
  c.save();
  c.rotate(bot.Angle ?? 0);
  c.translate(-pose.recoil * 2.2, 0);
  c.fillStyle = "#101920";
  c.fillRect(2, -2.9, 14, 5.8);
  c.fillStyle = "#6c8290";
  c.fillRect(3, -1.9, 11.5, 3.8);
  c.fillStyle = beacon;
  c.fillRect(11.5, -1.2, 2.6, 2.4);
  if (attacking) {
    c.globalAlpha = pulse;
    c.fillStyle = "#ff9fb2";
    c.beginPath();
    c.arc(16.5, 0, 3.6, 0, Math.PI * 2);
    c.fill();
  }
  c.restore();
  c.restore();
}

export function drawOutpostTurret(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) {
  const attacking = bot.State === "attack" || bot.State === "windup";
  const pulse = 0.65 + 0.35 * Math.sin(now * 0.012 + bot.ID);
  const beacon = attacking ? "#ff385c" : "#52e5ff";
  c.save();
  c.translate(bot.X * scale, bot.Y * scale);
  c.scale(bot.Scale || 1, bot.Scale || 1);
  // Concrete plinth & tripod legs (distinct from hostile hanging/floor turret).
  c.fillStyle = "#101920";
  c.beginPath();
  c.roundRect(-12, 3, 24, 6, 1.5);
  c.fill();
  c.fillStyle = "#536470";
  c.fillRect(-10.5, 4, 21, 4);
  c.fillStyle = "#d89b32";
  c.fillRect(-10, 6.2, 4, 1.4);
  c.fillRect(-2, 6.2, 4, 1.4);
  c.fillRect(6, 6.2, 4, 1.4);
  c.strokeStyle = "#101920";
  c.lineWidth = 2.6;
  c.beginPath();
  c.moveTo(-7, 4);
  c.lineTo(-2, -3);
  c.moveTo(7, 4);
  c.lineTo(2, -3);
  c.stroke();
  c.strokeStyle = "#8aa0ae";
  c.lineWidth = 1.2;
  c.stroke();
  drawTurretHead(c, bot, pose, beacon, attacking, pulse);
  // Status mast beacon (cyan friendly/hold, crimson when firing).
  c.fillStyle = "#101920";
  c.fillRect(-1.2, -13.5, 2.4, 5);
  c.globalAlpha = attacking ? pulse : 0.9;
  c.fillStyle = beacon;
  c.beginPath();
  c.arc(0, -14.2, attacking ? 2.6 : 2.1, 0, Math.PI * 2);
  c.fill();
  c.restore();
}

function drawDownedPrompt(
  c: Paint,
  ct: ContactView,
  x: number,
  y: number,
  sy: number,
) {
  const pct = Math.max(0, Math.min(100, ct.RevivePct));
  if (pct > 0) {
    c.save();
    c.strokeStyle = "#7ef7b8";
    c.lineWidth = 3;
    const end = -Math.PI / 2 + (Math.PI * 2 * pct) / 100;
    c.beginPath();
    c.arc(x, y, 22 * sy, -Math.PI / 2, end);
    c.stroke();
    c.restore();
  }
  drawRoundedPill(
    c,
    x,
    y - 34 * sy,
    `[E] Stabilize (3s / 1.5s Medkit) · ${ct.BleedSec}s`,
    "#ffe8ee",
    "#ff385c",
    "rgba(42, 10, 20, 0.92)",
  );
  if (pct > 0) {
    drawRoundedPill(
      c,
      x,
      y + 24 * sy,
      `${pct}%`,
      "#7ef7b8",
      "#7ef7b8",
      "rgba(8, 30, 24, 0.92)",
    );
  }
}

function drawPactSignalHalos(c: Paint, f: Frame, layer: RCLayer) {
  for (const ping of f.Signals ?? []) {
    if (!ping.Pact) {
      continue;
    }
    const pt = project(
      ping.X,
      ping.Y - 4.6,
      layer.eye,
      layer.kick,
      layer.sx,
      layer.sy,
      scale,
    );
    c.save();
    c.strokeStyle = "#52e5ff";
    c.lineWidth = 1.6;
    c.beginPath();
    c.arc(pt.x, pt.y + 14, 18, 0, Math.PI * 2);
    c.stroke();
    c.restore();
  }
}

function drawContactPrompt(
  c: Paint,
  ct: ContactView,
  x: number,
  y: number,
  sy: number,
  canTruce: boolean,
) {
  if (ct.Downed) {
    drawDownedPrompt(c, ct, x, y, sy);
    return;
  }
  if (ct.Pact) {
    drawRoundedPill(
      c,
      x,
      y - 39 * sy,
      "PACT",
      "#52e5ff",
      "#52e5ff",
      "rgba(7, 28, 38, 0.9)",
    );
    return;
  }
  if (canTruce) {
    drawRoundedPill(
      c,
      x,
      y + 20 * sy,
      "[T] Truce",
      "#dce8f2",
      "rgba(140, 195, 220, 0.7)",
      "rgba(8, 18, 28, 0.85)",
    );
  }
}

function isOnScreen(pt: { x: number; y: number }, layer: RCLayer): boolean {
  return (
    pt.x >= -80 && pt.x <= layer.w + 80 && pt.y >= -80 && pt.y <= layer.h + 80
  );
}

function drawSingleContact(
  c: Paint,
  f: Frame,
  me: Frame["Players"][string],
  pactMembers: ReadonlySet<string>,
  pactOpen: boolean,
  ct: ContactView,
  layer: RCLayer,
) {
  const p = f.Players[ct.ID];
  if (!p || p.Status !== "live") {
    return;
  }
  const pt = project(
    p.X,
    p.Y,
    layer.eye,
    layer.kick,
    layer.sx,
    layer.sy,
    scale,
  );
  if (!isOnScreen(pt, layer)) {
    return;
  }
  const canTruce =
    pactOpen &&
    !ct.Hostile &&
    !pactMembers.has(ct.ID) &&
    Math.hypot(p.X - me.X, p.Y - me.Y) <= TRUCE_HINT_RANGE;
  drawContactPrompt(c, ct, pt.x, pt.y, layer.sy, canTruce);
}

export function drawStandingWorld(c: Paint, f: Frame, layer: RCLayer) {
  const me = f.Players[f.ID];
  if (!f.Real || f.Compact || me?.Status !== "live") {
    return;
  }
  drawPactSignalHalos(c, f, layer);
  const pactMembers = new Set(f.Pact?.Members ?? []);
  const pactOpen = pactMembers.size < 3;
  for (const ct of f.Contacts ?? []) {
    drawSingleContact(c, f, me, pactMembers, pactOpen, ct, layer);
  }
}
