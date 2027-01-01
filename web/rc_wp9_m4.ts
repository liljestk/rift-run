// Register Milestone 4 PvPvE Standing badge, Truce/Downed HUD, and Outpost Turret renderer.
import "./standing_hud.css";
import { selection } from "./briefing";
import {
  registerEnemyDraw,
  registerLobbyTab,
  registerOverlayHud,
  registerOverlayWorld,
} from "./rc_hooks";
import type { Frame } from "./scene";
import {
  hideStandingHud,
  renderStandingBadge,
  updateStandingHud,
} from "./standing_hud";
import { drawOutpostTurret, drawStandingWorld } from "./standing_world";

let latestFrame: Frame | undefined;
let wired = false;

function refreshBadge() {
  if (!latestFrame) {
    return;
  }
  renderStandingBadge(latestFrame, selection.Rules === 1);
}

function wireListeners() {
  if (wired) {
    return;
  }
  wired = true;
  document.getElementById("board")?.addEventListener("change", (ev) => {
    if (ev.target instanceof HTMLInputElement && ev.target.name === "Rules") {
      refreshBadge();
    }
  });
}

registerEnemyDraw("outpost_turret", drawOutpostTurret);
registerOverlayWorld(drawStandingWorld);
registerOverlayHud(updateStandingHud);
registerLobbyTab((f) => {
  latestFrame = f;
  wireListeners();
  hideStandingHud();
  refreshBadge();
});
