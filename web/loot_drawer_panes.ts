// DOM pane builders for the live-raid inline Loot & Pack Drawer.
import type { ContainerView, LootCatalog, PackItem, PackView } from "./catalog";
import { canStowInSecure, findLootDef, formatPackItem } from "./loot_drawer";
import type { Frame } from "./scene";

const STOW_TICKS = 45;

export type SendFn = (payload: object) => void;
export type SwapRef = { cid: number; slot: number };
export type DrawerState = {
  open: boolean;
  cid: number;
  swap?: SwapRef;
  sig: string;
  frame?: Frame;
  beltTimer?: ReturnType<typeof setTimeout>;
};
export type PaneCtx = {
  f: Frame;
  pack: PackView;
  st: DrawerState;
  send: SendFn;
  redraw: () => void;
  close: () => void;
};

type ItemInfo = ReturnType<typeof formatPackItem>;

export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls: string,
  txt?: string,
) {
  const n = document.createElement(tag);
  if (cls) {
    n.className = cls;
  }
  if (txt !== undefined) {
    n.textContent = txt;
  }
  return n;
}

function btn(txt: string, cls: string, off: boolean, fn: () => void) {
  const b = el("button", cls, txt);
  b.type = "button";
  b.disabled = off;
  b.onclick = fn;
  return b;
}

function itemRow(info: ItemInfo, acts: HTMLElement[]) {
  const r = el("div", "ld-item");
  r.style.setProperty("--item-color", info.color);
  const head = el("div", "ld-item-head");
  head.append(el("span", "ld-badge", info.badge), el("strong", "", info.name));
  const main = el("div", "ld-item-main");
  main.append(head, el("small", "", info.meta));
  const box = el("div", "ld-actions");
  box.append(...acts);
  r.append(main, box);
  return r;
}

export function countKey(pack: PackView, keyID: string): number {
  const id = keyID || "vault_keycard";
  return [...(pack.Items ?? []), ...(pack.Secure ?? [])].reduce(
    (s, x) => s + (x.DefID === id && x.Qty > 0 ? x.Qty : 0),
    0,
  );
}

function sameMods(a?: string[], b?: string[]): boolean {
  for (let i = 0; i < 4; i++) {
    if ((a?.[i] ?? "") !== (b?.[i] ?? "")) {
      return false;
    }
  }
  return true;
}

function canMerge(item: PackItem, pack: PackView, cat?: LootCatalog): boolean {
  const def = findLootDef(cat, item.DefID);
  if (
    item.ToolID ||
    item.ArmorID ||
    (item.Loaded ?? 0) > 0 ||
    !def ||
    def.StackMax <= 1
  ) {
    return false;
  }
  const itemCat = item.Category || def.Category;
  return Boolean(
    pack.Items?.some(
      (p) =>
        p.DefID === item.DefID &&
        (p.Category ?? "") === itemCat &&
        !p.ToolID &&
        !p.ArmorID &&
        (p.Loaded ?? 0) === 0 &&
        sameMods(p.Mods, item.Mods) &&
        (p.Lining ?? "") === (item.Lining ?? "") &&
        p.Qty < def.StackMax,
    ),
  );
}

function swapPicker(
  ctx: PaneCtx,
  ct: ContainerView,
  idx: number,
  keys: number,
) {
  const { f, pack, st, send } = ctx;
  const keyID = ct.KeyID || "vault_keycard";
  const pick = el("div", "ld-swap-picker");
  (pack.Items ?? []).forEach((pi, pIdx) => {
    const sole = ct.Locked && pi.DefID === keyID && keys <= pi.Qty;
    const pName = formatPackItem(pi, f.Loot, f.Tools, f.ArmorShop).name;
    pick.append(
      btn(`↔ ${pName}`, "ld-btn", sole, () => {
        st.swap = undefined;
        send({
          LootAction: "swap",
          LootContainer: ct.ID,
          LootSlot: idx,
          PackSlot: pIdx,
        });
      }),
    );
  });
  return pick;
}

