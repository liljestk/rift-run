// Pure W3C standard gamepad detection and live Fast/Real input mapping.
import type { Point } from "./scene";

export {
  pickSpatialTarget,
  reticlePoint,
  stepSelectIndex,
  type Dir,
  type Rect,
} from "./gamepad_focus";

export type PadStyle = "ps" | "xbox";
export type PadButtonLike = { pressed: boolean; value: number };
export type PadLike = {
  index: number;
  id: string;
  connected: boolean;
  mapping: string;
  axes: readonly number[];
  buttons: readonly PadButtonLike[];
};
export type PadIntent = {
  Left: boolean;
  Right: boolean;
  Up: boolean;
  Down: boolean;
  Boost: boolean;
  Jump: boolean;
  Fire: boolean;
  Hook: boolean;
  Dash: boolean;
  Dig: boolean;
  Pick: boolean;
  Reload: boolean;
  Use: boolean;
  Select: number;
};
export type PadFrameInfo = {
  real: boolean;
  canExtract: boolean;
  hasAction: boolean;
  facing: number;
  slot: number;
  eligibleSlots: readonly number[];
  elementArmed: boolean;
};
export type LiveActions = {
  toggleMap: boolean;
  toggleMute: boolean;
  disarmElement: boolean;
  elementCode: string;
};
export type PadTracker = {
  prevButtons: boolean[];
  aimDir: Point | undefined;
  squareDownAt: number;
  squareUsed: boolean;
};

export const stickDeadzone = 0.22;
export const sprintThreshold = 0.72;
export const verticalDeadzone = 0.35;
export const triggerThreshold = 0.25;
export const activeStickThreshold = 0.35;
export const tapReloadMaxMs = 220;
export const padAimDistance = 48;

const xboxHints = ["xbox", "045e", "xinput"];
const psHints = [
  "dualsense",
  "dualshock",
  "054c",
  "playstation",
  "ps5",
  "ps4",
  "wireless controller",
];
const fastElements: readonly [number, string][] = [
  [14, "KeyZ"],
  [13, "KeyX"],
  [15, "KeyC"],
  [12, "KeyB"],
];

export function isStandardPad(pad: PadLike | null | undefined): pad is PadLike {
  return Boolean(pad && pad.connected && pad.mapping === "standard");
}

export function detectPadStyle(id: string): PadStyle {
  const low = id.toLowerCase();
  if (xboxHints.some((h) => low.includes(h))) {
    return "xbox";
  }
  return psHints.some((h) => low.includes(h)) ? "ps" : "xbox";
}

function btnDown(pad: PadLike, index: number): boolean {
  const b = pad.buttons[index];
  return Boolean(b && (b.pressed || b.value > triggerThreshold));
}

export function hasPadActivity(pad: PadLike): boolean {
  return (
    pad.buttons.some((_, i) => btnDown(pad, i)) ||
    pad.axes.slice(0, 4).some((v) => Math.abs(v) > activeStickThreshold)
  );
}

export function pickActivePad(
  pads: readonly (PadLike | null | undefined)[],
  currentIndex: number,
): PadLike | undefined {
  const standard = pads.filter(isStandardPad);
  const current = standard.find((p) => p.index === currentIndex);
  if (current && hasPadActivity(current)) {
    return current;
  }
  return standard.find(hasPadActivity) ?? current ?? standard[0];
}

export function emptyPadIntent(): PadIntent {
  return {
    Left: false,
    Right: false,
    Up: false,
    Down: false,
    Boost: false,
    Jump: false,
    Fire: false,
    Hook: false,
    Dash: false,
    Dig: false,
    Pick: false,
    Reload: false,
    Use: false,
    Select: 0,
  };
}

export function createPadTracker(): PadTracker {
  return {
    prevButtons: [],
    aimDir: undefined,
    squareDownAt: -1,
    squareUsed: false,
  };
}

