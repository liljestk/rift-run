// WP3 feature registration: Active Utilities, Saved Loadouts and Inventory Management.
import { selection } from "./briefing";
import {
  drawGadgetOverlayHud,
  drawGadgetOverlayWorld,
  drawGadgetWorld,
  hideGadgetHud,
  renderGadgetSlot,
  selectedGadgetFor,
} from "./gadgets";
import { renderLoadoutInventory } from "./inventory_manage";
import { onLoadoutRefresh } from "./loadout";
import {
  registerGadgetPicker,
  registerLobbyTab,
  registerOverlayHud,
  registerOverlayWorld,
  registerWorldDraw,
} from "./rc_hooks";
import { renderSavedLoadouts } from "./saved_loadouts";
import type { GameTransport } from "./transport";
import "./loadouts.css";
import "./gadget_hud.css";

let latestTransport: GameTransport | undefined;

registerGadgetPicker(selectedGadgetFor);

onLoadoutRefresh((f, real) => {
  renderGadgetSlot(f, real);
  renderSavedLoadouts(f, latestTransport, real);
  queueMicrotask(() => renderLoadoutInventory(f, latestTransport, real));
});

registerLobbyTab((f, transport) => {
  latestTransport = transport;
  hideGadgetHud();
  const real = selection.Rules === 1;
  renderGadgetSlot(f, real);
  renderSavedLoadouts(f, transport, real);
  renderLoadoutInventory(f, transport, real);
});

registerWorldDraw(drawGadgetWorld);
registerOverlayWorld(drawGadgetOverlayWorld);
registerOverlayHud(drawGadgetOverlayHud);
