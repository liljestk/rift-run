// Register Milestone 3 Hideout Stations Hub, Mod Bench, and Codex Trophy Room.
import "./codex.css";
import "./hideout_ui.css";
import { renderCodexRoom } from "./codex";
import { renderHideoutHub } from "./hideout_ui";
import { registerLobbyTab } from "./rc_hooks";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

let latestFrame: Frame | undefined;
let latestTransport: GameTransport | undefined;
let wired = false;

function refresh() {
  if (!latestFrame) {
    return;
  }
  renderHideoutHub(latestFrame, latestTransport);
  renderCodexRoom(latestFrame, latestTransport);
}

function wireListeners() {
  if (wired) {
    return;
  }
  wired = true;
  document.getElementById("board")?.addEventListener("change", (ev) => {
    if (ev.target instanceof HTMLInputElement && ev.target.name === "Rules") {
      refresh();
    }
  });
  document.getElementById("tabs")?.addEventListener("click", () => {
    refresh();
  });
}

registerLobbyTab((f, transport) => {
  latestFrame = f;
  latestTransport = transport;
  wireListeners();
  refresh();
});
