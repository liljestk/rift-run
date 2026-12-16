// World-space survey strip rendered in the HUD corner or expanded map view.
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

function drawStrip(
  c: Paint,
  f: Frame,
  me: Point,
  showMap: boolean,
  now: number,
) {
  c.save();
  if (showMap) {
    c.translate(218, 215);
    c.scale(2, 2);
  } else {
    c.translate(698, 502);
    c.globalAlpha = 0.62;
  }
  c.fillStyle = "#09151dc2";
  c.fillRect(0, 0, 240, 26);
  c.strokeStyle = "#d9e7e91f";
  for (let x = 1; x < 238; x += 12) {
    c.strokeRect(x, 1, 12, 24);
  }
  if (f.Compact) {
    c.fillStyle = "#ec8affb0";
    c.fillRect(116, 9, 8, 7);
  }
  for (const g of f.Gates) {
    c.fillStyle = "#78ffd2";
    c.fillRect((238 * g.X) / f.Size.X - 1.5, (23 * g.Y) / f.Size.Y, 3, 3);
  }
  if (f.Carrier) {
    c.fillStyle = "#ff55c6";
    const pulse = 3 + Math.sin(now * 0.01) * 1.4;
    c.beginPath();
    c.arc(
      (238 * f.Carrier.X) / f.Size.X,
      (23 * f.Carrier.Y) / f.Size.Y + 1,
      pulse,
      0,
      Math.PI * 2,
    );
    c.fill();
  }
  c.fillStyle = "#ffa444";
  c.fillRect((238 * me.X) / f.Size.X - 2, (23 * me.Y) / f.Size.Y - 1, 4, 5);
  c.restore();
}

export function navigation(c: Paint, f: Frame, showMap: boolean, now: number) {
  const me = f.Players[f.ID];
  if (me.Status !== "live") {
    return;
  }
  drawStrip(c, f, me, showMap, now);
}
