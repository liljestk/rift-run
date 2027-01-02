// Render shelter interiors behind solid destructible tiles and textured terrain material strips.
import { scale, renderScale } from "./art";
import { biomes, biomeAt } from "./biomes";
import { materialPatterns } from "./terrain_textures";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

export type Landmark = Point & {
  ID: string;
  Name: string;
  Hint: string;
  Action: string;
  Bit: number;
  Panel: Point;
  Backup?: Point;
  Cuts?: Point[];
};

export type SiteView = Point & {
  Base: boolean;
  ID?: number;
  Span?: number;
  Height?: number;
  Tier?: number;
  Style?: number;
  Faction?: number;
  Alarm?: number;
  Contested?: boolean;
  AlarmPos?: Point;
  BreachPts?: Point[];
};

export type District = {
  CompletedSites?: number;
  FallenSites?: number;
  Action?: Point & {
    Label: string;
    Ticks: number;
    Total: number;
    Amber: number;
  };
  Chart?: { Name: string; Sites: Landmark[] | null }[];
  Sites: SiteView[] | null;
  Compact: boolean;
  Biomes?: string[];
  Online: number;
  Materials: string[];
};

function landmarkSigns(c: Paint, f: Frame) {
  for (const area of f.Chart ?? []) {
    for (const site of area.Sites ?? []) {
      const down = (f.FallenSites ?? 0) & site.Bit;
      const panel = down && site.Backup ? site.Backup : (site.Panel ?? site);
      const x = (panel.X - f.Origin.X) * scale;
      const y = (panel.Y - f.Origin.Y) * scale;
      if (x < -100 || x > 1120 || y < -60 || y > 640) {
        continue;
      }
      c.save();
      c.translate(x, y - 38);
      c.font = '600 10.5px "IBM Plex Mono",monospace';
      c.textAlign = "center";
      const name = site.Name.toUpperCase();
      const span = c.measureText(name).width / 2 + 13;
      c.fillStyle = "#1a242c";
      c.fillRect(-span + 4, 7, 3.5, 39);
      c.fillRect(span - 7.5, 7, 3.5, 39);
      c.fillStyle = "#50606b66";
      c.fillRect(-span + 4, 7, 1, 39);
      c.fillRect(span - 7.5, 7, 1, 39);
      c.fillStyle = "#131e27";
      c.fillRect(-span, -13, span * 2, 20);
      c.strokeStyle = "#5e707d88";
      c.lineWidth = 1;
      c.strokeRect(-span + 0.5, -12.5, span * 2 - 1, 19);
      c.fillStyle = "#d99d3e";
      c.fillRect(-span + 1, -12, 3.5, 18);
      c.fillStyle = "#e4d9c3";
      c.fillText(name, 2, 1);
      c.restore();
    }
  }
}

function corrugatedWall(c: Paint, w: number, h: number, base: boolean) {
  const wall = c.createLinearGradient(0, -h, 0, 0);
  wall.addColorStop(0, "#10171e");
  wall.addColorStop(0.42, base ? "#2a3136" : "#3a3530");
  wall.addColorStop(0.86, base ? "#20262b" : "#2c2824");
  wall.addColorStop(1, "#13181d");
  c.fillStyle = wall;
  c.fillRect(-w, -h, 2 * w, h);
  for (let x = -w; x < w; x += 6) {
    c.fillStyle = "#080c1044";
    c.fillRect(x, -h, 2, h);
    c.fillStyle = "#9ab0bd16";
    c.fillRect(x + 2, -h, 1, h);
  }
  c.fillStyle = "#090e135c";
  c.fillRect(-w, -h * 0.52, 2 * w, 2);
  c.fillStyle = "#b9cbd614";
  c.fillRect(-w, -h * 0.52 + 2, 2 * w, 1);
}

function stanchionsAndPipes(c: Paint, w: number, h: number, base: boolean) {
  const step = base ? 48 : 44;
  for (let x = -w + 18; x < w - 16; x += step) {
    c.fillStyle = "#141c23";
    c.fillRect(x - 4, -h, 8, h);
    c.fillStyle = "#3f4b54";
    c.fillRect(x - 2, -h, 3, h);
    c.fillStyle = "#7a8d9a38";
    c.fillRect(x - 2, -h, 1, h);
    c.fillStyle = "#1e272e";
    c.fillRect(x - 6, -9, 12, 4);
  }
  c.fillStyle = "#2b363e";
  c.fillRect(-w, -h + 10, 2 * w, 4);
  c.fillStyle = "#7c8f9c3d";
  c.fillRect(-w, -h + 10, 2 * w, 1.2);
  c.fillStyle = "#141b21";
  c.fillRect(-w, -h + 16, 2 * w, 2.5);
  c.strokeStyle = "#11171dcc";
  c.lineWidth = 1.4;
  c.beginPath();
  c.moveTo(-w + 4, -h + 14);
  c.quadraticCurveTo(0, -h + 30, w - 4, -h + 14);
  c.stroke();
}

