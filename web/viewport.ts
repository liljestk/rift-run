// The world and aim share the canvas rectangle. Only the visible area needs a high-DPI overlay.
import type { Frame, Point } from "./scene";
import { camWidth, camHeight, scale } from "./art";

type Box = { w: number; h: number };
const sizes = new WeakMap<HTMLElement, Box>();
let observer: ResizeObserver | undefined;

function elementSize(el: HTMLElement): Box {
  let box = sizes.get(el);
  if (!box) {
    box = { w: el.clientWidth, h: el.clientHeight };
    sizes.set(el, box);
    if (typeof ResizeObserver !== "undefined") {
      if (!observer) {
        observer = new ResizeObserver((entries) => {
          for (const entry of entries) {
            const target = entry.target as HTMLElement;
            const b = sizes.get(target);
            if (b) {
              b.w = entry.contentRect.width;
              b.h = entry.contentRect.height;
            }
          }
        });
      }
      observer.observe(el);
    }
  }
  if (box.w <= 0 || box.h <= 0) {
    box.w = el.clientWidth;
    box.h = el.clientHeight;
  }
  return box;
}

function offset(
  container: number,
  surface: number,
  focus: number,
  step: number,
) {
  const clamped = Math.max(
    container - surface,
    Math.min(0, container / 2 - focus),
  );
  return Math.round(clamped * step) / step;
}

const lastTranslate = new WeakMap<HTMLCanvasElement, string>();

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
    if (lastTranslate.has(view)) {
      view.style.transform = "";
      lastTranslate.delete(view);
    }
    return { x: 0, y: 0, sx: w / camWidth, sy: h / camHeight, touch, focus };
  }
  const box = elementSize(view);
  if (box.w <= 0 || box.h <= 0) {
    return { x: 0, y: 0, sx: w / camWidth, sy: h / camHeight, touch, focus };
  }
  const sx = box.w / camWidth;
  const sy = box.h / camHeight;
  const step = Math.min(window.devicePixelRatio || 1, 2);
  const x = offset(w, box.w, (focus.X - eye.X) * scale * sx, step);
  const y = offset(h, box.h, (focus.Y - eye.Y) * scale * sy, step);
  const next = `translate3d(${x}px,${y}px,0)`;
  if (lastTranslate.get(view) !== next) {
    view.style.transform = next;
    lastTranslate.set(view, next);
  }
  return { x, y, sx, sy, touch, focus };
}

type OverlayState = { lastW: number; lastH: number; cleared: boolean };

export function syncOverlay(
  overlay: HTMLCanvasElement,
  ctx: CanvasRenderingContext2D,
  state: OverlayState,
  visible: boolean,
  reduced = false,
) {
  if (!visible) {
    if (!state.cleared) {
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.clearRect(0, 0, overlay.width, overlay.height);
      state.cleared = true;
    }
    return null;
  }
  const { w: cssW, h: cssH } = elementSize(overlay);
  if (cssW <= 0 || cssH <= 0) {
    return null;
  }
  const touch = document.body.classList.contains("touch");
  const cap = reduced ? 1 : touch ? 1.5 : 2;
  const dpr = Math.min(window.devicePixelRatio || 1, cap);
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
