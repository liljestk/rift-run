// Per-unit faction trim palettes, hardware accessories (Variant 0..7), and alert indicators.
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";

type Paint = CanvasRenderingContext2D;

const FACTION_PALETTE: Record<number, string> = {
  1: "#ff6b35", // Syndicate rust-orange
  2: "#4dd2ff", // Remnant ice-cyan
  3: "#c8e048", // Reclaimers salvage-lime
  4: "#b85cff", // Wild fauna violet
  5: "#38e8d4", // Neutral alpine teal
  6: "#ffd166", // Safe-hub gold
};

export function factionColor(faction?: number): string {
  return faction ? (FACTION_PALETTE[faction] ?? "") : "";
}

export function drawDroneVariety(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) {
  const accent = factionColor(bot.Faction);
  const f = pose.facing || bot.Facing || 1;
  const v = (bot.Variant ?? 0) & 7;
  if (accent && bot.Kind !== "drifter") {
    drawFactionTrim(c, accent, f);
  }
  if (v === 0) {
    return;
  }
  c.save();
  c.strokeStyle = accent || "#9fb8c9";
  c.fillStyle = accent || "#8ba4b5";
  c.lineWidth = 1.2;
  drawVariantHardware(c, v, f, now, bot.ID);
  c.restore();
}

function drawFactionTrim(c: Paint, accent: string, f: number) {
  c.save();
  c.fillStyle = accent;
  c.globalAlpha = 0.85;
  c.fillRect(-4.2 * f, -6.5, 4.4 * f, 1.8);
  c.fillRect(-2.0 * f, -2.5, 2.2 * f, 1.4);
  c.restore();
}

function drawVariantHardware(
  c: Paint,
  v: number,
  f: number,
  now: number,
  id: number,
) {
  switch (v) {
    case 1: // Twin comms antennas
      c.beginPath();
      c.moveTo(-2 * f, -10);
      c.lineTo(-4.5 * f, -16);
      c.moveTo(1.5 * f, -10);
      c.lineTo(0.5 * f, -15);
      c.stroke();
      return;
    case 2: // Heavy shoulder pauldrons
      c.fillRect(-7.5 * f, -8.5, 4 * f, 3.2);
      c.fillRect(3.5 * f, -8.5, 3.2 * f, 3.2);
      return;
    case 3: // Dorsal crest fin
      c.beginPath();
      c.moveTo(-4 * f, -9);
      c.lineTo(1 * f, -14.5);
      c.lineTo(3.5 * f, -9);
      c.closePath();
      c.fill();
      return;
    case 4: // Auxiliary sensor pod
      c.beginPath();
      c.arc(4.2 * f, -11.5, 2.1, 0, Math.PI * 2);
      c.fill();
      c.fillStyle = "#ffffff";
      c.fillRect(4.2 * f - 0.6, -12.1, 1.2, 1.2);
      return;
    case 5: // Angled chevron armor
      c.beginPath();
      c.moveTo(-5.5 * f, -4);
      c.lineTo(0, -7.5);
      c.lineTo(5.5 * f, -4);
      c.stroke();
      return;
    case 6: // Rear thruster vents
      c.globalAlpha = 0.55 + 0.35 * Math.sin(now * 0.02 + id);
      c.fillRect(-8 * f, -4, 2.8 * f, 2.2);
      c.fillRect(-8 * f, -0.5, 2.8 * f, 2.2);
      return;
    default: // Veteran commander twin-bar crest
      c.fillRect(-4.5 * f, -13.5, 9 * f, 1.6);
      c.fillRect(-3.0 * f, -16.0, 6 * f, 1.4);
  }
}

export function drawAlertCue(
  c: Paint,
  bot: Drone,
  x: number,
  top: number,
  now: number,
) {
  if (bot.Alert === 1 || bot.State === "search") {
    c.save();
    c.fillStyle = "#ffd166ee";
    c.font = "bold 9px monospace";
    c.textAlign = "center";
    c.fillText("?", x, top - 3);
    c.restore();
    return;
  }
  if (bot.Alert === 2 && bot.State === "windup") {
    c.save();
    c.fillStyle = factionColor(bot.Faction) || "#ff4455";
    c.globalAlpha = 0.75 + 0.25 * Math.sin(now * 0.03);
    c.font = "bold 10px monospace";
    c.textAlign = "center";
    c.fillText("!", x, top - 3);
    c.restore();
  }
}
