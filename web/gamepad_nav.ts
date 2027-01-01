// Spatial gamepad navigation for Lobby, Loadout, Workshop, P2P dialog, and Spectating.
import {
  activeScope,
  captureAnchor,
  closeBackView,
  cycleLobbyTab,
  elementRect,
  findAnchorMatch,
  focusables,
  isFocusable,
  markFocus,
  scrollLobbyPanel,
  stepSelect,
  type FocusAnchor,
} from "./gamepad_dom";
import {
  pickSpatialTarget,
  triggerThreshold,
  type Dir,
  type PadLike,
} from "./gamepad_map";
import { leaveRaid, skipKillcam, watchStep } from "./spectate";

export type NavDeps = { onDrop: () => void; onMute: () => void };
export type PadNav = {
  pollLobby: (pad: PadLike, now: number) => void;
  pollSpectate: (pad: PadLike) => void;
  reset: () => void;
};

type NavState = {
  prev: boolean[];
  lastDir: Dir | null;
  nextRepeatAt: number;
  editing: HTMLSelectElement | null;
  anchor: FocusAnchor | null;
};

const initialRepeatMs = 380;
const repeatCadenceMs = 140;
const navStickThreshold = 0.5;

function btn(pad: PadLike, idx: number): boolean {
  const b = pad.buttons[idx];
  return Boolean(b && (b.pressed || b.value > triggerThreshold));
}

function readDirection(pad: PadLike): Dir | null {
  if (btn(pad, 12) || (pad.axes[1] ?? 0) < -navStickThreshold) {
    return "up";
  }
  if (btn(pad, 13) || (pad.axes[1] ?? 0) > navStickThreshold) {
    return "down";
  }
  if (btn(pad, 14) || (pad.axes[0] ?? 0) < -navStickThreshold) {
    return "left";
  }
  if (btn(pad, 15) || (pad.axes[0] ?? 0) > navStickThreshold) {
    return "right";
  }
  return null;
}

function stopEdit(st: NavState) {
  st.editing?.classList.remove("pad-editing");
  st.editing = null;
}

function restoreFocus(st: NavState) {
  const scope = activeScope();
  if (!scope || !st.anchor) {
    return;
  }
  const list = focusables(scope);
  if (!list.length) {
    return;
  }
  const active = document.activeElement as HTMLElement | null;
  if (active && scope.contains(active) && isFocusable(active)) {
    active.classList.add("pad-focus");
    return;
  }
  const match = findAnchorMatch(st.anchor, list);
  if (match) {
    markFocus(match);
    if (
      st.editing &&
      !document.contains(st.editing) &&
      match instanceof HTMLSelectElement
    ) {
      st.editing = match;
      match.classList.add("pad-editing");
    }
  }
}

function currentFocus(
  st: NavState,
  scope: HTMLElement,
  list: HTMLElement[],
): HTMLElement | null {
  const active = document.activeElement as HTMLElement | null;
  if (active && scope.contains(active) && list.includes(active)) {
    return active;
  }
  const fallback =
    list.find((el) => el.id === "drop") ??
    (st.anchor ? findAnchorMatch(st.anchor, list) : undefined) ??
    list[0];
  if (fallback) {
    markFocus(fallback);
  }
  return fallback ?? null;
}

function moveFocus(
  st: NavState,
  dir: Dir,
  scope: HTMLElement,
  list: HTMLElement[],
) {
  if (st.editing) {
    const delta: -1 | 1 = dir === "up" || dir === "left" ? -1 : 1;
    st.anchor = captureAnchor(st.editing, list);
    stepSelect(st.editing, delta);
    queueMicrotask(() => restoreFocus(st));
    return;
  }
  const cur = currentFocus(st, scope, list);
  if (!cur) {
    return;
  }
  const others = list.filter((el) => el !== cur);
  const hit = pickSpatialTarget(elementRect(cur), others.map(elementRect), dir);
  if (hit >= 0) {
    markFocus(others[hit]);
    st.anchor = captureAnchor(others[hit], list);
  }
}

function switchTab(st: NavState, delta: -1 | 1) {
  stopEdit(st);
  const first = cycleLobbyTab(delta);
  if (first) {
    st.anchor = captureAnchor(
      first,
      focusables(activeScope() ?? document.body),
    );
  }
}

