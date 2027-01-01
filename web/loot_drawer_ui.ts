// Live-raid inline Loot & Pack Drawer state controller (I / F / Escape).
import type { ContainerView, PackView } from "./catalog";
import type { BeltTrigger } from "./consumables_fx";
import { sortContainersByDist } from "./loot_drawer";
import {
  containerPane,
  countKey,
  el,
  packPane,
  securePane,
  syncStow,
  type DrawerState,
  type PaneCtx,
  type SendFn,
  type SwapRef,
} from "./loot_drawer_panes";
import type { Frame } from "./scene";

const OPEN_RADIUS = 6.0;
const CLOSE_RADIUS = 7.5;

export type LootDrawer = {
  togglePack: (f?: Frame) => void;
  toggleContainer: (f?: Frame) => void;
  close: () => void;
  isOpen: () => boolean;
  update: (f?: Frame) => void;
  onKey: (code: string, f?: Frame) => boolean;
  onBelt: (
    a: BeltTrigger,
    f: Frame | undefined,
    sendMove: (p: { belt?: number; scan?: boolean }) => void,
  ) => void;
};

function isLivePack(f?: Frame): f is Frame & { Pack: PackView } {
  return Boolean(f?.Real && f.Pack && f.Players[f.ID]?.Status === "live");
}

function findNear(f: Frame, dist: number): ContainerView | undefined {
  const me = f.Players[f.ID];
  if (me?.Status !== "live" || !f.Containers?.length) {
    return undefined;
  }
  const near = sortContainersByDist(
    f.Containers.filter((c) => c.Items?.length > 0),
    me,
  )[0];
  return near && Math.hypot(near.X - me.X, near.Y - me.Y) <= dist
    ? near
    : undefined;
}

function drawerSig(
  pack: PackView,
  ct: ContainerView | undefined,
  swap?: SwapRef,
) {
  const hasKey = ct ? countKey(pack, ct.KeyID) > 0 : false;
  return JSON.stringify([
    ct?.ID ?? 0,
    ct?.Locked,
    ct?.Items,
    hasKey,
    pack.Items,
    pack.Capacity,
    pack.Secure,
    pack.SecureCap,
    pack.Belt,
    swap,
  ]);
}

function clearBeltTimer(st: DrawerState) {
  if (st.beltTimer !== undefined) {
    clearTimeout(st.beltTimer);
    st.beltTimer = undefined;
  }
}

function activeContainer(f: Frame, st: DrawerState) {
  if (!st.cid) {
    st.swap = undefined;
    return undefined;
  }
  const me = f.Players[f.ID];
  const ct = f.Containers?.find((x) => x.ID === st.cid && x.Items?.length);
  if (!ct || Math.hypot(ct.X - me.X, ct.Y - me.Y) > CLOSE_RADIUS) {
    st.cid = 0;
    st.swap = undefined;
    return undefined;
  }
  if (st.swap && (st.swap.cid !== ct.ID || st.swap.slot >= ct.Items.length)) {
    st.swap = undefined;
  }
  return ct;
}

function closeDrawer(st: DrawerState) {
  st.open = false;
  st.cid = 0;
  st.swap = undefined;
  st.sig = "";
  const host = document.getElementById("loot-drawer");
  if (host) {
    host.hidden = true;
  }
}

function renderDrawer(st: DrawerState, send: SendFn, f?: Frame) {
  st.frame = f;
  if (!isLivePack(f)) {
    clearBeltTimer(st);
    return closeDrawer(st);
  }
  const host = document.getElementById("loot-drawer");
  if (!host || !st.open) {
    return closeDrawer(st);
  }
  const ct = activeContainer(f, st);
  const sig = drawerSig(f.Pack, ct, st.swap);
  host.hidden = false;
  if (st.sig !== sig) {
    st.sig = sig;
    const ctx: PaneCtx = {
      f,
      pack: f.Pack,
      st,
      send,
      redraw: () => renderDrawer(st, send, st.frame),
      close: () => closeDrawer(st),
    };
    const body = el("div", "ld-grid");
    if (ct) {
      body.append(containerPane(ctx, ct));
    }
    body.append(packPane(ctx), securePane(ctx));
    host.replaceChildren(body);
  }
  syncStow(host, f.Pack.StowTicks, send);
}

function handleKey(
  code: string,
  f: Frame | undefined,
  st: DrawerState,
  close: () => void,
  togglePack: (f?: Frame) => void,
  toggleContainer: (f?: Frame) => void,
) {
  if (code === "Escape" && st.open) {
    close();
    return true;
  }
  if (!isLivePack(f)) {
    return false;
  }
  if (code === "KeyI") {
    togglePack(f);
    return true;
  }
  if (code === "KeyF" && findNear(f, OPEN_RADIUS)) {
    toggleContainer(f);
    return true;
  }
  return false;
}

export function createLootDrawer(send: SendFn): LootDrawer {
  const st: DrawerState = { open: false, cid: 0, sig: "" };
  const close = () => {
    clearBeltTimer(st);
    closeDrawer(st);
  };
  const update = (f?: Frame) => renderDrawer(st, send, f);
  const togglePack = (f?: Frame) => {
    if (!isLivePack(f)) {
      return;
    }
    if (st.open) {
      return close();
    }
    st.open = true;
    st.sig = "";
    update(f);
  };
  const toggleContainer = (f?: Frame) => {
    const near = isLivePack(f) ? findNear(f, OPEN_RADIUS) : undefined;
    if (!near || (st.open && st.cid === near.ID)) {
      return near ? close() : undefined;
    }
    st.open = true;
    st.cid = near.ID;
    st.swap = undefined;
    st.sig = "";
    update(f);
  };
  return {
    togglePack,
    toggleContainer,
    close,
    isOpen: () => st.open,
    update,
    onBelt(a, f, sendMove) {
      if (a.openPack) {
        if (!st.open && isLivePack(f) && findNear(f, OPEN_RADIUS)) {
          return toggleContainer(f);
        }
        return togglePack(f);
      }
      if (a.cancelStow) {
        return send({ LootAction: "cancel_stow" });
      }
      sendMove(a);
      clearBeltTimer(st);
      st.beltTimer = setTimeout(() => {
        st.beltTimer = undefined;
        if (isLivePack(st.frame)) {
          sendMove({});
        }
      }, 80);
    },
    onKey: (code, f) =>
      handleKey(code, f, st, close, togglePack, toggleContainer),
  };
}
