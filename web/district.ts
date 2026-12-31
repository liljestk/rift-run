// Render shelter interiors behind the solid, destructible roof and wall tiles.
import { scale } from "./art";
import { biomes, biomeAt } from "./biomes";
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
export type District = {
  CompletedSites?: number;
  FallenSites?: number;
  Action?: Point & {
    Label: string;
    Ticks: number;
    Total: number;
    Amber: number;
  };
  Chart?: { Name: string; Sites: Landmark[] }[];
  Sites: (Point & { Base: boolean })[] | null;
  Compact: boolean;
  Biomes?: string[];
  Online: number;
  Materials: string[];
};

function landmarkSigns(c: Paint, f: Frame) {
  for (const area of f.Chart ?? []) {
    for (const site of area.Sites) {
      const down = (f.FallenSites ?? 0) & site.Bit;
      const panel = down && site.Backup ? site.Backup : (site.Panel ?? site);
      const x = (panel.X - f.Origin.X) * scale;
      const y = (panel.Y - f.Origin.Y) * scale;
      if (x < -100 || x > 1060 || y < 0 || y > 600) {
        continue;
      }
      c.save();
      c.translate(x, y - 38);
      c.font = '600 11px "IBM Plex Mono",monospace';
      c.textAlign = "center";
      const name = site.Name.toUpperCase();
      const span = c.measureText(name).width / 2 + 12;
      c.fillStyle = "#142a37";
      c.fillRect(-span, -13, span * 2, 20);
      c.fillStyle = "#f4be5c";
      c.fillRect(-span, -13, 4, 20);
      c.fillText(name, 1, 1);
      c.fillStyle = "#1d313e";
      c.fillRect(-span + 4, 7, 3, 39);
      c.fillRect(span - 7, 7, 3, 39);
      c.restore();
    }
  }
}

export function interiors(c: Paint, f: Frame) {
  for (const site of f.Sites ?? []) {
    const w = site.Base ? 144 : 78;
    const h = site.Base ? 120 : 72;
    c.save();
    c.translate((site.X - f.Origin.X) * scale, (site.Y - f.Origin.Y) * scale);
    const shade = c.createLinearGradient(0, -h, 0, 0);
    shade.addColorStop(0, "#101a23");
    shade.addColorStop(1, site.Base ? "#4d5152" : "#655444");
    c.fillStyle = shade;
    c.fillRect(-w, -h, 2 * w, h);
    c.fillStyle = "#151f2666";
    for (let x = -w; x < w; x += 7) {
      c.fillRect(x, -h, 1, h);
    }
    for (let x = -w + 12; x < w - 24; x += 44) {
      c.fillStyle = "#12202c";
      c.fillRect(x, -h + 16, 31, 22);
      c.fillStyle = site.Base ? "#da7658" : "#ffe2a1";
      for (let j = 0; j < 3; j++) {
        c.fillRect(x + 2 + j * 9, -h + 18, 8, 17);
      }
      c.fillStyle = "#0d131bb0";
      c.fillRect(x - 9, -h, 4, h);
    }
    detail(c, w, h, site.Base);
    c.fillStyle = "#0008";
    c.fillRect(-w, -h + 2, 2 * w, 10);
    c.font = "bold 11px monospace";
    c.fillStyle = "#f1ddbd";
    c.fillText(
      site.Base ? "RESTRICTED  //  VAULT" : "SHELTER",
      -w + 14,
      -h + 52,
    );
    c.restore();
  }
  landmarkSigns(c, f);
}

export function materials(c: Paint, f: Frame) {
  const style = biomes[biomeAt(f)];
  for (let y = 0; y < f.Materials.length; y++) {
    const row = f.Materials[y];
    const py = y * scale;
    let x = 0;
    while (x < row.length) {
      const ch = row.charCodeAt(x);
      if (ch !== 97 && ch !== 115 && ch !== 98) {
        x++;
        continue;
      }
      const start = x;
      while (x < row.length && row.charCodeAt(x) === ch) {
        x++;
      }
      const w = (x - start) * scale;
      c.fillStyle =
        ch === 97 ? style.sand : ch === 98 ? style.brick : style.cap;
      c.fillRect(start * scale, py, w, scale);
      c.fillStyle = ch === 97 ? style.sandEdge : style.capEdge;
      c.fillRect(start * scale, py, w, 1.3);
    }
  }
}

function detail(c: Paint, w: number, h: number, base: boolean) {
  c.fillStyle = "#1d252c";
  c.fillRect(w - 44, -25, 27, 25);
  c.fillStyle = "#495255";
  c.fillRect(w - 42, -23, 23, 23);
  c.fillStyle = "#efb477";
  c.fillRect(w - 25, -14, 3, 2);
  for (let x = -w + 20; x < w; x += 44) {
    const glow = c.createRadialGradient(x + 5, 26 - h, 1, x + 5, 26 - h, 42);
    glow.addColorStop(0, base ? "#ff562247" : "#ffbd624f");
    glow.addColorStop(1, "#ffaa4400");
    c.fillStyle = glow;
    c.fillRect(x - 37, -h, 84, 72);
  }
  c.strokeStyle = "#121a20";
  c.lineWidth = 1.6;
  c.beginPath();
  c.moveTo(-w, -h + 6);
  c.quadraticCurveTo(0, -h + 28, w, -h + 6);
  c.stroke();
  c.fillStyle = "#0d131b70";
  c.fillRect(-w, -5, w * 2, 5);
}
