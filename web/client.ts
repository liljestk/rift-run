// Browser input and HUD. All gameplay outcomes arrive from Go (server or WASM P2P host).
import "@fontsource/barlow-condensed/latin-900-italic.css";
import "@fontsource/ibm-plex-mono/latin-600.css";
import "@fontsource/space-grotesk/latin-500.css";
import "@fontsource/space-grotesk/latin-700.css";
import "./style.css";
import { command, createFeed, type GameCatalog } from "./protocol";
import { catalog, discovery } from "./discovery";
import { initTabs } from "./store";
import { joinFields, selection } from "./briefing";
import { cues, toggle, enableSound } from "./sound";
import { createTimeline, solidRows } from "./motion";
import { camTilesH, camTilesW } from "./art";
import { createView, type Frame } from "./scene";
import { initProfile } from "./profile";
import { followAim } from "./aim_stick";
import { initTouch, resetDig } from "./touch";
import { initGamepad } from "./gamepad";
import { isTouchAssist, moveState, wireDesktopInput } from "./field_input";
import { createServerTransport, type GameTransport } from "./transport";
import { initP2PUI } from "./p2p_ui";
import { element, label, syncP2PChrome, updateHud, type HudState } from "./hud";
import * as spectate from "./spectate";
import "./console.css";
import "./phone.css";
import "./field.css";
import "./exits.css";
import "./events.css";
import "./rc_boot";
import { gadgetJoinField, initRCSettings } from "./rc_hooks";
import { armed, elementKey } from "./element_bar";
import { createLootDrawer } from "./loot_drawer_ui";

const canvas = element<HTMLCanvasElement>("canvas");
const render = createView(canvas);
const button = element<HTMLButtonElement>("#drop");
const keys = new Set<string>();
const aim = { X: camTilesW / 2, Y: camTilesH / 2 };
const timeline = createTimeline();
let origin = { X: 0, Y: 0 };
let firing = false;
let hooking = false;
let transport: GameTransport | undefined;
let latest: Frame | undefined;
let prior: Frame | undefined;
let pending = false;
let dirty = false;
let previous = "";
let prevButtons = "";
let lastMoveSent = 0;
const lootDrawer = createLootDrawer((p) => transport?.send(command("loot", p)));

initTabs();
initRCSettings();
spectate.init((raw) => transport?.send(raw));
initTouch({
  canvas,
  keys,
  aim,
  setFire: (on) => (firing = on),
  send: () => send(),
  enableSound,
});

const toggleMute = () => label("#sound", toggle() ? " MUTED" : "");
const pad = initGamepad({
  keys,
  getFrame: () => latest,
  send,
  enableSound,
  onMute: toggleMute,
  onDrop: () => !button.disabled && button.click(),
});

function clearInput() {
  resetDig(keys);
  keys.clear();
  hooking = false;
  firing = false;
  pad.clear();
  lootDrawer.close();
}

const p2pUI = initP2PUI({
  onConnected: (nextTransport, nextTools) =>
    attachTransport(nextTransport, nextTools),
});
element<HTMLButtonElement>("#p2p-open").onclick = () => p2pUI.open();

const hudState: HudState = {
  hurtUntil: 0,
  lastStatus: "",
  stock: "",
  onStatsUpdated: () => p2pUI.updateStats(),
  onBelt: (a) => lootDrawer.onBelt(a, latest, (p) => send(false, p)),
};

function attachTransport(next: GameTransport, nextTools: GameCatalog) {
  transport?.close();
  transport = next;
  latest = undefined;
  prior = undefined;
  timeline.clear();
  previous = "";
  prevButtons = "";
  lastMoveSent = 0;
  hudState.lastStatus = "";
  hudState.stock = "";
  spectate.setSender((raw) => transport?.send(raw));
  syncP2PChrome(next.mode);
  // An older native host can serve a newly built browser before it restarts.
  document.body.classList.toggle(
    "handgun",
    nextTools.RealStarter !== undefined,
  );
  button.onclick = () => {
    enableSound();
    button.blur();
    send(true);
  };
  const decode = createFeed(nextTools, (message) => label("#info", message));
  next.onFrame((raw) => {
    if (transport !== next) {
      return;
    }
    const frame = decode(raw);
    if (frame) {
      onFrameData(frame);
    }
  });
  next.onClose((reason) => {
    if (transport !== next) {
      return;
    }
    clearInput();
    latest = undefined;
    document.body.classList.remove("live", "low", "watching");
    label("#route", "");
    element("#info").textContent = reason;
    button.textContent = next.mode === "server" ? "Reconnect" : "Offline P2P";
    button.disabled = false;
    button.onclick =
      next.mode === "server"
        ? () => location.reload()
        : () => p2pUI.open("entry");
  });
}

