// Host & Join QR/code pairing panels for the offline P2P dialog.
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import type { HostAPI, InviteSession } from "./p2p_host";
import { startPeer, type PeerJoinResult } from "./p2p_peer";
import { renderQR } from "./qr";

function byId<T extends HTMLElement = HTMLElement>(id: string): T {
  const el = document.getElementById(id) as T | null;
  if (!el) {
    throw Error("Missing #" + id);
  }
  return el;
}

function setCopyShare(
  copyId: string,
  shareId: string,
  code: string,
  title: string,
) {
  const copyBtn = byId<HTMLButtonElement>(copyId);
  const shareBtn = byId<HTMLButtonElement>(shareId);
  copyBtn.onclick = () => {
    void navigator.clipboard?.writeText(code).then(() => {
      copyBtn.textContent = "Copied!";
      setTimeout(() => {
        copyBtn.textContent = "Copy Code";
      }, 1500);
    });
  };
  shareBtn.hidden = !navigator.share;
  shareBtn.onclick = () => {
    void navigator.share?.({ title, text: code }).catch(() => undefined);
  };
}

type HostPanel = {
  getHost: () => HostAPI | undefined;
  showError: (msg: string) => void;
  openScanner: (onCode: (code: string) => void) => void;
  closeDialog: () => void;
};

async function showOfferCard(
  inviteBox: HTMLElement,
  offerText: HTMLTextAreaElement,
  answerInput: HTMLTextAreaElement,
  offerQr: HTMLCanvasElement,
  code: string,
) {
  inviteBox.hidden = false;
  offerText.value = code;
  answerInput.value = "";
  setCopyShare("p2p-copy-offer", "p2p-share-offer", code, "Rift Run Invite");
  await renderQR(offerQr, code);
}

export function wireHostPanel(ctx: HostPanel) {
  let invite: InviteSession | undefined;
  const inviteBox = byId("p2p-offer-box");
  const offerText = byId<HTMLTextAreaElement>("p2p-offer-code");
  const answerInput = byId<HTMLTextAreaElement>("p2p-answer-input");
  const offerQr = byId<HTMLCanvasElement>("p2p-offer-qr");

  const submitAnswer = (code: string) => {
    if (!invite) {
      return;
    }
    ctx.showError("");
    void invite
      .acceptAnswer(code)
      .then(() => {
        invite = undefined;
        inviteBox.hidden = true;
        answerInput.value = "";
      })
      .catch((err: unknown) => {
        ctx.showError(err instanceof Error ? err.message : String(err));
      });
  };

  byId("p2p-add-peer").onclick = () => {
    const host = ctx.getHost();
    if (!host) {
      return;
    }
    invite?.cancel();
    ctx.showError("");
    void host
      .createInvite()
      .then(async (inv) => {
        invite = inv;
        await showOfferCard(
          inviteBox,
          offerText,
          answerInput,
          offerQr,
          inv.code,
        );
      })
      .catch((err: unknown) => {
        ctx.showError(err instanceof Error ? err.message : String(err));
      });
  };

  byId("p2p-accept-answer").onclick = () => submitAnswer(answerInput.value);
  byId("p2p-scan-answer").onclick = () =>
    ctx.openScanner((code) => {
      answerInput.value = code;
      submitAnswer(code);
    });
  byId("p2p-host-done").onclick = ctx.closeDialog;
}

export function wireJoinPanel(ctx: {
  nameInput: HTMLInputElement;
  showError: (msg: string) => void;
  openScanner: (onCode: (code: string) => void) => void;
  onPeerReady: (t: GameTransport, tools: Frame["Tools"]) => void;
}) {
  let pending: PeerJoinResult | undefined;
  const offerInput = byId<HTMLTextAreaElement>("p2p-join-offer");
  const answerBox = byId("p2p-join-answer-box");
  const answerText = byId<HTMLTextAreaElement>("p2p-join-answer-code");
  const answerQr = byId<HTMLCanvasElement>("p2p-join-answer-qr");

  const runJoin = (code: string) => {
    pending?.cancel();
    ctx.showError("");
    void startPeer(ctx.nameInput.value.trim(), code)
      .then(async (res) => {
        pending = res;
        answerBox.hidden = false;
        answerText.value = res.answerCode;
        setCopyShare(
          "p2p-copy-answer",
          "p2p-share-answer",
          res.answerCode,
          "Rift Run Answer",
        );
        await renderQR(answerQr, res.answerCode);
        const { transport, catalog } = await res.ready;
        pending = undefined;
        ctx.onPeerReady(transport, catalog);
      })
      .catch((err: unknown) => {
        ctx.showError(err instanceof Error ? err.message : String(err));
      });
  };

  byId("p2p-join-submit").onclick = () => runJoin(offerInput.value);
  byId("p2p-scan-offer").onclick = () =>
    ctx.openScanner((code) => {
      offerInput.value = code;
      runJoin(code);
    });
}
