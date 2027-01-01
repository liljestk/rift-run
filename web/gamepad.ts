// W3C Gamepad API polling coordinator, mode switching, live input bridge, and haptics.
import "./gamepad.css";
import { armed, disarm, elementKey } from "./element_bar";
import * as dom from "./gamepad_dom";
import * as haptics from "./gamepad_haptics";
import { setPadLiveVisual, syncPadChrome } from "./gamepad_hud";
import * as map from "./gamepad_map";
import { createPadNav, type PadNav } from "./gamepad_nav";
import { needed } from "./rank";
import type { Frame, Point } from "./scene";

export type GamepadAPI = {
  keys: Set<string>;
  getFrame: () => Frame | undefined;
  send: (join?: boolean) => void;
  enableSound: () => void;
  onMute: () => void;
  onDrop: () => void;
};
export type GamepadController = {
  intent: () => map.PadIntent;
  applyAim: (aim: Point, f: Frame, eye: Point) => void;
  observeFrame: (f: Frame, prior?: Frame) => void;
  clear: () => void;
};

type PadMode = "idle" | "live" | "spectate" | "lobby";
type PadState = {
  activeIndex: number;
  padActive: boolean;
  blurred: boolean;
  mode: PadMode;
  style: map.PadStyle;
  liveIntent: map.PadIntent;
  prevLiveKey: string;
  padMap: boolean;
  haptics: haptics.HapticsState;
  raf: number;
  tracker: map.PadTracker;
  nav: PadNav;
};

function createPadState(api: GamepadAPI): PadState {
  return {
    activeIndex: -1,
    padActive: false,
    blurred: false,
    mode: "idle",
    style: "xbox",
    liveIntent: map.emptyPadIntent(),
    prevLiveKey: "",
    padMap: false,
    haptics: haptics.createHaptics(),
    raf: 0,
    tracker: map.createPadTracker(),
    nav: createPadNav({ onDrop: api.onDrop, onMute: api.onMute }),
  };
}

function clearLive(st: PadState, api: GamepadAPI) {
  const hadLive = st.prevLiveKey !== "" || st.padMap;
  st.liveIntent = map.emptyPadIntent();
  st.prevLiveKey = "";
  if (st.padMap) {
    st.padMap = false;
    api.keys.delete("KeyM");
  }
  map.resetPadTracker(st.tracker);
  setPadLiveVisual(false, false);
  if (hadLive) {
    api.send();
  }
}

function deactivatePad(st: PadState, api: GamepadAPI) {
  if (!st.padActive) {
    return;
  }
  st.padActive = false;
  st.mode = "idle";
  clearLive(st, api);
  st.nav.reset();
  syncPadChrome(false, st.style);
}

function applyActions(
  st: PadState,
  actions: map.LiveActions,
  f: Frame,
  api: GamepadAPI,
) {
  if (actions.toggleMap) {
    st.padMap = !st.padMap;
    api.keys[st.padMap ? "add" : "delete"]("KeyM");
  }
  if (actions.toggleMute) {
    api.onMute();
  }
  if (actions.disarmElement) {
    disarm();
  }
  if (actions.elementCode) {
    elementKey(actions.elementCode, f);
  }
}

function stepLive(
  st: PadState,
  pad: map.PadLike,
  f: Frame,
  api: GamepadAPI,
  now: number,
) {
  const me = f.Players[f.ID];
  const slots = map.eligibleWeaponSlots(me.Backup, me.Bag, (id) =>
    Boolean(f.Real && needed(f, "w" + id)),
  );
  const info = {
    real: f.Real,
    canExtract: Boolean(f.CanExtract),
    hasAction: Boolean(f.Action),
    facing: me.Facing,
    slot: me.Slot,
    eligibleSlots: slots,
    elementArmed: Boolean(armed()),
  };
  const { intent, actions } = map.pollLivePad(pad, st.tracker, info, now);
  st.liveIntent = intent;
  setPadLiveVisual(intent.Dig, intent.Fire);
  applyActions(st, actions, f, api);
  const key = JSON.stringify([intent, st.tracker.aimDir, st.padMap, armed()]);
  const held = intent.Fire || intent.Hook || intent.Dig || intent.Use;
  if (key !== st.prevLiveKey || held) {
    st.prevLiveKey = key;
    api.send();
  }
}

