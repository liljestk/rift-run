// Short synthesized cues, started by a user gesture and muted with V.
import { breathSeconds } from "./armor";
import type { Frame } from "./scene";
import { distanceGain } from "./weather";
let ctx: AudioContext | undefined;
let noise: AudioBuffer | undefined;
let muted = false;

export function enableSound() {
  if (!window.AudioContext) {
    return;
  }
  ctx ??= new AudioContext();
  if (!noise) {
    noise = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
    const data = noise.getChannelData(0);
    for (let i = 0; i < data.length; i++) {
      data[i] = Math.random() * 2 - 1;
    }
  }
  if (ctx.state === "suspended") {
    void ctx.resume();
  }
}

function rumble(
  peak: number,
  freq: number,
  duration: number,
  filterType: BiquadFilterType,
) {
  if (!ctx || !noise || muted || document.hidden) {
    return;
  }
  const t = ctx.currentTime;
  const src = ctx.createBufferSource();
  src.buffer = noise;
  const filter = ctx.createBiquadFilter();
  filter.type = filterType;
  filter.frequency.setValueAtTime(freq, t);
  filter.frequency.exponentialRampToValueAtTime(
    Math.max(45, freq * 0.28),
    t + duration,
  );
  const gain = ctx.createGain();
  gain.gain.setValueAtTime(0.0001, t);
  gain.gain.exponentialRampToValueAtTime(peak, t + 0.015);
  gain.gain.exponentialRampToValueAtTime(0.0001, t + duration);
  src.connect(filter).connect(gain).connect(ctx.destination);
  src.start(t);
  src.stop(t + duration);
}

export function toggle() {
  muted = !muted;
  return muted;
}

function tone(
  start: number,
  end: number,
  duration: number,
  delay = 0,
  volume = 1,
) {
  if (!ctx || muted || document.hidden) {
    return;
  }
  const t = ctx.currentTime + delay;
  const osc = ctx.createOscillator();
  const gain = ctx.createGain();
  osc.type = "triangle";
  osc.frequency.setValueAtTime(start, t);
  osc.frequency.exponentialRampToValueAtTime(end, t + duration);
  gain.gain.setValueAtTime(0.0001, t);
  gain.gain.exponentialRampToValueAtTime(0.09 * volume, t + 0.008);
  gain.gain.exponentialRampToValueAtTime(0.0001, t + duration);
  osc.connect(gain).connect(ctx.destination);
  osc.start(t);
  osc.stop(t + duration);
}

export function cues(f: Frame, last?: Frame) {
  const me = f.Players[f.ID];
  const old = last?.Players[f.ID];
  if (me.Status === "live") {
    weatherCue(f, last);
  }
  if (!old) {
    return;
  }
  if (me.Status !== old.Status) {
    if (me.Status === "banked") {
      tone(440, 660, 0.25);
      tone(660, 990, 0.45, 0.16);
    } else if (me.Status === "lost") {
      tone(220, 46, 0.6);
    } else {
      tone(160, 450, 0.35);
    }
    return;
  }
  if (me.Status !== "live") {
    return;
  }
  play(me, old);
  fieldCues(f, last);
  if (me.Finds > old.Finds) {
    tone(660, 740, 0.2, 0.08);
    tone(990, 1320, 0.31, 0.16);
  }
  if (me.Fired !== old.Fired && !me.Beam) {
    const item = f.Tools[me.Gear];
    if (item) {
      const base = Math.max(70, 360 - item.Blast * 12);
      tone(base, 42, 0.16 + item.Blast * 0.01);
      if (item.Kind === "chicken") {
        tone(510, 990, 0.12);
        tone(680, 445, 0.13, 0.09);
      }
    }
  }
  destructionAudio(f, last);
}
function fieldCues(f: Frame, last?: Frame) {
  const me = f.Players[f.ID],
    prev = last?.Players[f.ID];
  if (!prev) {
    return;
  }
  if (me.Case && !prev.Case) {
    tone(524, 784, 0.2);
    tone(784, 1048, 0.25, 0.12);
  }
  if (me.Cores > prev.Cores) {
    tone(988, 440, 0.25);
    tone(880, 440, 0.3, 0.15);
  }
  if (last?.Case?.Opens && f.Case?.Opens === 0) {
    tone(440, 880, 0.4);
  }
  heatAudio(me, prev, f.Hz);
  tacticalAudio(f, last, me);
}
function tacticalAudio(f: Frame, last: Frame | undefined, me: Player) {
  if (!last || f.Seed !== last.Seed) {
    return;
  }
  const startedLift = f.Gates.some((g) => {
    if (g.Kind !== "lift" || (g.Wait ?? 0) <= 0) {
      return false;
    }
    const old = last.Gates.find((o) => o.ID === g.ID);
    return old !== undefined && (old.Wait ?? 0) < 0;
  });
  if (startedLift) {
    tone(190, 145, 0.32);
  }
  const newlyDone = (f.CompletedSites ?? 0) & ~(last.CompletedSites ?? 0);
  if (newlyDone && resuppliedNear(f, me, newlyDone)) {
    tone(520, 780, 0.14);
    tone(780, 1040, 0.18, 0.1);
  }
  if (torchExtinguished(f, last, me)) {
    rumble(0.08, 900, 0.14, "highpass");
  }
}
function resuppliedNear(f: Frame, me: Player, mask: number) {
  for (const area of f.Chart ?? []) {
    for (const s of area.Sites) {
      if (
        (s.Bit & mask) !== 0 &&
        (s.ID === "mining_camp" || s.ID === "machine_depot") &&
        Math.hypot(me.X - s.X, me.Y - s.Y) <= 28
      ) {
        return true;
      }
    }
  }
  return false;
}
function torchExtinguished(f: Frame, last: Frame, me: Player) {
  const cur = f.Torches ?? [];
  for (const t of last.Torches ?? []) {
    if (Math.hypot(me.X - t.X, me.Y - t.Y) > 45) {
      continue;
    }
    if (!cur.some((c) => c.X === t.X && c.Y === t.Y)) {
      return true;
    }
  }
  return false;
}
function heatAudio(me: Player, prev: Player, hz: number) {
  if (me.Burn && !prev.Burn) {
    rumble(0.16, 520, 0.35, "bandpass");
  }
  const warnTick = Math.max(1, (breathSeconds(me) - 3) * hz);
  if ((me.AirUsed ?? 0) >= warnTick && (prev.AirUsed ?? 0) < warnTick) {
    tone(300, 120, 0.35);
  }
  if (me.ElementWait && !prev.ElementWait) {
    rumble(0.08, 1200, 0.2, "bandpass");
  }
}
function weatherCue(f: Frame, last?: Frame) {
  const current = f.Tremor ?? 0;
  const prior = last?.Tremor ?? 0;
  if (current < 0 && prior >= 0) {
    rumble(0.24, 160, 1, "lowpass");
  }
  if (current > 0 && Math.ceil(current / f.Hz) !== Math.ceil(prior / f.Hz)) {
    tone(480, 270, 0.17);
  }
}

