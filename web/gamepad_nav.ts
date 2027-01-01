// Spatial gamepad navigation for Lobby, Loadout, Workshop, P2P dialog, and Spectating.
import {
  captureAnchor,
  closeBackView,
  elementRect,
  findAnchorMatch,
  focusables,
  isFocusable,
  markFocus,
  stepSelect,
  type FocusAnchor,
} from "./gamepad_dom";
import {
  isDialogScope,
  isEditableControl,
  rcActiveScope,
  rcCloseBackView,
  rcCycleLobbyTab,
  rcFocusables,
  rcScrollLobbyPanel,
  stepActiveTrigger,
  stepRange,
} from "./gamepad_rc";
import {
  pickSpatialTarget,
  readNavDirection,
  triggerThreshold,
  type Dir,
  type PadLike,
} from "./gamepad_map";
import { leaveRaid, skipKillcam, watchStep } from "./spectate";

export type NavDeps = { onDrop: () => void; onMute: () => void };
export type PadNav = {
  pollLobby: (pad: PadLike, now: number) => void;
  pollSpectate: (pad: PadLike) => void;
  seedButtons: (pad: PadLike) => void;
  reset: () => void;
};

type NavState = {
  prev: boolean[];
  lastDir: Dir | null;
  nextRepeatAt: number;
  editing: HTMLSelectElement | HTMLInputElement | null;
  anchor: FocusAnchor | null;
};

const initialRepeatMs = 380;
const repeatCadenceMs = 140;

function btn(pad: PadLike, idx: number): boolean {
  const b = pad.buttons[idx];
  return Boolean(b && (b.pressed || b.value > triggerThreshold));
}

function stopEdit(st: NavState) {
  st.editing?.classList.remove("pad-editing");
  st.editing = null;
}

function restoreFocus(st: NavState) {
  const scope = rcActiveScope();
  if (!scope || !st.anchor) {
    return;
  }
  const list = rcFocusables(scope, focusables(scope), isFocusable);
  if (!list.length) {
    return;
  }
  const active = document.activeElement as HTMLElement | null;
  if (active && list.includes(active) && isFocusable(active)) {
    active.classList.add("pad-focus");
    return;
  }
  const match = findAnchorMatch(st.anchor, list);
  if (match) {
    markFocus(match);
    if (
      st.editing &&
      !document.contains(st.editing) &&
      isEditableControl(match)
    ) {
      st.editing = match;
      match.classList.add("pad-editing");
    }
  }
}

function currentFocus(st: NavState, list: HTMLElement[]): HTMLElement | null {
  const active = document.activeElement as HTMLElement | null;
  if (active && list.includes(active)) {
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

function moveFocus(st: NavState, dir: Dir, list: HTMLElement[]) {
  if (st.editing) {
    const delta: -1 | 1 = dir === "up" || dir === "left" ? -1 : 1;
    st.anchor = captureAnchor(st.editing, list);
    if (st.editing instanceof HTMLSelectElement) {
      stepSelect(st.editing, delta);
    } else {
      stepRange(st.editing, delta);
    }
    queueMicrotask(() => restoreFocus(st));
    return;
  }
  const cur = currentFocus(st, list);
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
  const first = rcCycleLobbyTab(delta, focusables, markFocus);
  const scope = rcActiveScope();
  if (first && scope) {
    st.anchor = captureAnchor(
      first,
      rcFocusables(scope, focusables(scope), isFocusable),
    );
  }
}

function activateFocused(st: NavState, list: HTMLElement[]) {
  if (st.editing) {
    stopEdit(st);
    return;
  }
  const cur = currentFocus(st, list);
  if (!cur) {
    return;
  }
  if (isEditableControl(cur)) {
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

function handleBack(st: NavState, scope: HTMLElement) {
  if (st.editing) {
    stopEdit(st);
    return;
  }
  rcCloseBackView(scope, closeBackView, isFocusable, markFocus);
}

function stepDirection(
  st: NavState,
  pad: PadLike,
  now: number,
  list: HTMLElement[],
) {
  const dir = readNavDirection(pad, triggerThreshold);
  if (!dir) {
    st.lastDir = null;
    return;
  }
  if (dir !== st.lastDir) {
    st.lastDir = dir;
    st.nextRepeatAt = now + initialRepeatMs;
    moveFocus(st, dir, list);
  } else if (now >= st.nextRepeatAt) {
    st.nextRepeatAt = now + repeatCadenceMs;
    moveFocus(st, dir, list);
  }
}

function handleLobbyButtons(
  st: NavState,
  rising: (i: number) => boolean,
  deps: NavDeps,
  scope: HTMLElement,
  list: HTMLElement[],
) {
  const dialogOpen = isDialogScope(scope);
  if (rising(0)) {
    activateFocused(st, list);
  } else if (rising(1)) {
    handleBack(st, scope);
  } else if (!dialogOpen && rising(4)) {
    switchTab(st, -1);
  } else if (!dialogOpen && rising(5)) {
    switchTab(st, 1);
  } else if (!dialogOpen && rising(9)) {
    stopEdit(st);
    deps.onDrop();
  }
  stepActiveTrigger(rising, stepSelect, (sel) => {
    st.anchor = captureAnchor(sel, list);
    queueMicrotask(() => restoreFocus(st));
  });
}

function pollSpectateState(st: NavState, pad: PadLike, onMute: () => void) {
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
    onMute();
  }
  st.prev = pad.buttons.map((_, i) => btn(pad, i));
}

function pollLobbyState(
  st: NavState,
  pad: PadLike,
  now: number,
  deps: NavDeps,
) {
  const rising = (i: number) => btn(pad, i) && !st.prev[i];
  const scope = rcActiveScope();
  if (scope) {
    const list = rcFocusables(scope, focusables(scope), isFocusable);
    restoreFocus(st);
    if (st.editing && !document.contains(st.editing)) {
      stopEdit(st);
    }
    stepDirection(st, pad, now, list);
    const fresh = rcFocusables(scope, focusables(scope), isFocusable);
    handleLobbyButtons(st, rising, deps, scope, fresh);
    rcScrollLobbyPanel(pad.axes[3] ?? 0, scope);
  }
  if (rising(8)) {
    deps.onMute();
  }
  st.prev = pad.buttons.map((_, i) => btn(pad, i));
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
    pollSpectate: (pad) => pollSpectateState(st, pad, deps.onMute),
    pollLobby: (pad, now) => pollLobbyState(st, pad, now, deps),
    seedButtons(pad: PadLike) {
      st.prev = pad.buttons.map((_, i) => btn(pad, i));
      st.lastDir = readNavDirection(pad, triggerThreshold);
      const scope = rcActiveScope();
      if (scope) {
        currentFocus(st, rcFocusables(scope, focusables(scope), isFocusable));
      }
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
