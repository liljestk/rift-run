import { runLobbyTabs } from "./rc_hooks";
import {
  tracker,
  objective,
  coreWarning,
  resultTitle,
  raidClock,
} from "./raid_status";

import { recoveryAlert } from "./exits";
// Live HUD, lobby transitions, and P2P chrome updates.
import { forecast } from "./weather";
import { vitals } from "./armor";
import { prepare, report, selection, recoveryNotice } from "./briefing";
import { updateProfileTag } from "./mission_brief";
import { pack } from "./discovery";
import { recordRun } from "./p2p_stats";
import type { Frame } from "./scene";
import * as spectate from "./spectate";
import { updateTouch } from "./touch_actions";
import { workshop } from "./workshop";
import { cargo } from "./rank";
import type { GameTransport } from "./transport";
import { p2pCapacity, serverCapacity } from "./constants";

// Pilots deeper than this many tiles below the snapshot origin get the low-altitude tint.
const lowDepthTiles = 70;

import "./surge_hud.css";
import { warning } from "./events";
import { updateElements } from "./element_bar";
import { syncDropForOverflow } from "./loadout_ui";
import { updateSurgeHud } from "./surge_hud";
import { updateBeltHud, type BeltTrigger } from "./consumables_fx";
export type HudState = {
  hurtUntil: number;
  lastStatus: string;
  stock: string;
  onStatsUpdated: () => void;
  onBelt?: (action: BeltTrigger) => void;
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

function syncP2PTabs(isP2P: boolean) {
  for (const tab of ["shop", "skills"]) {
    const btn = document.querySelector<HTMLButtonElement>(
      `#tabs button[value="${tab}"]`,
    );
    if (btn) {
      btn.disabled = isP2P;
      btn.title = isP2P ? "Disabled in Offline P2P mode" : "";
    }
  }
  const board = document.getElementById("board");
  if (
    isP2P &&
    (board?.dataset.tab === "shop" || board?.dataset.tab === "skills")
  ) {
    board.dataset.tab = "raid";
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
      pill.textContent = `SERVER · ${serverCapacity} MAX`;
      hint.textContent = "Saved profile, shop & progression active";
    } else if (mode === "p2p-host") {
      pill.textContent = `P2P HOST · ${p2pCapacity} MAX`;
      hint.textContent = "Hosting locally · Invite friends via QR or code";
    } else if (mode === "p2p-peer") {
      pill.textContent = `P2P GUEST · ${p2pCapacity} MAX`;
      hint.textContent = "Connected to host · Local stats only";
    } else {
      pill.textContent = `OFFLINE P2P · ${p2pCapacity} MAX`;
      hint.textContent = "No server needed · Play solo or pair via QR";
    }
  }
  syncP2PTabs(isP2P);
  element("#p2p-open").textContent = isHost
    ? "Invite / Room"
    : isP2P
      ? "P2P Menu"
      : "Offline P2P";
}

function updateHeader(f: Frame, isP2P: boolean) {
  const activeSector = f.SectorID
    ? f.Sectors?.find((s) => s.ID === f.SectorID)
    : undefined;
  const sector = activeSector
    ? " / " + activeSector.Name.toUpperCase()
    : (f.Compact ? " / VAULT " : " / FRONTIER ") + String(f.Seed).slice(-5);
  label(
    "#sector",
    (document.body.matches(".live,.watching")
      ? f.Real
        ? "REAL"
        : "FAST"
      : "") + sector,
  );
  const real = document.body.matches(".live,.watching")
    ? f.Real
    : selection.Rules === 1;
  updateProfileTag(f, real, isP2P);
  const online = isP2P
    ? `${f.Online}/${p2pCapacity} ONLINE`
    : f.Online + " ONLINE";
  const clock = raidClock(f.Ticks, f.Hz);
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
  const nextStock = live
    ? ""
    : f.Locker.join(",") +
      ":" +
      f.Stash.join(",") +
      ":" +
      f.Bank +
      JSON.stringify(f.Career) +
      JSON.stringify([f.CampaignStage, f.Completed, f.Repeats]) +
      JSON.stringify(f.SectorPop ?? null) +
      (f.WorkAck ?? "") +
      (f.Board?.Current.ID ?? "");
  if (live || (st.lastStatus === me.Status && nextStock === st.stock)) {
    return;
  }
  prepare(f);
  workshop(f, transport);
  runLobbyTabs(f, transport);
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
    if (!live) {
      syncDropForOverflow(f, selection.Rules === 1);
    }
    return;
  }
  const wasActive = st.lastStatus === "live" || st.lastStatus === "spectating";
  st.lastStatus = me.Status;
  document.body.classList.remove("pack-open");
  element("#kit").setAttribute("aria-expanded", "false");
  recordP2POutcome(me, transport?.mode !== "server", wasActive && !live, st);
  const button = element<HTMLButtonElement>("#drop");
  element("#startup-retry").hidden = true;
  button.disabled = ["saving", "retrying save"].includes(me.Status);
  button.textContent = me.Status === "ready" ? "Drop in" : "Drop again";
  syncDropForOverflow(f, selection.Rules === 1);
  element("#medals").textContent = [
    f.Runs ? "★ First escape" : "",
    f.Earned >= 10 ? "★ Prospector" : "",
    f.Runs >= 5 ? "★ Regular" : "",
  ]
    .filter(Boolean)
    .join("   ");
  if (me.Status === "ready" && me.Report) {
    element("#info").textContent = recoveryNotice(me.Report, f);
  }
  if (!live && me.Status !== "ready") {
    element("h1").textContent = resultTitle(f);
    element("#info").textContent = report(f);
  }
}

function updateLiveBars(f: Frame, live: boolean, st: HudState) {
  const me = f.Players[f.ID];
  if (live) {
    vitals(f);
    updateTouch(f);
  }
  if (st.onBelt) {
    updateBeltHud(f, st.onBelt);
  }
  const rope =
    me.Tail && !me.OnRope
      ? "  /  Move to rope"
      : me.Anchor
        ? "  /  ROPE " +
          Math.round(me.Length) +
          (me.Grapple ? "" : " · Release to detach")
        : "";
  label(
    "#route",
    live
      ? ["◆ " + me.Cargo, objective(f) + rope, f.Real ? cargo(me.Parts) : ""]
          .filter(Boolean)
          .join(" / ")
      : "",
  );
  pack(f);
  label("#tracker", live ? tracker(f) : "");
  updateElements(f, live);
  label("#warning", live ? warning(f) || coreWarning(f) : "");
  label("#recovery", live ? recoveryAlert(f) : "");
  updateSurgeHud(f, live);
  const weather = element("#condition");
  label("#condition", live ? forecast(f) : "");
  weather.classList.toggle("urgent", !!f.Tremor);
  weather.classList.toggle("storm", f.Condition === "blizzard");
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
  if (live || watching) {
    document.body.classList.toggle("real", f.Real);
  }
  document.body.classList.toggle("watching", watching);
  document.body.classList.toggle(
    "low",
    live && me.Y - origin.Y > lowDepthTiles,
  );
  updateHeader(f, transport?.mode !== "server");
  updateLiveBars(f, live, st);
  spectate.sync(f);
  refreshLobby(f, transport, st, live || watching);
}
