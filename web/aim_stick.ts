// Aim is a direction from the pilot, even when the camera stops at the world boundary.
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
  const track = (e: PointerEvent) => {
    if (e.pointerId === owner) {
      trackAim(e, api, pad, nub);
    }
  };
  const reset = () => {
    owner = -1;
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
) {
  if (e.currentTarget === pad) {
    const box = pad.getBoundingClientRect();
    const dx = e.clientX - box.left - box.width / 2;
    const dy = e.clientY - box.top - box.height / 2;
    const dist = Math.hypot(dx, dy);
    const factor = Math.min(1, (box.width * 0.34) / Math.max(1, dist));
    nub.style.transform = `translate(${dx * factor}px,${dy * factor}px)`;
    direction = dist >= deadZonePx ? { X: dx / dist, Y: dy / dist } : undefined;
    pad.classList.toggle("shooting", !!direction);
    api.setFire(!!direction);
  } else {
    const box = api.canvas.getBoundingClientRect();
    api.aim.X = ((e.clientX - box.left) * 160) / box.width;
    api.aim.Y = ((e.clientY - box.top) * 90) / box.height;
    api.setFire(true);
  }
  api.send();
}
