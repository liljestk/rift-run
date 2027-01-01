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
    c.translate(680, 490);
    c.globalAlpha = 0.62;
  }
  c.fillStyle = "#09151dc2";
  c.fillRect(0, 0, 240, 26);
  c.strokeStyle = "#d9e7e91f";
  for (let x = 1; x < 238; x += 12) {
    c.strokeRect(x, 1, 12, 24);
  }
  if (f.Chart) {
    c.fillStyle = "#91dbff";
    for (const area of f.Chart) {
      for (const site of area.Sites ?? []) {
        c.fillRect((238 * site.X) / f.Size.X - 1, 5, 2, 3);
      }
    }
  }
  if (f.Compact) {
    c.fillStyle = "#ec8affb0";
    c.fillRect(116, 9, 8, 7);
  }
  for (const g of f.Gates) {
    c.fillStyle = g.Wait ? "#ffbb71" : "#78ffd2";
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
  if (document.body.classList.contains("touch") || me.Status !== "live") {
    return;
  }
  if (showMap && f.Chart) {
    return;
  }
  drawStrip(c, f, me, showMap, now);
}

export function touchMap(
  c: Paint,
  f: Frame,
  now: number,
  w: number,
  h: number,
) {
  const me = f.Players[f.ID];
  const zoom = Math.min(1.35, (w - (w > 580 ? 280 : 32)) / 480);
  const gate = Math.round(Math.hypot(me.X - f.Exit.X, me.Y - f.Exit.Y));
  c.save();
  c.translate(w / 2, h / 2);
  c.fillStyle = "#07182ff5";
  c.beginPath();
  c.roundRect(
    -240 * zoom - 8,
    -26 * zoom - 25,
    480 * zoom + 16,
    52 * zoom + 50,
    12,
  );
  c.fill();
  c.textAlign = "center";
  c.font = '700 12px "Space Grotesk",sans-serif';
  c.fillStyle = "#83edff";
  c.fillText(
    (f.Compact ? "Vault Run" : "Frontier") + "   /   " + f.Online + " online",
    0,
    -26 * zoom - 8,
  );
  c.fillStyle = "#84ffd4";
  c.fillText(
    "◆ You     • Gates     /     Nearest gate " + gate + " tiles",
    0,
    26 * zoom + 16,
  );
  c.restore();
  c.save();
  c.translate(w / 2, h / 2);
  c.scale(zoom, zoom);
  c.translate(-458, -241);
  drawStrip(c, f, f.Players[f.ID], true, now);
  c.restore();
}
