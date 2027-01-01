// Register Milestone 2 container props, consumable FX, drawer, and loadout hub.
import "./belt_hud.css";
import "./loadout_ui.css";
import "./loot_drawer.css";
import { scale } from "./art";
import { equipRecipe, selection } from "./briefing";
import { drawConsumableFX } from "./consumables_fx";
import { onLoadoutRefresh } from "./loadout";
import { renderLoadoutHub, setLoadoutBridge } from "./loadout_ui";
import { drawContainers, drawContainersOverlay } from "./loot_containers";
import {
  registerLobbyTab,
  registerOverlayWorld,
  registerWorldDraw,
} from "./rc_hooks";
import type { GameTransport } from "./transport";

let latestTransport: GameTransport | undefined;

setLoadoutBridge({
  getSelection: () => ({ gear: selection.Gear, suit: selection.Suit }),
  equip: (f, kind, id) =>
    equipRecipe(f, { Kind: kind, Item: id, Level: 1, Project: 0, Amber: 0 }),
});

onLoadoutRefresh((f, real) => renderLoadoutHub(f, real, latestTransport));
registerLobbyTab((f, transport) => {
  latestTransport = transport;
  renderLoadoutHub(f, selection.Rules === 1, transport);
});

registerWorldDraw((c, f, eye, now) => drawContainers(c, f, eye, now, scale));
registerWorldDraw(drawConsumableFX);
registerOverlayWorld((c, f, layer, now) =>
  drawContainersOverlay(c, f, layer, now, scale),
);
