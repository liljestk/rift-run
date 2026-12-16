// The world and aim share the canvas rectangle. Only the visible area needs a high-DPI overlay.
import type { Frame, Point } from "./scene";
import { width, height, scale } from "./art";

function offset(container: number, surface: number, focus: number) {
  return Math.round(
    Math.max(container - surface, Math.min(0, container / 2 - focus)),
  );
}

export function viewport(
  view: HTMLCanvasElement,
  f: Frame,
  eye: Point,
  w: number,
  h: number,
) {
  const me = f.Players[f.ID];
  const focus = f.Players[me.WatchID ?? ""] ?? me;
  const touch = document.body.classList.contains("touch");
  if (!touch) {
    return { x: 0, y: 0, sx: w / width, sy: h / height, touch, focus };
  }
  const sx = view.clientWidth / width;
  const sy = view.clientHeight / height;
  const x = offset(w, view.clientWidth, (focus.X - eye.X) * scale * sx);
  const y = offset(h, view.clientHeight, (focus.Y - eye.Y) * scale * sy);
  view.style.transform = `translate(${x}px,${y}px)`;
  return { x, y, sx, sy, touch, focus };
}

type OverlayState = { lastW: number; lastH: number; cleared: boolean };

export function syncOverlay(
  overlay: HTMLCanvasElement,
  ctx: CanvasRenderingContext2D,
  state: OverlayState,
  visible: boolean,
) {
  if (!visible) {
    if (!state.cleared) {
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.clearRect(0, 0, overlay.width, overlay.height);
      state.cleared = true;
    }
    return null;
  }
  const cssW = overlay.clientWidth;
  const cssH = overlay.clientHeight;
  if (cssW <= 0 || cssH <= 0) {
    return null;
  }
  const dpr = Math.min(window.devicePixelRatio || 1, 2.5);
  const pw = Math.round(cssW * dpr);
  const ph = Math.round(cssH * dpr);
  if (pw !== state.lastW || ph !== state.lastH) {
    overlay.width = pw;
    overlay.height = ph;
    state.lastW = pw;
    state.lastH = ph;
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, cssW, cssH);
  state.cleared = false;
  return { cssW, cssH };
}