function windowsAndLamps(c: Paint, w: number, h: number, base: boolean) {
  const step = base ? 48 : 44;
  for (let x = -w + 30; x < w - 34; x += step) {
    c.fillStyle = "#0e161d";
    c.fillRect(x, -h + 24, 28, 18);
    c.fillStyle = base ? "#4f3229" : "#4b4a42";
    c.fillRect(x + 2, -h + 26, 24, 14);
    c.fillStyle = base ? "#b9644466" : "#d9ba8266";
    c.fillRect(x + 3, -h + 27, 22, 5);
    c.fillStyle = "#18232c";
    c.fillRect(x + 13, -h + 25, 2, 16);
    c.fillRect(x + 2, -h + 32, 24, 1.5);
    const lx = x + 14;
    const ly = -h + 19;
    const glow = c.createRadialGradient(lx, ly + 2, 1, lx, ly + 6, 48);
    glow.addColorStop(0, base ? "#ff9c6380" : "#ffd89688");
    glow.addColorStop(0.35, base ? "#e863322e" : "#f0a95434");
    glow.addColorStop(1, "#ff993300");
    c.fillStyle = glow;
    c.fillRect(lx - 48, -h, 96, h);
    c.fillStyle = "#1d272f";
    c.fillRect(lx - 5, ly - 3, 10, 3);
    c.fillStyle = base ? "#ffc699" : "#fff1c7";
    c.fillRect(lx - 2.5, ly, 5, 2.5);
  }
}

function floorAndBulkhead(c: Paint, w: number, h: number, base: boolean) {
  c.fillStyle = "#1b232a";
  c.fillRect(w - 44, -31, 28, 26);
  c.fillStyle = "#3a454d";
  c.fillRect(w - 41, -28, 22, 23);
  c.fillStyle = "#222c33";
  c.fillRect(w - 39, -25, 18, 9);
  c.strokeStyle = "#80939f66";
  c.lineWidth = 1;
  c.strokeRect(w - 40.5, -27.5, 21, 22);
  c.fillStyle = "#d99e57";
  c.beginPath();
  c.arc(w - 24, -15, 2.2, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#3e484f";
  c.fillRect(-w, -5, 2 * w, 5);
  c.fillStyle = "#8a9aa444";
  c.fillRect(-w, -5, 2 * w, 1.2);
  c.fillStyle = "#080d127a";
  c.fillRect(-w, -h, 2 * w, 9);
  c.font = '600 9.5px "IBM Plex Mono",monospace';
  c.fillStyle = "#d4cbb888";
  c.fillText(
    base ? "SECTOR // REINFORCED VAULT" : "OUTPOST SHELTER",
    -w + 26,
    -h + 52,
  );
}

export function interiors(c: Paint, f: Frame) {
  for (const site of f.Sites ?? []) {
    const w = site.Span ? site.Span * scale : site.Base ? 144 : 78;
    const h = site.Height ? site.Height * scale : site.Base ? 120 : 72;
    c.save();
    c.translate((site.X - f.Origin.X) * scale, (site.Y - f.Origin.Y) * scale);
    corrugatedWall(c, w, h, site.Base);
    stanchionsAndPipes(c, w, h, site.Base);
    windowsAndLamps(c, w, h, site.Base);
    floorAndBulkhead(c, w, h, site.Base);
    c.restore();
  }
  landmarkSigns(c, f);
}

function edgeTrim(
  c: Paint,
  f: Frame,
  y: number,
  start: number,
  end: number,
  ch: number,
  topColor: string,
) {
  const above = f.Materials[y - 1];
  const below = f.Materials[y + 1];
  const py = y * scale;
  let x = start;
  while (x < end) {
    const topExposed = !above || above.charCodeAt(x) !== ch;
    const botExposed = !below || below.charCodeAt(x) !== ch;
    const runStart = x;
    while (
      x < end &&
      (!above || above.charCodeAt(x) !== ch) === topExposed &&
      (!below || below.charCodeAt(x) !== ch) === botExposed
    ) {
      x++;
    }
    const rx = runStart * scale;
    const rw = (x - runStart) * scale;
    if (topExposed) {
      c.fillStyle = topColor;
      c.fillRect(rx, py, rw, 1.5);
    }
    if (botExposed) {
      c.fillStyle = ch === 98 || ch === 118 ? "#060b1052" : "#070d1438";
      c.fillRect(rx, py + scale - 1.4, rw, 1.4);
    }
  }
}

export function materials(c: Paint, f: Frame) {
  const style = biomes[biomeAt(f)];
  const patterns = materialPatterns(c, style);
  const texScale = 1 / renderScale;
  const shift = new DOMMatrix()
    .translate(-f.Origin.X * scale, -f.Origin.Y * scale)
    .scale(texScale, texScale);
  patterns.brick.setTransform(shift);
  patterns.cap.setTransform(shift);
  patterns.sand.setTransform(shift);
  patterns.vault.setTransform(shift);
  for (let y = 0; y < f.Materials.length; y++) {
    const row = f.Materials[y];
    const py = y * scale;
    let x = 0;
    while (x < row.length) {
      const ch = row.charCodeAt(x);
      if (ch !== 97 && ch !== 115 && ch !== 98 && ch !== 118) {
        x++;
        continue;
      }
      const start = x;
      while (x < row.length && row.charCodeAt(x) === ch) {
        x++;
      }
      const w = (x - start) * scale;
      c.fillStyle =
        ch === 97
          ? patterns.sand
          : ch === 98
            ? patterns.brick
            : ch === 118
              ? patterns.vault
              : patterns.cap;
      c.fillRect(start * scale, py, w, scale);
      const top =
        ch === 97
          ? style.sandEdge
          : ch === 98
            ? "#d8e6ef33"
            : ch === 118
              ? "#c98b3cb3"
              : style.capEdge;
      edgeTrim(c, f, y, start, x, ch, top);
    }
  }
}
