import type { Frame } from "./scene";
import { needed, onlineCatalog } from "./rank";

let choice = -1;
let hook = false;
const selectedGadgets: [number, number] = [0, 0];
const refreshListeners: ((f: Frame, real: boolean) => void)[] = [];

export function onLoadoutRefresh(fn: (f: Frame, real: boolean) => void) {
  refreshListeners.push(fn);
}

export function notifyLoadoutRefresh(f: Frame, real: boolean) {
  for (const fn of refreshListeners) {
    fn(f, real);
  }
}

export function chooseHook(active: boolean) {
  hook = active;
}

export function chooseGadget(real: boolean, id: number) {
  selectedGadgets[real ? 1 : 0] = id;
}

export function selectedGadgetFor(real: boolean): number {
  return document.body.classList.contains("p2p")
    ? 0
    : selectedGadgets[real ? 1 : 0];
}

export function gadgetDetail(f: Frame, id: number): string {
  const g = f.Gadgets?.find((entry) => entry.ID === id);
  return g ? `${g.Detail} · ${g.Charges} charges` : "Active utility";
}

function gadgetOption(f: Frame, id: number, real: boolean) {
  const g = f.Gadgets!.find((entry) => entry.ID === id)!;
  if (!real) {
    return new Option(`${g.Name} · ×${g.Charges} · Free`, String(g.ID));
  }
  const count = f.Career.Gadgets?.[g.ID - 1] ?? 0;
  const lock = needed(f, g.Key);
  const opt = new Option(
    `${g.Name} · ${lock || `×${count} (${g.Charges} uses)`}`,
    String(g.ID),
  );
  opt.disabled = Boolean(lock) || count <= 0;
  return opt;
}

export function renderGadgetSlot(f: Frame, real: boolean) {
  const box = document.getElementById("gadget-slot");
  if (!box) {
    return;
  }
  box.replaceChildren();
  const off =
    !f.Gadgets?.length ||
    document.body.classList.contains("p2p") ||
    (real && !onlineCatalog(f));
  if (off) {
    return;
  }
  const slot = real ? 1 : 0;
  const cur = selectedGadgets[slot];
  const bad =
    real &&
    cur > 0 &&
    ((f.Career.Gadgets?.[cur - 1] ?? 0) <= 0 || Boolean(needed(f, "g" + cur)));
  if (bad) {
    selectedGadgets[1] = 0;
  }
  const select = document.createElement("select");
  select.setAttribute("aria-label", "Active Utility");
  select.add(new Option("None", "0"));
  f.Gadgets!.forEach((g) => select.add(gadgetOption(f, g.ID, real)));
  select.value = String(selectedGadgets[slot]);
  const hint = document.createElement("small");
  hint.className = "gadget-hint";
  const sync = () => {
    const def = f.Gadgets?.find((g) => g.ID === selectedGadgets[slot]);
    hint.textContent = def ? def.Detail : "Trigger in raid with G.";
  };
  select.onchange = () => {
    selectedGadgets[slot] = Number(select.value);
    sync();
  };
  sync();
  const label = document.createElement("label");
  label.append("Active Utility (G)", select, hint);
  box.append(label);
}

export function utility(f: Frame, real: boolean) {
  const box = document.getElementById("utility")!;
  box.replaceChildren();
  renderGadgetSlot(f, real);
  notifyLoadoutRefresh(f, real);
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