function activateFocused(
  st: NavState,
  scope: HTMLElement,
  list: HTMLElement[],
) {
  if (st.editing) {
    stopEdit(st);
    return;
  }
  const cur = currentFocus(st, scope, list);
  if (!cur) {
    return;
  }
  if (cur instanceof HTMLSelectElement) {
    st.editing = cur;
    cur.classList.add("pad-editing");
    return;
  }
  st.anchor = captureAnchor(cur, list);
  if (cur instanceof HTMLInputElement && cur.type === "radio") {
    cur.checked = true;
    cur.dispatchEvent(new Event("change", { bubbles: true }));
  } else {
    cur.click();
  }
  queueMicrotask(() => restoreFocus(st));
}

function handleBack(st: NavState, dialogOpen: boolean) {
  if (st.editing) {
    stopEdit(st);
    return;
  }
  closeBackView(dialogOpen);
}

function stepDirection(
  st: NavState,
  pad: PadLike,
  now: number,
  scope: HTMLElement,
  list: HTMLElement[],
) {
  const dir = readDirection(pad);
  if (!dir) {
    st.lastDir = null;
    return;
  }
  if (dir !== st.lastDir) {
    st.lastDir = dir;
    st.nextRepeatAt = now + initialRepeatMs;
    moveFocus(st, dir, scope, list);
  } else if (now >= st.nextRepeatAt) {
    st.nextRepeatAt = now + repeatCadenceMs;
    moveFocus(st, dir, scope, list);
  }
}

function handleLobbyButtons(
  st: NavState,
  rising: (i: number) => boolean,
  deps: NavDeps,
  scope: HTMLElement,
  list: HTMLElement[],
) {
  const dialogOpen = scope.id === "p2p-dialog";
  if (rising(0)) {
    activateFocused(st, scope, list);
  } else if (rising(1)) {
    handleBack(st, dialogOpen);
  } else if (!dialogOpen && rising(4)) {
    switchTab(st, -1);
  } else if (!dialogOpen && rising(5)) {
    switchTab(st, 1);
  } else if (!dialogOpen && rising(9)) {
    stopEdit(st);
    deps.onDrop();
  }
  const active = document.activeElement;
  if (active instanceof HTMLSelectElement && (rising(6) || rising(7))) {
    st.anchor = captureAnchor(active, list);
    stepSelect(active, rising(6) ? -1 : 1);
    queueMicrotask(() => restoreFocus(st));
  }
}

export function createPadNav(deps: NavDeps): PadNav {
  const st: NavState = {
    prev: [],
    lastDir: null,
    nextRepeatAt: 0,
    editing: null,
    anchor: null,
  };
  return {
    pollSpectate(pad: PadLike) {
      const rising = (i: number) => btn(pad, i) && !st.prev[i];
      if (rising(4) || rising(14)) {
        watchStep(-1);
      } else if (rising(5) || rising(15)) {
        watchStep(1);
      }
      if (rising(0)) {
        skipKillcam();
      }
      if (rising(1) || rising(9)) {
        leaveRaid();
      }
      if (rising(8)) {
        deps.onMute();
      }
      st.prev = pad.buttons.map((_, i) => btn(pad, i));
    },
    pollLobby(pad: PadLike, now: number) {
      const rising = (i: number) => btn(pad, i) && !st.prev[i];
      const scope = activeScope();
      if (scope) {
        const list = focusables(scope);
        restoreFocus(st);
        if (st.editing && !document.contains(st.editing)) {
          stopEdit(st);
        }
        stepDirection(st, pad, now, scope, list);
        handleLobbyButtons(st, rising, deps, scope, list);
        scrollLobbyPanel(pad.axes[3] ?? 0, scope.id === "p2p-dialog");
      }
      if (rising(8)) {
        deps.onMute();
      }
      st.prev = pad.buttons.map((_, i) => btn(pad, i));
    },
    reset() {
      stopEdit(st);
      markFocus(null);
      st.prev = [];
      st.lastDir = null;
      st.nextRepeatAt = 0;
      st.anchor = null;
    },
  };
}
