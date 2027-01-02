import test from "node:test";
import assert from "node:assert/strict";
import { registerHooks } from "node:module";

registerHooks({
  resolve(specifier, context, next) {
    if (
      specifier.startsWith(".") &&
      !specifier.endsWith(".ts") &&
      !specifier.endsWith(".js")
    ) {
      return next(specifier + ".ts", context);
    }
    return next(specifier, context);
  },
});

const { createTimeline, sample, smoothEye, solidRows } =
  await import("../web/motion.ts");

function makeFrame(ticks, x, y = 45, overrides = {}) {
  const ox = Math.max(0, Math.min(480, Math.floor(x) - 80));
  const oy = Math.max(0, Math.min(360, Math.floor(y) - 45));
  return {
    Seed: 7,
    Hz: 30,
    Ticks: ticks,
    Real: true,
    ID: "me",
    Origin: { X: ox, Y: oy },
    Size: { X: 640, Y: 450 },
    Players: {
      me: { X: x, Y: y, Status: "live", Grounded: true, Facing: 1 },
    },
    Drones: [],
    Chunks: [],
    Gates: [{ ID: 1, X: 200, Y: 45, Angle: 0, HP: 600, MaxHP: 600 }],
    Exit: { ID: 1, X: 200, Y: 45, Angle: 0, HP: 600, MaxHP: 600 },
    Shots: [],
    Rows: [],
    Materials: [],
    ...overrides,
  };
}

test("smoothEye glides continuously while integer snapshot Origin stays constant", () => {
  const f1 = makeFrame(100, 100.1);
  const f2 = makeFrame(99, 100.3);
  const f3 = makeFrame(98, 100.9);
  assert.equal(f1.Origin.X, f2.Origin.X);
  assert.equal(f2.Origin.X, f3.Origin.X);
  const e1 = smoothEye(f1);
  const e2 = smoothEye(f2);
  const e3 = smoothEye(f3);
  assert.ok(e2.X > e1.X + 0.15, "eye should advance sub-tile");
  assert.ok(e3.X > e2.X + 0.5, "eye should keep gliding before Origin steps");
  assert.ok(e3.X >= f3.Origin.X && e3.X <= f3.Origin.X + 4);
});

test("sample interpolates across dropped frames instead of snapping", () => {
  const a = makeFrame(100, 100.0);
  const b = makeFrame(98, 102.0); // 1 dropped tick (gap = 2)
  const mid = sample(a, b, 33.333);
  assert.ok(
    Math.abs(mid.frame.Players.me.X - 101.0) < 0.05,
    "expected midpoint across 2-tick gap, got " + mid.frame.Players.me.X,
  );
});

test("timeline absorbs network jitter and packet bursts monotonically", () => {
  const tl = createTimeline();
  // Arrive with jitter: 0ms, 52ms (late), 58ms (burst), 100ms, 134ms
  const arrivals = [
    [100, 100.0, 0],
    [99, 100.5, 52],
    [98, 101.0, 58],
    [97, 101.5, 100],
    [96, 102.0, 134],
  ];
  let idx = 0;
  let lastX = -1;
  let lastEyeX = -1;
  for (let t = 0; t <= 160; t += 16) {
    while (idx < arrivals.length && arrivals[idx][2] <= t) {
      const [ticks, x, at] = arrivals[idx++];
      tl.push(makeFrame(ticks, x), at);
    }
    const out = tl.at(t);
    assert.ok(out);
    assert.ok(
      out.frame.Players.me.X >= lastX - 1e-6,
      "position regressed under jitter",
    );
    assert.ok(out.eye.X >= lastEyeX - 1e-6, "camera regressed under jitter");
    lastX = out.frame.Players.me.X;
    lastEyeX = out.eye.X;
  }
  assert.ok(lastX > 101.0, "timeline failed to progress");
});

test("solidRows reuses unchanged row strings across snapshots", () => {
  const prev = { Materials: ["..asb..", "##..."], Rows: ["..###..", "##..."] };
  const next = solidRows(["..asb..", "##av."], prev);
  assert.equal(next[0], prev.Rows[0]);
  assert.equal(next[1], "####.");
});

test("solidRows skips regex replacement on pure air/rock rows without prev match", () => {
  const pure = "....####....####....";
  const out = solidRows([pure, "..v.."]);
  assert.equal(out[0], pure);
  assert.equal(out[1], "..#..");
});

test("timeline damps grounded vertical terrain steps without jittering camera Y", () => {
  const tl = createTimeline();
  tl.push(makeFrame(100, 100, 45), 0);
  tl.push(makeFrame(99, 100.5, 45), 33);
  const base = tl.at(33);
  assert.ok(base);
  // Pilot steps up 1 tile while staying grounded.
  tl.push(makeFrame(98, 101.0, 44), 66);
  tl.push(makeFrame(97, 101.5, 44), 99);
  const afterStep = tl.at(105);
  assert.ok(afterStep);
  const rawAfter = smoothEye(afterStep.frame).Y;
  // Camera Y should lag smoothly toward the new step height rather than snapping 100% instantly.
  assert.ok(
    afterStep.eye.Y > rawAfter + 0.15 && afterStep.eye.Y < base.eye.Y,
    `expected smooth camera transition between ${rawAfter} and ${base.eye.Y}, got ${afterStep.eye.Y}`,
  );
  // After settling on flat ground, camera Y converges to rawEye.
  tl.push(makeFrame(96, 102.0, 44), 132);
  tl.push(makeFrame(95, 102.5, 44), 165);
  tl.push(makeFrame(94, 103.0, 44), 198);
  tl.push(makeFrame(93, 103.5, 44), 231);
  tl.push(makeFrame(92, 104.0, 44), 264);
  const settled = tl.at(380);
  assert.ok(settled);
  const rawSettled = smoothEye(settled.frame).Y;
  assert.ok(
    Math.abs(settled.eye.Y - rawSettled) < 0.08,
    `expected camera Y to converge to ${rawSettled}, got ${settled.eye.Y}`,
  );
});
