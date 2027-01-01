// Filterable Armory Stash browser (#stash-browser) extracted from loadout_ui.ts.
import {
  AMMO_LABELS,
  buildStashEntries,
  countStashUsed,
  filterStashEntries,
  tryLoadBeltSlot,
  type DeploySelection,
  type StashCategory,
  type StashEntry,
} from "./loadout_calc";
import { needed } from "./rank";
import type { Frame } from "./scene";

export type StashCtx = {
  getState: () => DeploySelection;
  equip: (f: Frame, kind: "weapon" | "armor", id: number) => void;
  redraw: () => void;
};

const CATEGORIES: [StashCategory, string][] = [
  ["all", "All"],
  ["weapon", "Weapons"],
  ["armor", "Armor"],
  ["tool", "Tools"],
  ["consumable", "Consumables"],
  ["material", "Materials"],
  ["schematic", "Schematics"],
  ["relic", "Relics"],
];

let activeCategory: StashCategory = "all";
let stashNotice = "";

export function resetStashNotice() {
  stashNotice = "";
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls = "",
  text = "",
) {
  const n = document.createElement(tag);
  if (cls) {
    n.className = cls;
  }
  if (text) {
    n.textContent = text;
  }
  return n;
}

function btn(text: string, cls: string, onClick: () => void) {
  const n = el("button", cls, text);
  n.type = "button";
  n.onclick = onClick;
  return n;
}

function equipGear(f: Frame, e: StashEntry, ctx: StashCtx) {
  const kind = e.equipKind as "weapon" | "armor";
  const id = e.equipId!;
  const lock = needed(f, (kind === "weapon" ? "w" : "a") + id);
  if (lock) {
    stashNotice = `Requires ${lock}`;
    return;
  }
  ctx.equip(f, kind, id);
  stashNotice = `Equipped ${e.name}`;
}

function equipPackItem(f: Frame, e: StashEntry, ctx: StashCtx) {
  const st = ctx.getState();
  if (e.equipKind === "headlamp") {
    st.headlamp = !st.headlamp;
    stashNotice = st.headlamp ? "Headlamp packed" : "Headlamp removed";
    return;
  }
  if (e.equipKind === "belt" && e.equipId) {
    const res = tryLoadBeltSlot(st.deployBelt, f.Career?.BeltStock, e.equipId);
    if (!res.ok) {
      stashNotice =
        res.reason === "full"
          ? "Belt full (clear slot 5–7)"
          : `No spare ${e.name} in stash`;
      return;
    }
    st.deployBelt[res.slot] = e.equipId;
    stashNotice = `Loaded ${e.name} into slot ${5 + res.slot}`;
    return;
  }
  if (e.equipKind === "ammo" && e.equipId !== undefined) {
    const cap = Math.min(4, Math.max(0, f.Career?.AmmoStock?.[e.equipId] ?? 0));
    st.deployAmmo[e.equipId] = Math.min(cap, st.deployAmmo[e.equipId] + 1);
    stashNotice = `Packed ${st.deployAmmo[e.equipId]}/${cap} ${AMMO_LABELS[e.equipId]}`;
  }
}

function quickEquip(f: Frame, e: StashEntry, ctx: StashCtx) {
  stashNotice = "";
  if (
    (e.equipKind === "weapon" || e.equipKind === "armor") &&
    e.equipId !== undefined
  ) {
    equipGear(f, e, ctx);
  } else {
    equipPackItem(f, e, ctx);
  }
  ctx.redraw();
}

function actionLabel(e: StashEntry, headlamp: boolean): string {
  if (e.equipKind === "headlamp") {
    return headlamp ? "Unequip" : "Toggle";
  }
  if (e.equipKind === "belt") {
    return "+Belt";
  }
  return e.equipKind === "ammo" ? "+Box" : "Equip";
}

export function renderStashBrowser(f: Frame, host: HTMLElement, ctx: StashCtx) {
  const { used, cap } = countStashUsed(f);
  const head = el("div", "sb-head");
  head.append(
    el("h2", "", "ARMORY STASH"),
    el("span", "sb-cap", `${used} / ${cap}`),
  );
  const bar = el("div", "sb-filters");
  bar.setAttribute("role", "group");
  bar.setAttribute("aria-label", "Stash categories");
  CATEGORIES.forEach(([key, label]) => {
    const chip = btn(
      label,
      `sb-chip${activeCategory === key ? " active" : ""}`,
      () => {
        activeCategory = key;
        ctx.redraw();
      },
    );
    chip.setAttribute("aria-pressed", String(activeCategory === key));
    bar.append(chip);
  });
  const list = filterStashEntries(buildStashEntries(f), activeCategory);
  const grid = el("div", "sb-grid");
  if (!list.length) {
    grid.append(el("div", "sb-empty", "No items in this category yet."));
  }
  const lamp = ctx.getState().headlamp;
  list.forEach((e) => {
    const card = el("div", "sb-card");
    card.style.setProperty("--item-color", e.color);
    const top = el("div", "sb-card-top");
    top.append(el("span", "sb-badge", e.badge), el("b", "sb-qty", `×${e.qty}`));
    card.append(
      top,
      el("strong", "sb-name", e.name),
      el("small", "sb-detail", e.detail),
    );
    if (e.equipKind) {
      card.append(
        btn(actionLabel(e, lamp), "sb-equip", () => quickEquip(f, e, ctx)),
      );
    }
    grid.append(card);
  });
  const kids: HTMLElement[] = [head, bar];
  if (stashNotice) {
    const note = el("small", "sb-note", stashNotice);
    note.setAttribute("role", "status");
    kids.push(note);
  }
  kids.push(grid);
  host.replaceChildren(...kids);
}
