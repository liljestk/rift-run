// Offline P2P host: runs Go WASM sim in a Web Worker and bridges up to 9 WebRTC peers.
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import { compressText, decodeSignal, encodeSignal } from "./p2p_signal";
import { waitForIce } from "./p2p_ice";

export const MAX_P2P_PLAYERS = 10;
const MAX_BUFFER = 65536;
const HOST_ID = "host";

export type PeerInfo = { id: string; name: string; state: string };

export type InviteSession = {
  slotId: string;
  code: string;
  acceptAnswer: (code: string) => Promise<void>;
  cancel: () => void;
};

export type HostAPI = {
  transport: GameTransport;
  catalog: Frame["Tools"];
  createInvite: () => Promise<InviteSession>;
  peers: () => PeerInfo[];
  onPeersChange: (cb: () => void) => void;
  count: () => number;
};

type PeerConn = {
  id: string;
  name: string;
  state: string;
  pc: RTCPeerConnection;
  control?: RTCDataChannel;
  stream?: RTCDataChannel;
  joined: boolean;
};

type HostState = {
  worker: Worker;
  catalog: Frame["Tools"];
  hostName: string;
  conns: Map<string, PeerConn>;
  listeners: Set<() => void>;
  serial: number;
  frameCb?: (raw: string) => void;
  closeCb?: (reason: string) => void;
};

function notify(st: HostState) {
  st.listeners.forEach((fn) => fn());
}

function activeCount(st: HostState): number {
  let n = 1;
  st.conns.forEach((c) => {
    if (c.state === "connected" || c.state === "pairing") {
      n += 1;
    }
  });
  return n;
}

function dropPeer(st: HostState, id: string) {
  const conn = st.conns.get(id);
  if (!conn) {
    return;
  }
  st.conns.delete(id);
  if (conn.joined) {
    st.worker.postMessage({ type: "removePeer", id });
  }
  conn.pc.close();
  notify(st);
}

function sendFrameToPeer(conn: PeerConn, raw: string) {
  const ch = conn.stream;
  if (!ch || ch.readyState !== "open" || ch.bufferedAmount > MAX_BUFFER) {
    return;
  }
  void compressText(raw).then((packed) => {
    if (ch.readyState === "open" && ch.bufferedAmount <= MAX_BUFFER) {
      ch.send(packed as unknown as ArrayBuffer);
    }
  });
}

function bootWorker(worker: Worker, seed: number): Promise<Frame["Tools"]> {
  return new Promise((resolve, reject) => {
    const onMsg = (e: MessageEvent) => {
      const msg = e.data as {
        type: string;
        catalog?: string;
        message?: string;
      };
      if (msg.type === "ready" && msg.catalog) {
        worker.removeEventListener("message", onMsg);
        resolve(JSON.parse(msg.catalog) as Frame["Tools"]);
      } else if (msg.type === "error") {
        worker.removeEventListener("message", onMsg);
        reject(Error(msg.message || "WASM worker failed"));
      }
    };
    worker.addEventListener("message", onMsg);
    worker.postMessage({
      type: "init",
      seed,
      wasmUrl: new URL("./sim.wasm", location.href).href,
      execUrl: new URL("./wasm_exec.js", location.href).href,
    });
  });
}

function wireChannels(st: HostState, conn: PeerConn) {
  const control = conn.pc.createDataChannel("control", { ordered: true });
  const stream = conn.pc.createDataChannel("stream", {
    ordered: false,
    maxRetransmits: 0,
  });
  stream.binaryType = "arraybuffer";
  conn.control = control;
  conn.stream = stream;

  control.onopen = () => {
    conn.state = "connected";
    if (!conn.joined) {
      conn.joined = true;
      st.worker.postMessage({ type: "addPeer", id: conn.id, name: conn.name });
    }
    control.send(JSON.stringify({ type: "catalog", catalog: st.catalog }));
    notify(st);
  };
  stream.onmessage = (e) => {
    if (typeof e.data === "string") {
      st.worker.postMessage({ type: "input", id: conn.id, raw: e.data });
    }
  };
  conn.pc.onconnectionstatechange = () => {
    const s = conn.pc.connectionState;
    if (s === "failed" || s === "disconnected" || s === "closed") {
      dropPeer(st, conn.id);
    }
  };
}

async function createInvite(st: HostState): Promise<InviteSession> {
  if (activeCount(st) >= MAX_P2P_PLAYERS) {
    throw Error("Room is full (10/10 players).");
  }
  st.serial += 1;
  const slotId = "p" + st.serial;
  const pc = new RTCPeerConnection({ iceServers: [] });
  const conn: PeerConn = {
    id: slotId,
    name: "Pilot " + st.serial,
    state: "pairing",
    pc,
    joined: false,
  };
  wireChannels(st, conn);
  st.conns.set(slotId, conn);
  notify(st);

  const offer = await pc.createOffer();
  await pc.setLocalDescription(offer);
  await waitForIce(pc);
  const sdp = pc.localDescription?.sdp ?? "";
  const code = await encodeSignal({ v: 1, t: "o", s: sdp, n: st.hostName });

  return {
    slotId,
    code,
    async acceptAnswer(answerCode: string) {
      const payload = await decodeSignal(answerCode, "a");
      if (payload.n) {
        conn.name = payload.n;
      }
      await pc.setRemoteDescription({ type: "answer", sdp: payload.s });
      notify(st);
    },
    cancel() {
      if (!conn.joined) {
        dropPeer(st, slotId);
      }
    },
  };
}

function wireWorkerFrames(st: HostState) {
  st.worker.addEventListener("message", (e: MessageEvent) => {
    const msg = e.data as { type: string; frames?: Record<string, string> };
    if (msg.type !== "frames" || !msg.frames) {
      return;
    }
    for (const [id, raw] of Object.entries(msg.frames)) {
      if (id === HOST_ID) {
        st.frameCb?.(raw);
      } else {
        const peer = st.conns.get(id);
        if (peer) {
          sendFrameToPeer(peer, raw);
        }
      }
    }
  });
}

export async function startHost(callsign: string): Promise<HostAPI> {
  const worker = new Worker(new URL("./sim_worker.ts", import.meta.url));
  const catalog = await bootWorker(worker, Math.floor(Date.now() / 1000));
  const hostName = callsign.trim() || "Host";
  const st: HostState = {
    worker,
    catalog,
    hostName,
    conns: new Map(),
    listeners: new Set(),
    serial: 0,
  };
  wireWorkerFrames(st);
  worker.postMessage({ type: "addPeer", id: HOST_ID, name: hostName });

  const transport: GameTransport = {
    mode: "p2p-host",
    send: (raw) => worker.postMessage({ type: "input", id: HOST_ID, raw }),
    onFrame: (cb) => {
      st.frameCb = cb;
    },
    onClose: (cb) => {
      st.closeCb = cb;
    },
    close: () => {
      st.conns.forEach((c) => c.pc.close());
      st.conns.clear();
      worker.postMessage({ type: "stop" });
      worker.terminate();
      st.closeCb?.("Offline P2P room closed.");
    },
  };

  return {
    transport,
    catalog,
    createInvite: () => createInvite(st),
    peers: () => [
      { id: HOST_ID, name: hostName + " (Host)", state: "connected" },
      ...Array.from(st.conns.values()).map((c) => ({
        id: c.id,
        name: c.name,
        state: c.state,
      })),
    ],
    onPeersChange: (cb) => {
      st.listeners.add(cb);
    },
    count: () => activeCount(st),
  };
}
