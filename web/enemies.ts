// High-DPI NPC renderer dispatch, world-space soft glow, laser locks and status bars.
import { runEnemyDraw } from "./rc_hooks";
import { drawBoss } from "./boss";
import { scale } from "./art";
import { ratio } from "./constants";
import { light } from "./effects";
import {
  drawDrifterHD,
  drawMiteHD,
  drawScoutHD,
  drawSentryHD,
  drawStrikerHD,
} from "./enemy_air";
import {
  drawColossusHD,
  drawLeaperHD,
  drawSniperHD,
  drawWalkerHD,
} from "./enemy_heavy";
import { drawDiggerWorld, drawTurretHD } from "./enemy_special";
import { drawStalkerHD, drawSweeperHD } from "./enemy_surge";
import { drawAlertCue, drawDroneVariety, factionColor } from "./enemy_variety";
import { isWraithStealthed } from "./enemy_underground";
import type { EnemyPose } from "./enemy_rig";

export type Drone = {
  ID: number;
  X: number;
  Y: number;
  Kind: string;
  Elite?: string;
  HP: number;
  MaxHP: number;
  Radius?: number;
  Scale?: number;
  State?: string;
  Neutral?: boolean;
  Grounded?: boolean;
  Ceiling?: boolean;
  Lock: { X: number; Y: number } | null;
  Angle?: number;
  Facing?: number;
  VX?: number;
  VY?: number;
  Burn?: number;
  Wet?: number;
  Chill?: number;
  Heat?: number;
  ShieldHP?: number;
  ShieldMax?: number;
  ShieldAngle?: number;
  RepairTarget?: number;
  Faction?: number;
  Variant?: number;
  Alert?: number;
  Cloak?: number;
  Segments?: { X: number; Y: number }[];
};

type Paint = CanvasRenderingContext2D;

function drawCloak(c: Paint, cloak: readonly { x: number; y: number }[]) {
  if (cloak.length < 3) {
    return;
  }
  c.save();
  c.lineCap = "round";
  c.beginPath();
  c.moveTo(cloak[0].x, cloak[0].y);
  c.quadraticCurveTo(cloak[1].x, cloak[1].y, cloak[2].x, cloak[2].y);
  c.strokeStyle = "#091016";
  c.lineWidth = 3.6;
  c.stroke();
  c.strokeStyle = "#2b3942";
  c.lineWidth = 2.4;
  c.stroke();
  c.strokeStyle = "#ff4568";
  c.lineWidth = 0.7;
  c.stroke();
  c.restore();
}

function drawLock(c: Paint, x: number, y: number, bot: Drone) {
  if (!bot.Lock) {
    return;
  }
  const sniper = bot.Kind === "sniper";
  c.save();
  c.strokeStyle = sniper ? "#ff1f4cee" : "#ff4455cc";
  c.lineWidth = sniper ? 1.15 : 1.5;
  c.setLineDash(sniper ? [9, 3] : [5, 3]);
  c.beginPath();
  c.moveTo(x, y);
  c.lineTo(bot.Lock.X * scale, bot.Lock.Y * scale);
  c.stroke();
  c.restore();
}

function drawStatusBar(
  c: Paint,
  bot: Drone,
  x: number,
  y: number,
  sz: number,
  now: number,
) {
  const top = y - 21 * sz;
  if (bot.HP < bot.MaxHP) {
    const w = 18 * sz;
    c.fillStyle = "rgba(8,15,22,0.85)";
    c.fillRect(x - w / 2 - 0.5, top - 0.5, w + 1, 3.0);
    c.fillStyle = bot.Neutral
      ? "#45e6cf"
      : factionColor(bot.Faction) || "#ff524f";
    c.fillRect(x - w / 2, top, w * ratio(bot.HP, bot.MaxHP), 2.0);
  }
  if (bot.Kind === "colossus" || bot.Kind === "turret") {
    c.fillStyle = "#b8d4e8";
    c.fillRect(x + 9 * sz + 2, top - 0.5, 2.5, 3.0);
  }
  drawAlertCue(c, bot, x, top, now);
  drawElementPips(c, bot, x, top - 5);
}