export function resetPadTracker(tracker: PadTracker) {
  tracker.prevButtons = [];
  tracker.aimDir = undefined;
  tracker.squareDownAt = -1;
  tracker.squareUsed = false;
}

export function eligibleWeaponSlots(
  backup: number,
  bag: readonly number[] | null | undefined,
  isLocked: (weaponId: number) => boolean,
): number[] {
  const slots = [0];
  void backup;
  (bag ?? []).forEach((id, i) => {
    if (!isLocked(id)) {
      slots.push(i + 1);
    }
  });
  return slots;
}

function cycleSlot(slots: readonly number[], cur: number, delta: -1 | 1) {
  if (!slots.length) {
    return 1;
  }
  const base = Math.max(0, slots.indexOf(cur));
  return slots[(base + delta + slots.length) % slots.length] + 1;
}

function updateAim(pad: PadLike, tracker: PadTracker, facing: number) {
  const rx = pad.axes[2] ?? 0;
  const ry = pad.axes[3] ?? 0;
  const mag = Math.hypot(rx, ry);
  if (mag >= stickDeadzone) {
    tracker.aimDir = { X: rx / mag, Y: ry / mag };
  } else if (!tracker.aimDir) {
    tracker.aimDir = { X: facing < 0 ? -1 : 1, Y: 0 };
  }
}

function resolveSquare(
  down: boolean,
  wasDown: boolean,
  tracker: PadTracker,
  interact: boolean,
  now: number,
) {
  if (down && !wasDown) {
    tracker.squareDownAt = now;
    tracker.squareUsed = interact;
    return { use: interact, reload: !interact };
  }
  if (down) {
    return { use: tracker.squareUsed && interact, reload: false };
  }
  if (wasDown) {
    const tap =
      tracker.squareUsed &&
      interact &&
      tracker.squareDownAt >= 0 &&
      now - tracker.squareDownAt < tapReloadMaxMs;
    tracker.squareDownAt = -1;
    tracker.squareUsed = false;
    return { use: false, reload: tap };
  }
  return { use: false, reload: false };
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

export function pollLivePad(
  pad: PadLike,
  tracker: PadTracker,
  info: PadFrameInfo,
  now: number,
): { intent: PadIntent; actions: LiveActions } {
  const prev = tracker.prevButtons;
  const down = (i: number) => btnDown(pad, i);
  const rising = (i: number) => down(i) && !prev[i];
  const lx = pad.axes[0] ?? 0;
  const ly = pad.axes[1] ?? 0;
  updateAim(pad, tracker, info.facing);
  const r1 = down(5);
  const dig = info.real && r1;
  const sq = resolveSquare(
    down(2),
    Boolean(prev[2]),
    tracker,
    info.canExtract || info.hasAction,
    now,
  );
  const intent: PadIntent = {
    Left: lx < -stickDeadzone,
    Right: lx > stickDeadzone,
    Up: ly < -verticalDeadzone,
    Down: ly > verticalDeadzone,
    Boost: Math.abs(lx) > sprintThreshold || down(10),
    Jump: down(0) || down(4),
    Fire: down(7) && !dig,
    Hook: down(6),
    Dash: !info.real && r1,
    Dig: dig,
    Pick: down(1),
    Reload: sq.reload,
    Use: sq.use,
    Select: 0,
  };
  const actions: LiveActions = {
    toggleMap: rising(9) || rising(17),
    toggleMute: rising(8),
    disarmElement: false,
    elementCode: "",
  };
  if (rising(11)) {
    intent.Select = 1;
    actions.disarmElement = true;
  } else if (rising(3)) {
    actions.disarmElement = true;
    if (!info.elementArmed) {
      intent.Select = cycleSlot(info.eligibleSlots, info.slot, 1);
    }
  }
  applyDpad(rising, info, intent, actions);
  tracker.prevButtons = pad.buttons.map((_, i) => down(i));
  return { intent, actions };
}
