// Browser input and HUD. All gameplay outcomes arrive from Go (server or WASM P2P host).
import "@fontsource/barlow-condensed/latin-900-italic.css";
import "@fontsource/ibm-plex-mono/latin-600.css";
import "@fontsource/space-grotesk/latin-500.css";
import "@fontsource/space-grotesk/latin-700.css";
import "./style.css";
import { catalog, discovery } from "./discovery";
import { armor } from "./armor";
import { initTabs } from "./store";
import { selection } from "./briefing";
import { cues, toggle, enableSound } from "./sound";
import { sample } from "./motion";
import { createView, type Frame } from "./scene";
import { initProfile } from "./profile";
import { followAim } from "./aim_stick";
import { initTouch } from "./touch";
import { createServerTransport, type GameTransport } from "./transport";
import { initP2PUI } from "./p2p_ui";
import { element, label, syncP2PChrome, updateHud, type HudState } from "./hud";
import * as spectate from "./spectate";
import "./console.css";
import "./phone.css";
import "./field.css";

const canvas = element<HTMLCanvasElement>("canvas");
const render = createView(canvas);
const button = element<HTMLButtonElement>("#drop");
const keys = new Set<string>();
const aim = { X: 80, Y: 45 };
let origin = { X: 0, Y: 0 };
let firing = false;
let hooking = false;
let transport: GameTransport | undefined;
let tools: Frame["Tools"] | undefined;
let latest: Frame | undefined;
let prior: Frame | undefined;
let received = 0;
let pending = false;
let dirty = false;
let previous = "";

initTabs();
spectate.init((raw) => transport?.send(raw));
initTouch({
  canvas,
  keys,
  aim,
  setFire: (on) => (firing = on),

  send: () => send(),
  enableSound,
});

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
};

function attachTransport(next: GameTransport, nextTools: Frame["Tools"]) {
  transport?.close();
  transport = next;
  tools = nextTools;
  latest = undefined;
  prior = undefined;
  previous = "";
  hudState.lastStatus = "";
  hudState.stock = "";
  spectate.setSender((raw) => transport?.send(raw));
  syncP2PChrome(next.mode);
  button.onclick = () => {
    enableSound();
    button.blur();
    send(true);
  };
  next.onFrame(onFrameData);
  next.onClose((reason) => {
    if (transport !== next) {
      return;
    }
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

function onFrameData(raw: string) {
  if (!tools) {
    return;
  }
  prior = latest;
  const frame: Frame = JSON.parse(raw);
  frame.Tools = tools;
  discovery(frame, prior);
  frame.Materials = frame.Rows;
  frame.Rows = frame.Rows.map((row) => row.replace(/[asb]/g, "#"));
  latest = frame;
  spectate.observe(frame);
  cues(frame, prior);
  received = performance.now();
  dirty = true;
  schedule();
  if (firing) {
    send();
  }
}

function send(Join = false) {
  if (!transport) {
    return;
  }
  if (latest) {
    followAim(aim, latest.Players[latest.ID], origin);
  }
  const payload = JSON.stringify({
    ...selection,
    Armor: transport.mode === "server" ? armor : [0, 0, 0],
    Dash: keys.has("KeyQ"),
    Assist: document.body.classList.contains("touch"),
    Pick: keys.has("KeyF"),
    Reload: keys.has("KeyR"),
    Select:
      Array.from({ length: 9 }, (_, i) => "Digit" + i).findIndex((key) =>
        keys.has(key),
      ) + 1,
    Left: keys.has("KeyA"),
    Right: keys.has("KeyD"),
    Up: keys.has("KeyW"),
    Down: keys.has("KeyS"),
    Fire: firing,
    Hook: hooking,
    Jump: keys.has("Space") || keys.has("Flick"),
    Climb: keys.has("Climb"),
    Use: keys.has("KeyE"),
    Boost: keys.has("ShiftLeft") || keys.has("ShiftRight"),
    Aim: { X: aim.X + origin.X, Y: aim.Y + origin.Y },
    Join,
  });
  if (payload !== previous) {
    transport.send(payload);
    previous = payload;
  }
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
  if (!latest || document.hidden) {
    return;
  }
  const { frame, eye } = spectate.display(
    now,
    sample(prior, latest, now - received),
  );
  origin = eye;
  render(frame, keys.has("KeyM"), eye, now, aim);
  const status = latest.Players[latest.ID].Status;
  if (dirty || status === "spectating") {
    updateHud(latest, prior, origin, transport, hudState);
    dirty = false;
  }
  if (status === "live" || status === "spectating") {
    schedule();
  }
}

window.onkeydown = (e) => {
  const tag = document.activeElement?.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA") {
    return;
  }
  if (!e.repeat) {
    if (e.code === "KeyV") {
      label("#sound", toggle() ? " MUTED" : "");
    }
    if (spectate.onKey(e.code, latest)) {
      return;
    }
    keys.add(e.code);
    send();
  }
};
window.onkeyup = (e) => {
  keys.delete(e.code);
  send();
};
window.onblur = () => {
  keys.clear();
  hooking = false;
  firing = false;
  send();
};
document.onvisibilitychange = schedule;
function target(e: MouseEvent) {
  const box = canvas.getBoundingClientRect();
  aim.X = ((e.clientX - box.left) * 160) / box.width;
  aim.Y = ((e.clientY - box.top) * 90) / box.height;
}
canvas.onpointermove = (e) => {
  if (e.pointerType !== "touch") {
    target(e);
  }
};
canvas.oncontextmenu = (e) => e.preventDefault();
canvas.onmousedown = (e) => {
  target(e);
  firing = Boolean(e.buttons & 1);
  hooking = Boolean(e.buttons & 2);
  send();
};
window.onmouseup = (e) => {
  firing = Boolean(e.buttons & 1);
  hooking = Boolean(e.buttons & 2);
  send();
};

if ("serviceWorker" in navigator) {
  void navigator.serviceWorker.register("./sw.js").catch(() => undefined);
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
    button.textContent = "Start Offline P2P";
    button.disabled = false;
    button.onclick = () => p2pUI.open("entry");
    p2pUI.open("entry");
  });
