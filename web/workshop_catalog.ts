// Filterable Master-Detail visual project catalog and variant pill bar for Workshop.
import { requiredResearchLab, stationLevel } from "./m3_calc";
import * as rnk from "./rank";
import { node } from "./recipe";
import type { Frame } from "./scene";

export type CatalogFilter = "all" | "ready" | "weapon" | "armor" | "utility";

const filters: readonly [CatalogFilter, string][] = [
  ["all", "All"],
  ["ready", "Ready"],
  ["weapon", "Weapons"],
  ["armor", "Armor"],
  ["utility", "Utilities"],
];

const kindNames = {
  weapon: "Weapon",
  armor: "Armor",
  utility: "Utility",
} as const;

let activeFilter: CatalogFilter = "all";

function projectKind(
  entries: [string, rnk.Recipe][],
  projectId: number,
): "weapon" | "armor" | "utility" {
  const first = entries.find(([, r]) => r.Project === projectId)?.[1];
  if (!first || first.Kind === "weapon") {
    return "weapon";
  }
  return first.Kind === "armor" ? "armor" : "utility";
}

function matchesFilter(
  kind: "weapon" | "armor" | "utility",
  ready: boolean,
): boolean {
  if (activeFilter === "all") {
    return true;
  }
  if (activeFilter === "ready") {
    return ready;
  }
  return activeFilter === kind;
}

type PlanRow = {
  p: { Name: string; Level: number; Cores: number };
  i: number;
  learned: boolean;
  ready: boolean;
  cost: number;
  order: number;
};

function catalogRow(
  f: Frame,
  item: PlanRow,
  kind: "weapon" | "armor" | "utility",
  opts: [string, rnk.Recipe][],
  selectedProject: number,
  pinnedProj: number,
  choose: (key: string) => void,
) {
  const row = node("button", "", "catalog-row");
  row.type = "button";
  row.setAttribute("aria-pressed", String(item.i === selectedProject));
  row.dataset.status = item.learned ? "done" : item.ready ? "ready" : "locked";
  const owned = opts.reduce((sum, [, r]) => sum + rnk.owned(f, r), 0);
  const title = node(
    "strong",
    `${item.i === pinnedProj ? "★ " : ""}${item.p.Name} · Lv ${item.p.Level}`,
  );
  const meta = node("span", kindNames[kind] + (owned ? ` · ×${owned}` : ""));
  const tag = node(
    "b",
    item.learned ? "✓" : item.ready ? `Ready · ${item.cost}C` : `${item.cost}C`,
  );
  row.append(title, tag, meta);
  row.onclick = () => {
    const pick = opts.find(([, r]) => rnk.owned(f, r) > 0) ?? opts[0];
    choose(pick[0]);
  };
  return row;
}

export function buildCatalogList(
  f: Frame,
  entries: [string, rnk.Recipe][],
  selectedProject: number,
  choose: (key: string) => void,
  rerender: () => void,
): HTMLElement {
  const wrap = node("div", "", "bench-browser");
  const bar = node("div", "", "bench-filters");
  for (const [id, label] of filters) {
    const btn = node("button", label, "filter-chip");
    btn.type = "button";
    btn.setAttribute("aria-pressed", String(activeFilter === id));
    btn.onclick = () => {
      activeFilter = id;
      rerender();
    };
    bar.append(btn);
  }
  const list = node("div", "", "bench-list");
  const w = f.Workshop!;
  const lv = rnk.rank(f);
  const pinnedProj = w.Recipes[f.Career.Pinned]?.Project ?? -1;
  const sorted: PlanRow[] = w.Projects.map((p, i) => {
    const learned = Boolean(f.Career.Research[i]);
    const rec0 = entries.find(([, r]) => r.Project === i)?.[1];
    const cost = rnk.researchCoreCost(f, i, rec0);
    const labOk = stationLevel(f.Career, 0) >= requiredResearchLab(p.Level);
    const ready = !learned && labOk && lv >= p.Level && f.Career.Cores >= cost;
    return { p, i, learned, ready, cost, order: ready ? 0 : learned ? 1 : 2 };
  }).sort((a, b) => a.order - b.order || a.p.Level - b.p.Level);

  for (const item of sorted) {
    const kind = projectKind(entries, item.i);
    const opts = entries.filter(([, r]) => r.Project === item.i);
    if (matchesFilter(kind, item.ready) && opts.length) {
      list.append(
        catalogRow(f, item, kind, opts, selectedProject, pinnedProj, choose),
      );
    }
  }
  if (!list.childElementCount) {
    list.append(
      node(
        "p",
        "No projects match this filter yet. Extract Cores or level up in Real to unlock more.",
        "bench-empty",
      ),
    );
  }
  wrap.append(bar, list);
  return wrap;
}

export function buildVariantStrip(
  f: Frame,
  variants: [string, rnk.Recipe][],
  currentKey: string,
  choose: (key: string) => void,
): HTMLElement | null {
  if (variants.length <= 1) {
    return null;
  }
  const strip = node("div", "", "variant-pills");
  for (const [key, r] of variants) {
    const owned = rnk.owned(f, r);
    const label = rnk.itemName(f, r) + (owned ? ` ×${owned}` : "");
    const btn = node("button", label, "variant-pill");
    btn.type = "button";
    btn.setAttribute("aria-pressed", String(key === currentKey));
    btn.onclick = () => choose(key);
    strip.append(btn);
  }
  return strip;
}
