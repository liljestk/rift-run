// Realistic weathered steel landmark machinery in world space. Only the server offers holds or marks completion.
import { isGamepadMode, padGlyphs } from "./gamepad_hud";
import { scale } from "./art";
import { ratio, viewHalfH, viewHalfW } from "./constants";
import { light } from "./effects";
import type { Frame, Point } from "./scene";
import type { Landmark } from "./district";

type Paint = CanvasRenderingContext2D;
const amber = "#ffd472";
const mint = "#70fbd1";
const ink = "#0a1620";
const steelDark = "#22303a";
const steelMid = "#465a68";
const steelRim = "#8ba0ad";
const siteCullX = 22;
const siteCullY = 35;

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

function dot(c: Paint, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
}

function groundShadow(c: Paint, rx: number, y = 9) {
  c.fillStyle = "rgba(8, 14, 20, 0.52)";
  c.beginPath();
  c.ellipse(0, y, rx, 3, 0, 0, Math.PI * 2);
  c.fill();
}

function consoleBody(c: Paint, accent: string, now: number) {
  groundShadow(c, 19);
  c.strokeStyle = "#121b22";
  c.lineWidth = 2.4;
  c.beginPath();
  c.moveTo(-14, 7);
  c.quadraticCurveTo(-22, 9, -28, 8);
  c.moveTo(14, 7);
  c.quadraticCurveTo(22, 10, 29, 8);
  c.stroke();
  box(c, -16, 4, 32, 6, ink);
  box(c, -14, 5, 28, 4, steelDark);
  c.fillStyle = ink;
  c.beginPath();
  c.moveTo(-15, 5);
  c.lineTo(-14, -12);
  c.lineTo(14, -12);
  c.lineTo(15, 5);
  c.closePath();
  c.fill();
  box(c, -13, -10.5, 26, 14.5, steelMid);
  box(c, -13, -10.5, 26, 1.8, steelRim);
  box(c, -11, -8.5, 17, 9.5, "#10212c");
  box(c, -9.5, -6.8, 10, 1.6, accent);
  box(c, -9.5, -3.6, 5.5 + 2.5 * Math.sin(now * 0.005), 1.6, accent);
  box(c, -10.2, -8, 15.5, 1.5, "rgba(255,255,255,0.22)");
  box(c, 7.5, -8.5, 4.2, 9.5, steelDark);
  box(c, 8.6, -7, 2, 2, accent);
  box(c, -11, 2.2, 16, 1.4, "#8aa0ac");
  light(c, -2, -4, 18, accent, 0.24);
}

function antenna(c: Paint, color: string, now: number) {
  c.save();
  c.strokeStyle = ink;
  c.lineWidth = 3.2;
  c.beginPath();
  c.moveTo(-10, 6);
  c.lineTo(-3, -38);
  c.moveTo(10, 6);
  c.lineTo(3, -38);
  c.stroke();
  c.strokeStyle = steelMid;
  c.lineWidth = 1.6;
  c.stroke();
  c.strokeStyle = steelRim;
  c.lineWidth = 1.1;
  c.beginPath();
  for (let y = 2; y >= -30; y -= 10) {
    const w0 = 3 + ((y + 38) / 44) * 6.5;
    const w1 = 3 + ((y + 28) / 44) * 6.5;
    c.moveTo(-w0, y);
    c.lineTo(w1, y - 10);
    c.moveTo(w0, y);
    c.lineTo(-w1, y - 10);
  }
  c.stroke();
  c.strokeStyle = steelRim;
  c.lineWidth = 2.4;
  c.beginPath();
  c.arc(2, -32, 9, -2.35, -0.75);
  c.stroke();
  box(c, -2, -41, 4, 4, color);
  c.strokeStyle = color;
  c.lineWidth = 1.4;
  for (let i = 0; i < 3; i++) {
    c.globalAlpha = 0.45 + 0.45 * Math.sin(now / 220 - i * 1.5);
    c.beginPath();
    c.arc(0, -39, 6 + i * 4.5, -0.8, 0.8);
    c.stroke();
    c.beginPath();
    c.arc(0, -39, 6 + i * 4.5, Math.PI - 0.8, Math.PI + 0.8);
    c.stroke();
  }
  c.restore();
}

