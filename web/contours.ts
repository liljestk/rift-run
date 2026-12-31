// Follow clockwise exposed tile edges and round corners within a half tile.
import { scale } from "./art";

const stride = 256;
const maxVerts = stride * 128;
const deg = new Uint8Array(maxVerts);
const out0 = new Int32Array(maxVerts);
const out1 = new Int32Array(maxVerts);
const active = new Int32Array(32768);
const ring = new Int32Array(32768);

function collectEdges(rows: string[]) {
  let count = 0;
  function link(a: number, b: number) {
    const d = deg[a];
    if (d === 0) {
      active[count++] = a;
      out0[a] = b;
      deg[a] = 1;
    } else if (d === 1) {
      out1[a] = b;
      deg[a] = 2;
    }
  }
  const h = rows.length;
  for (let y = 0; y < h; y++) {
    const row = rows[y];
    const up = rows[y - 1];
    const down = rows[y + 1];
    const rowBase = y * stride;
    for (let x = 0, w = row.length; x < w; x++) {
      if (row.charCodeAt(x) !== 35) {
        continue;
      }
      const v = rowBase + x;
      if (!up || up.charCodeAt(x) !== 35) {
        link(v, v + 1);
      }
      if (x + 1 >= w || row.charCodeAt(x + 1) !== 35) {
        link(v + 1, v + stride + 1);
      }
      if (!down || down.charCodeAt(x) !== 35) {
        link(v + stride + 1, v + stride);
      }
      if (x === 0 || row.charCodeAt(x - 1) !== 35) {
        link(v + stride, v);
      }
    }
  }
  return count;
}

// Smooth single-tile spikes while keeping the collision silhouette within a few pixels.
function outline(path: Path2D, n: number, ox: number, oy: number) {
  for (let i = 0; i < n; i++) {
    const v = ring[i];
    const back = ring[(i + n - 1) % n];
    const ahead = ring[(i + 1) % n];
    const x = v & 255;
    const y = v >> 8;
    const hash = Math.imul(x + ox, 83492791) ^ Math.imul(y + oy, 19349663);
    const dx = (back & 255) + (ahead & 255) - 2 * x;
    const dy = (back >> 8) + (ahead >> 8) - 2 * y;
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
  const count = collectEdges(rows);
  const path = new Path2D();
  for (let i = 0; i < count; i++) {
    const start = active[i];
    while (deg[start] > 0) {
      let len = 0;
      let v = start;
      while (deg[v] > 0) {
        ring[len++] = v;
        const d = --deg[v];
        v = d === 1 ? out1[v] : out0[v];
      }
      outline(path, len, ox, oy);
    }
  }
  return path;
}