function blastAudio(f: Frame) {
  const blasts = f.Blasts?.filter((b) => b.Age === 0) ?? [];
  const gain = distanceGain(f, blasts);
  if (blasts.some((b) => b.Radius >= 7)) {
    tone(85, 18, 0.6, 0, gain);
    rumble(0.24 * gain, 190, 0.85, "lowpass");
  } else if (blasts.some((b) => b.Radius >= 6)) {
    tone(92, 24, 0.45, 0, gain);
    rumble(0.18 * gain, 220, 0.65, "lowpass");
  } else if (blasts.some((b) => b.Radius >= 4)) {
    tone(130, 36, 0.25, 0, gain);
    rumble(0.11 * gain, 320, 0.35, "lowpass");
  }
}
function destructionAudio(f: Frame, last?: Frame) {
  blastAudio(f);
  if ((f.Chunks?.length ?? 0) > (last?.Chunks?.length ?? 0) + 1) {
    rumble(0.075 * distanceGain(f, f.Chunks ?? []), 580, 0.28, "bandpass");
  }
  const freshGore = f.Gore?.filter((g) => g.Age === 0) ?? [];
  const gain = distanceGain(f, freshGore);
  if (freshGore.some((g) => g.Fatal)) {
    tone(140, 28, 0.34, 0, gain);
    rumble(0.18 * gain, 380, 0.28, "bandpass");
    rumble(0.12 * gain, 1250, 0.18, "highpass");
  } else if (freshGore.length > 0) {
    tone(185, 62, 0.09, 0, gain);
    rumble(0.09 * gain, 760, 0.14, "bandpass");
  }
}
type Player = Frame["Players"][string];
function play(me: Player, old: Player) {
  if (me.Beam) {
    tone(285 + (me.Gear % 4) * 77, 58, 0.12);
  }
  if (me.Anchor && !old.Anchor) {
    tone(800, 200, 0.09);
  }
  if (me.Cargo > old.Cargo) {
    tone(710, 1380, 0.23);
  }
  if (me.HP < old.HP) {
    tone(130, 38, 0.22);
  }
  if (me.Kills > old.Kills) {
    tone(1000, 460, 0.27);
  }
  if (me.Hunter && !old.Hunter) {
    tone(260, 780, 0.42);
  }
  if (me.Dash > old.Dash) {
    tone(560, 89, 0.3);
  }
  if (me.Hold > 0 && me.Hold % 10 === 1) {
    tone(450 + me.Hold * 8, 820, 0.1);
  }
}
