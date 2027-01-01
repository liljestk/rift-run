// Inventory resale helpers, favorites star toggles and Loadout management bar.
import { command } from "./protocol";
import { onlineCatalog, type Recipe } from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

const weaponPrices: Record<string, number> = {
  Common: 1,
  Uncommon: 2,
  Rare: 5,
  Epic: 10,
  Legendary: 20,
};
const armorPrices = [1, 2, 4, 8, 14];
const gadgetSellAmber = 2;

let pending = "";
let notice = "";
let lastTransport: GameTransport | undefined;

export function uniqueRequestId(): string {
  return Array.from(crypto.getRandomValues(new Uint32Array(3)), (n) =>
    n.toString(36),
  ).join("-");
}

export function weaponSellPrice(f: Frame, id: number): number {
  if (id < 2 || id === f.RealStarter || id >= f.Stash.length) {
    return 0;
  }
  return weaponPrices[f.Tools[id]?.Grade ?? ""] ?? 0;
}

export function armorSellPrice(f: Frame, id: number): number {
  if (id < 1 || id > f.ArmorShop.length) {
    return 0;
  }
  return armorPrices[(id - 1) % 5] ?? 0;
}

export function recipeSellPrice(f: Frame, r: Recipe): number {
  if (r.Kind === "weapon") {
    return weaponSellPrice(f, r.Item);
  }
  if (r.Kind === "armor") {
    return armorSellPrice(f, r.Item);
  }
  return r.Kind === "gadget" ? gadgetSellAmber : 0;
}

export function isFavorited(f: Frame, key: string): boolean {
  if (key.startsWith("w")) {
    return Boolean(f.Career.Favorites?.[Number(key.slice(1))]);
  }
  if (key.startsWith("a")) {
    return Boolean(f.Career.ArmorFav?.[Number(key.slice(1)) - 1]);
  }
  return false;
}

export function duplicateSummary(f: Frame): { count: number; amber: number } {
  let count = 0;
  let amber = 0;
  for (let id = 2; id < f.Stash.length; id++) {
    if (id === f.RealStarter || f.Stash[id] <= 1 || f.Career.Favorites?.[id]) {
      continue;
    }
    const extra = f.Stash[id] - 1;
    count += extra;
    amber += extra * weaponSellPrice(f, id);
  }
  for (let i = 0; i < f.Locker.length; i++) {
    if (f.Locker[i] <= 1 || f.Career.ArmorFav?.[i]) {
      continue;
    }
    const extra = f.Locker[i] - 1;
    count += extra;
    amber += extra * armorSellPrice(f, i + 1);
  }
  return { count, amber };
}

function makeButton(
  text: string,
  cls: string,
  onClick: () => void,
  disabled = false,
) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = cls;
  btn.textContent = text;
  btn.disabled = disabled;
  btn.onclick = onClick;
  return btn;
}

export function favButton(
  f: Frame,
  key: string,
  name: string,
  onClick: () => void,
  text?: string,
  disabled = false,
) {
  const fav = isFavorited(f, key);
  const btn = makeButton(
    text ?? (fav ? "★" : "☆"),
    "inv-fav",
    onClick,
    disabled,
  );
  btn.setAttribute("aria-pressed", String(fav));
  btn.setAttribute("aria-label", "Favorite " + name);
  return btn;
}

export function dupesButton(f: Frame, onClick: () => void, disabled = false) {
  const dupes = duplicateSummary(f);
  const label = dupes.count
    ? `Sell Duplicates (${dupes.count} · +${dupes.amber} ◆)`
    : "Sell Duplicates (0)";
  return makeButton(label, "inv-dupes", onClick, disabled || dupes.count === 0);
}

function sendOrder(
  f: Frame,
  transport: GameTransport,
  Work: "fav" | "sell",
  Target: string,
  refresh: () => void,
) {
  const status = f.Players[f.ID].Status;
  if (pending || status === "saving" || status === "retrying save") {
    return;
  }
  pending = uniqueRequestId();
  notice = Work === "fav" ? "Updating favorite…" : "Selling…";
  refresh();
  transport.send(command("workshop", { Work, Target, Request: pending }));
}

