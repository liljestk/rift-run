// The WASM host isolates peer failures. Worker failures close the entire room.
import { inbox, type GameCatalog } from "./protocol";
import { bootWorker, type WorkerOut } from "./p2p_boot";
import type { GameTransport } from "./transport";
import { compressText, decodeSignal, encodeSignal } from "./p2p_signal";
import { safeSend, waitForIce, watchConnection } from "./p2p_ice";

export const MAX_P2P_PLAYERS = 10;
const MAX_BUFFER = 65536;
const MAX_CONTROL_BUFFER = 4 * MAX_BUFFER;
const MAX_INPUT_CHARS = 512;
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
  catalog: GameCatalog;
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
  packing?: boolean;
};

type HostState = {
  worker: Worker;
  catalog: GameCatalog;
  hostName: string;
  conns: Map<string, PeerConn>;
  listeners: Set<() => void>;
  serial: number;
  feed: ReturnType<typeof inbox>;
  closeCbs: Set<(reason: string) => void>;
  closed: boolean;
};

function notify(st: HostState) {
  st.listeners.forEach((fn) => fn());
}

function activeCount(st: HostState): number {
  const live = Array.from(st.conns.values()).filter(
    (c) => c.state === "connected" || c.state === "pairing",
  );
  return 1 + live.length;
}

function dropPeer(st: HostState, id: string) {
  const conn = st.conns.get(id);
  if (!conn) {
    return;
  }
  st.conns.delete(id);
  if (conn.joined && !st.closed) {
    st.worker.postMessage({ type: "removePeer", id });
  }
  conn.pc.close();
  notify(st);
}

function shutdown(st: HostState, reason: string) {
  if (st.closed) {
    return;
  }
  st.closed = true;
  st.conns.forEach((c) => c.pc.close());
  st.conns.clear();
  st.worker.postMessage({ type: "stop" });
  st.worker.terminate();
  st.closeCbs.forEach((cb) => cb(reason));
}

function sendFrameToPeer(st: HostState, conn: PeerConn, raw: string) {
  const ch = conn.stream;
  if (
    !ch ||
    conn.packing ||
    ch.readyState !== "open" ||
    ch.bufferedAmount > MAX_BUFFER
  ) {
    return;
  }
  conn.packing = true;
  void compressText(raw)
    .then((packed) => {
      if (ch.readyState !== "open" || ch.bufferedAmount > MAX_BUFFER) {
        return;
      }
      if (!safeSend(ch, new Uint8Array(packed))) {
        dropPeer(st, conn.id);
      }
    })
    .catch((error: unknown) => {
      console.warn("Frame compression failed for " + conn.id, error);
    })
    .finally(() => {
      conn.packing = false;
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
  control.onclose = stream.onclose = () => dropPeer(st, conn.id);
  control.onopen = () => {
    conn.state = "connected";
    if (!conn.joined) {
      conn.joined = true;
      st.worker.postMessage({ type: "addPeer", id: conn.id, name: conn.name });
    }
    if (!safeSend(control, JSON.stringify(st.catalog))) {
      dropPeer(st, conn.id);
      return;
    }
    notify(st);
  };
  control.onmessage = stream.onmessage = (e) => {
    if (typeof e.data === "string" && e.data.length <= MAX_INPUT_CHARS) {
      st.worker.postMessage({ type: "input", id: conn.id, raw: e.data });
    }
  };
  watchConnection(conn.pc, () => dropPeer(st, conn.id));
}

async function createInvite(st: HostState): Promise<InviteSession> {
  if (st.closed) {
    throw Error("Offline P2P room is closed.");
  }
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
  st.conns.set(slotId, conn);
  notify(st);
  let code: string;
  try {
    wireChannels(st, conn);
    await pc.setLocalDescription(await pc.createOffer());
    await waitForIce(pc);
    const sdp = pc.localDescription?.sdp ?? "";
    code = await encodeSignal({ v: 1, t: "o", s: sdp, n: st.hostName });
  } catch (error) {
    dropPeer(st, slotId);
    throw error;
  }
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

function deliverPacket(st: HostState, id: string, type: string, raw: string) {
  if (id === HOST_ID) {
    st.feed.push(raw);
    return;
  }
  const peer = st.conns.get(id);
  if (!peer) {
    return;
  }
  if (type === "raid") {
    sendFrameToPeer(st, peer, raw);
    return;
  }
  const control = peer.control;
  if (
    !control ||
    control.bufferedAmount >= MAX_CONTROL_BUFFER ||
    !safeSend(control, raw)
  ) {
    dropPeer(st, id);
  }
}

function handleWorkerMessage(st: HostState, msg: WorkerOut) {
  if (msg.type === "frames" && msg.frames) {
    for (const [id, batch] of Object.entries(msg.frames)) {
      for (const packet of batch) {
        deliverPacket(st, id, packet.type, packet.raw);
      }
    }
  } else if (msg.type === "peerResult" && msg.ok === false && msg.id) {
    console.warn("Sim rejected peer " + msg.id + ": " + (msg.error ?? ""));
    if (msg.id === HOST_ID) {
      shutdown(st, "Offline P2P room failed: " + (msg.error ?? "rejected"));
    } else {
      dropPeer(st, msg.id);
    }
  } else if (msg.type === "error") {
    console.warn("Sim worker error: " + (msg.message ?? ""));
    shutdown(st, "Offline P2P sim stopped: " + (msg.message ?? "error"));
  }
}

function wireWorker(st: HostState) {
  st.worker.addEventListener("message", (e: MessageEvent) =>
    handleWorkerMessage(st, e.data as WorkerOut),
  );
  const onCrash = (e: Event) => {
    console.warn("Sim worker crashed", e);
    shutdown(st, "Offline P2P sim crashed.");
  };
  st.worker.addEventListener("error", onCrash);
  st.worker.addEventListener("messageerror", onCrash);
}

export async function startHost(callsign: string): Promise<HostAPI> {
  const worker = new Worker(new URL("./sim_worker.ts", import.meta.url));
  const catalog = await bootWorker(worker, Math.floor(Date.now() / 1000));
  const hostName = callsign.trim() || "Host";
  const st: HostState = {
    worker,
    catalog,
    hostName,
    feed: inbox(),
    conns: new Map(),
    listeners: new Set(),
    serial: 0,
    closeCbs: new Set(),
    closed: false,
  };
  wireWorker(st);
  worker.postMessage({ type: "addPeer", id: HOST_ID, name: hostName });
  worker.postMessage({ type: "start" });

  const transport: GameTransport = {
    mode: "p2p-host",
    send: (raw) => {
      if (!st.closed) {
        worker.postMessage({ type: "input", id: HOST_ID, raw });
      }
    },
    onFrame: st.feed.attach,
    onClose: (cb) => st.closeCbs.add(cb),
    close: () => shutdown(st, "Offline P2P room closed."),
  };

  return {
    transport,
    catalog,
    createInvite: () => createInvite(st),
    peers: () => [
      { id: HOST_ID, name: hostName + " (Host)", state: "connected" },
      ...Array.from(st.conns.values()).map(({ id, name, state }) => ({
        id,
        name,
        state,
      })),
    ],
    onPeersChange: (cb) => st.listeners.add(cb),
    count: () => activeCount(st),
  };
}
