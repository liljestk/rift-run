// Touch glyphs and contextual gate visibility.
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
  showDash(Math.ceil(me.Dash / f.Hz));
  const title = document.querySelector("#kit strong");
  const count = document.querySelector("#kit span");
  const ammo = magazine(f);
  if (title && title.textContent !== f.Tools[me.Gear].Name) {
    title.textContent = f.Tools[me.Gear].Name;
  }
  if (count && count.textContent !== ammo) {
    count.textContent = ammo;
  }
  const haul = me.Cargo || me.Bag?.length || me.Armor.some(Boolean);
  if (exit) {
    exit.hidden =
      !haul ||
      !f.Gates.length ||
      Math.hypot(me.X - f.Exit.X, me.Y - f.Exit.Y) >= 8;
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

function showDash(remaining: number) {
  const dash = document.querySelector<HTMLElement>('[data-key="KeyQ"] span');
  if (dash) {
    const label = remaining ? remaining + "s" : "Dash";
    if (dash.textContent !== label) {
      dash.textContent = label;
      dash.parentElement?.classList.toggle("cooling", remaining > 0);
    }
  }
}
