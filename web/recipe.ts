import { armorRoles } from "./armor";
import type { Frame } from "./scene";
import type { Recipe } from "./rank";
export function supplyHint(f: Frame, r: Recipe) {
  const c = f.Career;
  const project = f.Workshop!.Projects[r.Project];
  if (!c.Research[r.Project] && c.Cores < project.Cores) {
    return [
      "Redline",
      "Take a violet Core past the shelter. Escape the hunter and extract.",
    ];
  }
  if ((c.Scrap ?? 0) < (r.Scrap ?? 0)) {
    return ["Salvage", "Take the first cache near your spawn for scrap."];
  }
  if ((c.Circuits ?? 0) < (r.Circuits ?? 0)) {
    return [
      "Blackout",
      "Mines · Lv 3 and 15 active minutes. Collect circuits from wrecks or complete the depot.",
    ];
  }
  if ((c.Alloy ?? 0) < (r.Alloy ?? 0)) {
    return [
      "Salvage",
      "Depths · Lv 6 and 45 active minutes. Search buried caches and guarded bases for alloy.",
    ];
  }
  return ["Salvage", "Extract a find for contract amber and Real XP."];
}

export function detail(f: Frame, r: Recipe) {
  if (r.Kind === "armor") {
    const plate = f.ArmorShop[r.Item - 1];
    return (
      "+" +
      plate.Strength +
      " armor · " +
      armorRoles[plate.Slot] +
      " · One project covers all three pieces."
    );
  }
  if (r.Kind === "hook") {
    return "Swing and reel up to 88 tiles. Replaces the rope for one deployment.";
  }
  const tool = f.Tools[r.Item];
  return tool.Damage + " damage · " + tool.Detail;
}

export function node<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  text = "",
  name = "",
) {
  const el = document.createElement(tag);
  el.textContent = text;
  if (name) {
    el.className = name;
  }
  return el;
}

export function costRows(f: Frame, r: Recipe) {
  const c = f.Career;
  const rows = node("div", "", "costs");
  const row = (name: string, stock: number, cost: number) => {
    if (!cost) {
      return;
    }
    const after = stock - cost;
    const line = node("div", "", after < 0 ? "short" : "");
    line.append(
      node("strong", name),
      node("span", stock + " / " + cost),
      node("span", after < 0 ? "Need " + -after : after + " left"),
    );
    rows.append(line);
  };
  row("Amber", f.Bank, r.Amber);
  row("Scrap", c.Scrap ?? 0, r.Scrap ?? 0);
  row("Circuits", c.Circuits ?? 0, r.Circuits ?? 0);
  row("Rare alloy", c.Alloy ?? 0, r.Alloy ?? 0);
  return rows;
}
