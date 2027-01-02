// The survey is fixed for the life of a room. Pilot and gate positions stay live.
import type { Frame, Gate, Point } from "./scene";
import type { Landmark } from "./district";
import { exitName, exitStatus } from "./exits";
import { factionColor } from "./enemy_variety";
import {
  drawBountyRows,
  drawCrossSectionBounties,
  drawRouteBounties,
} from "./survey_bounty";
import { depthChart } from "./survey_strata";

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
  const sector = f.SectorID
    ? f.Sectors?.find((s) => s.ID === f.SectorID)
    : undefined;
  const world = sector ? sector.Name.toUpperCase() : "FROSTLINE";
  const rift = f.Deep ? ` · RIFT ${f.Deep.Code}` : "";
  const trait = traits[f.Biomes?.[idx] ?? "alpine"] ?? traits.alpine;
  const tag =
    world + rift + " / " + String(idx + 1).padStart(2, "0") + " · " + trait;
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

function drawRouteGates(c: Paint, f: Frame, w: number) {
  const finals = new Set(f.Surge?.Phase === 3 ? (f.Surge.Final ?? []) : []);
  for (const g of f.Gates) {
    c.fillStyle = g.Sealed
      ? "#ff5a72"
      : (g.SealSec ?? 0) > 0 || g.Wait
        ? gold
        : finals.has(g.ID)
          ? "#75ffdc"
          : mint;
    const gx = (w * g.X) / f.Size.X;
    const deepGate = g.Y >= deepY;
    c.fillRect(
      gx - (deepGate ? 2 : 1.5),
      deepGate ? 46 : 32,
      deepGate ? 4 : 3,
      deepGate ? 6 : 11,
    );
  }
}

function drawExitRows(
  c: Paint,
  f: Frame,
  exits: Gate[],
  width: number,
  height: number,
) {
  const me = f.Players[f.ID];
  const finals = new Set(f.Surge?.Phase === 3 ? (f.Surge.Final ?? []) : []);
  exits.forEach((g, i) => {
    const y = height - 14 - (exits.length - 1 - i) * 20;
    const isFinal = finals.has(g.ID);
    const row = exitTitle(f, g) + " · " + exitStatus(g, f.Hz, isFinal);
    c.fillStyle = g.Sealed
      ? "#ff5a72"
      : (g.SealSec ?? 0) > 0 || g.Wait
        ? gold
        : mint;
    c.font = sans;
    c.textAlign = "left";
    c.fillText(row, 16, y, width - 110);
    c.textAlign = "right";
    c.fillText(range(me, g), width - 16, y);
  });
}

function route(c: Paint, f: Frame, cur: number, w: number, now: number) {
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
    for (const s of area.Sites ?? []) {
      c.save();
      c.translate((w * s.X) / f.Size.X, 37);
      c.rotate(Math.PI / 4);
      c.fillStyle = (f.CompletedSites ?? 0) & s.Bit ? mint : gold;
      c.fillRect(-2.5, -2.5, 5, 5);
      c.restore();
    }
  });
  for (const e of f.Entryways ?? []) {
    c.fillStyle = "#88edffcc";
    c.fillRect((w * e.SurfaceX) / f.Size.X - 1, 38, 2, 7);
  }
  drawRouteGates(c, f, w);
  drawRouteBounties(c, f, w, now);
  drawRouteForts(c, f, w, now);
  if (f.Op?.SectorActive && f.Op.Target && !f.Op.Done) {
    c.save();
    c.translate((w * f.Op.Target.X) / f.Size.X, 37);
    c.rotate(Math.PI / 4);
    c.fillStyle = "#ffc84d";
    c.fillRect(-3.5, -3.5, 7, 7);
    c.restore();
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

function drawRouteForts(c: Paint, f: Frame, w: number, now: number) {
  for (const s of f.Sites ?? []) {
    if (!s.Tier || s.Tier < 2) {
      continue;
    }
    const sx = (w * s.X) / f.Size.X;
    c.save();
    c.translate(sx, 26);
    c.rotate(Math.PI / 4);
    c.fillStyle = factionColor(s.Faction) || gold;
    c.fillRect(-2.5, -2.5, 5, 5);
    c.restore();
    if (s.Contested && Math.sin(now * 0.014) > 0) {
      c.strokeStyle = "#ff5c77";
      c.lineWidth = 1.2;
      c.beginPath();
      c.arc(sx, 26, 6, 0, Math.PI * 2);
      c.stroke();
    }
  }
}

function siteNote(
  f: Frame,
  me: Frame["Players"][string],
  s: Landmark,
  done: boolean,
  down: boolean,
) {
  if (done) {
    return "Completed this raid";
  }
  const jam =
    f.Real && me.Cores && !me.Jammed && !me.HunterCleared
      ? "Jam hunter · "
      : "";
  const ok = s.ID === "mining_camp" || s.ID === "machine_depot";
  const hint = down ? "Use the fallen console on the road" : s.Hint;
  return jam + (ok ? "Resupply · " : "") + hint;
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
  c.fillText(siteNote(f, me, s, done, down), 34, y + 16, w - 48);
}

export function surveyMap(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  tp: boolean,
  now = 0,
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
  const sites = area.Sites ?? [];
  const zones = f.BountyZones ?? [];
  const height =
    deep + 132 + sites.length * 44 + exits.length * 20 + zones.length * 20;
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
  route(c, f, idx, width - 29, now);
  sites.forEach((s, i) => location(c, f, s, width, deep + 142 + i * 44));
  if (deep) {
    depthChart(c, f, idx, width, range, now);
    drawCrossSectionBounties(c, f, idx, width, now);
  }
  drawBountyRows(c, f, me, width, height, exits.length, range);
  drawExitRows(c, f, exits, width, height);
  c.restore();
}
