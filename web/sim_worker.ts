// Dedicated Web Worker running the Go WASM 30 Hz P2P simulation off the UI thread.
declare function importScripts(...urls: string[]): void;

type WasmAPI = {
  init: (seed: number) => boolean;
  catalog: () => string;
  addPeer: (id: string, name: string) => string;
  removePeer: (id: string) => void;
  input: (id: string, raw: string) => void;
  step: () => string;
};

type WorkerIn =
  | { type: "init"; seed: number; wasmUrl: string; execUrl: string }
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
    void go.run(inst.instance);
    for (let i = 0; i < 40 && !scope.__riftWasm; i++) {
      await new Promise((r) => setTimeout(r, 10));
    }
  }
  if (!scope.__riftWasm) {
    throw Error("WASM bridge did not initialize");
  }
  scope.__riftWasm.init(seed);
  const catalog = scope.__riftWasm.catalog();
  if (timer !== undefined) {
    clearInterval(timer);
  }
  timer = setInterval(tick, 1000 / 30);
  scope.postMessage({ type: "ready", catalog });
}

function tick() {
  if (!scope.__riftWasm) {
    return;
  }
  const raw = scope.__riftWasm.step();
  if (raw) {
    scope.postMessage({ type: "frames", frames: JSON.parse(raw) });
  }
}

scope.onmessage = (e: MessageEvent<WorkerIn>) => {
  const msg = e.data;
  if (msg.type === "init") {
    void boot(msg.seed, msg.wasmUrl, msg.execUrl).catch((err: unknown) => {
      const message = err instanceof Error ? err.message : String(err);
      scope.postMessage({ type: "error", message });
    });
    return;
  }
  if (msg.type === "stop") {
    if (timer !== undefined) {
      clearInterval(timer);
      timer = undefined;
    }
    return;
  }
  if (!scope.__riftWasm) {
    return;
  }
  if (msg.type === "addPeer") {
    const res = JSON.parse(scope.__riftWasm.addPeer(msg.id, msg.name)) as {
      ok: boolean;
      error?: string;
    };
    scope.postMessage({ type: "peerResult", id: msg.id, ...res });
  } else if (msg.type === "removePeer") {
    scope.__riftWasm.removePeer(msg.id);
  } else if (msg.type === "input") {
    scope.__riftWasm.input(msg.id, msg.raw);
  }
};