function drawElementPips(c: Paint, bot: Drone, x: number, y: number) {
  const colors: string[] = [];
  if (bot.Heat || bot.Burn) {
    colors.push("#ff7b29");
  }
  if (bot.Chill) {
    colors.push("#7ce8ff");
  }
  if (bot.Wet) {
    colors.push("#489dff");
  }
  const start = x - (colors.length * 4 - 1) / 2;
  colors.forEach((col, i) => {
    c.fillStyle = col;
    c.fillRect(start + i * 4, y, 3, 2.5);
  });
}

export function drawEnemyGlow(c: Paint, bot: Drone, now: number) {
  if (isWraithStealthed(bot)) {
    return;
  }
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 1;
  const col = bot.Neutral
    ? bot.State === "flee"
      ? "#ffae2b"
      : "#38e8d4"
    : bot.Kind === "sweeper" || bot.Kind === "stalker"
      ? "#ff3d8c"
      : factionColor(bot.Faction) || "#ff2d4f";
  const a = bot.State === "windup" ? 0.55 : 0.34;
  light(c, x, y, 24 * sz, col, a);
  if (bot.Heat || bot.Burn) {
    light(c, x, y - 3, 18 * sz, "#ff7b29", 0.5);
  }
  if (bot.Chill) {
    light(c, x, y, 18 * sz, "#7ce8ff", 0.45);
  }
  if (bot.HP * 2 < bot.MaxHP && Math.sin(now * 0.03 + bot.ID) > 0.35) {
    light(c, x + Math.sin(now * 0.02) * 4, y - 2, 12 * sz, "#ff8b2b", 0.55);
  }
}

function drawEnemyBody(c: Paint, bot: Drone, pose: EnemyPose, now: number) {
  switch (bot.Kind) {
    case "mite":
      drawMiteHD(c, bot, now);
      return;
    case "striker":
      drawStrikerHD(c, bot, now);
      return;
    case "sentry":
      drawSentryHD(c, bot, now);
      return;
    case "walker":
      drawWalkerHD(c, pose);
      return;
    case "leaper":
      drawLeaperHD(c, bot, pose);
      return;
    case "sniper":
      drawSniperHD(c, pose);
      return;
    case "colossus":
      drawColossusHD(c, bot, pose);
      return;
    case "turret":
      drawTurretHD(c, bot, pose);
      return;
    case "drifter":
      drawDrifterHD(c, bot, now);
      return;
    case "sweeper":
      drawSweeperHD(c, bot, now);
      return;
    case "stalker":
      drawStalkerHD(c, bot, pose, now);
      return;
    default:
      drawScoutHD(c, bot, now);
  }
}

export function drawEnemyHD(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) {
  const x = bot.X * scale;
  const y = bot.Y * scale;
  const sz = bot.Scale || 1;
  drawLock(c, x, y, bot);
  if (bot.Kind === "leviathan") {
    drawBoss(c, bot, now);
    return;
  }
  if (runEnemyDraw(c, bot, pose, now)) {
    if (bot.Kind !== "warden" && !isWraithStealthed(bot)) {
      drawStatusBar(c, bot, x, y, sz, now);
    }
    return;
  }
  if (bot.Kind === "digger") {
    drawDiggerWorld(c, bot, pose, now);
    drawStatusBar(c, bot, x, y, sz, now);
    return;
  }
  if (bot.Kind === "sniper") {
    drawCloak(c, pose.cloak);
  }
  c.save();
  c.translate(x, y);
  c.scale(sz, sz);
  drawEnemyBody(c, bot, pose, now);
  drawDroneVariety(c, bot, pose, now);
  c.restore();
  drawStatusBar(c, bot, x, y, sz, now);
}
