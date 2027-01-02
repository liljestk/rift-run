// Auto-registered Milestone 5 Endgame & Living World lobby panel, HUD, and world marker.
import "./endgame.css";
import { selection } from "./briefing";
import {
  drawEndgameWorld,
  hideEndgameHud,
  updateEndgameHud,
} from "./endgame_hud";
import { renderEndgameLobby } from "./endgame_lobby";
import {
  registerLobbyTab,
  registerOverlayHud,
  registerOverlayWorld,
} from "./rc_hooks";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

let latestFrame: Frame | undefined;
let latestTransport: GameTransport | undefined;
let wired = false;

function refreshEndgameLobby() {
  if (!latestFrame) {
    return;
  }
  renderEndgameLobby(
    latestFrame,
    latestTransport,
    selection.Rules === 1,
    selection.Mode === 0,
  );
}

function wireListeners() {
  if (wired) {
    return;
  }
  wired = true;
  document.getElementById("board")?.addEventListener("change", (ev) => {
    if (
      ev.target instanceof HTMLInputElement &&
      (ev.target.name === "Rules" || ev.target.name === "Mode")
    ) {
      refreshEndgameLobby();
    }
  });
}

registerOverlayWorld(drawEndgameWorld);
registerOverlayHud(updateEndgameHud);
registerLobbyTab((f, transport) => {
  latestFrame = f;
  latestTransport = transport;
  wireListeners();
  hideEndgameHud();
  refreshEndgameLobby();
});
