// Lobby Endgame Command panel: Deep Frontier Rift Ranks I-V & 3-Stage Operations.
import { uniqueRequestId } from "./inventory_manage";
import { stationLevel } from "./m3_calc";
import { command } from "./protocol";
import { rank } from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import {
  appendDebriefEndgame,
  buildCommunitySection,
} from "./endgame_community";
import {
  computeEffectiveRiftRank,
  operationLockReason,
  riftRankLockReason,
  type OperationDef,
  type RiftRankDef,
} from "./endgame_types";

let selectedRiftRank = 0;
let pendingWork = "";
let lastTransport: GameTransport | undefined;

export function getSelectedRiftRank(): number {
  return selectedRiftRank;
}

export function setSelectedRiftRank(rankNum: number) {
  selectedRiftRank = Math.max(0, Math.min(5, Math.trunc(rankNum)));
}

export function endgameJoinFields(
  f: Frame | undefined,
  real: boolean,
  frontier: boolean,
): { RiftRank?: number } {
  if (!real || !frontier || selectedRiftRank <= 0 || !f) {
    return {};
  }
  const isP2P = document.body.classList.contains("p2p");
  const unlocked = computeEffectiveRiftRank(f.Career, rank(f));
  if (riftRankLockReason(unlocked, selectedRiftRank, isP2P)) {
    return {};
  }
  return { RiftRank: selectedRiftRank };
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const n = document.createElement(tag);
  if (cls) {
    n.className = cls;
  }
  if (text !== undefined) {
    n.textContent = text;
  }
  return n;
}

function sendWork(work: "operation" | "claim_project", target: string) {
  if (!lastTransport || pendingWork) {
    return;
  }
  const req = uniqueRequestId();
  pendingWork = req;
  lastTransport.send(
    command("workshop", { Work: work, Target: target, Request: req }),
  );
}

function ensurePanel(): HTMLElement | null {
  let box = document.getElementById("endgame-panel");
  if (box) {
    return box;
  }
  const orders = document.querySelector("#raid .deploy-orders");
  if (!orders) {
    return null;
  }
  box = el("div", "endgame-panel");
  box.id = "endgame-panel";
  orders.append(box);
  return box;
}

function buildRiftRankRow(
  ranks: RiftRankDef[],
  unlocked: number,
  isP2P: boolean,
  rerender: () => void,
): HTMLElement {
  const row = el("div", "eg-rank-row");
  row.setAttribute("role", "group");
  row.setAttribute("aria-label", "Deep Frontier Rift Rank");
  const std = el("button", "eg-rank-btn", "STD");
  std.type = "button";
  std.dataset.rift = "0";
  std.setAttribute("aria-pressed", String(selectedRiftRank === 0));
  std.onclick = () => {
    selectedRiftRank = 0;
    rerender();
  };
  row.append(std);

  for (const rk of ranks) {
    const lock = riftRankLockReason(unlocked, rk.Rank, isP2P);
    const btn = el("button", "eg-rank-btn", rk.Code);
    btn.type = "button";
    btn.dataset.rift = String(rk.Rank);
    btn.disabled = Boolean(lock);
    btn.title = lock || rk.Name;
    btn.setAttribute("aria-pressed", String(selectedRiftRank === rk.Rank));
    btn.onclick = () => {
      selectedRiftRank = rk.Rank;
      rerender();
    };
    row.append(btn);
  }
  return row;
}

function buildRiftSection(
  f: Frame,
  ranks: RiftRankDef[],
  isP2P: boolean,
  rerender: () => void,
): HTMLElement {
  const unlocked = computeEffectiveRiftRank(f.Career, rank(f));
  if (
    selectedRiftRank > 0 &&
    riftRankLockReason(unlocked, selectedRiftRank, isP2P)
  ) {
    selectedRiftRank = 0;
  }
  const sec = el("div", "eg-card");
  sec.id = "deep-frontier-card";
  const head = el("div", "eg-head");
  const pillText =
    selectedRiftRank > 0
      ? `8M · RIFT ${ranks[selectedRiftRank - 1]?.Code ?? selectedRiftRank}`
      : "STANDARD 25M";
  head.append(el("h3", "", "DEEP FRONTIER"), el("span", "eg-pill", pillText));
  const row = buildRiftRankRow(ranks, unlocked, isP2P, rerender);
  const activeDef = selectedRiftRank > 0 ? ranks[selectedRiftRank - 1] : null;
  const noteText = activeDef
    ? `${activeDef.Name} — ${activeDef.Detail}`
    : unlocked > 0
      ? `Unlocked up to Rift Rank ${ranks[unlocked - 1]?.Code ?? unlocked}. Pick I–V for 8-minute endgame incursions.`
      : riftRankLockReason(unlocked, 1, isP2P);
  sec.append(head, row, el("p", "eg-note", noteText));
  return sec;
}

function buildOperationsSection(
  f: Frame,
  ops: OperationDef[],
  isP2P: boolean,
): HTMLElement {
  const sec = el("div", "eg-card");
  sec.id = "operations-card";
  const c = f.Career;
  const lv = rank(f);
  const survey = stationLevel(c, 3);
  const activeID = c?.OpID ?? 0;
  const activeStage = c?.OpStage ?? 0;
  const head = el("div", "eg-head");
  head.append(
    el("h3", "", "OPERATIONS"),
    el("span", "eg-pill", `CLEARS: ${c?.OpClears ?? 0}`),
  );
  const list = el("div", "eg-op-list");
  ops.forEach((op, idx) => {
    const active = activeID === idx + 1;
    const lock = operationLockReason(op, lv, survey, isP2P);
    const item = el("div", active ? "eg-op active" : "eg-op");
    item.dataset.op = op.ID;
    const top = el("div", "eg-op-top");
    top.append(el("strong", "", op.Name));
    if (!isP2P) {
      const btn = el(
        "button",
        active ? "eg-btn sec" : "eg-btn",
        active ? "Abandon" : lock ? "Locked" : "Track",
      );
      btn.type = "button";
      btn.disabled = Boolean(pendingWork) || (!active && Boolean(lock));
      btn.onclick = () => sendWork("operation", active ? "" : op.ID);
      top.append(btn);
    }
    item.append(top);
    const stageIdx = active ? Math.min(2, activeStage) : 0;
    const desc = lock
      ? lock
      : `Stage ${stageIdx + 1}/3: ${op.Stages[stageIdx]}`;
    item.append(el("span", "eg-note", desc));
    list.append(item);
  });
  sec.append(head, list);
  return sec;
}

export function renderEndgameLobby(
  f: Frame,
  transport: GameTransport | undefined,
  real: boolean,
  frontier: boolean,
) {
  lastTransport = transport;
  if (pendingWork && (f.WorkAck === pendingWork || f.WorkError)) {
    pendingWork = "";
  }
  appendDebriefEndgame(f);
  const box = ensurePanel();
  if (!box) {
    return;
  }
  const eg = f.Endgame;
  const isP2P = document.body.classList.contains("p2p");
  if (!real || !frontier || !eg) {
    box.hidden = true;
    return;
  }
  box.hidden = false;
  const rerender = () => renderEndgameLobby(f, transport, real, frontier);
  const nodes: HTMLElement[] = [
    buildRiftSection(f, eg.RiftRanks ?? [], isP2P, rerender),
    buildOperationsSection(f, eg.Operations ?? [], isP2P),
  ];
  if (!isP2P && f.Community) {
    nodes.push(
      buildCommunitySection(f.Community, Boolean(pendingWork), (cycle) =>
        sendWork("claim_project", cycle),
      ),
    );
  }
  box.replaceChildren(...nodes);
}
