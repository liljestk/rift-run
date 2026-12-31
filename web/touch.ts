import { disarm } from "./element_bar";
// Multi-touch controller for iPad, tablets, and phones. Keeps desktop keyboard/mouse clean.
import { buttons, icon, fullscreen } from "./touch_actions";
import "./touch.css";
import { wireStick } from "./move_stick";
import { wireAim } from "./aim_stick";

export type TouchAPI = {
  canvas: HTMLCanvasElement;
  keys: Set<string>;
  aim: { X: number; Y: number };
  setFire: (on: boolean) => void;

  send: () => void;
  enableSound: () => void;
};

function activateTouch() {
  document.body.classList.add("touch");
}

function wireButton(btn: HTMLButtonElement, code: string, api: TouchAPI) {
  const set = (on: boolean) => {
    btn.classList.toggle("on", on);
    if (on) {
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
    if (code === "KeyQ" && document.body.classList.contains("real")) {
      const dig = !api.keys.has("Dig");
      if (dig) {
        api.keys.add("Dig");
      } else {
        api.keys.delete("Dig");
      }
      showTool(btn, dig);
      api.send();
      return;
    }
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

function showTool(btn: HTMLButtonElement, digging: boolean) {
  btn.setAttribute("aria-pressed", String(digging));
  btn.classList.toggle("digging", digging);
  document
    .querySelector("#aim-pad")
    ?.setAttribute(
      "aria-label",
      digging ? "Drag to dig" : "Drag to aim and fire",
    );
}

export function resetDig(keys: Set<string>) {
  keys.delete("Dig");
  const btn = document.querySelector<HTMLButtonElement>('[data-key="KeyQ"]');
  if (btn) {
    showTool(btn, false);
    btn.removeAttribute("aria-pressed");
  }
}

function wirePack(api: TouchAPI) {
  const pack = document.getElementById("pack");
  if (!pack) {
    return;
  }
  const kit = document.getElementById("kit");
  const toggle = (open: boolean) => {
    document.body.classList.toggle("pack-open", open);
    kit?.setAttribute("aria-expanded", String(open));
  };
  kit?.addEventListener("click", () =>
    toggle(!document.body.classList.contains("pack-open")),
  );
  api.canvas.addEventListener("pointerdown", () => toggle(false));
  pack.addEventListener("click", (e) => {
    toggle(false);
    const row = (e.target as HTMLElement).closest<HTMLElement>("[data-slot]");
    if (!row?.dataset.slot) {
      return;
    }
    e.preventDefault();
    const code = "Digit" + row.dataset.slot;
    disarm();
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
    fullscreen();
    const info = document.getElementById("info");
    if (info) {
      info.textContent =
        "Left stick moves. Flick up to jump, hold up to hook, pull down to lower. Drag the right stick to fire. Loot is automatic.";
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
    const caption = document.createElement("span");
    caption.textContent = label;
    btn.append(icon(path), caption);
    btn.hidden = code === "KeyE";
    wireButton(btn, code, api);
    (code === "KeyM" || code === "KeyE" ? ui : actions).append(btn);
  }
  ui.append(pad, actions);
  main.append(ui);
  wireStick(pad, nub, api);
  wireAim(api, actions);
  wirePack(api);
}
