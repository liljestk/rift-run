// Multi-touch controller for iPad, tablets, and phones. Keeps desktop keyboard/mouse clean.
import { buttons, icon } from "./touch_actions";
import "./touch.css";

type TouchAPI = {
  canvas: HTMLCanvasElement;
  keys: Set<string>;
  aim: { X: number; Y: number };
  setFire: (on: boolean) => void;
  setHook: (on: boolean) => void;
  send: () => void;
  enableSound: () => void;
};

function activateTouch() {
  document.body.classList.add("touch");
}

const stickKeys = ["KeyA", "KeyD", "KeyW", "KeyS", "ShiftLeft"];

function applyStick(
  pad: HTMLElement,
  nub: HTMLElement,
  e: PointerEvent,
  api: TouchAPI,
) {
  const r = pad.getBoundingClientRect();
  const dx = e.clientX - (r.left + r.width / 2);
  const dy = e.clientY - (r.top + r.height / 2);
  const lim = r.width * 0.4;
  const dist = Math.hypot(dx, dy);
  const clamped = Math.min(dist, lim);
  const nx = dist ? (dx / dist) * clamped : 0;
  const ny = dist ? (dy / dist) * clamped : 0;
  nub.style.transform = `translate(${nx}px, ${ny}px)`;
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
  api.send();
}

function wireStick(pad: HTMLElement, nub: HTMLElement, api: TouchAPI) {
  let id = -1;
  const reset = () => {
    id = -1;
    nub.style.transform = "";
    for (const k of stickKeys) {
      api.keys.delete(k);
    }
    api.send();
  };
  pad.onpointerdown = (e) => {
    if (id !== -1) {
      return;
    }
    e.preventDefault();
    api.enableSound();
    activateTouch();
    id = e.pointerId;
    pad.setPointerCapture(id);
    applyStick(pad, nub, e, api);
  };
  pad.onpointermove = (e) => {
    if (e.pointerId === id) {
      applyStick(pad, nub, e, api);
    }
  };
  pad.onpointerup = (e) => {
    if (e.pointerId === id) {
      reset();
    }
  };
  pad.onpointercancel = (e) => {
    if (e.pointerId === id) {
      reset();
    }
  };
}

function wireButton(btn: HTMLButtonElement, code: string, api: TouchAPI) {
  const set = (on: boolean) => {
    btn.classList.toggle("on", on);
    if (code === "Hook") {
      api.setHook(on);
    } else if (on) {
      api.keys.add(code);
    } else {
      api.keys.delete(code);
    }
    api.send();
  };
  btn.onpointerdown = (e) => {
    e.preventDefault();
    api.enableSound();
    activateTouch();
    if (code === "KeyM") {
      set(!api.keys.has(code));
      return;
    }
    btn.setPointerCapture(e.pointerId);
    set(true);
  };
  const off = () => {
    if (code !== "KeyM") {
      set(false);
    }
  };
  btn.onpointerup = off;
  btn.onpointercancel = off;
  btn.onlostpointercapture = off;
}

function wireCanvas(api: TouchAPI) {
  let aimId = -1;
  const point = (e: PointerEvent) => {
    const box = api.canvas.getBoundingClientRect();
    api.aim.X = ((e.clientX - box.left) * 160) / box.width;
    api.aim.Y = ((e.clientY - box.top) * 90) / box.height;
  };
  api.canvas.addEventListener("pointerdown", (e) => {
    if (e.pointerType !== "touch" || aimId !== -1) {
      return;
    }
    e.preventDefault();
    api.enableSound();
    activateTouch();
    aimId = e.pointerId;
    api.canvas.setPointerCapture(aimId);
    point(e);
    api.setFire(true);
    api.send();
  });
  api.canvas.addEventListener("pointermove", (e) => {
    if (e.pointerType === "touch" && e.pointerId === aimId) {
      point(e);
      api.send();
    }
  });
  const end = (e: PointerEvent) => {
    if (e.pointerId !== aimId) {
      return;
    }
    aimId = -1;
    api.setFire(false);
    api.send();
  };
  api.canvas.addEventListener("pointerup", end);
  api.canvas.addEventListener("pointercancel", end);
}

function wirePack(api: TouchAPI) {
  const pack = document.getElementById("pack");
  if (!pack) {
    return;
  }
  pack.addEventListener("click", (e) => {
    const row = (e.target as HTMLElement).closest<HTMLElement>("[data-slot]");
    if (!row?.dataset.slot) {
      return;
    }
    e.preventDefault();
    const code = "Digit" + row.dataset.slot;
    api.keys.add(code);
    api.send();
    api.keys.delete(code);
  });
}

export function initTouch(api: TouchAPI) {
  if (
    window.matchMedia("(pointer: coarse)").matches ||
    (navigator.maxTouchPoints > 0 &&
      !window.matchMedia("(pointer: fine)").matches)
  ) {
    activateTouch();
    const info = document.getElementById("info");
    if (info) {
      info.textContent =
        "Drag to move and sprint. Touch the world to aim and fire. Loot and reload automatically. Hold Exit at a green gate to bank your haul.";
    }
  }
  const main = document.querySelector("main");
  if (!main) {
    return;
  }
  const ui = document.createElement("div");
  ui.id = "touch-ui";
  const pad = document.createElement("div");
  pad.id = "pad-move";
  const nub = document.createElement("div");
  nub.id = "pad-nub";
  pad.append(nub);
  const actions = document.createElement("div");
  actions.id = "pad-actions";
  for (const [code, label, path] of buttons) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "tbtn";
    btn.dataset.key = code;
    btn.setAttribute("aria-label", label);
    btn.append(icon(path), label);
    btn.hidden = code === "KeyE";
    wireButton(btn, code, api);
    (code === "KeyM" || code === "KeyE" ? ui : actions).append(btn);
  }
  ui.append(pad, actions);
  main.append(ui);
  wireStick(pad, nub, api);
  wireCanvas(api);
  wirePack(api);
  const dismiss = document.getElementById("rotate-dismiss");
  if (dismiss) {
    dismiss.onclick = () => document.body.classList.add("rotate-dismissed");
  }
}
