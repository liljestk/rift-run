// Touch glyphs and contextual gate visibility.
import type { Frame } from "./scene";
export const buttons: [string, string, string][] = [
  ["KeyE", "Hold exit", "M13 4H4V20H13M9 12H21M17 8L21 12L17 16"],
  ["KeyQ", "Dash", "M4 5L11 12L4 19M13 5L20 12L13 19"],
  [
    "Hook",
    "Hook",
    "M12 8V16A5 5 0 0 1 2 16V13L6 16M12 8A3 3 0 1 1 12 2A3 3 0 1 1 12 8M15 5H22",
  ],
  ["Space", "Jump", "M4 12L12 4L20 12M12 5V17M6 21H18"],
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
  const haul = me.Cargo || me.Bag?.length || me.Armor.some(Boolean);
  if (exit) {
    exit.hidden =
      !haul ||
      !f.Gates.length ||
      Math.hypot(me.X - f.Exit.X, me.Y - f.Exit.Y) >= 8;
  }
}