function onFrameData(frame: Frame) {
  prior = latest;
  discovery(frame, prior);
  frame.Materials = frame.Rows;
  frame.Rows = solidRows(frame.Materials, prior);
  latest = frame;
  timeline.push(frame, performance.now());
  spectate.observe(frame);
  cues(frame, prior);
  pad.observeFrame(frame, prior);
  dirty = true;
  schedule();
  const pi = pad.intent();
  if (firing || keys.has("KeyQ") || pi.Fire || pi.Dig || pi.Hook) {
    send();
  }
}

function send(Join = false, pulse?: { belt?: number; scan?: boolean }) {
  if (!transport) {
    return;
  }
  if (latest) {
    followAim(aim, latest.Players[latest.ID], origin);
    pad.applyAim(aim, latest, origin);
  }
  if (Join) {
    resetDig(keys);
    const payload = joinFields(
      latest,
      transport.mode === "server",
      gadgetJoinField(selection.Rules === 1),
      isTouchAssist(),
    );
    transport.send(command("join", payload));
    previous = "";
    prevButtons = "";
  }
  const state = {
    Element: armed(),
    ...moveState(
      keys,
      !!latest?.Real && latest.RealStarter !== undefined,
      firing,
      hooking,
      pad.intent(),
      !!latest?.Pack,
    ),
    ...(pulse?.belt ? { BeltSlot: pulse.belt } : {}),
    ...(pulse?.scan ? { HeadlampScan: true } : {}),
  };
  const buttons = JSON.stringify(state);
  const Aim = {
    X: Math.round((aim.X + origin.X) * 10) / 10,
    Y: Math.round((aim.Y + origin.Y) * 10) / 10,
  };
  const payload = command("move", { ...state, Aim });
  if (payload === previous) {
    return;
  }
  const now = performance.now();
  if (buttons === prevButtons && now - lastMoveSent < 28) {
    return;
  }
  transport.send(payload);
  previous = payload;
  prevButtons = buttons;
  lastMoveSent = now;
}

function schedule() {
  if (pending || document.hidden) {
    return;
  }
  pending = true;
  requestAnimationFrame(paint);
}

function paint(now: number) {
  pending = false;
  const sampled = timeline.at(now);
  if (!latest || !sampled || document.hidden) {
    return;
  }
  const { frame, eye } = spectate.display(now, sampled);
  origin = eye;
  pad.applyAim(aim, frame, eye);
  render(frame, keys.has("KeyM"), eye, now, aim);
  const status = latest.Players[latest.ID].Status;
  if (dirty || status === "spectating") {
    updateHud(latest, prior, origin, transport, hudState);
    lootDrawer.update(latest);
    dirty = false;
  }
  if (status === "live" || status === "spectating") {
    schedule();
  }
}

document.onvisibilitychange = schedule;
wireDesktopInput({
  canvas,
  keys,
  aim,
  onKeyDown: (code) => {
    if (code === "KeyV") {
      toggleMute();
    }
    if (lootDrawer.onKey(code, latest) || spectate.onKey(code, latest)) {
      return true;
    }
    elementKey(code, latest);
    return false;
  },
  setButtons: (fire, hook) => {
    firing = fire;
    hooking = hook;
  },
  onMove: () => {
    if (firing || hooking || keys.has("KeyQ")) {
      send();
    }
  },
  onSend: () => send(),
  onBlur: clearInput,
});

if ("serviceWorker" in navigator) {
  void navigator.serviceWorker
    .register("./sw.js", { updateViaCache: "none" })
    .catch((error: unknown) =>
      console.warn("Offline cache unavailable", error),
    );
}

void catalog()
  .then((serverTools) => {
    initProfile();
    attachTransport(createServerTransport(), serverTools);
  })
  .catch(() => {
    syncP2PChrome("offline");
    element("#info").textContent =
      "Play solo right away or pair up to 10 devices offline on Wi-Fi / hotspot.";
    element("#startup-retry").hidden = true;
    button.textContent = "Start Offline P2P";
    button.disabled = false;
    button.onclick = () => p2pUI.open("entry");
    p2pUI.open("entry");
  });
