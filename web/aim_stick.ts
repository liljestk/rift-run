// Aim is a direction from the pilot, even when the camera stops at the world boundary.
import { camTilesH, camTilesW } from "./art";
import type { Frame, Point } from "./scene";
import type { TouchAPI } from "./touch";
import { icon } from "./touch_actions";

const aimDistance = 48;
const deadZonePx = 6;
let direction: Point | undefined;

export function followAim(
  aim: Point,
  me: Frame["Players"][string],
  eye: Point,
) {
  if (direction) {
    aim.X = me.X - eye.X + direction.X * aimDistance;
    aim.Y = me.Y - eye.Y + direction.Y * aimDistance;
  }
}

function aimPad(actions: HTMLElement) {
  const pad = document.createElement("div");
  pad.id = "aim-pad";
  pad.setAttribute("aria-label", "Drag to aim and fire");
  const nub = icon(
    "M12 2V7M12 17V22M2 12H7M17 12H22M20 12A8 8 0 1 1 4 12A8 8 0 1 1 20 12M11 12H13",
  );
  pad.append(nub);
  actions.append(pad);
  return { pad, nub };
}

export function wireAim(api: TouchAPI, actions: HTMLElement) {
  const { pad, nub } = aimPad(actions);
  let owner = -1;
  let cachedBox: DOMRect | undefined;
  const track = (e: PointerEvent) => {
    if (e.pointerId === owner) {
      trackAim(e, api, pad, nub, cachedBox);
    }
  };
  const reset = () => {
    owner = -1;
    cachedBox = undefined;
    direction = undefined;
    nub.style.transform = "";
    pad.classList.remove("shooting");
    api.setFire(false);
    api.send();
  };
  const end = (e: PointerEvent) => {
    if (e.pointerId === owner) {
      reset();
    }
  };
  window.addEventListener("blur", reset);
  for (const target of [pad, api.canvas] as HTMLElement[]) {
    target.addEventListener("pointerdown", (e) => {
      if (
        owner !== -1 ||
        (target === api.canvas && e.pointerType !== "touch")
      ) {
        return;
      }
      e.preventDefault();
      api.enableSound();
      document.body.classList.add("touch");
      owner = e.pointerId;
      cachedBox = target === pad ? pad.getBoundingClientRect() : undefined;
      target.setPointerCapture(owner);
      track(e);
    });
    target.addEventListener("pointermove", track);
    target.addEventListener("pointerup", end);
    target.addEventListener("pointercancel", end);
    target.addEventListener("lostpointercapture", end);
  }
}

function trackAim(
  e: PointerEvent,
  api: TouchAPI,
  pad: HTMLElement,
  nub: SVGSVGElement,
  padBox?: DOMRect,
) {
  if (e.currentTarget === pad) {
    const box = padBox ?? pad.getBoundingClientRect();
    const dx = e.clientX - box.left - box.width / 2;
    const dy = e.clientY - box.top - box.height / 2;
    const dist = Math.hypot(dx, dy);
    const factor = Math.min(1, (box.width * 0.34) / Math.max(1, dist));
    nub.style.transform = `translate3d(${dx * factor}px,${dy * factor}px,0)`;
    direction = dist >= deadZonePx ? { X: dx / dist, Y: dy / dist } : undefined;
    pad.classList.toggle("shooting", !!direction);
    api.setFire(!!direction);
  } else {
    const box = api.canvas.getBoundingClientRect();
    if (box.width > 0 && box.height > 0) {
      api.aim.X = ((e.clientX - box.left) * camTilesW) / box.width;
      api.aim.Y = ((e.clientY - box.top) * camTilesH) / box.height;
    }
    api.setFire(true);
  }
  api.send();
}
