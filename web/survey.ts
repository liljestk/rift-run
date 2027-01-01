// The survey is fixed for the life of a room. Pilot and gate positions stay live.
import type { Frame, Gate, Point } from "./scene";
import type { Landmark } from "./district";
import { exitName, exitStatus } from "./exits";

type Paint = CanvasRenderingContext2D;
const ink = "#091c29";
const ice = "#88edff";
const mint = "#8cf6c9";
const gold = "#ffd383";
const deepY = 380;
const mono = '600 11px "IBM Plex Mono",monospace';
const sans = '700 12px "Space Grotesk",sans-serif';

const traits: Record<string, string> = {
  alpine: "ALPINE · AVALANCHE",
  cavern: "CAVERN · ECHOES",
  canyon: "CANYON · CROSSWIND",
  volcanic: "VOLCANIC · THERMALS",
  ruins: "RUINS · BRITTLE ARCHES",
};

function box(c: Paint, x: number, y: number, w: number, h: number) {
  c.beginPath();
  c.roundRect(x, y, w, h, 7);
  c.fill();
}
function range(me: Point, pt: Point) {
  const d = Math.round(Math.hypot(pt.X - me.X, pt.Y - me.Y));
  return (pt.X < me.X ? "← " : "→ ") + d + " tiles";
}
function exitTag(f: Frame) {
  if (!f.Exit.ID) {
    return "NO OPEN GATE";
  }
  if (f.Exit.Kind === "lift") {
    return f.Exit.Y >= deepY ? "DEEP LIFT" : "NEAREST LIFT";
  }
  return f.Real ? "NEAREST BUNKER" : "NEAREST GATE";
}
function exitTitle(f: Frame, g: Gate) {
  if (f.Real && !g.Kind) {
    return "Bunker " + g.ID;
  }
  return g.Kind === "lift" && g.Y >= deepY ? "Deep lift" : exitName(g);
}

function header(c: Paint, f: Frame, idx: number, w: number) {
  const me = f.Players[f.ID];
  const area = f.Chart![idx];
  const trait = traits[f.Biomes?.[idx] ?? "alpine"] ?? traits.alpine;
  const tag = "FROSTLINE / " + String(idx + 1).padStart(2, "0") + " · " + trait;
  c.textAlign = "left";
  c.font = mono;
  c.fillStyle = ice;
  c.fillText(tag, 16, 22, w - 132);
  c.font = 'italic 900 26px "Barlow Condensed",sans-serif';
  c.fillStyle = "#f2fcff";
  c.fillText(area.Name.toUpperCase(), 15, 48);
  c.textAlign = "right";
  c.fillStyle = mint;
  c.font = mono;
  c.fillText(exitTag(f), w - 16, 22);
  c.font = '700 16px "Space Grotesk",sans-serif';
  if (f.Exit.ID) {
    c.fillText(range(me, f.Exit), w - 16, 45);
  }
}

function route(c: Paint, f: Frame, cur: number, w: number) {
  const me = f.Players[f.ID];
  const areas = f.Chart!;
  const dx = w / areas.length;
  c.save();
  c.translate(16, 60);
  c.textAlign = "center";
  areas.forEach((area, i) => {
    const x = i * dx;
    const on = i === cur;
    c.fillStyle = on ? "#18536a" : "#102e40";
    box(c, x, 0, dx - 3, 58);
    c.fillStyle = on ? ice : "#99b8c5";
    c.font = mono;
    const lbl = dx < 77 ? String(i + 1).padStart(2, "0") : area.Name;
    c.fillText(lbl, x + dx / 2 - 1, 18);
    c.fillRect(x + 4, 37, dx - 11, 1);
    for (const s of area.Sites) {
      c.save();
      c.translate((w * s.X) / f.Size.X, 37);
      c.rotate(Math.PI / 4);
      c.fillStyle = (f.CompletedSites ?? 0) & s.Bit ? mint : gold;
      c.fillRect(-2.5, -2.5, 5, 5);
      c.restore();
    }
  });
  for (const g of f.Gates) {
    c.fillStyle = g.Wait ? gold : mint;
    const gx = (w * g.X) / f.Size.X;
    if (g.Y >= deepY) {
      c.fillRect(gx - 2, 46, 4, 6);
    } else {
      c.fillRect(gx - 1.5, 32, 3, 11);
    }
  }
  if (f.Case && f.Case.State !== "paid") {
    c.fillStyle = gold;
    c.fillRect((w * f.Case.X) / f.Size.X - 5, 33, 10, 8);
  }
  const px = (w * me.X) / f.Size.X;
  c.beginPath();
  c.moveTo(px, 37);
  c.lineTo(px - 5, 28);
  c.lineTo(px + 5, 28);
  c.closePath();
  c.fillStyle = ice;
  c.fill();
  c.restore();
}

