// Register Milestone 2 container props, consumable FX, and drawer styles.
import "./belt_hud.css";
import "./loot_drawer.css";
import { scale } from "./art";
import { drawConsumableFX } from "./consumables_fx";
import { drawContainers, drawContainersOverlay } from "./loot_containers";
import { registerOverlayWorld, registerWorldDraw } from "./rc_hooks";

registerWorldDraw((c, f, eye, now) => drawContainers(c, f, eye, now, scale));
registerWorldDraw(drawConsumableFX);
registerOverlayWorld((c, f, layer, now) =>
  drawContainersOverlay(c, f, layer, now, scale),
);
