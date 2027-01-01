// Post-Raid Recovery Tray (#recovery-tray) and #drop overflow gating.
import { uniqueRequestId } from "./inventory_manage";
import { countOverflowItems } from "./loadout_calc";
import { formatPackItem } from "./loot_drawer";
import { command } from "./protocol";
import { onlineCatalog } from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

let pendingWork = "";
let trayNotice = "";
let lastTransport: GameTransport | undefined;

export function syncTrayTransport(
  f: Frame,
  transport: GameTransport | undefined,
  onReset?: () => void,
) {
  if (lastTransport !== transport) {
    lastTransport = transport;
    pendingWork = "";
    trayNotice = "";
    onReset?.();
  }
  if (f.WorkAck && f.WorkAck === pendingWork) {
    pendingWork = "";
    trayNotice = f.WorkError || "Recovery tray updated";
  }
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

function btn(text: string, cls: string, onClick: () => void, disabled = false) {
  const n = el("button", cls, text);
  n.type = "button";
  n.disabled = disabled;
  n.onclick = onClick;
  return n;
}

const isBusy = (f: Frame) =>
  Boolean(pendingWork) ||
  ["saving", "retrying save"].includes(f.Players[f.ID]?.Status ?? "");

export function syncDropForOverflow(f: Frame, real: boolean) {
  const button = document.querySelector<HTMLButtonElement>("#drop");
  const me = f.Players[f.ID];
  if (!button || !me || me.Status === "live" || me.Status === "spectating") {
    return;
  }
  if (me.Status === "saving" || me.Status === "retrying save") {
    delete button.dataset.overflowLock;
    return;
  }
  const p2p = document.body.classList.contains("p2p");
  const blocked = real && !p2p && countOverflowItems(f.Career).count > 0;
  if (blocked) {
    button.disabled = true;
    button.textContent = "CLEAR RECOVERY TRAY";
    button.dataset.overflowLock = "1";
  } else if (button.dataset.overflowLock === "1") {
    button.disabled = false;
    button.textContent = me.Status === "ready" ? "Drop in" : "Drop again";
    delete button.dataset.overflowLock;
  }
}

function sendOverflow(
  f: Frame,
  t: GameTransport | undefined,
  Work: "clear_overflow" | "sell_overflow",
  Target: string,
) {
  if (!t || isBusy(f)) {
    return;
  }
  pendingWork = uniqueRequestId();
  trayNotice = "Updating…";
  syncRecoveryTray(f, true, t);
  t.send(command("workshop", { Work, Target, Request: pendingWork }));
}

function buildTrayList(
  f: Frame,
  items: ReturnType<typeof countOverflowItems>["items"],
  transport: GameTransport | undefined,
  busy: boolean,
) {
  const list = el("div", "rt-list");
  items.forEach(({ slot, item }) => {
    const info = formatPackItem(item, f.Loot, f.Tools, f.ArmorShop);
    const row = el("div", "rt-row");
    row.style.setProperty("--item-color", info.color);
    row.append(
      el("span", "rt-item-name", `${info.name} (${info.meta})`),
      btn(
        "Sell",
        "rt-btn",
        () => sendOverflow(f, transport, "sell_overflow", String(slot)),
        busy,
      ),
    );
    list.append(row);
  });
  return list;
}

export function syncRecoveryTray(
  f: Frame,
  real: boolean,
  transport: GameTransport | undefined,
  onReset?: () => void,
) {
  const tray = document.getElementById("recovery-tray");
  if (!tray) {
    return;
  }
  syncTrayTransport(f, transport, onReset);
  const ov = countOverflowItems(f.Career);
  const show = real && onlineCatalog(f) && ov.count > 0;
  tray.hidden = !show;
  if (!show) {
    tray.replaceChildren();
    return;
  }
  const busy = isBusy(f);
  const noun = ov.count === 1 ? "item" : "items";
  const head = el("div", "rt-head");
  const msg = `POST-RAID RECOVERY TRAY · ${ov.count} ${noun} — Clear or sell before next Real drop`;
  head.append(el("strong", "rt-title", msg));
  const actions = el("div", "rt-actions");
  actions.append(
    btn(
      "Move All to Stash",
      "rt-btn accent",
      () => sendOverflow(f, transport, "clear_overflow", ""),
      busy,
    ),
    btn(
      "Sell All",
      "rt-btn danger",
      () => sendOverflow(f, transport, "sell_overflow", "all"),
      busy,
    ),
  );
  const kids: HTMLElement[] = [
    head,
    actions,
    buildTrayList(f, ov.items, transport, busy),
  ];
  if (trayNotice) {
    const status = el("small", "rt-status", trayNotice);
    status.setAttribute("role", "status");
    kids.push(status);
  }
  tray.replaceChildren(...kids);
}
