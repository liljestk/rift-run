// Vertical camera damping for grounded 1-2 tile steps on uneven cave terrain.
import { camTilesH } from "./art";
import { clamp, viewTilesH } from "./constants";
import type { Frame, Point } from "./scene";

const STEP_CAM_MAX = 2.5;
const STEP_CAM_DECAY = 12;
const AIR_CAM_DECAY = 18;

export type CamStepState = {
  offset: number;
  lastY: number;
  lastGrounded: boolean;
  lastWatch: string;
  lastSeed: number;
};

export function createCamStep(): CamStepState {
  return {
    offset: 0,
    lastY: Number.NaN,
    lastGrounded: false,
    lastWatch: "",
    lastSeed: -1,
  };
}

export function resetCamStep(cam: CamStepState, seed = -1) {
  cam.offset = 0;
  cam.lastY = Number.NaN;
  cam.lastGrounded = false;
  cam.lastWatch = "";
  cam.lastSeed = seed;
}

function resolveFocus(f: Frame) {
  const me = f.Players[f.ID];
  if (!me || (me.Status !== "live" && me.Status !== "spectating")) {
    return undefined;
  }
  const watch = me.Status === "spectating" ? (me.WatchID ?? "") : "";
  const focus = watch && f.Players[watch] ? f.Players[watch] : me;
  return { focus, watch };
}

export function dampGroundedEye(
  cam: CamStepState,
  f: Frame,
  eye: Point,
  dtSec: number,
): Point {
  const target = resolveFocus(f);
  if (!target) {
    resetCamStep(cam, f.Seed);
    return eye;
  }
  const { focus, watch } = target;
  const reset =
    Number.isNaN(cam.lastY) ||
    cam.lastSeed !== f.Seed ||
    cam.lastWatch !== watch;
  const dy = reset ? 0 : focus.Y - cam.lastY;
  if (reset || Math.abs(dy) > 3) {
    cam.offset = 0;
  } else if (cam.lastGrounded && focus.Grounded && Math.abs(dy) <= 2.2) {
    cam.offset = clamp(cam.offset - dy, -STEP_CAM_MAX, STEP_CAM_MAX);
  }
  const rate = focus.Grounded ? STEP_CAM_DECAY : AIR_CAM_DECAY;
  cam.offset *= Math.exp(-dtSec * rate);
  if (Math.abs(cam.offset) < 0.001) {
    cam.offset = 0;
  }
  cam.lastY = focus.Y;
  cam.lastGrounded = focus.Grounded;
  cam.lastWatch = watch;
  cam.lastSeed = f.Seed;
  const maxY = Math.max(0, f.Size.Y - camTilesH);
  const y = clamp(eye.Y + cam.offset, 0, maxY);
  return {
    X: eye.X,
    Y: clamp(y, f.Origin.Y, f.Origin.Y + viewTilesH - camTilesH),
  };
}
