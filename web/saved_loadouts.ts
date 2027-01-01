// 3 saved Real loadout slots (#loadout-kits): atomic save and safe restore with
// starter fallbacks (Handgun, Rope, empty armor/gadget) that never auto-purchase.
import { armor, chooseOutfit } from "./armor";
import { equipRecipe, selection } from "./briefing";
import { chooseGadget, selectedGadgetFor } from "./gadgets";
import { uniqueRequestId } from "./inventory_manage";
import { chooseHook, usingHook } from "./loadout";
import { command } from "./protocol";
import { needed, onlineCatalog, type SavedKit } from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

const kitCount = 3;
const drafts = ["", "", ""];
let pending = "";
let notice = "";
let lastTransport: GameTransport | undefined;

function hasKit(kit: SavedKit | undefined): boolean {
  if (!kit) {
    return false;
  }
  return Boolean(
    kit.Name ||
    kit.Gear ||
    kit.Suit ||
    kit.Grapple ||
    kit.Gadget ||
    kit.Armor?.some(Boolean),
  );
}

function kitSummary(f: Frame, kit: SavedKit | undefined): string {
  if (!hasKit(kit) || !kit) {
    return "Empty slot";
  }
  const weapon =
    kit.Gear > 0 && f.Tools[kit.Gear] ? f.Tools[kit.Gear].Name : "Handgun";
  const suit = f.Suits[kit.Suit]?.Name ?? "Scout";
  const plates = (kit.Armor ?? []).filter(Boolean).length;
  const parts = [weapon, suit];
  if (plates > 0) {
    parts.push(`${plates} armor`);
  }
  if (kit.Grapple) {
    parts.push("Hook");
  }
  if (kit.Gadget > 0) {
    const g = f.Gadgets?.find((entry) => entry.ID === kit.Gadget);
    parts.push(g ? g.Name : "Utility");
  }
  return parts.join(" · ");
}

function resolveArmor(f: Frame, kit: SavedKit) {
  const nextArmor = [0, 0, 0];
  let fellBack = false;
  for (let slot = 0; slot < 3; slot++) {
    const id = kit.Armor?.[slot] ?? 0;
    if (!id) {
      continue;
    }
    const owned =
      f.ArmorShop[id - 1]?.Slot === slot &&
      (f.Locker[id - 1] ?? 0) > 0 &&
      !needed(f, "a" + id);
    if (owned) {
      nextArmor[slot] = id;
    } else {
      fellBack = true;
    }
  }
  return { nextArmor, fellBack };
}

function resolveGadget(f: Frame, id: number) {
  if (id <= 0 || id > 3) {
    return { gadget: 0, fellBack: false };
  }
  const ok = (f.Career.Gadgets?.[id - 1] ?? 0) > 0 && !needed(f, "g" + id);
  return ok ? { gadget: id, fellBack: false } : { gadget: 0, fellBack: true };
}

function resolveKit(f: Frame, kit: SavedKit) {
  const gearOk =
    kit.Gear >= 2 && (f.Stash[kit.Gear] ?? 0) > 0 && !needed(f, "w" + kit.Gear);
  const gear = gearOk ? kit.Gear : 0;
  const armorRes = resolveArmor(f, kit);
  const gadRes = resolveGadget(f, kit.Gadget);
  const suit = kit.Suit >= 0 && kit.Suit < f.Suits.length ? kit.Suit : 0;
  const grapple =
    Boolean(kit.Grapple) && f.Career.Hooks > 0 && !needed(f, "hook");
  const fellBack =
    (kit.Gear >= 2 && !gearOk) ||
    armorRes.fellBack ||
    gadRes.fellBack ||
    (Boolean(kit.Grapple) && !grapple);
  return {
    gear,
    nextArmor: armorRes.nextArmor,
    suit,
    grapple,
    gadget: gadRes.gadget,
    fellBack,
  };
}

