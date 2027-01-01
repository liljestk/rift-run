// Client-side kill-cam ring buffer, death banner and live spectator HUD.
import "./spectate.css";
import { command } from "./protocol";
import { describeCause, renderDebrief } from "./debrief";
import { smoothEye } from "./motion";
import type { Frame, Point } from "./scene";

const MAX_BUFFER = 105;
const REPLAY_FPS = 22.5;

let ring: Frame[] = [];
let replay: Frame[] = [];
let replayStart = 0;
let killcamKiller = "";
let wasWatching = false;
let sendRaw: ((raw: string) => void) | undefined;

function byId<T extends HTMLElement = HTMLElement>(id: string): T | null {
  return document.getElementById(id) as T | null;
}
function setText(id: string, value: string) {
  const el = byId(id);
  if (el && el.textContent !== value) {
    el.textContent = value;
  }
}
function setHidden(id: string, hidden: boolean) {
  const el = byId(id);
  if (el) {
    el.hidden = hidden;
  }
}
function sendCommand(payload: Record<string, unknown>) {
  sendRaw?.(command("watch", payload));
}

export function skipKillcam() {
  replay = [];
  killcamKiller = "";
}

export function setSender(fn: (raw: string) => void) {
  sendRaw = fn;
}

export function watchStep(delta: -1 | 1) {
  sendCommand({ Watch: delta });
}

export function leaveRaid() {
  skipKillcam();
  sendCommand({ Leave: true });
}

export function init(sender: (raw: string) => void) {
  sendRaw = sender;
  byId("skip-killcam")?.addEventListener("click", skipKillcam);
  byId("watch-prev")?.addEventListener("click", () => watchStep(-1));
  byId("watch-next")?.addEventListener("click", () => watchStep(1));
  byId("watch-exit")?.addEventListener("click", leaveRaid);
}

export function observe(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Status === "live") {
    wasWatching = false;
    skipKillcam();
    ring.push(f);
    if (ring.length > MAX_BUFFER) {
      ring.shift();
    }
    return;
  }
  if (me.Status === "spectating") {
    if (!wasWatching) {
      wasWatching = true;
      const rep = me.Report;
      if (rep?.Cause === "pilot" && rep.KillerID && ring.length >= 6) {
        replay = ring.slice();
        replayStart = performance.now();
        killcamKiller = rep.KillerID;
      }
      ring = [];
    }
    return;
  }
  wasWatching = false;
  ring = [];
  skipKillcam();
}

export function display(
  now: number,
  liveSample: { frame: Frame; eye: Point },
): { frame: Frame; eye: Point } {
  if (replay.length === 0) {
    return liveSample;
  }
  // rAF timestamps can precede performance.now() from the transport callback.
  const idx = Math.max(
    0,
    Math.floor(((now - replayStart) / 1000) * REPLAY_FPS),
  );
  if (idx >= replay.length) {
    skipKillcam();
    return liveSample;
  }
  const fill = byId("killcam-fill");
  if (fill) {
    fill.style.width = Math.min(100, ((idx + 1) / replay.length) * 100) + "%";
  }
  const base = replay[idx];
  return {
    frame: { ...base, HighlightID: killcamKiller },
    eye: smoothEye(base),
  };
}

export function sync(f: Frame) {
  renderDebrief(f);
  const me = f.Players[f.ID];
  const watching = me.Status === "spectating";
  setHidden("death-banner", !watching);
  setHidden("spectate-bar", !watching);
  if (!watching) {
    return;
  }
  const kc = replay.length > 0;
  byId("death-banner")?.classList.toggle("killcam", kc);
  setText("death-tag", kc ? "KILL CAM REPLAY" : "ELIMINATED");
  if (me.Report) {
    setText("death-detail", describeCause(f, me.Report));
  }
  setHidden("killcam-track", !kc);
  setHidden("skip-killcam", !kc);
  const target = me.WatchID ? f.Players[me.WatchID] : undefined;
  const label = me.WatchID
    ? "Watching " + (target?.Name || "Pilot #" + me.WatchID)
    : "Death Site · No live pilots";
  setText("watch-label", label);
  const disabled = f.Online <= 1;
  const prev = byId<HTMLButtonElement>("watch-prev");
  const next = byId<HTMLButtonElement>("watch-next");
  if (prev) {
    prev.disabled = disabled;
  }
  if (next) {
    next.disabled = disabled;
  }
}

export function onKey(code: string, f: Frame | undefined): boolean {
  if (f?.Players[f.ID]?.Status !== "spectating") {
    return false;
  }
  if (code === "Escape") {
    leaveRaid();
    return true;
  }
  if (code === "Space" && replay.length > 0) {
    skipKillcam();
    return true;
  }
  if (code === "KeyA" || code === "ArrowLeft") {
    watchStep(-1);
    return true;
  }
  if (code === "KeyD" || code === "ArrowRight") {
    watchStep(1);
    return true;
  }
  return false;
}