function cargo(c: Paint, color: string, wide: boolean) {
  const w = wide ? 34 : 23;
  groundShadow(c, w + 2);
  box(c, -w, -19, w * 2, 28, ink);
  box(c, 2 - w, -17, w * 2 - 4, 24, "#6c422f");
  for (let x = 5 - w; x < w - 5; x += 6) {
    box(c, x, -15, 2, 20, "#4d2d20");
    box(c, x + 2, -15, 1.8, 20, "#8d5840");
  }
  box(c, 1 - w, -18, w * 2 - 2, 2.5, steelMid);
  box(c, 1 - w, 5.5, w * 2 - 2, 2.5, steelMid);
  for (const cx of [-w, w - 5]) {
    box(c, cx, -19, 5, 6, steelDark);
    box(c, cx, 3, 5, 6, steelDark);
  }
  box(c, 4 - w, -13, w * 2 - 8, 2.2, color);
}

function turbine(c: Paint, color: string, now: number) {
  c.save();
  groundShadow(c, 26);
  box(c, -23, -24, 46, 33, ink);
  box(c, 14, -39, 8, 17, ink);
  box(c, -21, -22, 42, 29, steelDark);
  box(c, -21, -22, 42, 3, steelMid);
  box(c, 15.5, -37, 5, 15, steelMid);
  box(c, 14.5, -39.5, 7, 2.5, "#111a21");
  // Circular armored stator & rotating multi-blade steel rotor
  c.translate(-4, -14);
  dot(c, 0, 0, 14.5, "#101a22");
  c.strokeStyle = steelRim;
  c.lineWidth = 2;
  c.stroke();
  c.rotate(now / 420);
  for (let i = 0; i < 6; i++) {
    c.rotate(Math.PI / 3);
    c.fillStyle = steelMid;
    c.beginPath();
    c.moveTo(-2, -3);
    c.lineTo(-4.5, -12.5);
    c.lineTo(2.5, -12.5);
    c.lineTo(2, -3);
    c.closePath();
    c.fill();
    box(c, -3, -12, 1.5, 8, steelRim);
  }
  dot(c, 0, 0, 3.6, color);
  c.restore();
}

function drillRig(c: Paint, color: string, now: number) {
  box(c, -15, -39, 5, 47, ink);
  box(c, 10, -39, 5, 47, ink);
  box(c, -17, -41, 34, 9, ink);
  box(c, -14, -38, 3, 45, steelMid);
  box(c, 11, -38, 3, 45, steelMid);
  box(c, -15.5, -39.5, 31, 6.5, "#3a4c58");
  box(c, -13, -38, 26, 2, color);
  box(c, -5, -33, 10, 38, steelDark);
  const shift = (now * 0.02) % 6;
  for (let y = -31 + shift; y < 2; y += 6) {
    box(c, -5, y, 10, 2, steelRim);
  }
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
    drillRig(c, color, done ? 0 : now);
  }
  consoleBody(c, color, now);
  c.translate(23, -22 + (done ? 0 : Math.sin(now / 260) * 2));
  dot(c, 0, 0, 7, ink);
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
    box(c, -6.5, -6.5, 13, 13, ink);
    box(c, -5.2, -5.2, 10.4, 10.4, steelMid);
    box(c, -4.6, -1.1, 9.2, 2.2, "#ff765c");
    box(c, -1.1, -4.6, 2.2, 9.2, "#ff765c");
    c.restore();
  }
}

export function drawStations(c: Paint, f: Frame, now: number) {
  for (const area of f.Chart ?? []) {
    for (const s of area.Sites ?? []) {
      if (
        !s.Panel ||
        Math.abs(s.X - f.Origin.X - viewHalfW) >= viewHalfW + siteCullX ||
        Math.abs(s.Y - f.Origin.Y - viewHalfH) >= viewHalfH + siteCullY
      ) {
        continue;
      }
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
  box(c, 9, 28, width - 18, 3, "#546471");
  box(c, 9, 28, (width - 18) * ratio(a.Ticks, a.Total), 3, mint);
  c.restore();
}
