import type { Frame } from "./scene";
import { needed, onlineCatalog } from "./rank";

let choice = -1;
let hook = false;

export function chooseHook(active: boolean) {
  hook = active;
}

export function utility(f: Frame, real: boolean) {
  const box = document.getElementById("utility")!;
  box.replaceChildren();
  if (!real || !onlineCatalog(f)) {
    return;
  }
  const select = document.createElement("select");
  select.add(new Option("Climbing rope · Free", "rope"));
  const lock = needed(f, "hook");
  if (lock || !f.Career.Hooks) {
    hook = false;
  }
  const option = new Option(
    "Grappling hook · " + (lock || "×" + f.Career.Hooks),
    "hook",
  );
  option.disabled = !!lock || !f.Career.Hooks;
  select.add(option);
  select.value = hook ? "hook" : "rope";
  select.onchange = () => chooseHook(select.value === "hook");
  const label = document.createElement("label");
  label.append("Utility", select);
  box.append(label);
}
export function usingHook(real: boolean) {
  return real && hook && !document.body.classList.contains("p2p");
}

export function weaponList(f: Frame, real: boolean, refresh: () => void) {
  const box = document.getElementById("families")!;
  box.replaceChildren();
  const free = !real && onlineCatalog(f);
  const note = document.getElementById("armor-note")!;
  note.textContent = free ? "FREE THIS RUN" : "STORED COPIES";
  if (free) {
    const list = document.createElement("select");
    list.setAttribute("aria-label", "Weapon family");
    list.add(new Option("Starter weapons", "-1"));
    const families = f.Workshop!.Projects.slice(0, 20);
    for (const [i, p] of families.entries()) {
      list.add(new Option(p.Name + " family", String(i)));
    }
    list.value = String(choice);
    list.onchange = () => {
      choice = Number(list.value);
      refresh();
    };
    box.append(list);
  }
  return f.Stash.map((count, i) => {
    if (!free) {
      return count;
    }
    if (i < 2) {
      return 1;
    }
    if (choice === -1) {
      return i < 4 ? 1 : 0;
    }
    const rec = f.Workshop!.Recipes["w" + i];
    return rec?.Project === choice && i < f.RealStarter! ? 1 : 0;
  });
}
