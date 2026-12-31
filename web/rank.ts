import type { Frame } from "./scene";

export type Parts = { Scrap?: number; Circuits?: number; Alloy?: number };
export type Career = Parts & {
  RealXP: number;
  ActiveTicks: number;
  Cores: number;
  Hooks: number;
  Pinned: string;
  Research: boolean[];
};
export type Recipe = Parts & {
  Kind: "weapon" | "armor" | "hook";
  Item: number;
  Level: number;
  Project: number;
  Amber: number;
};
export type Workshop = {
  Thresholds: number[];
  Supply: Record<string, number>;
  Projects: { ID: string; Name: string; Level: number; Cores: number }[];
  Recipes: Record<string, Recipe>;
};
export function onlineCatalog(f: Frame) {
  return !!f.Workshop && !!f.Career && !document.body.classList.contains("p2p");
}
export function rank(f: Frame) {
  return f.Workshop?.Thresholds.filter((x) => x <= f.Career.RealXP).length ?? 1;
}
export function needed(f: Frame, key: string) {
  const rec = f.Workshop?.Recipes[key];
  if (!rec || !f.Career) {
    return "";
  }
  const project = f.Workshop!.Projects[rec.Project];
  return [
    rank(f) < rec.Level ? "Lv " + rec.Level : "",
    !f.Career.Research[rec.Project]
      ? project.Name + " research · " + cores(project.Cores)
      : "",
  ]
    .filter(Boolean)
    .join(" + ");
}
export function cores(n: number) {
  return n + (n === 1 ? " Core" : " Cores");
}

export function cargo(parts?: Parts) {
  return [
    parts?.Scrap && parts.Scrap + " scrap",
    parts?.Circuits &&
      parts.Circuits + (parts.Circuits === 1 ? " circuit" : " circuits"),
    parts?.Alloy && parts.Alloy + " alloy",
  ]
    .filter(Boolean)
    .join(" · ");
}
export function owned(f: Frame, r: Recipe) {
  switch (r.Kind) {
    case "armor":
      return f.Locker[r.Item - 1];
    case "weapon":
      return f.Stash[r.Item];
    default:
      return f.Career.Hooks;
  }
}
export function itemName(f: Frame, r: Recipe) {
  if (r.Kind === "hook") {
    return "Grappling hook";
  }
  const item = r.Kind === "weapon" ? f.Tools[r.Item] : f.ArmorShop[r.Item - 1];
  return item.Grade + " " + item.Name;
}

export function xpSummary(f: Frame) {
  const n = rank(f);
  const next = f.Workshop?.Thresholds[n];
  return (
    "Real Lv " +
    n +
    " · " +
    f.Career.RealXP +
    (next ? " / " + next : "") +
    " XP"
  );
}

export function nextGoal(f: Frame) {
  const w = f.Workshop!;
  const n = rank(f);
  if (w.Recipes[f.Career.Pinned]) {
    return "Pinned · " + itemName(f, w.Recipes[f.Career.Pinned]);
  }
  const choices = w.Projects.filter((p) => p.Level === n + 1).map(
    (p) => p.Name,
  );
  return choices.length
    ? "Lv " + (n + 1) + " · " + choices.join(", ")
    : "Frostline level cap";
}

export function rankCard(f: Frame, real: boolean) {
  const card = document.querySelector<HTMLButtonElement>("#rank")!;
  card.hidden = !real || !onlineCatalog(f);
  if (card.hidden) {
    return;
  }
  const lv = rank(f);
  const levels = f.Workshop!.Thresholds;
  const bar = document.createElement("progress");
  bar.max = (levels[lv] ?? levels[lv - 1] + 1) - levels[lv - 1];
  bar.value = levels[lv] ? f.Career.RealXP - levels[lv - 1] : 1;
  bar.setAttribute("aria-label", "Real XP");
  const title = document.createElement("strong");
  title.textContent = xpSummary(f);
  const subtitle = document.createElement("span");
  subtitle.textContent = nextGoal(f);
  const link = document.createElement("b");
  link.textContent = "Workshop ›";
  card.replaceChildren(title, link, bar, subtitle);
  card.onclick = () =>
    document.querySelector<HTMLButtonElement>('#tabs [value="shop"]')?.click();
}

// A pin should help decide whether a pickup is worth the detour.
export function forGoal(f: Frame, loot: Parts = {}, cores = 0) {
  if (!f.Real || !f.Career?.Pinned) {
    return false;
  }
  const c = f.Career;
  const r = f.Workshop?.Recipes[c.Pinned];
  if (!r) {
    return false;
  }
  const me = f.Players[f.ID];
  const project = f.Workshop!.Projects[r.Project];
  if (cores && !c.Research[r.Project] && c.Cores + me.Cores < project.Cores) {
    return true;
  }
  return (["Scrap", "Circuits", "Alloy"] as const).some(
    (key) =>
      loot[key] && (c[key] ?? 0) + (me.Parts?.[key] ?? 0) < (r[key] ?? 0),
  );
}
