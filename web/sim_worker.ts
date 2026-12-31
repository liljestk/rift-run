// Dedicated Web Worker running the Go WASM 30 Hz P2P simulation off the UI thread.
// Messages out: {type:"ready",catalog}, {type:"frames",frames}, {type:"peerResult",id,ok,error?}
// and {type:"error",message}. Any post-boot "error" is fatal: the ticker stops and the host closes the room.
declare function importScripts(...urls: string[]): void;

/** Simulation step interval (30 Hz). */
const TICK_MS = 1000 / 30;
/** Poll for the Go bridge global after go.run() starts. */
const BRIDGE_POLL_MS = 10;
const BRIDGE_POLL_TRIES = 40;

type WasmAPI = {
  init: (seed: number) => boolean;
  catalog: () => string;
  addPeer: (id: string, name: string) => string;
  removePeer: (id: string) => void;
  // Returns false when the hub rejects the command; rejected input is ignored.
  input: (id: string, raw: string) => boolean | undefined;
  step: () => string;
};

type WorkerIn =
  | { type: "init"; seed: number; wasmUrl: string; execUrl: string }
  | { type: "start" }
  | { type: "addPeer"; id: string; name: string }
  | { type: "removePeer"; id: string }
  | { type: "input"; id: string; raw: string }
  | { type: "stop" };

type GoRuntime = {
  importObject: WebAssembly.Imports;
  run: (inst: WebAssembly.Instance) => Promise<void>;
};

const scope = self as unknown as {
  Go?: new () => GoRuntime;
  __riftWasm?: WasmAPI;
  postMessage: (msg: unknown) => void;
  onmessage: ((e: MessageEvent<WorkerIn>) => void) | null;
};

let timer: ReturnType<typeof setInterval> | undefined;
let failed = false;

function stopTicker() {
  if (timer !== undefined) {
    clearInterval(timer);
    timer = undefined;
  }
}

function fail(err: unknown) {
  stopTicker();
  if (failed) {
    return;
  }
  failed = true;
  const message = err instanceof Error ? err.message : String(err);
  console.warn("Sim worker failed: " + message);
  scope.postMessage({ type: "error", message });
}

async function boot(seed: number, wasmUrl: string, execUrl: string) {
  if (!scope.__riftWasm) {
    importScripts(execUrl);
    if (!scope.Go) {
      throw Error("Go WASM runtime missing");
    }
    const go = new scope.Go();
    const res = await fetch(wasmUrl);
    if (!res.ok) {
      throw Error("Failed to load sim.wasm (" + res.status + ")");
    }
    const bytes = await res.arrayBuffer();
    const inst = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(inst.instance).then(
      () => fail(Error("Go WASM runtime exited")),
      (err: unknown) => fail(err),
    );
    for (let i = 0; i < BRIDGE_POLL_TRIES && !scope.__riftWasm; i++) {
      await new Promise((r) => setTimeout(r, BRIDGE_POLL_MS));
    }
  }
  if (!scope.__riftWasm) {
    throw Error("WASM bridge did not initialize");
  }
  scope.__riftWasm.init(seed);
  const catalog = scope.__riftWasm.catalog();
  stopTicker();
  scope.postMessage({ type: "ready", catalog });
}

function tick() {
  try {
    if (!scope.__riftWasm) {
      return;
    }
    const raw = scope.__riftWasm.step();
    if (!raw) {
      return;
    }
    const parsed = JSON.parse(raw) as Record<string, { Type: string }[]>;
    const frames: Record<string, { type: string; raw: string }[]> = {};
    for (const [id, batch] of Object.entries(parsed)) {
      frames[id] = batch.map((packet) => ({
        type: packet.Type,
        raw: JSON.stringify(packet),
      }));
    }
    scope.postMessage({ type: "frames", frames });
  } catch (err) {
    fail(err);
  }
}

function handle(api: WasmAPI, msg: WorkerIn) {
  if (msg.type === "start") {
    stopTicker();
    timer = setInterval(tick, TICK_MS);
  } else if (msg.type === "addPeer") {
    const res = JSON.parse(api.addPeer(msg.id, msg.name)) as {
      ok: boolean;
      error?: string;
    };
    scope.postMessage({ type: "peerResult", id: msg.id, ...res });
  } else if (msg.type === "removePeer") {
    api.removePeer(msg.id);
  } else if (msg.type === "input") {
    api.input(msg.id, msg.raw);
  }
}

scope.onmessage = (e: MessageEvent<WorkerIn>) => {
  const msg = e.data;
  if (msg.type === "init") {
    boot(msg.seed, msg.wasmUrl, msg.execUrl).catch(fail);
    return;
  }
  if (msg.type === "stop") {
    stopTicker();
    return;
  }
  if (!scope.__riftWasm || failed) {
    return;
  }
  try {
    handle(scope.__riftWasm, msg);
  } catch (err) {
    fail(err);
  }
};
