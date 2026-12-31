import { canExtract } from "./exits";
// The same hold gesture serves gates and nearby landmark controls.
import { magazine } from "./discovery";
import type { Frame } from "./scene";
export const buttons: [string, string, string][] = [
  ["KeyE", "Hold exit", "M13 4H4V20H13M9 12H21M17 8L21 12L17 16"],
  ["KeyQ", "Dash", "M4 5L11 12L4 19M13 5L20 12L13 19"],
  ["KeyM", "Map", "M3 5L9 3L15 5L21 3V19L15 21L9 19L3 21ZM9 3V19M15 5V21"],
];

export function icon(path: string) {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const line = document.createElementNS(ns, "path");
  line.setAttribute("d", path);
  svg.append(line);
  return svg;
}

export function updateTouch(f: Frame) {
  if (!document.body.classList.contains("touch")) {
    return;
  }
  const exit = document.querySelector<HTMLButtonElement>('[data-key="KeyE"]');
  const me = f.Players[f.ID];
  showAction(f.Real, Math.ceil(me.Dash / f.Hz));
  const title = document.querySelector("#kit strong");
  const count = document.querySelector("#kit span");
  const ammo = magazine(f);
  if (title && title.textContent !== f.Tools[me.Gear].Name) {
    title.textContent = f.Tools[me.Gear].Name;
  }
  if (count && count.textContent !== ammo) {
    count.textContent = ammo;
  }
  if (exit) {
    showUse(exit, f);
  }
}

function showUse(btn: HTMLButtonElement, f: Frame) {
  btn.hidden = !canExtract(f) && !f.Action;
  const label = f.Action ? "Hold use" : "Hold exit";
  const span = btn.querySelector("span");
  if (span && span.textContent !== label) {
    span.textContent = label;
    btn.setAttribute("aria-label", label);
    btn.classList.toggle("station", !!f.Action);
    const path = f.Action
      ? "M12 2L22 12L12 22L2 12ZM9 12L11 14L16 9"
      : buttons[0][2];
    btn.querySelector("svg")?.replaceWith(icon(path));
  }
}

export function fullscreen() {
  const btn = document.querySelector<HTMLButtonElement>("#expand");
  if (!btn || !document.fullscreenEnabled) {
    return;
  }
  btn.hidden = false;
  document.addEventListener("fullscreenchange", () => {
    btn.textContent = document.fullscreenElement ? "Windowed" : "Fullscreen";
  });
  btn.onclick = async () => {
    try {
      if (document.fullscreenElement) {
        await document.exitFullscreen();
      } else {
        await document.documentElement.requestFullscreen({
          navigationUI: "hide",
        });
      }
    } catch {
      btn.textContent = "Fullscreen unavailable";
      btn.disabled = true;
    }
  };
}

function showAction(real: boolean, remaining: number) {
  const btn = document.querySelector<HTMLButtonElement>('[data-key="KeyQ"]');
  const caption = btn?.querySelector("span");
  if (!btn || !caption) {
    return;
  }
  const label = real ? "Dig" : "Dash";
  if (btn.getAttribute("aria-label") !== label) {
    btn.setAttribute("aria-label", label);
    btn
      .querySelector("svg")
      ?.replaceWith(
        icon(real ? "M4 5Q15 1 21 15L13 9L5 21L3 19L11 7Z" : buttons[1][2]),
      );
  }
  const text = !real && remaining ? remaining + "s" : label;
  if (caption.textContent !== text) {
    caption.textContent = text;
    btn.classList.toggle("cooling", !real && remaining > 0);
  }
}
