import { disarm } from "./element_bar";
// Multi-touch controller for iPad, tablets, and phones. Keeps desktop keyboard/mouse clean.
import {
  buttons,
  fullscreen,
  gadgetIcon,
  icon,
  installTouchRCStyle,
  pingSignals,
  pingToggleIcon,
} from "./touch_actions";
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
  initTouchRC(main, api);
  wireStick(pad, nub, api);
  wireAim(api, actions);
  wirePack(api);
}

const pingPulseMs = 120;

function initTouchRC(main: Element, api: TouchAPI) {
  installTouchRCStyle();
  const root = document.createElement("div");
  root.id = "touch-rc";
  const row = document.createElement("div");
  row.id = "touch-rc-row";
  const ping = document.createElement("button");
  ping.type = "button";
  ping.id = "touch-ping";
  ping.className = "rc-tbtn";
  ping.setAttribute("aria-label", "Ping");
  ping.setAttribute("aria-expanded", "false");
  ping.setAttribute("aria-controls", "touch-ping-strip");
  const pingText = document.createElement("span");
  pingText.textContent = "Ping";
  ping.append(icon(pingToggleIcon), pingText);
  const gadget = document.createElement("button");
  gadget.type = "button";
  gadget.id = "touch-gadget";
  gadget.className = "rc-tbtn";
  gadget.dataset.key = "KeyG";
  gadget.setAttribute("aria-label", "Utility");
  gadget.hidden = true;
  const charges = document.createElement("span");
  charges.textContent = "0";
  gadget.append(icon(gadgetIcon(1)), charges);
  wireButton(gadget, "KeyG", api);
  const strip = buildPingStrip(ping, api);
  row.append(ping, gadget);
  root.append(row, strip);
  main.append(root);
}

function buildPingStrip(ping: HTMLButtonElement, api: TouchAPI) {
  const strip = document.createElement("div");
  strip.id = "touch-ping-strip";
  strip.setAttribute("role", "group");
  strip.setAttribute("aria-label", "Quick signals");
  strip.hidden = true;
  let timer = 0;
  let active = "";
  const setOpen = (open: boolean) => {
    strip.hidden = !open;
    ping.setAttribute("aria-expanded", String(open));
  };
  const pulse = (code: string) => {
    if (timer) {
      window.clearTimeout(timer);
      if (active) {
        api.keys.delete(active);
      }
    }
    active = code;
    api.keys.add(code);
    api.send();
    timer = window.setTimeout(() => {
      timer = 0;
      active = "";
      if (api.keys.delete(code)) {
        api.send();
      }
    }, pingPulseMs);
  };
  ping.onpointerdown = (e) => {
    e.preventDefault();
    api.enableSound();
    activateTouch();
    setOpen(Boolean(strip.hidden));
  };
  api.canvas.addEventListener("pointerdown", () => setOpen(false));
  for (const [code, label, path] of pingSignals) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "rc-tbtn";
    btn.dataset.key = code;
    btn.setAttribute("aria-label", label);
    btn.title = label;
    btn.append(icon(path));
    btn.onpointerdown = (e) => {
      e.preventDefault();
      api.enableSound();
      activateTouch();
      pulse(code);
      setOpen(false);
    };
    strip.append(btn);
  }
  return strip;
}
