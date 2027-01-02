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

const { createPilotRig, probeGroundY, solveLegIK } =
  await import("../web/pilot_rig.ts");

function makeRows(groundByCol) {
  const rows = Array.from({ length: 24 }, () => ".".repeat(30).split(""));
  for (let x = 0; x < 30; x++) {
    const gy = groundByCol(x);
    if (gy === null) {
      continue;
    }
    for (let y = gy; y < 24; y++) {
      rows[y][x] = "#";
    }
  }
  return rows.map((r) => r.join(""));
}

function makeFrame(pilot, overrides = {}) {
  return {
    Seed: 42,
    Hz: 30,
    Origin: { X: 0, Y: 0 },
    Rows: makeRows(() => 12),
    ID: "me",
    Players: { me: pilot },
    ...overrides,
  };
}

function makePilot(overrides = {}) {
  return {
    X: 10,
    Y: 10.5,
    Facing: 1,
    Grounded: true,
    Anchor: null,
    Length: 0,
    Fall: 0,
    HP: 100,
    Cargo: 0,
    Hold: 0,
    Status: "live",
    Beam: null,
    Evade: 0,
    Fired: 0,
    Gear: 0,
    Suit: 0,
    Armor: [0, 0, 0],
    Plates: [0, 0, 0],
    ...overrides,
  };
}

test("solveLegIK solves reachable targets and handles degenerate distances", () => {
  const hip = { x: 0, y: 0 };
  const target = { x: 2, y: 8 };
  const thigh = 5.4;
  const shin = 5.4;
  const knee = solveLegIK(hip, target, thigh, shin, 1);

  assert.ok(Number.isFinite(knee.x) && Number.isFinite(knee.y));
  assert.ok(
    Math.abs(Math.hypot(knee.x - hip.x, knee.y - hip.y) - thigh) < 0.05,
  );
  assert.ok(
    Math.abs(Math.hypot(knee.x - target.x, knee.y - target.y) - shin) < 0.05,
  );
  assert.ok(knee.x > (hip.x + target.x) / 2, "knee should bend forward (+x)");

  const far = solveLegIK(hip, { x: 0, y: 30 }, thigh, shin, 1);
  assert.ok(Number.isFinite(far.x) && Number.isFinite(far.y));
  assert.ok(Math.hypot(far.x - hip.x, far.y - hip.y) <= thigh + 0.05);

  const zero = solveLegIK(hip, { x: 0, y: 0 }, thigh, shin, 1);
  assert.ok(Number.isFinite(zero.x) && Number.isFinite(zero.y));
});

test("probeGroundY detects flat surfaces, steps, and open pits", () => {
  const rows = makeRows((x) => {
    if (x < 10) {
      return 12;
    }
    if (x < 15) {
      return 11;
    }
    if (x < 20) {
      return 13;
    }
    return null;
  });

  assert.equal(probeGroundY(rows, 0, 0, 5.2, 12), 12);
  assert.equal(probeGroundY(rows, 0, 0, 12.1, 12), 11);
  assert.equal(probeGroundY(rows, 0, 0, 17.4, 12), 13);
  assert.equal(probeGroundY(rows, 0, 0, 24.5, 12), null);
});

test("createPilotRig selects locomotion states accurately", () => {
  const rig = createPilotRig();
  const p = makePilot();
  let t = 1000;

  let pose = rig.update(makeFrame(p), "me", p, t, { X: 20, Y: 10 });
  assert.equal(pose.state, "idle");

  // Walk (~0.6 tiles/tick -> ~18 tiles/s)
  for (let i = 1; i <= 6; i++) {
    t += 16;
    p.X += 0.25;
    pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  }
  assert.equal(pose.state, "walk");

  // Run (~1.6 tiles/tick -> ~48 tiles/s)
  for (let i = 1; i <= 6; i++) {
    t += 16;
    p.X += 0.85;
    pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  }
  assert.equal(pose.state, "run");

  // Jump (upward airborne)
  p.Grounded = false;
  for (let i = 1; i <= 3; i++) {
    t += 16;
    p.Y -= 0.7;
    pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  }
  assert.equal(pose.state, "jump");

  // Fall (downward airborne)
  for (let i = 1; i <= 5; i++) {
    t += 16;
    p.Y += 0.9;
    pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  }
  assert.equal(pose.state, "fall");

  // Grapple
  p.Anchor = { X: p.X + 6, Y: p.Y - 8 };
  t += 16;
  pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  assert.equal(pose.state, "grapple");
  p.Anchor = null;

  // Dash
  p.Evade = 4;
  t += 16;
  p.X += 1.2;
  pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  assert.equal(pose.state, "dash");
  assert.ok(pose.ghosts.length >= 1, "dash should record at least one ghost");
  p.Evade = 0;

  // Extract
  p.Grounded = true;
  p.Hold = 20;
  t += 16;
  pose = rig.update(makeFrame(p), "me", p, t, { X: p.X + 8, Y: p.Y });
  assert.equal(pose.state, "extract");

  // Real mode uses scaled walk/run thresholds (walk ~16.2 tiles/s, sprint ~24.3 tiles/s)
  const realRig = createPilotRig();
  const rp = makePilot();
  let rt = 1000;
  realRig.update(makeFrame(rp, { Real: true }), "me", rp, rt, null);
  for (let i = 0; i < 8; i++) {
    rt += 16;
    rp.X += 0.26; // ~16.2 tiles/s (Real walk)
    pose = realRig.update(makeFrame(rp, { Real: true }), "me", rp, rt, null);
  }
  assert.equal(pose.state, "walk");
  for (let i = 0; i < 8; i++) {
    rt += 16;
    rp.X += 0.4; // ~25 tiles/s (Real sprint)
    pose = realRig.update(makeFrame(rp, { Real: true }), "me", rp, rt, null);
  }
  assert.equal(pose.state, "run");
});

