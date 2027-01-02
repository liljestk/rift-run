// Direct GPU-accelerated Canvas2D compositor with cached background/terrain layers.
import {
  surface,
  renderScale,
  width,
  height,
  terrainWidth,
  terrainHeight,
  camWidth,
  camHeight,
} from "./art";

export type Layer = {
  ctx: CanvasRenderingContext2D;
  w: number;
  h: number;
  position: { x: number; y: number };
  scale: number;
  visible: boolean;
};

function makeLayer(w = width, h = height, dpr = renderScale): Layer {
  return {
    ctx: surface(w * dpr, h * dpr),
    w,
    h,
    position: { x: 0, y: 0 },
    scale: 1,
    visible: true,
  };
}

// Drop framebuffer resolution only after sustained misses on software/slow devices.
function pacing(canvas: HTMLCanvasElement) {
  const fullW = width * renderScale;
  const fullH = height * renderScale;
  let started = 0;
  let count = 0;
  let misses = 0;
  let wasLive = false;
  let reduced = false;
  return {
    step(now: number, live: boolean) {
      if (!live || !wasLive || !started || now - started > 1800) {
        wasLive = live;
        started = now;
        count = 0;
        misses = 0;
        if (reduced && !live) {
          canvas.width = fullW;
          canvas.height = fullH;
          reduced = false;
        }
        return reduced;
      }
      count++;
      const span = now - started;
      if (span < 850) {
        return reduced;
      }
      const rate = (count * 1000) / span;
      misses = rate < 45 ? misses + 1 : 0;
      if (!reduced && misses >= 2) {
        canvas.width = 1280;
        canvas.height = 720;
        reduced = true;
      }
      started = now;
      count = 0;
      return reduced;
    },
  };
}

export function compositor(canvas: HTMLCanvasElement) {
  const camera = { x: 0, y: 0 };
  const background = makeLayer();
  const terrain = makeLayer(terrainWidth, terrainHeight);
  canvas.width = width * renderScale;
  canvas.height = height * renderScale;
  const ctx = canvas.getContext("2d", { alpha: false });
  if (!ctx) {
    throw Error("Canvas unavailable");
  }
  canvas.dataset.renderer = "2d";
  const pacer = pacing(canvas);

  const blit = (l: Layer) => {
    if (!l.visible) {
      return;
    }
    const w = l.w * l.scale;
    const h = l.h * l.scale;
    const x = (camWidth - w) / 2 + l.position.x - camera.x;
    const y = (camHeight - h) / 2 - l.position.y + camera.y;
    ctx.drawImage(l.ctx.canvas, x, y, w, h);
  };

  return {
    background,
    terrain,
    camera,
    render(drawDynamic?: (c: CanvasRenderingContext2D) => void) {
      const sx = canvas.width / camWidth;
      const sy = canvas.height / camHeight;
      ctx.globalCompositeOperation = "source-over";
      ctx.globalAlpha = 1;
      ctx.setTransform(sx, 0, 0, sy, 0, 0);
      blit(background);
      blit(terrain);
      if (drawDynamic) {
        ctx.save();
        ctx.translate(-camera.x, camera.y);
        try {
          drawDynamic(ctx);
        } finally {
          ctx.restore();
        }
      }
    },
    pace: pacer.step,
  };
}
