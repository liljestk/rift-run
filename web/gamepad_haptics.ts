// Throttled dual-rumble haptic feedback via W3C Gamepad vibrationActuator.
import type { Frame } from "./scene";

type VibratingPad = Gamepad & {
  vibrationActuator?: {
    playEffect?: (
      type: string,
      p: { duration: number; strongMagnitude: number; weakMagnitude: number },
    ) => Promise<unknown>;
  };
};

export type HapticsState = {
  disabled: boolean;
  lastFireAt: number;
};

export function createHaptics(): HapticsState {
  return { disabled: false, lastFireAt: -100 };
}

function pulse(
  st: HapticsState,
  pad: Gamepad | null | undefined,
  duration: number,
  weak: number,
  strong: number,
) {
  if (st.disabled || document.hidden || !document.hasFocus()) {
    return;
  }
  const actuator = (pad as VibratingPad | null | undefined)?.vibrationActuator;
  if (!actuator?.playEffect) {
    return;
  }
  void actuator
    .playEffect("dual-rumble", {
      duration,
      strongMagnitude: strong,
      weakMagnitude: weak,
    })
    .catch((err: unknown) => {
      st.disabled = true;
      console.debug("Gamepad rumble unavailable", err);
    });
}

function liveRumble(
  st: HapticsState,
  pad: Gamepad | null | undefined,
  firing: boolean,
  f: Frame,
  prior: Frame,
) {
  const me = f.Players[f.ID];
  const prev = prior.Players[prior.ID];
  if (me.HP < prev.HP || (me.Fall > 0 && prev.Fall === 0)) {
    pulse(st, pad, 140, 0.55, 0.45);
    return;
  }
  if ((f.CompletedSites ?? 0) > (prior.CompletedSites ?? 0)) {
    pulse(st, pad, 110, 0.3, 0.1);
    return;
  }
  const fired = me.Fired > prev.Fired || Boolean(me.Beam);
  if (firing && fired && performance.now() - st.lastFireAt >= 90) {
    st.lastFireAt = performance.now();
    pulse(st, pad, 55, 0.2, 0.12);
  }
}

export function observePadRumble(
  st: HapticsState,
  pad: Gamepad | null | undefined,
  firing: boolean,
  f: Frame,
  prior?: Frame,
) {
  if (!prior) {
    return;
  }
  const me = f.Players[f.ID];
  const prev = prior.Players[prior.ID];
  if (!me || !prev) {
    return;
  }
  if (me.Status === "banked" && prev.Status === "live") {
    pulse(st, pad, 110, 0.3, 0.1);
    return;
  }
  if (me.Status !== "live" || prev.Status !== "live" || f.Seed !== prior.Seed) {
    return;
  }
  liveRumble(st, pad, firing, f, prior);
}
