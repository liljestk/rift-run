import { camTilesH, camTilesW } from "./art";
import { isTextInput } from "./gamepad_dom";
import type { PadIntent } from "./gamepad_map";
import type { Point } from "./scene";

export function isTouchAssist(): boolean {
  return (
    typeof document !== "undefined" &&
    document.body.classList.contains("touch") &&
    !document.body.classList.contains("gamepad")
  );
}

const padBoolFields = [
  "Pick",
  "Reload",
  "Left",
  "Right",
  "Up",
  "Down",
  "Hook",
  "Jump",
  "Use",
  "Boost",
  "UseGadget",
] as const;

const signalKeys: readonly [string, number][] = [
  ["KeyH", 1],
  ["KeyJ", 2],
  ["KeyK", 3],
  ["KeyL", 4],
];

function keyboardSignal(keys: ReadonlySet<string>): number {
  for (const [code, kind] of signalKeys) {
    if (keys.has(code)) {
      return kind;
    }
  }
  return 0;
}

function beltSlot(keys: ReadonlySet<string>): number {
  if (keys.has("Digit5")) {
    return 1;
  }
  if (keys.has("Digit6")) {
    return 2;
  }
  if (keys.has("Digit7")) {
    return 3;
  }
  return 0;
}

function selectSlot(keys: ReadonlySet<string>, skipBelt: boolean): number {
  for (let i = 0; i < 9; i++) {
    if (skipBelt && i >= 5 && i <= 7) {
      continue;
    }
    if (keys.has("Digit" + i)) {
      return i + 1;
    }
  }
  return 0;
}

type MoveOut = {
  Dash: boolean;
  Dig: true | undefined;
  Assist: boolean;
  Pick: boolean;
  Reload: boolean;
  Select: number;
  Left: boolean;
  Right: boolean;
  Up: boolean;
  Down: boolean;
  Fire: boolean;
  Hook: boolean;
  Jump: boolean;
  Climb: boolean;
  Use: boolean;
  Boost: boolean;
  UseGadget: boolean;
  Signal: number;
  BeltSlot?: number;
  HeadlampScan?: boolean;
  Truce?: boolean;
};

function mergePad(out: MoveOut, real: boolean, pad?: PadIntent) {
  if (!pad) {
    return out;
  }
  if (!real && pad.Dash) {
    out.Dash = true;
  }
  if (real && pad.Dig) {
    out.Dig = true;
    out.Fire = false;
  } else if (pad.Fire && !out.Dig) {
    out.Fire = true;
  }
  if (!out.Select && pad.Select) {
    out.Select = pad.Select;
  }
  if (!out.Signal && pad.Signal) {
    out.Signal = pad.Signal;
  }
  for (const field of padBoolFields) {
    if (pad[field]) {
      out[field] = true;
    }
  }
  return out;
}

function modeExtras(
  keys: ReadonlySet<string>,
  real: boolean,
  packMode: boolean,
): Partial<MoveOut> {
  return {
    ...(packMode ? { BeltSlot: beltSlot(keys) || undefined } : {}),
    ...(packMode && keys.has("KeyN") ? { HeadlampScan: true } : {}),
    ...(real && keys.has("KeyT") ? { Truce: true } : {}),
  };
}

// Q, the touch tool selector, and gamepad R1 share the authoritative Real dig intent.
export function moveState(
  keys: ReadonlySet<string>,
  real: boolean,
  firing: boolean,
  hooking: boolean,
  pad?: PadIntent,
  hasPack?: boolean,
): MoveOut {
  const packMode = Boolean(real && hasPack);
  const dig = real && (keys.has("KeyQ") || (keys.has("Dig") && firing));
  const out: MoveOut = {
    Dash: !real && keys.has("KeyQ"),
    Dig: dig || undefined,
    Assist: isTouchAssist(),
    Pick: keys.has("KeyF"),
    Reload: keys.has("KeyR"),
    Select: selectSlot(keys, packMode),
    Left: keys.has("KeyA"),
    Right: keys.has("KeyD"),
    Up: keys.has("KeyW"),
    Down: keys.has("KeyS"),
    Fire: firing && !dig,
    Hook: hooking,
    Jump: keys.has("Space") || keys.has("Flick"),
    Climb: keys.has("Climb"),
    Use: keys.has("KeyE"),
    Boost: keys.has("ShiftLeft") || keys.has("ShiftRight"),
    UseGadget: keys.has("KeyG"),
    Signal: keyboardSignal(keys),
    ...modeExtras(keys, real, packMode),
  };
  return mergePad(out, real, pad);
}

// Convert pointer client coordinates to camera-tile space, ignoring collapsed layouts.
export function aimFromEvent(
  canvas: HTMLCanvasElement,
  e: MouseEvent,
  aim: Point,
) {
  const box = canvas.getBoundingClientRect();
  if (box.width <= 0 || box.height <= 0) {
    return;
  }
  aim.X = ((e.clientX - box.left) * camTilesW) / box.width;
  aim.Y = ((e.clientY - box.top) * camTilesH) / box.height;
}

export function wireDesktopInput(opts: {
  canvas: HTMLCanvasElement;
  keys: Set<string>;
  aim: Point;
  onKeyDown: (code: string) => boolean;
  setButtons: (fire: boolean, hook: boolean) => void;
  onMove: () => void;
  onSend: () => void;
  onBlur: () => void;
}) {
  window.onkeydown = (e) => {
    if (isTextInput(document.activeElement) || e.repeat) {
      return;
    }
    if (opts.onKeyDown(e.code)) {
      return;
    }
    opts.keys.add(e.code);
    opts.onSend();
  };
  window.onkeyup = (e) => {
    opts.keys.delete(e.code);
    opts.onSend();
  };
  window.onblur = () => {
    opts.onBlur();
    opts.onSend();
  };
  opts.canvas.onpointermove = (e) => {
    if (e.pointerType !== "touch") {
      aimFromEvent(opts.canvas, e, opts.aim);
      opts.onMove();
    }
  };
  opts.canvas.oncontextmenu = (e) => e.preventDefault();
  opts.canvas.onmousedown = (e) => {
    aimFromEvent(opts.canvas, e, opts.aim);
    opts.setButtons(Boolean(e.buttons & 1), Boolean(e.buttons & 2));
    opts.onSend();
  };
  window.onmouseup = (e) => {
    opts.setButtons(Boolean(e.buttons & 1), Boolean(e.buttons & 2));
    opts.onSend();
  };
}
