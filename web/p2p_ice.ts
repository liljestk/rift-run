// Shared local WebRTC helpers: ICE gathering for offline SDP exchange, guarded
// DataChannel sends, and connection-loss detection with a reconnect grace period.

/** Stop gathering this long after the first candidate (local host candidates arrive together). */
export const ICE_SETTLE_MS = 1500;
/** Hard cap on ICE gathering so code generation never stalls. */
export const ICE_GATHER_LIMIT_MS = 3000;
/** "disconnected" often recovers on its own; wait this long before tearing down. */
export const DISCONNECT_GRACE_MS = 4000;

export function waitForIce(pc: RTCPeerConnection): Promise<void> {
  if (pc.iceGatheringState === "complete") {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    let settled = false;
    let firstTimer: number | undefined;
    const finish = () => {
      if (settled) {
        return;
      }
      settled = true;
      clearTimeout(hardTimer);
      clearTimeout(firstTimer);
      pc.removeEventListener("icegatheringstatechange", onState);
      pc.removeEventListener("icecandidate", onCand);
      resolve();
    };
    const onState = () => {
      if (pc.iceGatheringState === "complete") {
        finish();
      }
    };
    const onCand = (e: RTCPeerConnectionIceEvent) => {
      if (!e.candidate) {
        finish();
      } else if (firstTimer === undefined) {
        firstTimer = window.setTimeout(finish, ICE_SETTLE_MS);
      }
    };
    const hardTimer = window.setTimeout(finish, ICE_GATHER_LIMIT_MS);
    pc.addEventListener("icegatheringstatechange", onState);
    pc.addEventListener("icecandidate", onCand);
  });
}

/**
 * Calls onDown immediately on "failed"/"closed", or after DISCONNECT_GRACE_MS of
 * continuous "disconnected". onDown may fire more than once; callers must be idempotent.
 */
export function watchConnection(pc: RTCPeerConnection, onDown: () => void) {
  let grace: number | undefined;
  pc.addEventListener("connectionstatechange", () => {
    const state = pc.connectionState;
    clearTimeout(grace);
    grace = undefined;
    if (state === "failed" || state === "closed") {
      onDown();
    } else if (state === "disconnected") {
      grace = window.setTimeout(onDown, DISCONNECT_GRACE_MS);
    }
  });
}

/** Sends on an open channel. Returns false when closed or when send throws (logged). */
export function safeSend(
  ch: RTCDataChannel | undefined,
  data: string | Uint8Array<ArrayBuffer>,
): boolean {
  if (ch?.readyState !== "open") {
    return false;
  }
  try {
    if (typeof data === "string") {
      ch.send(data);
    } else {
      ch.send(data);
    }
    return true;
  } catch (error) {
    console.warn("DataChannel send failed on " + ch.label, error);
    return false;
  }
}
