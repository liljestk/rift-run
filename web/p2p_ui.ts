// Native <dialog> shell for offline P2P entry, peer roster, camera QR scan, and local stats.
import "./p2p.css";
import type { GameCatalog } from "./protocol";
import type { GameTransport } from "./transport";
import { MAX_P2P_PLAYERS, startHost, type HostAPI } from "./p2p_host";
import {
  wireHostPanel,
  wireJoinPanel,
  type PanelHandle,
} from "./p2p_pairing";
import { startScanner } from "./qr";
import { loadStats, resetStats, saveCallsign } from "./p2p_stats";

export type P2PCallbacks = {
  onConnected: (transport: GameTransport, tools: GameCatalog) => void;
};

export type P2PController = {
  open: (view?: "entry" | "host" | "join") => void;
  updateStats: () => void;
};

function byId<T extends HTMLElement = HTMLElement>(id: string): T {
  const el = document.getElementById(id) as T | null;
  if (!el) {
    throw Error("Missing #" + id);
  }
  return el;
}

function renderStatsLine() {
  const s = loadStats();
  const text =
    "Local stats · " +
    s.runs +
    " runs · " +
    s.extractions +
    " extracts · " +
    s.kills +
    " kills · Best ◆ " +
    s.bestAmber;
  for (const id of ["p2p-stats-text", "p2p-lobby-stats"]) {
    const el = document.getElementById(id);
    if (el) {
      el.textContent = text;
    }
  }
}

function renderRoster(hostApi: HostAPI) {
  byId("p2p-count").textContent =
    hostApi.count() + " / " + MAX_P2P_PLAYERS + " PLAYERS";
  byId<HTMLButtonElement>("p2p-add-peer").disabled =
    hostApi.count() >= MAX_P2P_PLAYERS;
  byId("p2p-peers").replaceChildren(
    ...hostApi.peers().map((p) => {
      const li = document.createElement("li");
      li.textContent = p.name + " · " + p.state;
      return li;
    }),
  );
}

function wireEntry(
  nameInput: HTMLInputElement,
  showError: (msg: string) => void,
  showView: (v: "entry" | "host" | "join") => void,
  onHostReady: (api: HostAPI) => void,
) {
  const hostBtn = byId<HTMLButtonElement>("p2p-start-host");
  hostBtn.onclick = () => {
    const name = nameInput.value.trim();
    saveCallsign(name);
    hostBtn.disabled = true;
    hostBtn.textContent = "Starting WASM…";
    showError("");
    void startHost(name)
      .then(onHostReady)
      .catch((err: unknown) => {
        showError(err instanceof Error ? err.message : String(err));
      })
      .finally(() => {
        hostBtn.disabled = false;
        hostBtn.textContent = "Play Solo / Host Room";
      });
  };
  byId("p2p-start-join").onclick = () => {
    saveCallsign(nameInput.value.trim());
    showView("join");
  };
}

function createScannerControl(showError: (msg: string) => void) {
  let stopScan: (() => void) | undefined;
  const stopCamera = () => {
    stopScan?.();
    stopScan = undefined;
    byId("p2p-scan-wrap").hidden = true;
  };
  const openScanner = (onResult: (code: string) => void) => {
    stopCamera();
    const wrap = byId("p2p-scan-wrap");
    wrap.hidden = false;
    stopScan = startScanner(
      byId<HTMLVideoElement>("p2p-video"),
      (code) => {
        wrap.hidden = true;
        onResult(code);
      },
      (err) => {
        wrap.hidden = true;
        showError(err);
      },
    );
  };
  return { stopCamera, openScanner };
}

function wireDialogControls(
  dialog: HTMLDialogElement,
  stopCamera: () => void,
  panels: PanelHandle[],
) {
  byId("p2p-close").onclick = () => dialog.close();
  byId("p2p-scan-cancel").onclick = stopCamera;
  byId("p2p-reset-stats").onclick = () => {
    resetStats();
    renderStatsLine();
  };
  // Closing the dialog abandons any half-finished invite or join.
  dialog.addEventListener("close", () => {
    stopCamera();
    panels.forEach((p) => p.cancel());
  });
}

export function initP2PUI(cb: P2PCallbacks): P2PController {
  const dialog = byId<HTMLDialogElement>("p2p-dialog");
  const nameInput = byId<HTMLInputElement>("p2p-callsign");
  const statusEl = byId("p2p-status");
  let hostApi: HostAPI | undefined;
  const showError = (msg: string) => {
    statusEl.textContent = msg;
    statusEl.hidden = !msg;
  };
  const { stopCamera, openScanner } = createScannerControl(showError);
  const showView = (view: "entry" | "host" | "join") => {
    stopCamera();
    showError("");
    byId("p2p-entry").hidden = view !== "entry";
    byId("p2p-host").hidden = view !== "host";
    byId("p2p-join").hidden = view !== "join";
    renderStatsLine();
  };
  wireEntry(nameInput, showError, showView, (api) => {
    hostApi = api;
    api.transport.onClose(() => {
      if (hostApi === api) {
        hostApi = undefined;
      }
    });
    api.onPeersChange(() => renderRoster(api));
    renderRoster(api);
    cb.onConnected(api.transport, api.catalog);
    showView("host");
  });
  const hostPanel = wireHostPanel({
    getHost: () => hostApi,
    showError,
    openScanner,
    closeDialog: () => dialog.close(),
  });
  const joinPanel = wireJoinPanel({
    nameInput,
    showError,
    openScanner,
    onPeerReady: (transport, catalog) => {
      // Joining another room replaces (and closes) any room this tab hosted.
      hostApi = undefined;
      cb.onConnected(transport, catalog);
      dialog.close();
    },
  });
  wireDialogControls(dialog, stopCamera, [hostPanel, joinPanel]);
  nameInput.value = loadStats().callsign;
  renderStatsLine();
  return {
    open: (view) => {
      showView(view ?? (hostApi ? "host" : "entry"));
      if (!dialog.open) {
        dialog.showModal();
      }
    },
    updateStats: renderStatsLine,
  };
}