function decorateGearRows(
  f: Frame,
  transport: GameTransport,
  busy: boolean,
  refresh: () => void,
) {
  const box = document.getElementById("Gear");
  if (!box) {
    return;
  }
  box.querySelectorAll(".gear-actions").forEach((el) => el.remove());
  const ownedIds: number[] = [];
  for (let i = 2; i < f.Stash.length; i++) {
    if (i !== f.RealStarter && f.Stash[i] > 0) {
      ownedIds.push(i);
    }
  }
  const labels = box.querySelectorAll<HTMLLabelElement>(":scope > label");
  ownedIds.forEach((id, idx) => {
    const label = labels[idx + 1];
    if (!label) {
      return;
    }
    const key = "w" + id;
    const price = weaponSellPrice(f, id);
    const bar = document.createElement("div");
    bar.className = "gear-actions";
    const star = favButton(
      f,
      key,
      f.Tools[id].Name,
      () => sendOrder(f, transport, "fav", key, refresh),
      isFavorited(f, key) ? "★ Fav" : "☆ Fav",
      busy,
    );
    const sell = makeButton(
      `Sell 1 (+${price} ◆)`,
      "inv-sell",
      () => sendOrder(f, transport, "sell", key, refresh),
      busy || price <= 0,
    );
    bar.append(star, sell);
    label.after(bar);
  });
}

function armorManageList(
  f: Frame,
  transport: GameTransport,
  busy: boolean,
  refresh: () => void,
) {
  const wrap = document.createElement("div");
  wrap.className = "locker-list";
  for (let i = 0; i < f.Locker.length; i++) {
    if (f.Locker[i] <= 0) {
      continue;
    }
    const plate = f.ArmorShop[i];
    const key = "a" + (i + 1);
    const row = document.createElement("div");
    row.className = "locker-row";
    const title = document.createElement("span");
    title.textContent = `${plate.Grade} ${plate.Name} ×${f.Locker[i]}`;
    const star = favButton(
      f,
      key,
      `${plate.Grade} ${plate.Name}`,
      () => sendOrder(f, transport, "fav", key, refresh),
      undefined,
      busy,
    );
    const sell = makeButton(
      `Sell +${armorSellPrice(f, i + 1)} ◆`,
      "inv-sell",
      () => sendOrder(f, transport, "sell", key, refresh),
      busy,
    );
    row.append(title, star, sell);
    wrap.append(row);
  }
  return wrap;
}

function ensureManagePanel() {
  let panel = document.getElementById("inv-manage");
  if (!panel) {
    const slots = document.getElementById("slots");
    if (slots) {
      panel = document.createElement("div");
      panel.id = "inv-manage";
      panel.className = "inv-manage";
      slots.after(panel);
    }
  }
  return panel;
}

export function renderLoadoutInventory(
  f: Frame,
  transport: GameTransport | undefined,
  real: boolean,
) {
  if (lastTransport !== transport) {
    lastTransport = transport;
    pending = "";
    notice = "";
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Inventory updated";
  }
  const panel = ensureManagePanel();
  if (!real || !onlineCatalog(f) || !transport) {
    document
      .querySelectorAll("#Gear .gear-actions")
      .forEach((el) => el.remove());
    panel?.replaceChildren();
    return;
  }
  const status = f.Players[f.ID].Status;
  const busy =
    Boolean(pending) || status === "saving" || status === "retrying save";
  const refresh = () => renderLoadoutInventory(f, transport, real);
  decorateGearRows(f, transport, busy, refresh);
  const nodes: HTMLElement[] = [];
  const locker = armorManageList(f, transport, busy, refresh);
  if (locker.childElementCount > 0) {
    nodes.push(locker);
  }
  nodes.push(
    dupesButton(
      f,
      () => sendOrder(f, transport, "sell", "dupes", refresh),
      busy,
    ),
  );
  if (notice) {
    const fb = document.createElement("small");
    fb.className = "inv-status";
    fb.setAttribute("role", "status");
    fb.textContent = notice;
    nodes.push(fb);
  }
  panel?.replaceChildren(...nodes);
}
