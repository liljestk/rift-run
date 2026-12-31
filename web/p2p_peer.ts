// Offline P2P peer: connects to a host over local WebRTC DataChannels.
// `ready` rejects on cancel, timeout, incompatible host or connection loss; startPeer
// closes the RTCPeerConnection if any SDP/ICE step fails.
import { checkedCatalog, inbox, type GameCatalog } from "./protocol";
import type { GameTransport } from "./transport";
import { decodeSignal, decompressText, encodeSignal } from "./p2p_signal";
import { safeSend, waitForIce, watchConnection } from "./p2p_ice";

/** Covers carrying the answer code back to the host (QR scan or copy/paste). */
const PAIRING_TIMEOUT_MS = 180000;
const MOVE_MARKER = '"Type":"move"';

type Ready = { transport: GameTransport; catalog: GameCatalog };

export type PeerJoinResult = {
  answerCode: string;
  hostName: string;
  ready: Promise<Ready>;
  cancel: () => void;
};

type PeerState = {
  pc: RTCPeerConnection;
  stream?: RTCDataChannel;
  control?: RTCDataChannel;
  feed: ReturnType<typeof inbox>;
  closeCb?: (reason: string) => void;
  fail?: (reason: string) => void;
  closed: boolean;
};

function closePeer(st: PeerState, reason: string) {
  if (st.closed) {
    return;
  }
  st.closed = true;
  st.pc.close();
  st.fail?.(reason);
  st.closeCb?.(reason);
}

function warnDecode(error: unknown) {
  console.warn("Dropped undecodable stream frame", error);
}

function decodeStreamData(data: unknown, deliver: (raw: string) => void) {
  if (typeof data === "string") {
    deliver(data);
    return;
  }
  if (data instanceof ArrayBuffer) {
    decompressText(new Uint8Array(data)).then(deliver, warnDecode);
  } else if (data instanceof Blob) {
    data
      .arrayBuffer()
      .then((buf) => decompressText(new Uint8Array(buf)))
      .then(deliver, warnDecode);
  }
}

function wireControl(
  st: PeerState,
  ch: RTCDataChannel,
  onCatalog: (raw: string) => boolean,
) {
  st.control = ch;
  let gotCatalog = false;
  ch.onmessage = (e) => {
    if (typeof e.data !== "string") {
      return;
    }
    if (gotCatalog) {
      st.feed.push(e.data);
    } else {
      gotCatalog = onCatalog(e.data);
    }
  };
  ch.onclose = () => closePeer(st, "Host disconnected.");
}

function wireStream(st: PeerState, ch: RTCDataChannel, check: () => void) {
  st.stream = ch;
  ch.binaryType = "arraybuffer";
  ch.onopen = check;
  ch.onmessage = (e) => {
    if (st.stream?.readyState === "open") {
      decodeStreamData(e.data, st.feed.push);
    }
  };
  ch.onclose = () => closePeer(st, "Host disconnected.");
  if (ch.readyState === "open") {
    check();
  }
}

function awaitReady(st: PeerState, transport: GameTransport): Promise<Ready> {
  return new Promise((resolve, reject) => {
    let catalog: GameCatalog | undefined;
    const timer = window.setTimeout(
      () => closePeer(st, "Timed out waiting for the host."),
      PAIRING_TIMEOUT_MS,
    );
    st.fail = (reason) => {
      clearTimeout(timer);
      reject(Error(reason));
    };
    const check = () => {
      if (catalog && st.stream?.readyState === "open") {
        clearTimeout(timer);
        resolve({ transport, catalog });
      }
    };
    const onCatalog = (raw: string) => {
      try {
        catalog = checkedCatalog(raw);
      } catch (error) {
        console.warn("Rejected host catalog", error);
        closePeer(st, "Incompatible host. Reload both clients.");
        return false;
      }
      check();
      return true;
    };
    st.pc.ondatachannel = (ev) => {
      if (ev.channel.label === "control") {
        wireControl(st, ev.channel, onCatalog);
      } else if (ev.channel.label === "stream") {
        wireStream(st, ev.channel, check);
      }
    };
    watchConnection(st.pc, () => closePeer(st, "Host disconnected."));
  });
}

async function answerOffer(pc: RTCPeerConnection, sdp: string, name: string) {
  await pc.setRemoteDescription({ type: "offer", sdp });
  await pc.setLocalDescription(await pc.createAnswer());
  await waitForIce(pc);
  const local = pc.localDescription?.sdp ?? "";
  return encodeSignal({ v: 1, t: "a", s: local, n: name });
}

export async function startPeer(
  callsign: string,
  offerCode: string,
): Promise<PeerJoinResult> {
  const offer = await decodeSignal(offerCode, "o");
  const pc = new RTCPeerConnection({ iceServers: [] });
  const peerName = callsign.trim() || "Pilot";
  const st: PeerState = { pc, closed: false, feed: inbox() };

  const transport: GameTransport = {
    mode: "p2p-peer",
    send(raw: string) {
      // Commands come from protocol.command(); escaped user text cannot match the marker.
      const channel = raw.includes(MOVE_MARKER) ? st.stream : st.control;
      safeSend(channel, raw);
    },
    onFrame: st.feed.attach,
    onClose: (cb) => {
      st.closeCb = cb;
    },
    close: () => closePeer(st, "Left offline P2P room."),
  };

  const ready = awaitReady(st, transport);
  // Callers may never await `ready` if pairing fails early; keep the rejection handled.
  ready.catch((error: unknown) => console.warn("P2P join ended", error));
  let answerCode: string;
  try {
    answerCode = await answerOffer(pc, offer.s, peerName);
  } catch (error) {
    closePeer(st, "Could not answer the host offer.");
    throw error;
  }
  return {
    answerCode,
    hostName: offer.n || "Host",
    ready,
    cancel: () => closePeer(st, "Cancelled."),
  };
}
