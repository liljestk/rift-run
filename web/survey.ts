// The survey is fixed for the life of a room. Pilot and gate positions stay live.
import type { Frame, Point } from "./scene";
import type { Landmark } from "./district";
import { exitName, exitStatus } from "./exits";

type Paint = CanvasRenderingContext2D;
const ink = "#091c29";
const ice = "#88edff";
const mint = "#8cf6c9";
const gold = "#ffd383";

function panel(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  fill: string,
) {
  c.beginPath();
  c.roundRect(x, y, w, h, 7);
  c.fillStyle = fill;
  c.fill();
}

function range(me: Point, site: Point) {
  const dir = site.X < me.X ? "←" : "→";
  return (
    dir + " " + Math.round(Math.hypot(site.X - me.X, site.Y - me.Y)) + " tiles"
  );
}

const biomeTraits: Record<string, string> = {
  alpine: "ALPINE · AVALANCHE",
  cavern: "CAVERN · ECHOES",
  canyon: "CANYON · CROSSWIND",
  volcanic: "VOLCANIC · THERMALS",
  ruins: "RUINS · BRITTLE ARCHES",
};

function header(c: Paint, f: Frame, me: Point, index: number, width: number) {
  const area = f.Chart![index];
  const biome = f.Biomes?.[index] ?? "alpine";
  const trait = biomeTraits[biome] ?? biomeTraits.alpine;
  c.textAlign = "left";
  c.font = '600 11px "IBM Plex Mono",monospace';
  c.fillStyle = ice;
  c.fillText(
    "FROSTLINE  /  " + String(index + 1).padStart(2, "0") + "  ·  " + trait,
    16,
    22,
    width - 132,
  );
  c.font = 'italic 900 26px "Barlow Condensed",sans-serif';
  c.fillStyle = "#f2fcff";
  c.fillText(area.Name.toUpperCase(), 15, 48);
  c.textAlign = "right";
  c.fillStyle = mint;
  c.font = '600 11px "IBM Plex Mono",monospace';
  c.fillText(
    f.Exit.ID
      ? f.Exit.Kind === "lift"
        ? "NEAREST LIFT"
        : f.Real
          ? "NEAREST BUNKER"
          : "NEAREST GATE"
      : "NO OPEN GATE",
    width - 16,
    22,
  );
  c.font = '700 16px "Space Grotesk",sans-serif';
  if (f.Exit.ID) {
    c.fillText(range(me, f.Exit), width - 16, 45);
  }
}

function route(c: Paint, f: Frame, me: Point, current: number, width: number) {
  const areas = f.Chart!;
  const dx = width / areas.length;
  c.save();
  c.translate(16, 60);
  c.textAlign = "center";
  areas.forEach((area, i) => {
    const x = i * dx;
    const active = i === current;
    panel(c, x, 0, dx - 3, 58, active ? "#18536a" : "#102e40");
    c.fillStyle = active ? ice : "#99b8c5";
    c.font = '600 11px "IBM Plex Mono",monospace';
    c.fillText(
      dx < 77 ? String(i + 1).padStart(2, "0") : area.Name,
      x + dx / 2 - 1,
      18,
    );
    c.fillRect(x + 4, 37, dx - 11, 1);
    for (const site of area.Sites) {
      c.save();
      c.translate((width * site.X) / f.Size.X, 37);
      c.rotate(Math.PI / 4);
      c.fillStyle = (f.CompletedSites ?? 0) & site.Bit ? mint : gold;
      c.fillRect(-2.5, -2.5, 5, 5);
      c.restore();
    }
  });
  for (const g of f.Gates) {
    c.fillStyle = g.Wait ? gold : mint;
    c.fillRect((width * g.X) / f.Size.X - 1.5, 32, 3, 11);
  }
  if (f.Case && f.Case.State !== "paid") {
    c.fillStyle = gold;
    c.fillRect((width * f.Case.X) / f.Size.X - 5, 33, 10, 8);
  }
  const px = (width * me.X) / f.Size.X;
  c.beginPath();
  c.moveTo(px, 37);
  c.lineTo(px - 5, 28);
  c.lineTo(px + 5, 28);
  c.closePath();
  c.fillStyle = ice;
  c.fill();
  c.restore();
}

function siteHint(site: Landmark, f: Frame, down: boolean) {
  const hint = down ? "Use the fallen console on the road" : site.Hint;
  const pilot = f.Players[f.ID];
  const jam = f.Real && pilot.Cores && !pilot.Jammed ? "Jam hunter · " : "";
  const resupply =
    site.ID === "mining_camp" || site.ID === "machine_depot"
      ? "Resupply · "
      : "";
  return jam + resupply + hint;
}

