// Interpolate adjacent server samples without predicting through collisions.
import type { Frame, Point } from "./scene";
function mix(a: Point, b: Point, t: number) {
  return { X: a.X + (b.X - a.X) * t, Y: a.Y + (b.Y - a.Y) * t };
}
function canInterpolate(a: Frame | undefined, b: Frame, t: number): a is Frame {
  if (!a || t === 1 || a.Seed !== b.Seed || a.Ticks !== b.Ticks + 1) {
    return false;
  }
  const prevMe = a.Players[b.ID];
  const currMe = b.Players[b.ID];
  const active = currMe?.Status === "live" || currMe?.Status === "spectating";
  if (!active || prevMe?.Status !== currMe?.Status) {
    return false;
  }
  if (prevMe?.WatchID !== currMe?.WatchID) {
    return false;
  }
  return Math.hypot(a.Origin.X - b.Origin.X, a.Origin.Y - b.Origin.Y) <= 12;
}
export function sample(a: Frame | undefined, b: Frame, elapsedMs: number) {
  const t = Math.min(1, Math.max(0, (elapsedMs * b.Hz) / 1000));
  if (!canInterpolate(a, b, t)) {
    return { frame: b, eye: b.Origin };
  }
  const players = { ...b.Players };
  for (const [id, p] of Object.entries(players)) {
    const old = a.Players[id];
    if (old?.Status === "live") {
      players[id] = { ...p, ...mix(old, p, t) };
    }
  }
  const prevDrones = new Map(a.Drones.map((d) => [d.ID, d]));
  const drones = b.Drones.map((bot) => {
    const old = prevDrones.get(bot.ID);
    if (!old || Math.hypot(old.X - bot.X, old.Y - bot.Y) > 4) {
      return bot;
    }
    const a0 = old.Angle ?? 0;
    const a1 = bot.Angle ?? 0;
    const diff = ((a1 - a0 + Math.PI * 3) % (Math.PI * 2)) - Math.PI;
    return { ...bot, ...mix(old, bot, t), Angle: a0 + diff * t };
  });
  const chunks = fragments(a, b, t);
  const gates = interpolateGates(a, b, t);
  const exit = gates.find((g) => g.ID === b.Exit.ID) ?? b.Exit;
  const past = new Map(a.Shots?.map((s) => [s.ID, s]));
  const shots =
    b.Shots?.map((s) => {
      const old = past.get(s.ID);
      return old ? { ...s, ...mix(old, s, t) } : s;
    }) ?? null;
  return {
    frame: {
      ...b,
      Players: players,
      Drones: drones,
      Chunks: chunks,
      Gates: gates,
      Exit: exit,
      Shots: shots,
    },
    eye: mix(a.Origin, b.Origin, t),
  };
}
function interpolateGates(a: Frame, b: Frame, t: number) {
  const prior = new Map(a.Gates.map((g) => [g.ID, g]));
  return b.Gates.map((g) => {
    const before = prior.get(g.ID);
    if (!before) {
      return g;
    }
    return {
      ...g,
      ...mix(before, g, t),
      Angle: before.Angle + (g.Angle - before.Angle) * t,
    };
  });
}
function fragments(a: Frame, b: Frame, t: number) {
  const prior = new Map(a.Chunks?.map((v) => [v.ID, v]));
  return (
    b.Chunks?.map((v) => {
      const before = prior.get(v.ID);
      return before ? { ...v, ...mix(before, v, t) } : v;
    }) ?? null
  );
}
