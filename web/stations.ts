// Machines sit in world space. Only the server can offer a hold or mark a site complete.
import { isGamepadMode, padGlyphs } from "./gamepad_hud";
import { scale } from "./art";
import { ratio, viewHalfH, viewHalfW } from "./constants";
import type { Frame, Point } from "./scene";
import type { Landmark } from "./district";

type Paint = CanvasRenderingContext2D;
const amber = "#ffd472";
const mint = "#70fbd1";
const ink = "#0a1823";
// Tiles beyond the snapshot half extents that still draw a site, since panels and backups sit off its anchor.
const siteCullX = 22;
const siteCullY = 35;

function consoleBody(c: Paint, accent: string) {
  c.fillStyle = ink;
  c.fillRect(-15, -12, 30, 21);
  c.fillStyle = "#496477";
  c.fillRect(-13, -10, 26, 15);
  c.fillStyle = "#18303f";
  c.fillRect(-11, -9, 22, 10);
  c.fillStyle = accent;
  c.fillRect(-9, -7, 12, 2);
  c.fillRect(-9, -3, 6, 2);
  c.fillRect(7, -7, 2, 6);
  c.fillRect(-12, 5, 4, 2);
  c.fillRect(8, 5, 4, 2);
}

function antenna(c: Paint, color: string, now: number) {
  c.save();
  c.translate(0, -25);
  c.strokeStyle = ink;
  c.lineWidth = 4;
  c.beginPath();
  c.moveTo(0, 0);
  c.lineTo(0, 14);
  c.stroke();
  c.fillStyle = color;
  c.fillRect(-2, -2, 4, 4);
  c.strokeStyle = color;
  c.lineWidth = 1.5;
  for (let i = 0; i < 3; i++) {
    c.globalAlpha = 0.55 + 0.43 * Math.sin(now / 220 - i * 1.6);
    c.beginPath();
    c.arc(0, 0, 6 + i * 4, -0.75, 0.75);
    c.stroke();
    c.beginPath();
    c.arc(0, 0, 6 + i * 4, Math.PI - 0.75, Math.PI + 0.75);
    c.stroke();
  }
  c.restore();
}

function cargo(c: Paint, color: string, wide: boolean) {
  const w = wide ? 32 : 21;
  c.fillStyle = ink;
  c.fillRect(-w, -17, w * 2, 26);
  c.fillStyle = "#935435";
  c.fillRect(2 - w, -15, w * 2 - 4, 21);
  c.fillStyle = color;
  for (let x = 6 - w; x < w; x += 9) {
    c.fillRect(x, -14, 2, 19);
  }
}

function turbine(c: Paint, color: string, now: number) {
  c.save();
  c.translate(0, -16);
  c.rotate(now / 450);
  for (let i = 0; i < 6; i++) {
    c.rotate(Math.PI / 3);
    c.fillStyle = ink;
    c.fillRect(-6, -18, 12, 16);
    c.fillStyle = color;
    c.fillRect(-4, -16, 8, 7);
  }
  c.restore();
}

function machine(
  c: Paint,
  site: Landmark,
  at: Point,
  done: boolean,
  now: number,
) {
  c.save();
  c.translate(at.X * scale, at.Y * scale);
  const color = done ? mint : amber;
  if (site.ID === "relay_station" && at === site.Panel) {
    antenna(c, color, now);
  } else if (site.ID === "freight_bridge" || site.ID === "mining_camp") {
    cargo(c, color, site.ID === "freight_bridge");
  } else if (site.ID === "machine_depot") {
    turbine(c, color, done ? 0 : now);
  } else if (site.ID === "excavation_pit") {
    c.fillStyle = "#253849";
    c.fillRect(-6, -35, 12, 24);
    c.fillStyle = color;
    for (let i = 0; i < 3; i++) {
      c.fillRect(-9, -31 + i * 6, 18, 3);
    }
  }
  consoleBody(c, color);
  c.translate(23, -22 + (done ? 0 : Math.sin(now / 260) * 2));
  c.fillStyle = ink;
  c.beginPath();
  c.arc(0, 0, 7, 0, Math.PI * 2);
  c.fill();
  c.lineWidth = 1.8;
  c.strokeStyle = color;
  c.stroke();
  c.fillStyle = color;
  c.textAlign = "center";
  c.font = "bold 11px sans-serif";
  c.fillText(done ? "✓" : "!", 0, 4);
  c.restore();
}

function weakPoints(c: Paint, f: Frame, site: Landmark) {
  for (const cut of site.Cuts ?? []) {
    const x = Math.floor(cut.X) - f.Origin.X;
    const y = Math.floor(cut.Y) - f.Origin.Y;
    if (f.Materials[y]?.[x] !== "b") {
      continue;
    }
    c.save();
    c.translate(cut.X * scale, cut.Y * scale);
    c.rotate(Math.PI / 4);
    c.fillStyle = ink;
    c.fillRect(-6, -6, 12, 12);
    c.fillStyle = "#ff8068";
    c.fillRect(-5, -1, 10, 2);
    c.fillRect(-1, -5, 2, 10);
    c.restore();
  }
}

function drawSite(c: Paint, f: Frame, s: Landmark, now: number) {
  const done = Boolean((f.CompletedSites ?? 0) & s.Bit);
  const down = Boolean((f.FallenSites ?? 0) & s.Bit);
  if (!down) {
    weakPoints(c, f, s);
    machine(c, s, s.Panel, done, now);
  }
  if (s.Backup && (down || !s.Cuts)) {
    machine(c, s, s.Backup, done, now);
  }
}

export function drawStations(c: Paint, f: Frame, now: number) {
  for (const area of f.Chart ?? []) {
    for (const s of area.Sites) {
      if (
        s.Panel &&
        Math.abs(s.X - f.Origin.X - viewHalfW) < viewHalfW + siteCullX &&
        Math.abs(s.Y - f.Origin.Y - viewHalfH) < viewHalfH + siteCullY
      ) {
        drawSite(c, f, s, now);
      }
    }
  }
}

export function stationPrompt(
  c: Paint,
  a: NonNullable<Frame["Action"]>,
  w: number,
  h: number,
  touch: boolean,
) {
  c.save();
  const width = Math.min(w - 20, 252);
  c.translate(
    Math.round((w - width) / 2),
    Math.max(66, Math.floor(h * 0.5) - Math.max(104, h * 0.18)),
  );
  c.beginPath();
  c.roundRect(0, 0, width, 36, 8);
  c.fillStyle = "#091925f5";
  c.fill();
  c.strokeStyle = "#bd9749";
  c.stroke();
  c.font = '700 13px "Space Grotesk",sans-serif';
  c.textAlign = "left";
  c.fillStyle = amber;
  const holdText = touch
    ? "Hold use"
    : isGamepadMode()
      ? "Hold " + padGlyphs().use
      : "Hold E";
  c.fillText(holdText, 12, 21);
  c.fillStyle = "white";
  c.fillText(a.Label, touch ? 76 : 64, 21, width - 124);
  c.textAlign = "right";
  c.fillStyle = amber;
  if (a.Amber) {
    c.fillText("+" + a.Amber + " ◆", width - 12, 21);
  }
  c.fillStyle = "#546471";
  c.fillRect(9, 28, width - 18, 3);
  c.fillStyle = mint;
  c.fillRect(9, 28, (width - 18) * ratio(a.Ticks, a.Total), 3);
  c.restore();
}