function location(
  c: Paint,
  site: Landmark,
  f: Frame,
  me: Point,
  width: number,
  y: number,
) {
  c.textAlign = "left";
  const done = Boolean((f.CompletedSites ?? 0) & site.Bit);
  const down = Boolean((f.FallenSites ?? 0) & site.Bit);
  c.fillStyle = done ? mint : gold;
  c.font = '700 14px "Space Grotesk",sans-serif';
  c.fillText((done ? "✓  " : "◆  ") + site.Name, 16, y);
  c.textAlign = "right";
  c.font = '600 12px "IBM Plex Mono",monospace';
  c.fillStyle = "#f3fbff";
  c.fillText(
    range(me, down && site.Backup ? site.Backup : (site.Panel ?? site)),
    width - 16,
    y,
  );
  c.textAlign = "left";
  c.font = '500 12px "Space Grotesk",sans-serif';
  c.fillStyle = "#b6d0dc";
  c.fillText(
    done ? "Completed this raid" : siteHint(site, f, down),
    34,
    y + 16,
    width - 48,
  );
}

export function surveyMap(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  touch: boolean,
) {
  if (!f.Chart?.length) {
    return;
  }
  const me = f.Players[f.ID];
  const index = Math.max(
    0,
    Math.min(
      f.Chart.length - 1,
      Math.floor((me.X / f.Size.X) * f.Chart.length),
    ),
  );
  const area = f.Chart[index];
  const inset = touch && w > h ? Math.min(196, (w - 330) / 2) : 16;
  const width = Math.min(640, Math.max(300, w - 2 * inset));
  const exits = f.Gates.filter(
    (g) => g.Kind && Math.floor((g.X * f.Chart!.length) / f.Size.X) === index,
  );
  const deep = f.Layers?.length ? 56 : 0;
  const height = deep + 132 + area.Sites.length * 44 + exits.length * 20;
  const zoom = Math.min(1, (h - 60) / height, (w - 16) / width);
  c.save();
  c.translate((w - width * zoom) / 2, (h - height * zoom) / 2);
  c.scale(zoom, zoom);
  c.shadowBlur = 22;
  c.shadowColor = "#00131e99";
  panel(c, 0, 0, width, height, ink);
  c.shadowBlur = 0;
  c.lineWidth = 1.5;
  c.strokeStyle = "#548393";
  c.stroke();
  header(c, f, me, index, width);
  route(c, f, me, index, width - 29);
  area.Sites.forEach((site, i) =>
    location(c, site, f, me, width, deep + 142 + i * 44),
  );
  if (deep) {
    depthChart(c, f, index, width);
  }
  exits.forEach((g, i) => {
    const y = height - 14 - (exits.length - 1 - i) * 20;
    c.fillStyle = g.Wait ? gold : mint;
    c.font = '700 12px "Space Grotesk",sans-serif';
    c.textAlign = "left";
    const name = f.Real && !g.Kind ? "Bunker " + g.ID : exitName(g);
    c.fillText(name + "  ·  " + exitStatus(g, f.Hz), 16, y, width - 110);
    c.textAlign = "right";
    c.fillText(range(me, g), width - 16, y);
  });
  c.restore();
}

function depthChart(c: Paint, f: Frame, index: number, width: number) {
  const me = f.Players[f.ID],
    tiers = f.Tier;
  const entry = f.Layers![index * tiers];
  if (!entry) {
    return;
  }
  c.save();
  c.translate(16, 126);
  c.textAlign = "left";
  const w = Math.min(170, width * 0.3),
    dx = w / (entry.Right - entry.Left);
  c.fillStyle = mint;
  c.fillRect(0, 0, w, 2);
  const explored = [];
  for (let i = 0; i < tiers; i++) {
    const n = index * tiers + i,
      l = f.Layers![n],
      y = (i + 1) * 14;
    c.fillStyle = "#7290a4";
    c.fillRect(0, y - 14, 2, 14);
    c.fillRect(w - 2, y - 14, 2, 14);
    if (!((me.Explored ?? 0) & (1 << n))) {
      continue;
    }
    c.fillStyle = mint;
    c.fillRect(0, y, w, 2);
    c.fillStyle = l.Hazard === 5 ? "#ff8451" : "#63caff";
    c.fillRect((l.Pool - l.Left - l.Span / 2) * dx, y - 1, l.Span * dx, 5);
    explored.push(l.Hazard === 5 ? "Lava" : "Water");
  }
  const depth = Math.max(0, Math.round(me.Y - 218));
  c.fillStyle = gold;
  c.fillRect(
    Math.min(w, Math.max(0, (me.X - entry.Left) * dx)) - 2,
    Math.min(tiers * 14, depth * 0.24) - 2,
    5,
    5,
  );
  c.font = '700 12px "Space Grotesk",sans-serif';
  c.fillStyle = "#f1fbff";
  c.fillText(
    "Depth " + depth + " · " + (explored.join(" / ") || "Unexplored"),
    w + 14,
    11,
    width - w - 48,
  );
  c.fillStyle = mint;
  c.fillText("Climb either shaft to return", w + 14, 27, width - w - 48);
  c.fillStyle = ice;
  c.fillText(
    "West shaft " + range(me, { X: entry.Left, Y: 218 }),
    w + 14,
    43,
    width - w - 48,
  );
  c.restore();
}