export function containerPane(ctx: PaneCtx, ct: ContainerView) {
  const { f, pack, st, send, redraw } = ctx;
  const pane = el("div", "ld-pane ld-container");
  const hdr = el("div", "ld-head");
  const title = ct.Kind.replace(/_/g, " ").toUpperCase();
  hdr.append(
    el("strong", "", title),
    btn("×", "ld-close", false, () => {
      st.cid = 0;
      st.swap = undefined;
      redraw();
    }),
  );
  pane.append(hdr);
  const keys = countKey(pack, ct.KeyID);
  const unlocked = !ct.Locked || keys > 0;
  if (ct.Locked) {
    const msg = unlocked
      ? "Unlocks with Vault Keycard"
      : "Requires Vault Keycard";
    pane.append(el("div", unlocked ? "ld-lock ok" : "ld-lock", msg));
  }
  const full = (pack.Items?.length ?? 0) >= pack.Capacity;
  const items = ct.Items ?? [];
  if (st.swap && (st.swap.cid !== ct.ID || st.swap.slot >= items.length)) {
    st.swap = undefined;
  }
  items.forEach((it, idx) => {
    const info = formatPackItem(it, f.Loot, f.Tools, f.ArmorShop);
    const swapping = st.swap?.cid === ct.ID && st.swap.slot === idx;
    const act =
      !full || canMerge(it, pack, f.Loot)
        ? btn("Take", "ld-btn accent", !unlocked, () =>
            send({ LootAction: "take", LootContainer: ct.ID, LootSlot: idx }),
          )
        : btn("Swap", "ld-btn", !unlocked, () => {
            st.swap = swapping ? undefined : { cid: ct.ID, slot: idx };
            redraw();
          });
    pane.append(itemRow(info, [act]));
    if (swapping) {
      pane.append(swapPicker(ctx, ct, idx, keys));
    }
  });
  return pane;
}

export function packPane(ctx: PaneCtx) {
  const { f, pack, send, close } = ctx;
  const items = pack.Items ?? [];
  const secFull = (pack.Secure?.length ?? 0) >= pack.SecureCap;
  const beltOpen = (pack.Belt ?? []).some((b) => !b.DefID || b.Qty <= 0);
  const pane = el("div", "ld-pane ld-pack");
  const hdr = el("div", "ld-head");
  hdr.append(
    el("strong", "", `PACK ${items.length} / ${pack.Capacity}`),
    btn("Close [I]", "ld-close", false, close),
  );
  pane.append(hdr);
  if (!items.length) {
    pane.append(el("div", "ld-empty", "Pack empty"));
    return pane;
  }
  items.forEach((it, idx) => {
    const acts: HTMLElement[] = [];
    if (it.ToolID > 0 || (it.Category === "consumable" && beltOpen)) {
      const lbl = it.ToolID > 0 ? "Equip" : "Belt";
      acts.push(
        btn(lbl, "ld-btn accent", false, () =>
          send({ LootAction: "equip_pack", PackSlot: idx }),
        ),
      );
    }
    const ok = canStowInSecure(it, f.Loot);
    const stowLbl = !ok
      ? "Not allowed"
      : secFull
        ? "Secure full"
        : "Stow (1.5s)";
    acts.push(
      btn(stowLbl, "ld-btn", !ok || secFull, () =>
        send({ LootAction: "stow", PackSlot: idx }),
      ),
      btn("Drop", "ld-btn warn", false, () =>
        send({ LootAction: "drop", PackSlot: idx }),
      ),
    );
    pane.append(
      itemRow(formatPackItem(it, f.Loot, f.Tools, f.ArmorShop), acts),
    );
  });
  return pane;
}

export function securePane(ctx: PaneCtx) {
  const { f, pack } = ctx;
  const sec = pack.Secure ?? [];
  const pane = el("div", "ld-pane ld-secure");
  const hdr = el("div", "ld-head");
  hdr.append(el("strong", "", `SECURE CASE ${sec.length} / ${pack.SecureCap}`));
  pane.append(
    hdr,
    el(
      "small",
      "ld-safe-note",
      "SAFE ON DEATH · Schematics / Intel / Keycards",
    ),
  );
  if (!sec.length) {
    pane.append(el("div", "ld-empty", "No secured items"));
    return pane;
  }
  sec.forEach((it) =>
    pane.append(itemRow(formatPackItem(it, f.Loot, f.Tools, f.ArmorShop), [])),
  );
  return pane;
}

export function syncStow(host: HTMLElement, ticks: number, send: SendFn) {
  let bar = host.querySelector<HTMLElement>(".ld-stow-bar");
  if (ticks <= 0) {
    return bar?.remove();
  }
  if (!bar) {
    bar = el("div", "ld-stow-bar");
    const prog = el("progress", "");
    prog.max = STOW_TICKS;
    bar.append(
      el("span", "", "Stowing… 1.5s"),
      prog,
      btn("Cancel", "ld-btn warn", false, () =>
        send({ LootAction: "cancel_stow" }),
      ),
    );
    host.querySelector(".ld-secure")?.append(bar);
  }
  const prog = bar.querySelector("progress");
  if (prog) {
    prog.value = Math.max(0, STOW_TICKS - ticks);
  }
}
