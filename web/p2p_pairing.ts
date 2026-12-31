// Host & Join QR/code pairing panels for the offline P2P dialog.
// Async buttons are disabled while in flight; a newer request or cancel() supersedes
// older ones via a request token so stale results are cancelled, never shown.
import type { GameCatalog } from "./protocol";
import type { GameTransport } from "./transport";
import { MAX_P2P_PLAYERS, type HostAPI, type InviteSession } from "./p2p_host";
import { startPeer, type PeerJoinResult } from "./p2p_peer";
import { renderQR } from "./qr";

const COPY_RESET_MS = 1500;
const COPY_FAIL_RESET_MS = 4000;
const copyTimers = new WeakMap<HTMLButtonElement, number>();

function byId<T extends HTMLElement = HTMLElement>(id: string): T {
  const el = document.getElementById(id) as T | null;
  if (!el) {
    throw Error("Missing #" + id);
  }
  return el;
}

function errorText(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

function flashCopy(btn: HTMLButtonElement, text: string, ms: number) {
  clearTimeout(copyTimers.get(btn));
  btn.textContent = text;
  copyTimers.set(
    btn,
    window.setTimeout(() => {
      btn.textContent = "Copy Code";
    }, ms),
  );
}

function setCopyShare(
  copyId: string,
  shareId: string,
  field: HTMLTextAreaElement,
  title: string,
) {
  const code = field.value;
  const copyBtn = byId<HTMLButtonElement>(copyId);
  const shareBtn = byId<HTMLButtonElement>(shareId);
  const fallback = (error: unknown) => {
    console.warn("Clipboard copy failed", error);
    field.focus();
    field.select();
    flashCopy(copyBtn, "Copy blocked: code selected", COPY_FAIL_RESET_MS);
  };
  copyBtn.onclick = () => {
    if (!navigator.clipboard) {
      fallback(Error("Clipboard API unavailable"));
      return;
    }
    navigator.clipboard
      .writeText(code)
      .then(() => flashCopy(copyBtn, "Copied!", COPY_RESET_MS), fallback);
  };
  shareBtn.hidden = !navigator.share;
  shareBtn.onclick = () => {
    navigator.share?.({ title, text: code }).catch((error: unknown) => {
      console.warn("Share cancelled or failed", error);
    });
  };
}

type HostPanel = {
  getHost: () => HostAPI | undefined;
  showError: (msg: string) => void;
  openScanner: (onCode: (code: string) => void) => void;
  closeDialog: () => void;
};

export type PanelHandle = { cancel: () => void };

type HostSlot = {
  invite?: InviteSession;
  token: number;
  box: HTMLElement;
  offerText: HTMLTextAreaElement;
  answerInput: HTMLTextAreaElement;
  offerQr: HTMLCanvasElement;
  acceptBtn: HTMLButtonElement;
};

async function showInvite(s: HostSlot, inv: InviteSession) {
  s.invite = inv;
  s.box.hidden = false;
  s.offerText.value = inv.code;
  s.answerInput.value = "";
  setCopyShare(
    "p2p-copy-offer",
    "p2p-share-offer",
    s.offerText,
    "Rift Run Invite",
  );
  await renderQR(s.offerQr, inv.code);
}

function submitAnswer(ctx: HostPanel, s: HostSlot, code: string) {
  const current = s.invite;
  if (!current || s.acceptBtn.disabled) {
    return;
  }
  ctx.showError("");
  s.acceptBtn.disabled = true;
  current
    .acceptAnswer(code)
    .then(() => {
      if (s.invite === current) {
        s.invite = undefined;
        s.box.hidden = true;
        s.answerInput.value = "";
      }
    })
    .catch((err: unknown) => {
      if (s.invite === current) {
        ctx.showError(errorText(err));
      }
    })
    .finally(() => {
      s.acceptBtn.disabled = false;
    });
}

function requestInvite(ctx: HostPanel, s: HostSlot, addBtn: HTMLButtonElement) {
  const host = ctx.getHost();
  if (!host) {
    return;
  }
  s.invite?.cancel();
  s.invite = undefined;
  const mine = ++s.token;
  ctx.showError("");
  addBtn.disabled = true;
  host
    .createInvite()
    .then((inv) => {
      if (mine !== s.token) {
        inv.cancel();
        return;
      }
      return showInvite(s, inv);
    })
    .catch((err: unknown) => {
      if (mine === s.token) {
        ctx.showError(errorText(err));
      }
    })
    .finally(() => {
      addBtn.disabled = host.count() >= MAX_P2P_PLAYERS;
    });
}

export function wireHostPanel(ctx: HostPanel): PanelHandle {
  const s: HostSlot = {
    token: 0,
    box: byId("p2p-offer-box"),
    offerText: byId<HTMLTextAreaElement>("p2p-offer-code"),
    answerInput: byId<HTMLTextAreaElement>("p2p-answer-input"),
    offerQr: byId<HTMLCanvasElement>("p2p-offer-qr"),
    acceptBtn: byId<HTMLButtonElement>("p2p-accept-answer"),
  };
  const addBtn = byId<HTMLButtonElement>("p2p-add-peer");
  addBtn.onclick = () => requestInvite(ctx, s, addBtn);
  s.acceptBtn.onclick = () => submitAnswer(ctx, s, s.answerInput.value);
  byId("p2p-scan-answer").onclick = () =>
    ctx.openScanner((code) => {
      s.answerInput.value = code;
      submitAnswer(ctx, s, code);
    });
  byId("p2p-host-done").onclick = ctx.closeDialog;
  return {
    cancel: () => {
      s.token += 1;
      s.invite?.cancel();
      s.invite = undefined;
      s.box.hidden = true;
    },
  };
}

type JoinPanel = {
  nameInput: HTMLInputElement;
  showError: (msg: string) => void;
  openScanner: (onCode: (code: string) => void) => void;
  onPeerReady: (t: GameTransport, tools: GameCatalog) => void;
};

type JoinSlot = {
  pending?: PeerJoinResult;
  token: number;
  submitBtn: HTMLButtonElement;
};

async function showAnswer(res: PeerJoinResult) {
  byId("p2p-join-answer-box").hidden = false;
  const answerText = byId<HTMLTextAreaElement>("p2p-join-answer-code");
  answerText.value = res.answerCode;
  setCopyShare(
    "p2p-copy-answer",
    "p2p-share-answer",
    answerText,
    "Rift Run Answer",
  );
  await renderQR(byId<HTMLCanvasElement>("p2p-join-answer-qr"), res.answerCode);
}

async function runJoin(
  ctx: JoinPanel,
  s: JoinSlot,
  code: string,
  mine: number,
) {
  const res = await startPeer(ctx.nameInput.value.trim(), code);
  if (mine !== s.token) {
    res.cancel();
    return;
  }
  s.pending = res;
  s.submitBtn.disabled = false;
  await showAnswer(res);
  const { transport, catalog } = await res.ready;
  if (mine === s.token) {
    s.pending = undefined;
    ctx.onPeerReady(transport, catalog);
  } else {
    transport.close();
  }
}

function join(ctx: JoinPanel, s: JoinSlot, code: string) {
  s.pending?.cancel();
  s.pending = undefined;
  const mine = ++s.token;
  ctx.showError("");
  s.submitBtn.disabled = true;
  runJoin(ctx, s, code, mine)
    .catch((err: unknown) => {
      if (mine === s.token) {
        ctx.showError(errorText(err));
      } else {
        console.warn("Superseded join attempt ended", err);
      }
    })
    .finally(() => {
      if (mine === s.token) {
        s.submitBtn.disabled = false;
      }
    });
}

export function wireJoinPanel(ctx: JoinPanel): PanelHandle {
  const s: JoinSlot = {
    token: 0,
    submitBtn: byId<HTMLButtonElement>("p2p-join-submit"),
  };
  const offerInput = byId<HTMLTextAreaElement>("p2p-join-offer");
  s.submitBtn.onclick = () => join(ctx, s, offerInput.value);
  byId("p2p-scan-offer").onclick = () =>
    ctx.openScanner((code) => {
      offerInput.value = code;
      join(ctx, s, code);
    });
  return {
    cancel: () => {
      s.token += 1;
      s.pending?.cancel();
      s.pending = undefined;
      s.submitBtn.disabled = false;
    },
  };
}
