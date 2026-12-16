// Offline P2P peer: connects to a host over local WebRTC DataChannels.
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import { decodeSignal, decompressText, encodeSignal } from "./p2p_signal";
import { waitForIce } from "./p2p_ice";

export type PeerJoinResult = {
  answerCode: string;
  hostName: string;
  ready: Promise<{ transport: GameTransport; catalog: Frame["Tools"] }>;
  cancel: () => void;
};

type PeerState = {
  pc: RTCPeerConnection;
  stream?: RTCDataChannel;
  frameCb?: (raw: string) => void;
  closeCb?: (reason: string) => void;
  closed: boolean;
};

function closePeer(st: PeerState, reason: string) {
  if (st.closed) {
    return;
  }
  st.closed = true;
  st.pc.close();
  st.closeCb?.(reason);
}

function decodeStreamData(data: unknown, deliver: (raw: string) => void) {
  if (typeof data === "string") {
    deliver(data);
    return;
  }
  if (data instanceof ArrayBuffer) {
    void decompressText(new Uint8Array(data)).then(deliver);
  } else if (data instanceof Blob) {
    void data
      .arrayBuffer()
      .then((buf) => decompressText(new Uint8Array(buf)))
      .then(deliver);
  }
}

function awaitReady(
  st: PeerState,
  transport: GameTransport,
): Promise<{ transport: GameTransport; catalog: Frame["Tools"] }> {
  return new Promise((resolve, reject) => {
    let gotCatalog: Frame["Tools"] | undefined;
    const check = () => {
      if (gotCatalog && st.stream?.readyState === "open") {
        resolve({ transport, catalog: gotCatalog });
      }
    };
    st.pc.ondatachannel = (ev) => {
      const ch = ev.channel;
      if (ch.label === "control") {
        ch.onmessage = (e) => {
          if (typeof e.data !== "string") {
            return;
          }
          const msg = JSON.parse(e.data) as {
            type: string;
            catalog?: Frame["Tools"];
          };
          if (msg.type === "catalog" && msg.catalog) {
            gotCatalog = msg.catalog;
            check();
          }
        };
        ch.onclose = () => closePeer(st, "Host disconnected.");
      } else if (ch.label === "stream") {
        st.stream = ch;
        ch.binaryType = "arraybuffer";
        ch.onopen = check;
        ch.onmessage = (e) => {
          if (st.frameCb) {
            decodeStreamData(e.data, st.frameCb);
          }
        };
        ch.onclose = () => closePeer(st, "Host disconnected.");
      }
    };
    st.pc.onconnectionstatechange = () => {
      const s = st.pc.connectionState;
      if (s === "failed" || s === "disconnected" || s === "closed") {
        reject(Error("Connection to host failed."));
        closePeer(st, "Host disconnected.");
      }
    };
  });
}

export async function startPeer(
  callsign: string,
  offerCode: string,
): Promise<PeerJoinResult> {
  const offer = await decodeSignal(offerCode, "o");
  const pc = new RTCPeerConnection({ iceServers: [] });
  const peerName = callsign.trim() || "Pilot";
  const st: PeerState = { pc, closed: false };

  const transport: GameTransport = {
    mode: "p2p-peer",
    send(raw: string) {
      if (st.stream?.readyState === "open") {
        st.stream.send(raw);
      }
    },
    onFrame: (cb) => {
      st.frameCb = cb;
    },
    onClose: (cb) => {
      st.closeCb = cb;
    },
    close: () => closePeer(st, "Left offline P2P room."),
  };

  const ready = awaitReady(st, transport);
  await pc.setRemoteDescription({ type: "offer", sdp: offer.s });
  const answer = await pc.createAnswer();
  await pc.setLocalDescription(answer);
  await waitForIce(pc);
  const sdp = pc.localDescription?.sdp ?? "";
  const answerCode = await encodeSignal({ v: 1, t: "a", s: sdp, n: peerName });

  return {
    answerCode,
    hostName: offer.n || "Host",
    ready,
    cancel: () => closePeer(st, "Cancelled."),
  };
}