test("grounded terrain step damps pelvis visually instead of popping in one frame", () => {
  const rig = createPilotRig();
  const p = makePilot({ Y: 10.5, Grounded: true });
  let t = 1000;
  rig.update(makeFrame(p, { Real: true }), "me", p, t, null);
  p.X += 0.5;
  p.Y = 9.5; // 1-tile step up while grounded
  t += 16;
  const stepped = rig.update(makeFrame(p, { Real: true }), "me", p, t, null);
  assert.ok(
    stepped.pelvisY > 2,
    `expected positive pelvis damping after 1-tile step up, got ${stepped.pelvisY}`,
  );
  let settled = stepped;
  for (let i = 0; i < 20; i++) {
    t += 16;
    settled = rig.update(makeFrame(p, { Real: true }), "me", p, t, null);
  }
  assert.ok(
    Math.abs(settled.pelvisY) < Math.abs(stepped.pelvisY) * 0.35,
    "step offset should decay smoothly",
  );
});

test("touchdown triggers landing compression that recovers over time", () => {
  const rig = createPilotRig();
  const p = makePilot({ Grounded: false, Y: 6 });
  let t = 1000;

  for (let i = 0; i < 6; i++) {
    t += 16;
    p.Y += 0.75;
    rig.update(makeFrame(p), "me", p, t, { X: p.X + 6, Y: p.Y });
  }

  p.Grounded = true;
  p.Y = 10.5;
  t += 16;
  const landed = rig.update(makeFrame(p), "me", p, t, { X: p.X + 6, Y: p.Y });
  t += 16;
  const peak = rig.update(makeFrame(p), "me", p, t, { X: p.X + 6, Y: p.Y });
  assert.ok(
    peak.pelvisY > 0.6 || landed.pelvisY > 0.6,
    "landing should compress pelvis downward",
  );

  let settled = peak;
  for (let i = 0; i < 40; i++) {
    t += 16;
    settled = rig.update(makeFrame(p), "me", p, t, { X: p.X + 6, Y: p.Y });
  }
  assert.ok(
    Math.abs(settled.pelvisY) < Math.max(landed.pelvisY, peak.pelvisY),
    "compression should decay",
  );
});

test("teleport, seed reset, extreme dt, and remote aim stay clean and finite", () => {
  const rig = createPilotRig();
  const p = makePilot({ Evade: 3 });
  let pose = rig.update(makeFrame(p), "me", p, 1000, null);
  assert.ok(Number.isFinite(pose.aimAngle));

  // Duplicate timestamp (dt = 0) and huge pause (dt = 5000)
  pose = rig.update(makeFrame(p), "me", p, 1000, null);
  assert.ok(
    Number.isFinite(pose.pelvisY) && Number.isFinite(pose.frontLeg.knee.x),
  );
  pose = rig.update(makeFrame(p), "me", p, 6000, null);
  assert.ok(Number.isFinite(pose.pelvisY) && Number.isFinite(pose.scarf[2].x));

  // Teleport > 8 tiles resets scarf and clears ghosts
  p.X = 50;
  p.Y = 10.5;
  p.Evade = 0;
  pose = rig.update(makeFrame(p), "me", p, 6016, null);
  assert.equal(pose.ghosts.length, 0);
  const dx = Math.hypot(pose.scarf[2].x - p.X * 6, pose.scarf[2].y - p.Y * 6);
  assert.ok(dx < 20, "scarf should snap near pilot after teleport");

  // Remote pilot with active Beam aims toward beam
  p.Beam = { X: p.X + 5, Y: p.Y - 5 };
  pose = rig.update(makeFrame(p), "me", p, 6032, null);
  assert.ok(pose.aimAngle < -0.3, "aimAngle should angle upward toward beam");
});

const { createEnemyRig } = await import("../web/enemy_rig.ts");
test("enemy soles meet the floor in either orientation and release in flight", () => {
  const frame = makeFrame({}, { Rows: makeRows(() => 14) });
  for (const [Kind, Scale, sole] of [
    ["walker", 1.05, 10.6],
    ["sniper", 1, 10.9],
    ["colossus", 1.85, 14.9],
    ["leaper", 0.95, 9.6],
  ]) {
    for (const Facing of [-1, 1]) {
      const bot = {
        ID: 5,
        X: 12,
        Y: 14 - (sole * Scale) / 6,
        Kind,
        Scale,
        Facing,
        Grounded: true,
      };
      const rig = createEnemyRig();
      const pose = rig.update(frame, bot, 0);
      assert.ok(pose.frontLeg.foot.x - pose.backLeg.foot.x > 5);
      for (const leg of [pose.frontLeg, pose.backLeg]) {
        assert.ok(leg.planted);
        assert.ok(
          Math.abs(bot.Y + ((leg.foot.y + 1.4) * Scale) / 6 - 14) < 1e-6,
        );
      }
      bot.Grounded = false;
      assert.equal(rig.update(frame, bot, 33).frontLeg.planted, false);
    }
  }
});
test("a toe reaching a higher tile lifts the boot", () => {
  const frame = makeFrame({}, { Rows: makeRows((x) => (x >= 13 ? 13 : 14)) });
  const bot = {
    ID: 1,
    X: 12.05,
    Y: 14 - (10.6 * 1.05) / 6,
    Kind: "walker",
    Scale: 1.05,
    Facing: 1,
    Grounded: true,
  };
  const pose = createEnemyRig().update(frame, bot, 0);
  assert.ok(
    Math.abs(pose.backLeg.foot.y - pose.frontLeg.foot.y - 6 / 1.05) < 1e-6,
  );
});
