// Live HUD, lobby transitions, and P2P chrome updates.
import { armory, vitals } from "./armor";
import { prepare, report, tracker, objective } from "./briefing";
import { pack } from "./discovery";
import { recordRun } from "./p2p_stats";
import type { Frame } from "./scene";
import * as spectate from "./spectate";
import { updateTouch } from "./touch_actions";
import { market } from "./store";
import type { GameTransport } from "./transport";

export type HudState = {
  hurtUntil: number;
  lastStatus: string;
  stock: string;
  onStatsUpdated: () => void;
};

export function element<T extends HTMLElement = HTMLElement>(selector: string) {
  const node = document.querySelector<T>(selector);
  if (!node) {
    throw Error(selector);
  }
  return node;
}

export function label(selector: string, value: string) {
  const node = element(selector);
  if (node.textContent !== value) {
    node.textContent = value;
  }
}

export function syncP2PChrome(
  mode: "server" | "p2p-host" | "p2p-peer" | "offline",
) {
  const isP2P = mode !== "server";
  const isHost = mode === "p2p-host";
  document.body.classList.toggle("p2p", isP2P);
  element("#p2p-banner").hidden = !isP2P;
  const pill = document.getElementById("mode-pill");
  const hint = document.getElementById("mode-hint");
  if (pill && hint) {
    if (mode === "server") {
      pill.textContent = "SERVER · 20 MAX";
      hint.textContent = "Saved profile, shop & progression active";
    } else if (mode === "p2p-host") {
      pill.textContent = "P2P HOST · 10 MAX";
      hint.textContent = "Hosting locally · Invite friends via QR or code";
    } else if (mode === "p2p-peer") {
      pill.textContent = "P2P GUEST · 10 MAX";
      hint.textContent = "Connected to host · Local stats only";
    } else {
      pill.textContent = "OFFLINE P2P · 10 MAX";
      hint.textContent = "No server needed · Play solo or pair via QR";
    }
  }
  const shopTab = document.querySelector<HTMLButtonElement>(
    '#tabs button[value="shop"]',
  );
  if (shopTab) {
    shopTab.disabled = isP2P;
    shopTab.title = isP2P ? "Shop is disabled in Offline P2P mode" : "";
  }
  const board = document.getElementById("board");
  if (isP2P && board?.dataset.tab === "shop") {
    board.dataset.tab = "raid";
  }
  element("#p2p-open").textContent = isHost
    ? "Invite / Room"
    : isP2P
      ? "P2P Menu"
      : "Offline P2P";
}

function updateHeader(f: Frame, isP2P: boolean) {
  const sector =
    (f.Compact ? " / VAULT " : " / FRONTIER ") + String(f.Seed).slice(-5);
  label("#sector", sector);
  const tag = isP2P
    ? "P2P · LOCAL"
    : "LV " + (1 + Math.floor(f.Earned / 5)) + "   ◆ " + f.Bank + " AMBER";
  const prefix = f.Name ? f.Name.toUpperCase() + "  ·  " : "";
  label("#profile", prefix + tag);
  const online = isP2P ? f.Online + "/10 ONLINE" : f.Online + " ONLINE";
  const clock = new Date(Math.ceil(f.Ticks / f.Hz) * 1000)
    .toISOString()
    .slice(14, 19);
  label(
    "#clock",
    document.body.matches(".touch.live") && innerWidth < 940
      ? clock
      : online + "    /    " + clock,
  );
}

function updateStore(
  f: Frame,
  transport: GameTransport | undefined,
  st: HudState,
  live: boolean,
) {
  const me = f.Players[f.ID];
  const isP2P = transport?.mode !== "server";
  const nextStock = live
    ? ""
    : f.Locker.join(",") + ":" + f.Stash.join(",") + ":" + f.Bank;
  if (live || (st.lastStatus === me.Status && nextStock === st.stock)) {
    return;
  }
  const noop = () => undefined;
  const buyArmor = isP2P
    ? noop
    : (id: number) => transport?.send(JSON.stringify({ BuyArmor: id }));
  const buyTool = isP2P
    ? noop
    : (id: number) => transport?.send(JSON.stringify({ Buy: id }));
  armory(f, buyArmor);
  prepare(f);
  market(f, buyTool);
  st.stock = nextStock;
}

function recordP2POutcome(
  me: Frame["Players"][string],
  isP2P: boolean,
  finished: boolean,
  st: HudState,
) {
  if (!isP2P || !finished) {
    return;
  }
  if (me.Status !== "banked" && me.Status !== "lost") {
    return;
  }
  const amber = (me.Report?.Amber ?? 0) + (me.Report?.Bonus ?? 0);
  recordRun(me.Status === "banked", amber, me.Report?.Kills ?? 0);
  st.onStatsUpdated();
}

function refreshLobby(
  f: Frame,
  transport: GameTransport | undefined,
  st: HudState,
  live: boolean,
) {
  updateStore(f, transport, st, live);
  const me = f.Players[f.ID];
  if (st.lastStatus === me.Status) {
    return;
  }
  const wasActive = st.lastStatus === "live" || st.lastStatus === "spectating";
  st.lastStatus = me.Status;
  document.body.classList.remove("pack-open");
  element("#kit").setAttribute("aria-expanded", "false");
  recordP2POutcome(me, transport?.mode !== "server", wasActive && !live, st);
  const button = element<HTMLButtonElement>("#drop");
  button.disabled = false;
  button.textContent = me.Status === "ready" ? "Drop in" : "Drop again";
  element("#medals").textContent = [
    f.Runs ? "★ First escape" : "",
    f.Earned >= 10 ? "★ Prospector" : "",
    f.Runs >= 5 ? "★ Regular" : "",
  ]
    .filter(Boolean)
    .join("   ");
  if (!live && me.Status !== "ready") {
    element("h1").textContent = me.Status;
    element("#info").textContent = report(f);
  }
}

function updateLiveBars(f: Frame, live: boolean) {
  const me = f.Players[f.ID];
  if (live) {
    vitals(f);
    updateTouch(f);
  }
  const rope = me.Anchor ? "  /  ROPE " + Math.round(me.Length) : "";
  label(
    "#route",
    live ? "◆ " + me.Cargo + "   /   " + objective(f) + rope : "",
  );
  pack(f);
  label("#tracker", live ? tracker(f) : "");
  let warn = "";
  if (live && me.Hunter) {
    warn = "HUNTER  /  DODGE OR FIRE";
  } else if (live && me.Cores) {
    warn = "CORE TRACKED";
  }
  label("#warning", warn);
}

export function updateHud(
  f: Frame,
  prior: Frame | undefined,
  origin: { X: number; Y: number },
  transport: GameTransport | undefined,
  st: HudState,
) {
  const me = f.Players[f.ID];
  const live = me.Status === "live";
  const watching = me.Status === "spectating";
  if (me.Fall || me.HP < (prior?.Players[f.ID]?.HP ?? 0)) {
    st.hurtUntil = performance.now() + 650;
  }
  document.body.classList.toggle(
    "hurt",
    live && performance.now() < st.hurtUntil,
  );
  document.body.classList.toggle("live", live);
  document.body.classList.toggle("watching", watching);
  document.body.classList.toggle("low", live && me.Y - origin.Y > 70);
  updateHeader(f, transport?.mode !== "server");
  updateLiveBars(f, live);
  spectate.sync(f);
  refreshLobby(f, transport, st, live || watching);
}
