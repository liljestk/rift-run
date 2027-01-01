import type { Frame } from "./scene";
import { caseText } from "./events";
import { syncElementKeys } from "./gamepad_hud";
const shortcuts = ["KeyZ", "KeyX", "KeyC", "KeyB"];
const labels = ["Water", "Ice", "Fire", "Wind"];
const tips = [
  "Douse fire · Cool lava",
  "Freeze a path over water",
  "Melt ice · Ignite fuel",
  "Fan flames · Ride steam",
];
let selected = 0;
export function disarm() {
  selected = 0;
}
export function armed() {
  return selected || undefined;
}
export function elementKey(code: string, f?: Frame) {
  if (!f || f.Real || !f.Elements || f.Players[f.ID].Status !== "live") {
    return;
  }
  if (code.startsWith("Digit")) {
    selected = 0;
  }
  const n = shortcuts.indexOf(code) + 1;
  if (n) {
    selected = selected === n ? 0 : n;
  }
}
function mounts(f: Frame, box: HTMLElement) {
  f.Elements!.Tools.forEach((v, i) => {
    const b = document.createElement("button");
    b.type = "button";
    b.title = v.Name + " · " + tips[i];
    b.setAttribute("aria-label", v.Name);
    b.textContent = labels[i];
    const k = document.createElement("kbd");
    k.textContent = shortcuts[i].slice(-1);
    b.prepend(k);
    b.onclick = () => {
      selected = selected === i + 1 ? 0 : i + 1;
      b.blur();
    };
    box.append(b);
  });
}
export function updateElements(f: Frame, live: boolean) {
  const bar = document.getElementById("element-bar");
  const line = document.getElementById("case-tracker");
  if (!bar || !line) {
    return;
  }
  const show = live && !f.Real && !!f.Elements;
  bar.hidden = !show;
  const text = live ? caseText(f) : "";
  if (line.textContent !== text) {
    line.textContent = text;
  }
  if (!show) {
    selected = 0;
    return;
  }
  if (!bar.childElementCount) {
    mounts(f, bar);
  }
  syncElementKeys(bar);
  const wait = f.Players[f.ID].ElementWait ?? 0;
  bar.querySelectorAll("button").forEach((b, i) => {
    b.setAttribute("aria-pressed", String(i + 1 === selected));
    b.style.setProperty(
      "--charge",
      100 * Math.min(1, wait / f.Elements!.Tools[i].Cooldown) + "%",
    );
  });
  bar.dataset.hint = selected
    ? tips[selected - 1] + " · Tap again to stow"
    : "";
}