function location(c: Paint, f: Frame, s: Landmark, w: number, y: number) {
  const me = f.Players[f.ID];
  const done = Boolean((f.CompletedSites ?? 0) & s.Bit);
  const down = Boolean((f.FallenSites ?? 0) & s.Bit);
  c.textAlign = "left";
  c.fillStyle = done ? mint : gold;
  c.font = '700 14px "Space Grotesk",sans-serif';
  c.fillText((done ? "✓  " : "◆  ") + s.Name, 16, y);
  c.textAlign = "right";
  c.font = '600 12px "IBM Plex Mono",monospace';
  c.fillStyle = "#f3fbff";
  const pt = down && s.Backup ? s.Backup : (s.Panel ?? s);
  c.fillText(range(me, pt), w - 16, y);
  c.textAlign = "left";
  c.font = '500 12px "Space Grotesk",sans-serif';
  c.fillStyle = "#b6d0dc";
  const jam = f.Real && me.Cores && !me.Jammed ? "Jam hunter · " : "";
  const ok = s.ID === "mining_camp" || s.ID === "machine_depot";
  const hint = down ? "Use the fallen console on the road" : s.Hint;
  const note = done
    ? "Completed this raid"
    : jam + (ok ? "Resupply · " : "") + hint;
  c.fillText(note, 34, y + 16, w - 48);
}

function drawBands(c: Paint, f: Frame, idx: number, w: number, h: number) {
  const maxY = Math.max(450, f.Size.Y);
  const magma = !f.Real || f.Tier >= 3;
  const cuts = [0, 262, 490, 700, maxY];
  const col = ["#1b4557", "#153647", "#122738", magma ? "#3b1d20" : "#0f1f2f"];
  for (let i = 0; i < 4; i++) {
    const y0 = (cuts[i] / maxY) * h;
    const y1 = (Math.min(maxY, cuts[i + 1]) / maxY) * h;
    c.fillStyle = col[i];
    c.fillRect(0, y0, w, Math.max(1, y1 - y0));
    c.fillStyle = "#3a6578";
    c.fillRect(0, y0, w, 1);
  }
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  for (const g of f.Gates) {
    if (g.Kind === "lift" && g.Y >= deepY && g.X >= x0 && g.X < x0 + dw) {
      c.fillStyle = g.Wait ? gold : mint;
      c.fillRect(((g.X - x0) / dw) * w - 2, (g.Y / maxY) * h - 2, 5, 5);
    }
  }
}

function drawLayers(c: Paint, f: Frame, idx: number, w: number, h: number) {
  const seen: string[] = [];
  if (!f.Layers?.length || f.Tier <= 0) {
    return seen;
  }
  const me = f.Players[f.ID];
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  const maxY = Math.max(450, f.Size.Y);
  const sy = (218 / maxY) * h;
  for (let i = 0; i < f.Tier; i++) {
    const n = idx * f.Tier + i;
    const l = f.Layers[n];
    if (!l) {
      continue;
    }
    const y = (l.Floor / maxY) * h;
    const lx = ((l.Left - x0) / dw) * w;
    const rx = ((l.Right - x0) / dw) * w;
    c.fillStyle = "#7290a4";
    c.fillRect(lx, sy, 1.5, Math.max(2, y - sy));
    c.fillRect(rx, sy, 1.5, Math.max(2, y - sy));
    if (!((me.Explored ?? 0) & (1 << n))) {
      continue;
    }
    c.fillStyle = mint;
    c.fillRect(lx, y, Math.max(4, rx - lx), 1.5);
    c.fillStyle = l.Hazard === 5 ? "#ff8451" : "#63caff";
    const px = ((l.Pool - l.Span / 2 - x0) / dw) * w;
    c.fillRect(px, y - 1, Math.max(3, (l.Span / dw) * w), 3);
    seen.push(l.Hazard === 5 ? "Lava" : "Water");
  }
  return seen;
}

