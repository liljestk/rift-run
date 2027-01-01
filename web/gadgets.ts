// Live Active Utility HUD badge (#gadget-hud), world rendering for armed
// Remote Charges and Survey Pulse scan overlays.
import { scale } from "./art";
import { cacheLoot } from "./chase";
import { light } from "./effects";
import { isGamepadMode } from "./gamepad_hud";
import { drawKeyPrompt, project, type Paint } from "./marker_icons";
import { needed } from "./rank";
import type { RCLayer } from "./rc_hooks";
import type { Frame, Point } from "./scene";
export {
  chooseGadget,
  gadgetDetail,
  renderGadgetSlot,
  selectedGadgetFor,
} from "./loadout";

const surveyRange = 60;

export function hideGadgetHud() {
  const el = document.getElementById("gadget-hud");
  if (el) {
    el.hidden = true;
    el.dataset.state = "";
  }
}

function gadgetHudView(f: Frame, gid: number, charges: number, armed: boolean) {
  const title = f.Gadgets?.find((g) => g.ID === gid)?.Name ?? "Remote Charge";
  if (armed) {
    const extra = charges > 0 ? " · ×" + charges : "";
    return { mode: "armed", title, badge: "DETONATE" + extra };
  }
  if (f.Real && gid > 0 && needed(f, "g" + gid)) {
    return { mode: "locked", title, badge: "LOCKED · ×" + charges };
  }
  const scan = f.ScanUntil ?? 0;
  const tag =
    gid === 2 && scan > 0 ? ` · SCAN ${(scan / f.Hz).toFixed(1)}s` : "";
  return {
    mode: charges > 0 ? "ready" : "empty",
    title,
    badge: `×${charges}${tag}`,
  };
}

function syncGadgetHud(f: Frame) {
  const el = document.getElementById("gadget-hud");
  if (!el) {
    return;
  }
  const me = f.Players[f.ID];
  const armed = f.Charges?.some((c) => c.Armed && c.Owner === f.ID) ?? false;
  const gid = me.Gadget ?? 0;
  const charges = me.GadgetCharges ?? 0;
  if (me.Status !== "live" || (!gid && !armed)) {
    hideGadgetHud();
    return;
  }
  const view = gadgetHudView(f, gid, charges, armed);
  const kbdText = isGamepadMode() ? "L3" : "G";
  const key = `${kbdText}:${view.mode}:${view.title}:${view.badge}`;
  if (el.dataset.state === key) {
    return;
  }
  el.dataset.state = key;
  el.hidden = false;
  el.className = view.mode;
  const kbd = document.createElement("kbd");
  kbd.textContent = kbdText;
  const name = document.createElement("strong");
  name.textContent = view.title;
  const info = document.createElement("span");
  info.textContent = view.badge;
  el.replaceChildren(kbd, name, info);
}

function drawRemoteCharge(
  c: Paint,
  x: number,
  y: number,
  a: number,
  now: number,
) {
  const pulse = 0.5 + 0.5 * Math.sin(now * 0.014);
  c.save();
  c.translate(x, y);
  c.rotate(a);
  c.fillStyle = "#18222a";
  c.fillRect(-6, -4, 12, 8);
  c.fillStyle = "#ffae42";
  c.fillRect(-5, -3, 10, 2);
  c.fillStyle = pulse > 0.45 ? "#ff3b6b" : "#70182d";
  c.beginPath();
  c.arc(2, 1, 2.2, 0, Math.PI * 2);
  c.fill();
  c.restore();
  light(c, x, y, 18 + pulse * 8, "#ff3b6b", 0.35 + pulse * 0.35);
}

export function drawGadgetWorld(c: Paint, f: Frame, _eye: Point, now: number) {
  syncGadgetHud(f);
  for (const ch of f.Charges ?? []) {
    if (ch.Armed) {
      drawRemoteCharge(c, ch.X * scale, ch.Y * scale, ch.Angle, now);
    }
  }
  const me = f.Players[f.ID];
  if ((f.ScanUntil ?? 0) <= 0 || me.Status !== "live") {
    return;
  }
  const p = (((now * 0.00085) % 1) + 1) % 1;
  c.save();
  for (let i = 0; i < 2; i++) {
    const t = (p + i * 0.5) % 1;
    c.strokeStyle = `rgba(116, 245, 255, ${(1 - t) * 0.65})`;
    c.lineWidth = 2.4 - t * 1.4;
    c.beginPath();
    c.arc(me.X * scale, me.Y * scale, t * surveyRange * scale, 0, Math.PI * 2);
    c.stroke();
  }
  c.restore();
}

