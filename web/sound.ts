// Short synthesized cues, started by a user gesture and muted with V.
import { breathSeconds } from "./armor";
import type { Frame } from "./scene";
import { ambientScale, onSettingsChange, sfxScale } from "./settings";
import { distanceGain } from "./weather";
type Filter = BiquadFilterType;
type Amb = { gain: GainNode; filter: BiquadFilterNode };
let ctx: AudioContext | undefined;
let noise: AudioBuffer | undefined;
let amb: Amb | undefined;
let live = false;
let muted = false;

function syncAmbient(f?: Frame) {
  if (f) {
    const me = f.Players[f.ID];
    live = me?.Status === "live";
    if (ctx && amb && live) {
      const deep = f.Depth !== undefined && me.Y > f.Depth.CavernLine;
      const hz = deep ? 130 : f.Condition === "blizzard" ? 480 : 320;
      amb.filter.frequency.setTargetAtTime(hz, ctx.currentTime, 0.2);
    }
  }
  if (!ctx || !amb) {
    return;
  }
  const level = muted || document.hidden || !live ? 0 : ambientScale() * 0.045;
  amb.gain.gain.setTargetAtTime(level, ctx.currentTime, 0.12);
}

function initAmbient(audio: AudioContext, buf: AudioBuffer): Amb {
  const src = audio.createBufferSource();
  src.buffer = buf;
  src.loop = true;
  const filter = audio.createBiquadFilter();
  filter.type = "bandpass";
  filter.Q.value = 2.4;
  const gain = audio.createGain();
  gain.gain.value = 0;
  src.connect(filter).connect(gain).connect(audio.destination);
  src.start();
  onSettingsChange(() => syncAmbient());
  document.addEventListener("visibilitychange", () => syncAmbient());
  return { gain, filter };
}

export function enableSound() {
  if (!window.AudioContext) {
    return;
  }
  ctx ??= new AudioContext();
  if (!noise) {
    noise = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
    noise
      .getChannelData(0)
      .forEach((_, i, a) => (a[i] = Math.random() * 2 - 1));
  }
  amb ??= initAmbient(ctx, noise);
  if (ctx.state === "suspended") {
    void ctx.resume();
  }
  syncAmbient();
}

function envelope(t: number, peak: number, attack: number, dur: number) {
  const gain = ctx!.createGain();
  gain.gain.setValueAtTime(0.0001, t);
  gain.gain.exponentialRampToValueAtTime(peak, t + attack);
  gain.gain.exponentialRampToValueAtTime(0.0001, t + dur);
  return gain;
}

function rumble(peak: number, freq: number, dur: number, type: Filter) {
  const level = peak * sfxScale();
  if (!ctx || !noise || muted || document.hidden || level <= 0.0001) {
    return;
  }
  const t = ctx.currentTime;
  const src = ctx.createBufferSource();
  src.buffer = noise;
  const filter = ctx.createBiquadFilter();
  filter.type = type;
  filter.frequency.setValueAtTime(freq, t);
  filter.frequency.exponentialRampToValueAtTime(
    Math.max(45, freq * 0.28),
    t + dur,
  );
  const gain = envelope(t, level, 0.015, dur);
  src.connect(filter).connect(gain).connect(ctx.destination);
  src.start(t);
  src.stop(t + dur);
}

export function toggle() {
  muted = !muted;
  syncAmbient();
  return muted;
}

function tone(start: number, end: number, dur: number, delay = 0, vol = 1) {
  const level = 0.09 * vol * sfxScale();
  if (!ctx || muted || document.hidden || level <= 0.0001) {
    return;
  }
  const t = ctx.currentTime + delay;
  const osc = ctx.createOscillator();
  osc.type = "triangle";
  osc.frequency.setValueAtTime(start, t);
  osc.frequency.exponentialRampToValueAtTime(end, t + dur);
  osc.connect(envelope(t, level, 0.008, dur)).connect(ctx.destination);
  osc.start(t);
  osc.stop(t + dur);
}

export function cues(f: Frame, last?: Frame) {
  syncAmbient(f);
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
  const item =
    me.Fired !== old.Fired && !me.Beam ? f.Tools[me.Gear] : undefined;
  if (item) {
    const base = Math.max(70, 360 - item.Blast * 12);
    tone(base, 42, 0.16 + item.Blast * 0.01);
    if (item.Kind === "chicken") {
      tone(510, 990, 0.12);
      tone(680, 445, 0.13, 0.09);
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
  const startedLift = f.Gates.some(
    (g) =>
      g.Kind === "lift" &&
      (g.Wait ?? 0) > 0 &&
      (last.Gates.find((o) => o.ID === g.ID)?.Wait ?? 0) < 0,
  );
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
  return (f.Chart ?? []).some((area) =>
    (area.Sites ?? []).some(
      (s) =>
        (s.Bit & mask) !== 0 &&
        (s.ID === "mining_camp" || s.ID === "machine_depot") &&
        Math.hypot(me.X - s.X, me.Y - s.Y) <= 28,
    ),
  );
}
function torchExtinguished(f: Frame, last: Frame, me: Player) {
  const cur = f.Torches ?? [];
  return (last.Torches ?? []).some(
    (t) =>
      Math.hypot(me.X - t.X, me.Y - t.Y) <= 45 &&
      !cur.some((c) => c.X === t.X && c.Y === t.Y),
  );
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

const blastTiers = [
  [7, 85, 18, 0.6, 0.24, 190, 0.85],
  [6, 92, 24, 0.45, 0.18, 220, 0.65],
  [4, 130, 36, 0.25, 0.11, 320, 0.35],
] as const;

function blastAudio(f: Frame) {
  const blasts = f.Blasts?.filter((b) => b.Age === 0) ?? [];
  const gain = distanceGain(f, blasts);
  const tier = blastTiers.find(([r]) => blasts.some((b) => b.Radius >= r));
  if (tier) {
    tone(tier[1], tier[2], tier[3], 0, gain);
    rumble(tier[4] * gain, tier[5], tier[6], "lowpass");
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
  } else if (old.Hunter && !me.Hunter && me.HunterCleared) {
    tone(620, 980, 0.16);
  }
  if (me.Dash > old.Dash) {
    tone(560, 89, 0.3);
  }
  if (me.Hold > 0 && me.Hold % 10 === 1) {
    tone(450 + me.Hold * 8, 820, 0.1);
  }
}
