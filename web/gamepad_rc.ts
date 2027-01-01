// Frostline RC gamepad extensions: L3 utility, Create+D-Pad quick signals, and dialog/tab navigation.
import type { LiveActions, PadFrameInfo, PadIntent } from "./gamepad_map";
import type { Frame } from "./scene";

export const tapMuteMaxMs = 240;

export type PadRCState = {
  createDownAt: number;
  createUsed: boolean;
};

const signalDpad: readonly [number, number][] = [
  [14, 1],
  [12, 2],
  [13, 3],
  [15, 4],
];

const fastElements: readonly [number, string][] = [
  [14, "KeyZ"],
  [13, "KeyX"],
  [15, "KeyC"],
  [12, "KeyB"],
];

const rcTabPanelIds: Record<string, string> = {
  raid: "#raid",
  gear: "#armory",
  shop: "#shop",
  skills: "#skills-tab",
  journal: "#journal-tab",
};

export function createRCState(): PadRCState {
  return { createDownAt: -1, createUsed: false };
}

export function resetRCState(rc: PadRCState) {
  rc.createDownAt = -1;
  rc.createUsed = false;
}

export function cycleSlot(
  slots: readonly number[],
  cur: number,
  delta: -1 | 1,
) {
  if (!slots.length) {
    return 1;
  }
  const base = Math.max(0, slots.indexOf(cur));
  return slots[(base + delta + slots.length) % slots.length] + 1;
}

function applyDpad(
  rising: (idx: number) => boolean,
  info: PadFrameInfo,
  intent: PadIntent,
  actions: LiveActions,
) {
  if (!info.real) {
    const hit = fastElements.find(([btn]) => rising(btn));
    if (hit) {
      actions.elementCode = hit[1];
    }
    return;
  }
  if (rising(14)) {
    intent.Select = cycleSlot(info.eligibleSlots, info.slot, -1);
  } else if (rising(15)) {
    intent.Select = cycleSlot(info.eligibleSlots, info.slot, 1);
  } else if (rising(13)) {
    intent.Select = 1;
  } else if (rising(12)) {
    actions.toggleMap = true;
  }
}

// Hold Create/View (8) + D-Pad for quick signals (1..4); quick release (< 240ms) without D-Pad toggles mute.
export function resolveLiveRC(
  down: (idx: number) => boolean,
  rising: (idx: number) => boolean,
  wasCreate: boolean,
  rc: PadRCState,
  info: PadFrameInfo,
  now: number,
  intent: PadIntent,
  actions: LiveActions,
) {
  const createDown = down(8);
  if (createDown && !wasCreate) {
    rc.createDownAt = now;
    rc.createUsed = false;
  }
  if (createDown) {
    const hit = signalDpad.find(([btn]) => rising(btn));
    if (hit) {
      intent.Signal = hit[1];
      rc.createUsed = true;
    }
    return;
  }
  if (wasCreate) {
    if (
      !rc.createUsed &&
      rc.createDownAt >= 0 &&
      now - rc.createDownAt < tapMuteMaxMs
    ) {
      actions.toggleMute = true;
    }
    resetRCState(rc);
  }
  applyDpad(rising, info, intent, actions);
}

export function isDialogScope(scope: HTMLElement): boolean {
  return scope.id === "p2p-dialog" || scope.id === "settings-dialog";
}

export function rcActiveScope(): HTMLElement | null {
  return (
    document.querySelector<HTMLDialogElement>(
      "#settings-dialog[open], #p2p-dialog[open]",
    ) ?? document.querySelector<HTMLElement>("section")
  );
}

export function resolvePadMode(
  f: Frame | undefined,
): "live" | "spectate" | "lobby" {
  if (document.querySelector("#settings-dialog[open]")) {
    return "lobby";
  }
  const status = f?.Players[f.ID]?.Status;
  if (status === "live" && f) {
    return "live";
  }
  return status === "spectating" ? "spectate" : "lobby";
}

export function rcFocusables(
  scope: HTMLElement,
  base: HTMLElement[],
  isFocusable: (el: HTMLElement) => boolean,
): HTMLElement[] {
  if (isDialogScope(scope)) {
    return base;
  }
  const settingsBtn = document.getElementById("settings-open");
  if (settingsBtn && isFocusable(settingsBtn) && !base.includes(settingsBtn)) {
    return [...base, settingsBtn];
  }
  return base;
}

export function rcCycleLobbyTab(
  delta: -1 | 1,
  focusables: (el: HTMLElement) => HTMLElement[],
  markFocus: (el: HTMLElement | null) => void,
): HTMLElement | null {
  const tabs = Array.from(
    document.querySelectorAll<HTMLButtonElement>("#tabs button"),
  ).filter((b) => !b.disabled);
  if (tabs.length < 2) {
    return null;
  }
  const idx = tabs.findIndex((t) => t.getAttribute("aria-pressed") === "true");
  const next = tabs[(Math.max(0, idx) + delta + tabs.length) % tabs.length];
  next.click();
  const panel = document.querySelector<HTMLElement>(
    rcTabPanelIds[next.value] ?? "#raid",
  );
  const first = (panel ? focusables(panel) : [])[0] ?? next;
  markFocus(first);
  return first;
}

export function rcScrollLobbyPanel(ry: number, scope: HTMLElement) {
  if (Math.abs(ry) <= 0.25) {
    return;
  }
  const box = isDialogScope(scope) ? scope : document.getElementById("board");
  if (box) {
    box.scrollTop += ry * 14;
  }
}

export function rcCloseBackView(
  scope: HTMLElement,
  closeDefault: (dialogOpen: boolean) => void,
  isFocusable: (el: HTMLElement) => boolean,
  markFocus: (el: HTMLElement | null) => void,
) {
  if (scope.id === "settings-dialog") {
    const closeBtn = scope.querySelector<HTMLButtonElement>(
      '#settings-close, [data-close], button[value="close"]',
    );
    closeBtn?.click();
    if (scope instanceof HTMLDialogElement && scope.open) {
      scope.close();
    }
    const openBtn = document.getElementById("settings-open");
    if (openBtn && isFocusable(openBtn)) {
      markFocus(openBtn);
    }
    return;
  }
  closeDefault(scope.id === "p2p-dialog");
}

export function isEditableControl(
  el: HTMLElement,
): el is HTMLSelectElement | HTMLInputElement {
  return (
    el instanceof HTMLSelectElement ||
    (el instanceof HTMLInputElement && el.type === "range")
  );
}

export function stepRange(el: HTMLInputElement, delta: -1 | 1) {
  const min = el.min === "" ? 0 : Number(el.min);
  const max = el.max === "" ? 100 : Number(el.max);
  const step = Number(el.step) > 0 ? Number(el.step) : 5;
  const next = Math.max(min, Math.min(max, Number(el.value) + delta * step));
  if (String(next) !== el.value) {
    el.value = String(next);
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
  }
}

export function stepActiveTrigger(
  rising: (i: number) => boolean,
  stepSelect: (el: HTMLSelectElement, delta: -1 | 1) => void,
  onSelectStepped: (el: HTMLSelectElement) => void,
) {
  const delta: -1 | 1 | 0 = rising(6) ? -1 : rising(7) ? 1 : 0;
  const active = document.activeElement;
  if (!delta || !(active instanceof HTMLElement)) {
    return;
  }
  if (active instanceof HTMLSelectElement) {
    onSelectStepped(active);
    stepSelect(active, delta);
  } else if (active instanceof HTMLInputElement && active.type === "range") {
    stepRange(active, delta);
  }
}