function depthChart(c: Paint, f: Frame, idx: number, width: number) {
  const me = f.Players[f.ID];
  const dw = f.Size.X / f.Chart!.length;
  const x0 = idx * dw;
  const maxY = Math.max(450, f.Size.Y);
  const magma = !f.Real || f.Tier >= 3;
  const w = Math.min(176, width * 0.31);
  const h = 56;
  c.save();
  c.translate(16, 126);
  c.textAlign = "left";
  drawBands(c, f, idx, w, h);
  const seen = drawLayers(c, f, idx, w, h);
  const mx = Math.min(w - 3, Math.max(2, ((me.X - x0) / dw) * w));
  const my = Math.min(h - 3, Math.max(2, (me.Y / maxY) * h));
  c.fillStyle = gold;
  c.fillRect(mx - 2.5, my - 2.5, 5, 5);
  const m = Math.round(Math.max(0, me.Y - 218) * 0.6);
  const last = magma ? "Magma Core" : "Abyssal";
  const z = ["Surface", "Upper Caves", "Deep Caverns", last];
  const zi = me.Y < 262 ? 0 : me.Y < 490 ? 1 : me.Y < 700 ? 2 : 3;
  const tx = w + 14;
  const tw = width - w - 48;
  c.font = sans;
  c.fillStyle = "#f1fbff";
  c.fillText(z[zi] + " · " + m + "m", tx, 13, tw);
  c.fillStyle = mint;
  const def = magma ? "4 Strata · Water & Magma" : "4 Strata · Flooded Caverns";
  c.fillText(seen.length ? "Explored: " + seen.join(" / ") : def, tx, 31, tw);
  const lift = f.Gates.find(
    (g) => g.Kind === "lift" && g.Y >= deepY && g.X >= x0 && g.X < x0 + dw,
  );
  const ent = f.Layers?.[idx * f.Tier];
  const sh = ent ? "West shaft " + range(me, { X: ent.Left, Y: 218 }) : "";
  const cue = lift ? "Deep lift " + range(me, lift) : sh || "Deep lifts";
  c.fillStyle = ice;
  c.fillText(cue, tx, 49, tw);
  c.restore();
}

export function surveyMap(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  tp: boolean,
) {
  if (!f.Chart?.length) {
    return;
  }
  const me = f.Players[f.ID];
  const raw = Math.floor((me.X / f.Size.X) * f.Chart.length);
  const idx = Math.max(0, Math.min(f.Chart.length - 1, raw));
  const area = f.Chart[idx];
  const inset = tp && w > h ? Math.min(196, (w - 330) / 2) : 16;
  const width = Math.min(640, Math.max(300, w - 2 * inset));
  const inIdx = (g: Gate) =>
    g.Kind && Math.floor((g.X * f.Chart!.length) / f.Size.X) === idx;
  const exits = f.Gates.filter(inIdx);
  const deep = f.Size.Y > 400 || f.Layers?.length ? 70 : 0;
  const height = deep + 132 + area.Sites.length * 44 + exits.length * 20;
  const zoom = Math.min(1, (h - 60) / height, (w - 16) / width);
  c.save();
  c.translate((w - width * zoom) / 2, (h - height * zoom) / 2);
  c.scale(zoom, zoom);
  c.shadowBlur = 22;
  c.shadowColor = "#00131e99";
  c.fillStyle = ink;
  box(c, 0, 0, width, height);
  c.shadowBlur = 0;
  c.lineWidth = 1.5;
  c.strokeStyle = "#548393";
  c.stroke();
  header(c, f, idx, width);
  route(c, f, idx, width - 29);
  area.Sites.forEach((s, i) => location(c, f, s, width, deep + 142 + i * 44));
  if (deep) {
    depthChart(c, f, idx, width);
  }
  exits.forEach((g, i) => {
    const y = height - 14 - (exits.length - 1 - i) * 20;
    const row = exitTitle(f, g) + " · " + exitStatus(g, f.Hz);
    c.fillStyle = g.Wait ? gold : mint;
    c.font = sans;
    c.textAlign = "left";
    c.fillText(row, 16, y, width - 110);
    c.textAlign = "right";
    c.fillText(range(me, g), width - 16, y);
  });
  c.restore();
}
