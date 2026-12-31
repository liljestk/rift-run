import type { Frame, Point } from "./scene";
import { scale } from "./art";
type Paint = CanvasRenderingContext2D;
// Preview the first visible surface. Only the server can attach a line.
export function preview(c: Paint, f: Frame, eye: Point, aim: Point) {
  const me = f.Players[f.ID];
  if (me.Anchor || me.Throw) {
    return;
  }
  const angle = Math.atan2(eye.Y + aim.Y - me.Y, eye.X + aim.X - me.X);
  for (let t = 0.25; t <= f.Reach; t += 0.25) {
    const x = me.X + t * Math.cos(angle);
    const y = me.Y + t * Math.sin(angle);
    if (
      f.Rows[Math.floor(y) - f.Origin.Y]?.[Math.floor(x) - f.Origin.X] !== "#"
    ) {
      continue;
    }
    c.save();
    c.beginPath();
    c.arc((x - eye.X) * scale, (y - eye.Y) * scale, 4, 0, Math.PI * 2);
    c.strokeStyle = "#102029";
    c.lineWidth = 2.8;
    c.stroke();
    c.strokeStyle = "#85ffed";
    c.lineWidth = 1.3;
    c.stroke();
    if (f.Real && !me.Grapple) {
      previewLine(c, f, eye, x, y, angle);
    }
    c.restore();
    return;
  }
}

// Indicate the hanging column before a throw. The actual arc can hit cover.
function previewLine(
  c: Paint,
  f: Frame,
  eye: Point,
  x: number,
  y: number,
  angle: number,
) {
  const column = x - 0.25 * Math.cos(angle);
  const start = y - 0.25 * Math.sin(angle);
  const ix = Math.floor(column) - f.Origin.X;
  let end = start;
  while (
    end - start < f.Reach &&
    f.Rows[Math.floor(end) - f.Origin.Y]?.[ix] === "."
  ) {
    end += 0.5;
  }
  c.setLineDash([3, 5]);
  c.beginPath();
  c.moveTo((column - eye.X) * scale, (start - eye.Y) * scale);
  c.lineTo((column - eye.X) * scale, (end - eye.Y) * scale);
  c.stroke();
}
