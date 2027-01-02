// World-space renderer for compositional fort banners, alarm relays, glowing BreachPts, and contested tags.
import { scale } from "./art";
import { light } from "./effects";
import { factionColor } from "./enemy_variety";
import { registerWorldDraw } from "./rc_hooks";
import type { SiteView } from "./district";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

function drawFortBanner(c: Paint, site: SiteView, now: number) {
  const h = (site.Height || (site.Base ? 20 : 12)) * scale;
  const bx = site.X * scale;
  const by = site.Y * scale - h;
  const col = factionColor(site.Faction) || "#7f96a6";
  c.save();
  c.strokeStyle = "#2b3740";
  c.lineWidth = 2.2;
  c.beginPath();
  c.moveTo(bx, by);
  c.lineTo(bx, by - 24);
  c.stroke();
  const wave = Math.sin(now * 0.008 + site.X * 0.2) * 3.5;
  c.fillStyle = col;
  c.beginPath();
  c.moveTo(bx + 1, by - 23);
  c.quadraticCurveTo(bx + 11, by - 22 + wave, bx + 20, by - 19 - wave * 0.5);
  c.lineTo(bx + 18, by - 12 - wave * 0.4);
  c.quadraticCurveTo(bx + 9, by - 13 + wave * 0.7, bx + 1, by - 13);
  c.closePath();
  c.fill();
  if (site.Contested) {
    const pulse = 0.55 + 0.45 * Math.sin(now * 0.015);
    c.globalAlpha = pulse;
    c.font = '700 9px "IBM Plex Mono",monospace';
    c.textAlign = "center";
    c.fillStyle = "#ff5c77";
    c.fillText("CONTESTED", bx, by - 29);
  }
  c.restore();
}

function drawAlarmRelay(c: Paint, site: SiteView, now: number) {
  const ap = site.AlarmPos;
  if (!ap || (!ap.X && !ap.Y)) {
    return;
  }
  const x = ap.X * scale;
  const y = ap.Y * scale;
  const active = (site.Alarm ?? 0) > 0;
  const blink = active
    ? Math.sin(now * 0.035) > 0
    : Math.sin(now * 0.004 + ap.X) > 0.7;
  c.save();
  c.strokeStyle = "#485966";
  c.lineWidth = 1.8;
  c.beginPath();
  c.moveTo(x, y + 10);
  c.lineTo(x, y - 4);
  c.moveTo(x - 4, y);
  c.lineTo(x + 4, y);
  c.stroke();
  c.fillStyle = active ? "#ff3b5c" : "#ffae42";
  c.beginPath();
  c.arc(x, y - 5, active ? 3.2 : 2.1, 0, Math.PI * 2);
  c.fill();
  c.restore();
  if (blink) {
    light(c, x, y - 5, active ? 30 : 14, active ? "#ff3355" : "#ffaa44", 0.55);
  }
}

function drawBreachJoint(c: Paint, bp: Point, now: number) {
  const x = bp.X * scale;
  const y = bp.Y * scale;
  const pulse = 0.65 + 0.35 * Math.sin(now * 0.01 + bp.X);
  light(c, x, y, 16, "#ff9933", 0.35 * pulse);
  c.save();
  c.translate(x, y);
  c.fillStyle = "#261a14";
  c.fillRect(-5, -5, 10, 10);
  c.strokeStyle = `rgba(255, 168, 56, ${pulse.toFixed(2)})`;
  c.lineWidth = 1.4;
  c.strokeRect(-5, -5, 10, 10);
  c.fillStyle = "#ffd166";
  c.fillRect(-2, -2, 4, 4);
  c.restore();
}

export function drawFortsWorld(c: Paint, f: Frame, _eye: Point, now: number) {
  for (const site of f.Sites ?? []) {
    if (!site.Tier) {
      continue;
    }
    drawFortBanner(c, site, now);
    drawAlarmRelay(c, site, now);
    for (const bp of site.BreachPts ?? []) {
      drawBreachJoint(c, bp, now);
    }
  }
}

registerWorldDraw(drawFortsWorld);