function restoreKit(
  f: Frame,
  slot: number,
  kit: SavedKit,
  onRestored: () => void,
) {
  const res = resolveKit(f, kit);
  chooseOutfit(f, 1);
  armor[0] = res.nextArmor[0];
  armor[1] = res.nextArmor[1];
  armor[2] = res.nextArmor[2];
  selection.Suit = res.suit;
  chooseHook(res.grapple);
  chooseGadget(true, res.gadget);
  // equipRecipe updates briefing.ts's private Real weapon selection and refreshes Loadout.
  equipRecipe(f, {
    Kind: "weapon",
    Item: res.gear,
    Level: 1,
    Project: 0,
    Amber: 0,
  });
  const name = kit.Name || `Kit ${slot + 1}`;
  notice = res.fellBack
    ? `Restored ${name} (missing items fell back to starter)`
    : `Restored ${name}`;
  onRestored();
}

function saveSlot(
  f: Frame,
  transport: GameTransport,
  slot: number,
  name: string,
  refresh: () => void,
) {
  const status = f.Players[f.ID].Status;
  if (pending || status === "saving" || status === "retrying save") {
    return;
  }
  pending = uniqueRequestId();
  notice = `Saving Kit ${slot + 1}…`;
  refresh();
  transport.send(
    command("loadout", {
      Request: pending,
      KitSlot: slot,
      KitName: name
        .replace(/[^\x20-\x7e]/g, "")
        .trim()
        .slice(0, 18),
      Gear: selection.Gear,
      Armor: [...armor],
      Suit: selection.Suit,
      Grapple: usingHook(true),
      Gadget: selectedGadgetFor(true),
    }),
  );
}

function kitCard(
  f: Frame,
  transport: GameTransport,
  slot: number,
  busy: boolean,
  refresh: () => void,
) {
  const kit = f.Career.Loadouts?.[slot];
  const card = document.createElement("div");
  card.className = "kit-card";
  const input = document.createElement("input");
  input.type = "text";
  input.maxLength = 18;
  input.placeholder = `Kit ${slot + 1} name…`;
  input.setAttribute("aria-label", `Saved loadout ${slot + 1} name`);
  input.value = drafts[slot] || kit?.Name || "";
  input.oninput = () => {
    drafts[slot] = input.value;
  };
  const info = document.createElement("small");
  info.textContent = kitSummary(f, kit);
  const actions = document.createElement("div");
  actions.className = "kit-actions";
  const save = document.createElement("button");
  save.type = "button";
  save.textContent = "Save";
  save.disabled = busy;
  save.onclick = () => {
    drafts[slot] = input.value;
    saveSlot(f, transport, slot, input.value, refresh);
  };
  const load = document.createElement("button");
  load.type = "button";
  load.textContent = "Restore";
  load.disabled = busy || !hasKit(kit);
  load.onclick = () => {
    if (kit) {
      restoreKit(f, slot, kit, refresh);
    }
  };
  actions.append(save, load);
  card.append(input, info, actions);
  return card;
}

export function renderSavedLoadouts(
  f: Frame,
  transport: GameTransport | undefined,
  real: boolean,
) {
  const box = document.getElementById("loadout-kits");
  if (!box) {
    return;
  }
  if (lastTransport !== transport) {
    lastTransport = transport;
    pending = "";
    notice = "";
    drafts.fill("");
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Loadout saved";
  }
  if (!real || !onlineCatalog(f) || !transport) {
    box.replaceChildren();
    return;
  }
  const status = f.Players[f.ID].Status;
  const busy =
    Boolean(pending) || status === "saving" || status === "retrying save";
  const refresh = () => renderSavedLoadouts(f, transport, real);
  const head = document.createElement("h2");
  head.textContent = "SAVED LOADOUTS ";
  const sub = document.createElement("span");
  sub.textContent = "3 REAL KITS";
  head.append(sub);
  const list = document.createElement("div");
  list.className = "kit-grid";
  for (let slot = 0; slot < kitCount; slot++) {
    list.append(kitCard(f, transport, slot, busy, refresh));
  }
  const children: HTMLElement[] = [head, list];
  if (notice) {
    const fb = document.createElement("small");
    fb.className = "kit-status";
    fb.setAttribute("role", "status");
    fb.textContent = notice;
    children.push(fb);
  }
  box.replaceChildren(...children);
}
