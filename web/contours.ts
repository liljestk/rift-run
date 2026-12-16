// Follow clockwise exposed tile edges and round corners within a half tile.
import { scale } from "./art";
const stride = 1024;
function edges(rows: string[]) {
  const links = new Map<number, number[]>();
  function link(a: number, b: number) {
    const list = links.get(a);
    if (list) {
      list.push(b);
    } else {
      links.set(a, [b]);
    }
  }
  rows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) {
      if (row[x] !== "#") {
        continue;
      }
      const v = y * stride + x;
      if (rows[y - 1]?.[x] !== "#") {
        link(v, v + 1);
      }
      if (row[x + 1] !== "#") {
        link(v + 1, v + stride + 1);
      }
      if (rows[y + 1]?.[x] !== "#") {
        link(v + stride + 1, v + stride);
      }
      if (row[x - 1] !== "#") {
        link(v + stride, v);
      }
    }
  });
  return links;
}

// Smooth single-tile spikes while keeping the collision silhouette within a few pixels.
function outline(path: Path2D, ring: number[], ox: number, oy: number) {
  const n = ring.length;
  for (let i = 0; i < n; i++) {
    const v = ring[i];
    const back = ring[(i + n - 1) % n];
    const ahead = ring[(i + 1) % n];
    const x = v % stride;
    const y = Math.floor(v / stride);
    const hash = Math.imul(x + ox, 83492791) ^ Math.imul(y + oy, 19349663);
    const dx = (back % stride) + (ahead % stride) - 2 * x;
    const dy = Math.floor(back / stride) + Math.floor(ahead / stride) - 2 * y;
    const px = x * scale + dx * 1.6 + ((hash & 31) - 15) * 0.096;
    const py = y * scale + dy * 1.6 + (((hash >>> 7) & 31) - 15) * 0.084;
    if (i === 0) {
      path.moveTo(px, py);
    } else {
      path.lineTo(px, py);
    }
  }
  path.closePath();
}

export function contours(rows: string[], ox: number, oy: number) {
  const links = edges(rows);
  const path = new Path2D();
  while (links.size) {
    const ring: number[] = [];
    let v = links.keys().next().value as number;
    while (links.has(v)) {
      ring.push(v);
      const list = links.get(v) as number[];
      const next = list.pop() as number;
      if (!list.length) {
        links.delete(v);
      }
      v = next;
    }
    outline(path, ring, ox, oy);
  }
  return path;
}
