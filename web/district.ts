// Render shelter interiors behind the solid, destructible roof and wall tiles.
import { scale } from "./art";
import { biomes, biomeAt } from "./biomes";
import type { Frame, Point } from "./scene";
type Paint = CanvasRenderingContext2D;
export type District = {
  Sites: (Point & { Base: boolean })[] | null;
  Compact: boolean;
  Biomes?: string[];
  Online: number;
  Materials: string[];
};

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
}

export function materials(c: Paint, f: Frame) {
  const style = biomes[biomeAt(f)];
  f.Materials.forEach((row, y) => {
    for (const run of row.matchAll(/a+|s+|b+/g)) {
      const x = run.index * scale;
      const w = run[0].length * scale;
      const kind = run[0][0];
      c.fillStyle =
        kind === "a" ? style.sand : kind === "b" ? style.brick : style.cap;
      c.fillRect(x, y * scale, w, scale);
      c.fillStyle = kind === "a" ? style.sandEdge : style.capEdge;
      c.fillRect(x, y * scale, w, 1.3);
    }
  });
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
