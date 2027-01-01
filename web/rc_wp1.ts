// Register WP1 combat support visuals, quick signals and dynamic event overlays.
import "./signals.css";
import {
  registerEnemyDraw,
  registerOverlayHud,
  registerOverlayWorld,
  registerWorldDraw,
} from "./rc_hooks";
import {
  drawRepairDroneHD,
  drawShieldCarrierHD,
  drawSupportWorldFX,
} from "./enemy_support";
import { drawSignalsHud, drawSignalsWorld } from "./signals";
import {
  drawEventsHud,
  drawEventsWorld,
  drawEventsWorldFX,
} from "./events_world";

registerEnemyDraw("shield_carrier", drawShieldCarrierHD);
registerEnemyDraw("repair_drone", drawRepairDroneHD);
registerWorldDraw(drawSupportWorldFX);
registerWorldDraw(drawEventsWorldFX);
registerOverlayWorld(drawSignalsWorld);
registerOverlayWorld(drawEventsWorld);
registerOverlayHud(drawSignalsHud);
registerOverlayHud(drawEventsHud);