function drawScanTarget(
  c: Paint,
  x: number,
  y: number,
  color: string,
  tag: string,
  now: number,
) {
  const r = 10 * (1 + 0.14 * Math.sin(now * 0.01));
  c.save();
  c.beginPath();
  c.moveTo(x, y - r);
  c.lineTo(x + r, y);
  c.lineTo(x, y + r);
  c.lineTo(x - r, y);
  c.closePath();
  c.strokeStyle = "rgba(8, 18, 28, 0.85)";
  c.lineWidth = 3.2;
  c.stroke();
  c.strokeStyle = color;
  c.lineWidth = 1.6;
  c.stroke();
  c.font = '600 10px "IBM Plex Mono", monospace';
  c.textAlign = "center";
  c.textBaseline = "bottom";
  c.lineWidth = 3;
  c.strokeStyle = "rgba(8, 16, 24, 0.9)";
  c.strokeText(tag, x, y - r - 3);
  c.fillStyle = color;
  c.fillText(tag, x, y - r - 3);
  c.restore();
}

function drawScannedCaches(c: Paint, f: Frame, layer: RCLayer, now: number) {
  const me = f.Players[f.ID];
  for (const cache of f.Caches) {
    const dist = Math.hypot(cache.X - me.X, cache.Y - me.Y);
    if (dist > surveyRange) {
      continue;
    }
    const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
    const buried = !row || row[Math.floor(cache.X) - f.Origin.X] === "#";
    if (!buried && dist <= 14) {
      continue;
    }
    const pt = project(
      cache.X,
      cache.Y,
      layer.eye,
      layer.kick,
      layer.sx,
      layer.sy,
    );
    const loot = cacheLoot(cache, f);
    const tag = cache.Recorder
      ? "RECORDER"
      : buried
        ? "BURIED"
        : (loot.tool?.Name ?? "CACHE");
    drawScanTarget(c, pt.x, pt.y, buried ? "#7cf5ff" : loot.color, tag, now);
  }
}

export function drawGadgetOverlayWorld(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  for (const ch of f.Charges ?? []) {
    if (ch.Armed && ch.Owner === f.ID) {
      const pt = project(ch.X, ch.Y, layer.eye, layer.kick, layer.sx, layer.sy);
      drawKeyPrompt(
        c,
        pt.x,
        pt.y - 20 * layer.sy,
        isGamepadMode() ? "L3" : "G",
        "DETONATE",
        "#ff688c",
      );
    }
  }
  if ((f.ScanUntil ?? 0) > 0 && f.Players[f.ID].Status === "live") {
    drawScannedCaches(c, f, layer, now);
  }
}

export function drawGadgetOverlayHud(
  c: Paint,
  f: Frame,
  w: number,
  _h: number,
  touch: boolean,
) {
  const scan = f.ScanUntil ?? 0;
  if (scan <= 0) {
    return;
  }
  const bw = touch ? 132 : 168;
  const x = Math.round(w / 2 - bw / 2);
  const y = touch ? 78 : 88;
  c.save();
  c.fillStyle = "rgba(8, 22, 34, 0.85)";
  c.beginPath();
  c.roundRect(x, y, bw, 20, 5);
  c.fill();
  c.fillStyle = "#5eeeff";
  const fill = Math.round((bw - 6) * Math.min(1, scan / (6 * f.Hz)));
  c.fillRect(x + 3, y + 15, fill, 2.5);
  c.font = '600 10px "IBM Plex Mono", monospace';
  c.fillStyle = "#c9f9ff";
  c.textAlign = "center";
  c.textBaseline = "middle";
  c.fillText(`SURVEY SCAN ${(scan / f.Hz).toFixed(1)}s`, x + bw / 2, y + 8);
  c.restore();
}
