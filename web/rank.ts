import type { ModdedCopy, PackItem } from "./catalog";
import {
  effectiveResearchCores,
  requiredResearchLab,
  stationLevel,
} from "./m3_calc";
import type { Frame } from "./scene";

export type Parts = { Scrap?: number; Circuits?: number; Alloy?: number };
export type SavedKit = {
  Name: string;
  Gear: number;
  Armor: number[];
  Suit: number;
  Grapple: boolean;
  Gadget: number;
};
export type JournalRecord = {
  Enemies: number;
  Landmarks: number;
  Events: number;
  WeaponsSeen: number[];
  BestAmber: number;
  BestKills: number;
  BossKills: number;
};
export type Career = Parts & {
  RealXP: number;
  ActiveTicks: number;
  Cores: number;
  Hooks: number;
  Pinned: string;
  Research: boolean[];
  Skills?: number[];
  Gadgets?: number[];
  Favorites?: boolean[];
  ArmorFav?: boolean[];
  Loadouts?: SavedKit[];
  Journal?: JournalRecord;
  MatBank?: number[];
  BeltStock?: number[];
  AmmoStock?: number[];
  Headlamps?: number;
  PackTier?: number;
  CutterTier?: number;
  SecureTier?: number;
  RelicMask?: number;
  SchematicMask?: number;
  Keycards?: number;
  ModCopies?: ModdedCopy[];
  Overflow?: PackItem[];
  Stations?: number[];
  DecodedMask?: number;
  ChapterStage?: number;
  SectorsVisited?: number;
  CodexClaims?: number;
  Standing?: number;
  RiftRank?: number;
  OpID?: number;
  OpStage?: number;
  OpClears?: number;
  OpDoneMask?: number;
};
export type Recipe = Parts & {
  Kind: "weapon" | "armor" | "hook" | "gadget";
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
export function researchCoreCost(f: Frame, projectIdx: number, rec?: Recipe) {
  const project = f.Workshop?.Projects[projectIdx];
  if (!project || !f.Career) {
    return 0;
  }
  const kind = rec?.Kind === "weapon" ? f.Tools[rec.Item]?.Kind : undefined;
  return effectiveResearchCores(
    project.Cores,
    f.Career.DecodedMask ?? 0,
    projectIdx,
    kind,
  );
}
export function needed(f: Frame, key: string) {
  if (key.startsWith("w")) {
    const id = Number(key.slice(1));
    if (id >= 343 && f.Career) {
      return rank(f) < 40 ? "Lv 40" : "";
    }
  }
  const rec = f.Workshop?.Recipes[key];
  if (!rec || !f.Career) {
    return "";
  }
  const project = f.Workshop!.Projects[rec.Project];
  const needLab = requiredResearchLab(rec.Level);
  const cost = researchCoreCost(f, rec.Project, rec);
  const disc = cost < project.Cores ? " (50% schematic discount)" : "";
  return [
    rank(f) < rec.Level ? "Lv " + rec.Level : "",
    stationLevel(f.Career, 0) < needLab ? "Research Lab Lv " + needLab : "",
    !f.Career.Research[rec.Project]
      ? project.Name + " research · " + cores(cost) + disc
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
    case "gadget":
      return f.Career.Gadgets?.[r.Item - 1] ?? 0;
    default:
      return f.Career.Hooks;
  }
}
export function itemName(f: Frame, r: Recipe) {
  if (r.Kind === "hook") {
    return "Grappling hook";
  }
  if (r.Kind === "gadget") {
    return f.Gadgets?.[r.Item - 1]?.Name ?? "Utility";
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
