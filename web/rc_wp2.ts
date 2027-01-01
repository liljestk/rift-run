// Register WP2 Frostline Guardian (The Warden) enemy and weak-point renderers.
import { registerEnemyDraw, registerOverlayWorld } from "./rc_hooks";
import { drawWarden, drawWardenWeakPoint } from "./warden";

registerEnemyDraw("warden", drawWarden);
registerOverlayWorld(drawWardenWeakPoint);
