// W3C Gamepad API polling coordinator, mode switching, live input bridge, and haptics.
import "./gamepad.css";
import { armed, disarm, elementKey } from "./element_bar";
import { wirePadHandoff } from "./gamepad_dom";
import {
  createHaptics,
  observePadRumble,
  type HapticsState,
} from "./gamepad_haptics";
import { setPadLiveVisual, syncPadChrome } from "./gamepad_hud";
import {
  createPadTracker,
  detectPadStyle,
  eligibleWeaponSlots,
  emptyPadIntent,
  hasPadActivity,
  isStandardPad,
  padAimDistance,
  pickActivePad,
  pollLivePad,
  resetPadTracker,
  type PadIntent,
  type PadLike,
  type PadStyle,
  type PadTracker,
} from "./gamepad_map";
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
  intent: () => PadIntent;
  applyAim: (aim: Point, f: Frame, eye: Point) => void;
  observeFrame: (f: Frame, prior?: Frame) => void;
  clear: () => void;
};

type PadState = {
  activeIndex: number;
  padActive: boolean;
  style: PadStyle;
  liveIntent: PadIntent;
  prevLiveKey: string;
  wasLive: boolean;
  padMap: boolean;
  haptics: HapticsState;
  raf: number;
  tracker: PadTracker;
  nav: PadNav;
};

function createPadState(api: GamepadAPI): PadState {
  return {
    activeIndex: -1,
    padActive: false,
    style: "xbox",
    liveIntent: emptyPadIntent(),
    prevLiveKey: "",
    wasLive: false,
    padMap: false,
    haptics: createHaptics(),
    raf: 0,
    tracker: createPadTracker(),
    nav: createPadNav({ onDrop: api.onDrop, onMute: api.onMute }),
  };
}

function readPads(): readonly (Gamepad | null)[] {
  return typeof navigator !== "undefined" && navigator.getGamepads
    ? (navigator.getGamepads() ?? [])
    : [];
}

function hasStandardPad(): boolean {
  return Array.from(readPads()).some((p) => isStandardPad(p));
}

function clearLive(st: PadState, api: GamepadAPI) {
  const hadLive = st.prevLiveKey !== "" || st.padMap;
  st.liveIntent = emptyPadIntent();
  st.prevLiveKey = "";
  st.wasLive = false;
  if (st.padMap) {
    st.padMap = false;
    api.keys.delete("KeyM");
  }
  resetPadTracker(st.tracker);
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
  clearLive(st, api);
  st.nav.reset();
  syncPadChrome(false, st.style);
}

function stepLive(
  st: PadState,
  pad: PadLike,
  f: Frame,
  api: GamepadAPI,
  now: number,
) {
  if (!st.wasLive) {
    st.nav.reset();
    st.wasLive = true;
  }
  const me = f.Players[f.ID];
  const slots = eligibleWeaponSlots(me.Backup, me.Bag, (id) =>
    Boolean(f.Real && needed(f, "w" + id)),
  );
  const { intent, actions } = pollLivePad(
    pad,
    st.tracker,
    {
      real: f.Real,
      canExtract: Boolean(f.CanExtract),
      hasAction: Boolean(f.Action),
      facing: me.Facing,
      slot: me.Slot,
      eligibleSlots: slots,
      elementArmed: Boolean(armed()),
    },
    now,
  );
  st.liveIntent = intent;
  setPadLiveVisual(intent.Dig, intent.Fire);
  if (actions.toggleMap) {
    st.padMap = !st.padMap;
    if (st.padMap) {
      api.keys.add("KeyM");
    } else {
      api.keys.delete("KeyM");
    }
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
  const key = JSON.stringify([intent, st.tracker.aimDir, st.padMap, armed()]);
  const continuous = intent.Fire || intent.Hook || intent.Dig || intent.Use;
  if (key !== st.prevLiveKey || continuous) {
    st.prevLiveKey = key;
    api.send();
  }
}

function activateIfNeeded(st: PadState, pad: PadLike, api: GamepadAPI) {
  const nextStyle = detectPadStyle(pad.id);
  st.activeIndex = pad.index;
  if (hasPadActivity(pad) && !st.padActive) {
    st.padActive = true;
    st.style = nextStyle;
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

function routePad(st: PadState, pad: PadLike, api: GamepadAPI, now: number) {
  const f = api.getFrame();
  const status = f?.Players[f.ID]?.Status;
  if (status === "live" && f) {
    stepLive(st, pad, f, api, now);
    return;
  }
  clearLive(st, api);
  if (status === "spectating") {
    st.nav.pollSpectate(pad);
  } else {
    st.nav.pollLobby(pad, now);
  }
}

function wireListeners(
  st: PadState,
  api: GamepadAPI,
  startLoop: () => void,
  stopLoop: () => void,
  clear: () => void,
) {
  wirePadHandoff(
    () => st.padActive,
    () => deactivatePad(st, api),
  );
  window.addEventListener("gamepadconnected", (e) => {
    if (isStandardPad(e.gamepad)) {
      st.haptics.disabled = false;
      startLoop();
    }
  });
  window.addEventListener("gamepaddisconnected", (e) => {
    if (e.gamepad.index === st.activeIndex || !hasStandardPad()) {
      clear();
      st.activeIndex = -1;
      if (!hasStandardPad()) {
        stopLoop();
      }
    }
  });
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      clear();
      stopLoop();
    } else {
      startLoop();
    }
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
    if (document.hidden) {
      return;
    }
    const pad = pickActivePad(Array.from(readPads()), st.activeIndex);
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
    if (!st.raf && !document.hidden && hasStandardPad()) {
      st.raf = requestAnimationFrame(step);
    }
  };
  const clear = () => {
    clearLive(st, api);
    st.nav.reset();
  };
  wireListeners(st, api, startLoop, stopLoop, clear);
  startLoop();
  return {
    intent: () => st.liveIntent,
    applyAim(aim: Point, f: Frame, eye: Point) {
      const me = f.Players[f.ID];
      if (st.padActive && st.tracker.aimDir && me) {
        aim.X = me.X - eye.X + st.tracker.aimDir.X * padAimDistance;
        aim.Y = me.Y - eye.Y + st.tracker.aimDir.Y * padAimDistance;
      }
    },
    observeFrame(f: Frame, prior?: Frame) {
      if (st.padActive) {
        observePadRumble(
          st.haptics,
          readPads()[st.activeIndex],
          st.liveIntent.Fire,
          f,
          prior,
        );
      }
    },
    clear,
  };
}
