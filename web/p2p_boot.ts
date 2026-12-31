// Boots the sim Web Worker for the offline P2P host and defines its outbound message shape
// (see sim_worker.ts). Rejects on worker "error"/"messageerror", an "error" message,
// an incompatible catalog, or BOOT_TIMEOUT_MS; the worker is terminated on failure.
import { checkedCatalog, type GameCatalog } from "./protocol";

/** Fetch + compile + Go runtime start; slow phones need several seconds. */
const BOOT_TIMEOUT_MS = 20000;

export type WorkerOut = {
  type: string;
  catalog?: string;
  message?: string;
  id?: string;
  ok?: boolean;
  error?: string;
  frames?: Record<string, { type: string; raw: string }[]>;
};

export function bootWorker(worker: Worker, seed: number): Promise<GameCatalog> {
  return new Promise((resolve, reject) => {
    const cleanup = () => {
      clearTimeout(timer);
      worker.removeEventListener("message", onMsg);
      worker.removeEventListener("error", onCrash);
      worker.removeEventListener("messageerror", onCrash);
    };
    const fail = (error: Error) => {
      cleanup();
      worker.terminate();
      reject(error);
    };
    const onCrash = (e: Event) => {
      const detail = e instanceof ErrorEvent && e.message ? e.message : "";
      fail(Error("WASM worker crashed. " + detail));
    };
    const onMsg = (e: MessageEvent) => {
      const msg = e.data as WorkerOut;
      if (msg.type === "ready" && msg.catalog) {
        cleanup();
        try {
          resolve(checkedCatalog(msg.catalog));
        } catch (error) {
          fail(error instanceof Error ? error : Error(String(error)));
        }
      } else if (msg.type === "error") {
        fail(Error(msg.message || "WASM worker failed"));
      }
    };
    const timer = window.setTimeout(
      () => fail(Error("WASM worker did not start in time.")),
      BOOT_TIMEOUT_MS,
    );
    worker.addEventListener("message", onMsg);
    worker.addEventListener("error", onCrash);
    worker.addEventListener("messageerror", onCrash);
    worker.postMessage({
      type: "init",
      seed,
      wasmUrl: new URL("./sim.wasm", location.href).href,
      execUrl: new URL("./wasm_exec.js", location.href).href,
    });
  });
}
