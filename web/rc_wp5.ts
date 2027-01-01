// WP5 client registration: Journal tab, Settings dialog, and recorder marker.
import "./journal.css";
import "./settings.css";
import { scale } from "./art";
import { renderJournal } from "./journal";
import { project, type Paint } from "./marker_icons";
import {
  registerLobbyTab,
  registerOverlayWorld,
  registerSettingsInit,
  type RCLayer,
} from "./rc_hooks";
import type { Frame } from "./scene";
import { initSettings } from "./settings";

// Highlight the authored buried recorder cache when nearby or illuminated by Survey Pulse.
function drawRecorderMarker(c: Paint, f: Frame, layer: RCLayer) {
  const me = f.Players[f.ID];
  if (!me || me.Status !== "live") {
    return;
  }
  const range = (f.ScanUntil ?? 0) > 0 ? 60 : 28;
  for (const cache of f.Caches) {
    if (!cache.Recorder || Math.hypot(cache.X - me.X, cache.Y - me.Y) > range) {
      continue;
    }
    const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
    const buried = row?.[Math.floor(cache.X) - f.Origin.X] === "#";
    const pt = project(
      cache.X,
      cache.Y,
      layer.eye,
      layer.kick,
      layer.sx,
      layer.sy,
      scale,
    );
    const text = buried ? "◉ BURIED RECORDER" : "◉ FIELD RECORDER";
    c.save();
    c.font = '700 11px "IBM Plex Mono", monospace';
    c.textAlign = "center";
    c.textBaseline = "bottom";
    c.lineJoin = "round";
    c.lineWidth = 3.2;
    c.strokeStyle = "rgba(8, 16, 24, 0.92)";
    c.strokeText(text, Math.round(pt.x), Math.round(pt.y - 22 * layer.sy));
    c.fillStyle = "#7af7ff";
    c.fillText(text, Math.round(pt.x), Math.round(pt.y - 22 * layer.sy));
    c.restore();
  }
}

registerLobbyTab((f) => renderJournal(f));
registerSettingsInit(initSettings);
registerOverlayWorld(drawRecorderMarker);
