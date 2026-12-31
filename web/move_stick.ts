import type { TouchAPI } from "./touch";
const climbDelayMs = 230;
const jumpPulseMs = 90;

// Give quick flicks at least two simulation ticks. Keep the rope through neutral until lift.
function vertical(api: TouchAPI) {
  let timer = 0;
  let pulse = 0;
  let raised = false;
  function stop() {
    window.clearTimeout(timer);
    raised = false;
    api.keys.delete("Climb");
  }
  function climb() {
    api.keys.add("Climb");
    api.send();
  }
  function update(y: number) {
    if (api.keys.has("Climb")) {
      return;
    }
    if (y > 0.7) {
      window.clearTimeout(timer);
      climb();
      return;
    }
    if (y > -0.38) {
      raised = false;
      window.clearTimeout(timer);
    }
    if (raised || y > -0.65) {
      return;
    }
    raised = true;
    api.keys.add("Flick");
    window.clearTimeout(pulse);
    pulse = window.setTimeout(() => {
      api.keys.delete("Flick");
      api.send();
    }, jumpPulseMs);
    timer = window.setTimeout(climb, climbDelayMs);
  }
  return { update, stop };
}

const stickKeys = ["KeyA", "KeyD", "KeyW", "KeyS", "ShiftLeft"];

type StickBox = { cx: number; cy: number; lim: number };

function applyStick(
  box: StickBox,
  nub: HTMLElement,
  e: PointerEvent,
  api: TouchAPI,
  gesture: ReturnType<typeof vertical>,
) {
  const dx = e.clientX - box.cx;
  const dy = e.clientY - box.cy;
  const lim = box.lim;
  const dist = Math.hypot(dx, dy);
  const clamped = Math.min(dist, lim);
  const nx = dist ? (dx / dist) * clamped : 0;
  const ny = dist ? (dy / dist) * clamped : 0;
  nub.style.transform = `translate3d(${nx}px,${ny}px,0)`;
  for (const k of stickKeys) {
    api.keys.delete(k);
  }
  if (nx < -12) {
    api.keys.add("KeyA");
  } else if (nx > 12) {
    api.keys.add("KeyD");
  }
  if (Math.abs(nx) > lim * 0.65) {
    api.keys.add("ShiftLeft");
  }
  if (ny < -16) {
    api.keys.add("KeyW");
  } else if (ny > 16) {
    api.keys.add("KeyS");
  }
  gesture.update(ny / lim);
  api.send();
}

export function wireStick(pad: HTMLElement, nub: HTMLElement, api: TouchAPI) {
  const zone = document.createElement("div");
  zone.id = "move-zone";
  pad.before(zone);
  zone.append(pad);
  const gesture = vertical(api);
  let id = -1;
  let stickBox: StickBox = { cx: 0, cy: 0, lim: 40 };
  const reset = () => {
    id = -1;
    gesture.stop();
    pad.style.transform = "";
    zone.classList.remove("moving");
    nub.style.transform = "";
    for (const k of stickKeys) {
      api.keys.delete(k);
    }
    api.send();
  };
  window.addEventListener("blur", reset);
  zone.onpointerdown = (e) => {
    if (id !== -1) {
      return;
    }
    e.preventDefault();
    api.enableSound();

    id = e.pointerId;
    zone.setPointerCapture(id);
    const box = pad.getBoundingClientRect();
    const x = e.clientX - box.left - box.width / 2;
    const y = e.clientY - box.top - box.height / 2;
    pad.style.transform = `translate3d(${x}px,${y}px,0)`;
    stickBox = {
      cx: e.clientX,
      cy: e.clientY,
      lim: Math.max(1, box.width * 0.4),
    };
    zone.classList.add("moving");
    applyStick(stickBox, nub, e, api, gesture);
  };
  zone.onpointermove = (e) => {
    if (e.pointerId === id) {
      applyStick(stickBox, nub, e, api, gesture);
    }
  };
  zone.onpointerup = (e) => {
    if (e.pointerId === id) {
      reset();
    }
  };
  zone.onpointercancel = zone.onlostpointercapture = (e) => {
    if (e.pointerId === id) {
      reset();
    }
  };
}