function activateIfNeeded(st: PadState, pad: map.PadLike, api: GamepadAPI) {
  const nextStyle = map.detectPadStyle(pad.id);
  st.activeIndex = pad.index;
  if (map.hasPadActivity(pad) && !st.padActive) {
    st.padActive = true;
    st.style = nextStyle;
    st.mode = "idle";
    document.body.classList.remove("touch");
    syncPadChrome(true, st.style);
    api.enableSound();
    const f = api.getFrame();
    if (f?.Players[f.ID]?.Status === "live") {
      api.send();
    }
  } else if (st.padActive && nextStyle !== st.style) {
    st.style = nextStyle;
    syncPadChrome(true, st.style);
  }
}

function routePad(
  st: PadState,
  pad: map.PadLike,
  api: GamepadAPI,
  now: number,
) {
  const f = api.getFrame();
  const status = f?.Players[f.ID]?.Status;
  const next: PadMode =
    status === "live" && f
      ? "live"
      : status === "spectating"
        ? "spectate"
        : "lobby";
  if (next !== st.mode) {
    st.mode = next;
    if (next === "live") {
      st.nav.reset();
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur();
      }
      map.seedPadButtons(st.tracker, pad);
    } else {
      clearLive(st, api);
      st.nav.seedButtons(pad);
    }
  }
  if (next === "live" && f) {
    stepLive(st, pad, f, api, now);
  } else if (next === "spectate") {
    st.nav.pollSpectate(pad);
  } else {
    st.nav.pollLobby(pad, now);
  }
}

function bindEvents(
  st: PadState,
  api: GamepadAPI,
  startLoop: () => void,
  stopLoop: () => void,
  clear: () => void,
) {
  const pause = () => {
    clear();
    stopLoop();
  };
  dom.wirePadHandoff(
    () => st.padActive,
    () => deactivatePad(st, api),
  );
  dom.wirePadLifecycle({
    onConnect: (pad) => {
      if (map.isStandardPad(pad)) {
        st.haptics.disabled = false;
        startLoop();
      }
    },
    onDisconnect: (pad) => {
      if (pad.index !== st.activeIndex && dom.hasStandardPad()) {
        return;
      }
      clear();
      st.activeIndex = -1;
      if (!dom.hasStandardPad()) {
        deactivatePad(st, api);
        stopLoop();
      }
    },
    onBlur: () => {
      st.blurred = true;
      pause();
    },
    onFocus: () => {
      st.blurred = false;
      startLoop();
    },
    onVisibility: (hidden) => (hidden ? pause() : startLoop()),
  });
}

export function initGamepad(api: GamepadAPI): GamepadController {
  const st = createPadState(api);
  const stopLoop = () => {
    if (st.raf) {
      cancelAnimationFrame(st.raf);
      st.raf = 0;
    }
  };
  const step = (now: number) => {
    st.raf = 0;
    if (document.hidden || st.blurred) {
      return;
    }
    const pad = map.pickActivePad(Array.from(dom.readPads()), st.activeIndex);
    if (!pad) {
      return;
    }
    activateIfNeeded(st, pad, api);
    if (st.padActive) {
      routePad(st, pad, api, now);
    }
    st.raf = requestAnimationFrame(step);
  };
  const startLoop = () => {
    if (!st.raf && !document.hidden && !st.blurred && dom.hasStandardPad()) {
      st.raf = requestAnimationFrame(step);
    }
  };
  const clear = () => {
    st.mode = "idle";
    clearLive(st, api);
    st.nav.reset();
  };
  bindEvents(st, api, startLoop, stopLoop, clear);
  startLoop();
  return {
    intent: () => st.liveIntent,
    applyAim(aim: Point, f: Frame, eye: Point) {
      const me = f.Players[f.ID];
      if (st.padActive && st.tracker.aimDir && me) {
        aim.X = me.X - eye.X + st.tracker.aimDir.X * map.padAimDistance;
        aim.Y = me.Y - eye.Y + st.tracker.aimDir.Y * map.padAimDistance;
      }
    },
    observeFrame(f: Frame, prior?: Frame) {
      if (st.padActive) {
        haptics.observePadRumble(
          st.haptics,
          dom.readPads()[st.activeIndex],
          st.liveIntent.Fire,
          f,
          prior,
        );
      }
    },
    clear,
  };
}
