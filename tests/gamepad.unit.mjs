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

const {
  createPadTracker,
  detectPadStyle,
  eligibleWeaponSlots,
  emptyPadIntent,
  hasPadActivity,
  isStandardPad,
  pickActivePad,
  pickSpatialTarget,
  pollLivePad,
  resetPadTracker,
  reticlePoint,
  seedPadButtons,
  stepSelectIndex,
} = await import("../web/gamepad_map.ts");
const { createHaptics, observePadRumble } =
  await import("../web/gamepad_haptics.ts");

const { padGlyphs, padLiveVisual, setPadLiveVisual } =
  await import("../web/gamepad_hud.ts");
const { isTouchAssist, moveState } = await import("../web/field_input.ts");

function makePad(overrides = {}) {
  const buttons = Array.from({ length: 18 }, () => ({
    pressed: false,
    value: 0,
  }));
  for (const [idx, val] of Object.entries(overrides.pressed ?? {})) {
    const v = typeof val === "number" ? val : val ? 1 : 0;
    buttons[Number(idx)] = { pressed: v > 0.25, value: v };
  }
  return {
    index: overrides.index ?? 0,
    id:
      overrides.id ??
      "DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)",
    connected: overrides.connected ?? true,
    mapping: overrides.mapping ?? "standard",
    axes: overrides.axes ?? [0, 0, 0, 0],
    buttons,
  };
}

function makeInfo(overrides = {}) {
  return {
    real: false,
    canExtract: false,
    hasAction: false,
    facing: 1,
    slot: 0,
    eligibleSlots: [0, 1, 2],
    elementArmed: false,
    ...overrides,
  };
}

test("detectPadStyle recognizes PlayStation and Xbox/generic controllers", () => {
  assert.equal(
    detectPadStyle(
      "DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)",
    ),
    "ps",
  );
  assert.equal(
    detectPadStyle("Sony Interactive Entertainment Wireless Controller"),
    "ps",
  );
  assert.equal(detectPadStyle("PS4 DualShock"), "ps");
  assert.equal(detectPadStyle("054c:0ce6"), "ps");
  assert.equal(
    detectPadStyle("Xbox Wireless Controller (STANDARD GAMEPAD Vendor: 045e)"),
    "xbox",
  );
  assert.equal(detectPadStyle("8BitDo Ultimate"), "xbox");
});

test("isStandardPad and pickActivePad ignore non-standard peripherals with resting -1 axes", () => {
  const flightStick = makePad({
    index: 0,
    id: "Virtual Joystick",
    mapping: "",
    axes: [-1, -1, 0, 0],
  });
  const dualSense = makePad({ index: 1 });
  assert.equal(isStandardPad(flightStick), false);
  assert.equal(isStandardPad(dualSense), true);
  assert.equal(hasPadActivity(dualSense), false);
  assert.equal(pickActivePad([flightStick, dualSense], -1)?.index, 1);

  const pad0Idle = makePad({ index: 0 });
  const pad1Active = makePad({ index: 1, pressed: { 0: 1 } });
  assert.equal(pickActivePad([pad0Idle, pad1Active], 0)?.index, 1);

  const pad0Active = makePad({ index: 0, pressed: { 4: 1 } });
  assert.equal(pickActivePad([pad0Active, pad1Active], 0)?.index, 0);
});

test("pollLivePad maps left stick deadzones, sprint, vertical climb, and persistent right-stick aim", () => {
  const tracker = createPadTracker();
  const r0 = pollLivePad(
    makePad({ axes: [-0.18, 0, 0, 0] }),
    tracker,
    makeInfo({ facing: -1 }),
    10,
  );
  assert.equal(r0.intent.Left, false);
  assert.equal(r0.intent.Right, false);
  assert.deepEqual(tracker.aimDir, { X: -1, Y: 0 });

  const r1 = pollLivePad(
    makePad({ axes: [0.45, -0.5, 0.6, -0.8] }),
    tracker,
    makeInfo(),
    20,
  );
  assert.equal(r1.intent.Right, true);
  assert.equal(r1.intent.Boost, false);
  assert.equal(r1.intent.Up, true);
  assert.ok(Math.abs(tracker.aimDir.X - 0.6) < 1e-6);
  assert.ok(Math.abs(tracker.aimDir.Y + 0.8) < 1e-6);

  const r2 = pollLivePad(
    makePad({ axes: [0.8, 0, 0, 0] }),
    tracker,
    makeInfo(),
    30,
  );
  assert.equal(r2.intent.Boost, true);
  assert.ok(Math.abs(tracker.aimDir.X - 0.6) < 1e-6);
  assert.ok(Math.abs(tracker.aimDir.Y + 0.8) < 1e-6);

  const r3 = pollLivePad(
    makePad({ axes: [0.4, 0, 0, 0], pressed: { 10: 1 } }),
    tracker,
    makeInfo(),
    40,
  );
  assert.equal(r3.intent.Boost, false);
  assert.equal(r3.intent.UseGadget, true);

  const r3Held = pollLivePad(
    makePad({ axes: [0.4, 0, 0, 0], pressed: { 10: 1 } }),
    tracker,
    makeInfo(),
    60,
  );
  assert.equal(r3Held.intent.UseGadget, false);
});

test("pollLivePad triggers L3 UseGadget cleanly alongside simultaneous Real L1+R1 jump-dig", () => {
  const tracker = createPadTracker();
  const combo = pollLivePad(
    makePad({ pressed: { 4: 1, 5: 1, 10: 1 } }),
    tracker,
    makeInfo({ real: true }),
    10,
  );
  assert.equal(combo.intent.Jump, true);
  assert.equal(combo.intent.Dig, true);
  assert.equal(combo.intent.UseGadget, true);
  assert.equal(combo.intent.Boost, false);
});

test("pollLivePad maps triggers, jump, loot, and Fast dash vs Real dig suppression", () => {
  const tracker = createPadTracker();
  const fast = pollLivePad(
    makePad({ pressed: { 0: 1, 1: 1, 5: 1, 6: 0.6, 7: 0.8 } }),
    tracker,
    makeInfo({ real: false }),
    10,
  );
  assert.equal(fast.intent.Jump, true);
  assert.equal(fast.intent.Pick, true);
  assert.equal(fast.intent.Dash, true);
  assert.equal(fast.intent.Dig, false);
  assert.equal(fast.intent.Hook, true);
  assert.equal(fast.intent.Fire, true);

  const real = pollLivePad(
    makePad({ pressed: { 4: 1, 5: 1, 7: 0.9 } }),
    tracker,
    makeInfo({ real: true }),
    20,
  );
  assert.equal(real.intent.Jump, true);
  assert.equal(real.intent.Dash, false);
  assert.equal(real.intent.Dig, true);
  assert.equal(real.intent.Fire, false);
});

test("pollLivePad splits Square between instant reload and exit/console hold without phantom reload", () => {
  const tracker = createPadTracker();
  const instant = pollLivePad(
    makePad({ pressed: { 2: 1 } }),
    tracker,
    makeInfo({ canExtract: false, hasAction: false }),
    100,
  );
  assert.equal(instant.intent.Reload, true);
  assert.equal(instant.intent.Use, false);
  pollLivePad(makePad(), tracker, makeInfo(), 150);

  // Quick tap at exit -> Use while held, Reload pulse on release < 220ms.
  const holdStart = pollLivePad(
    makePad({ pressed: { 2: 1 } }),
    tracker,
    makeInfo({ canExtract: true }),
    200,
  );
  assert.equal(holdStart.intent.Use, true);
  assert.equal(holdStart.intent.Reload, false);
  const quickRelease = pollLivePad(
    makePad(),
    tracker,
    makeInfo({ canExtract: true }),
    300,
  );
  assert.equal(quickRelease.intent.Use, false);
  assert.equal(quickRelease.intent.Reload, true);

  // Long hold at exit (> 220ms) -> no Reload on release.
  pollLivePad(
    makePad({ pressed: { 2: 1 } }),
    tracker,
    makeInfo({ hasAction: true }),
    400,
  );
  const longRelease = pollLivePad(
    makePad(),
    tracker,
    makeInfo({ hasAction: true }),
    700,
  );
  assert.equal(longRelease.intent.Reload, false);

  // Knocked out of extraction range mid-hold -> drop Use immediately, no Reload on release.
  pollLivePad(
    makePad({ pressed: { 2: 1 } }),
    tracker,
    makeInfo({ canExtract: true }),
    1000,
  );
  const knockedOut = pollLivePad(
    makePad({ pressed: { 2: 1 } }),
    tracker,
    makeInfo({ canExtract: false }),
    1250,
  );
  assert.equal(knockedOut.intent.Use, false);
  assert.equal(knockedOut.intent.Reload, false);
  const afterKnock = pollLivePad(
    makePad(),
    tracker,
    makeInfo({ canExtract: false }),
    1300,
  );
  assert.equal(afterKnock.intent.Reload, false);
});

test("pollLivePad handles weapon cycling, R3 backup, D-Pad elements/shortcuts, map and mute", () => {
  assert.deepEqual(
    eligibleWeaponSlots(340, [20, 21, 22], (id) => id === 21),
    [0, 1, 3],
  );
  const tracker = createPadTracker();
  const disarm = pollLivePad(
    makePad({ pressed: { 3: 1 } }),
    tracker,
    makeInfo({ elementArmed: true, slot: 1, eligibleSlots: [0, 1, 3] }),
    10,
  );
  assert.equal(disarm.actions.disarmElement, true);
  assert.equal(disarm.intent.Select, 0);
  pollLivePad(makePad(), tracker, makeInfo(), 20);

  const cycle = pollLivePad(
    makePad({ pressed: { 3: 1 } }),
    tracker,
    makeInfo({ elementArmed: false, slot: 1, eligibleSlots: [0, 1, 3] }),
    30,
  );
  assert.equal(cycle.intent.Select, 4);
  pollLivePad(makePad(), tracker, makeInfo(), 40);

  const wrap = pollLivePad(
    makePad({ pressed: { 3: 1 } }),
    tracker,
    makeInfo({ elementArmed: false, slot: 3, eligibleSlots: [0, 1, 3] }),
    50,
  );
  assert.equal(wrap.intent.Select, 1);
  pollLivePad(makePad(), tracker, makeInfo(), 60);

  const backup = pollLivePad(
    makePad({ pressed: { 11: 1 } }),
    tracker,
    makeInfo({ slot: 2 }),
    70,
  );
  assert.equal(backup.intent.Select, 1);
  assert.equal(backup.actions.disarmElement, true);
  pollLivePad(makePad(), tracker, makeInfo(), 80);

  // Fast D-Pad elements (rising edge only).
  for (const [btn, code] of [
    [14, "KeyZ"],
    [13, "KeyX"],
    [15, "KeyC"],
    [12, "KeyB"],
  ]) {
    const down = pollLivePad(
      makePad({ pressed: { [btn]: 1 } }),
      tracker,
      makeInfo({ real: false }),
      100,
    );
    assert.equal(down.actions.elementCode, code);
    const held = pollLivePad(
      makePad({ pressed: { [btn]: 1 } }),
      tracker,
      makeInfo({ real: false }),
      110,
    );
    assert.equal(held.actions.elementCode, "");
    pollLivePad(makePad(), tracker, makeInfo({ real: false }), 120);
  }

  // Real D-Pad weapon cycling, backup and map.
  const prevW = pollLivePad(
    makePad({ pressed: { 14: 1 } }),
    tracker,
    makeInfo({ real: true, slot: 0, eligibleSlots: [0, 1, 3] }),
    200,
  );
  assert.equal(prevW.intent.Select, 4);
  pollLivePad(makePad(), tracker, makeInfo({ real: true }), 210);
  const nextW = pollLivePad(
    makePad({ pressed: { 15: 1 } }),
    tracker,
    makeInfo({ real: true, slot: 1, eligibleSlots: [0, 1, 3] }),
    220,
  );
  assert.equal(nextW.intent.Select, 4);
  pollLivePad(makePad(), tracker, makeInfo({ real: true }), 230);
  const downBackup = pollLivePad(
    makePad({ pressed: { 13: 1 } }),
    tracker,
    makeInfo({ real: true, slot: 3 }),
    240,
  );
  assert.equal(downBackup.intent.Select, 1);
  pollLivePad(makePad(), tracker, makeInfo({ real: true }), 250);
  const upMap = pollLivePad(
    makePad({ pressed: { 12: 1 } }),
    tracker,
    makeInfo({ real: true }),
    260,
  );
  assert.equal(upMap.actions.toggleMap, true);
  pollLivePad(makePad(), tracker, makeInfo({ real: true }), 270);

  // Options / Touchpad map & Create short tap (< 240ms) mute on release.
  const opt = pollLivePad(
    makePad({ pressed: { 9: 1, 8: 1 } }),
    tracker,
    makeInfo(),
    300,
  );
  assert.equal(opt.actions.toggleMap, true);
  assert.equal(opt.actions.toggleMute, false);
  const createTap = pollLivePad(makePad(), tracker, makeInfo(), 450);
  assert.equal(createTap.actions.toggleMute, true);

  // Create long hold (>= 240ms) without D-Pad does not toggle mute.
  pollLivePad(makePad({ pressed: { 8: 1 } }), tracker, makeInfo(), 500);
  const createLong = pollLivePad(makePad(), tracker, makeInfo(), 750);
  assert.equal(createLong.actions.toggleMute, false);

  const touchPad = pollLivePad(
    makePad({ pressed: { 17: 1 } }),
    tracker,
    makeInfo(),
    800,
  );
  assert.equal(touchPad.actions.toggleMap, true);

  resetPadTracker(tracker);
  assert.equal(tracker.aimDir, undefined);
  assert.equal(emptyPadIntent().Select, 0);
  assert.equal(emptyPadIntent().UseGadget, false);
  assert.equal(emptyPadIntent().Signal, 0);
});

test("pollLivePad maps Create/View + D-Pad to quick signals without mute or D-Pad bleed", () => {
  const tracker = createPadTracker();
  const cases = [
    [14, 1], // Left -> Friendly
    [12, 2], // Up -> Danger
    [13, 3], // Down -> Help
    [15, 4], // Right -> Extract
  ];
  let now = 100;
  for (const [btn, signal] of cases) {
    pollLivePad(
      makePad({ pressed: { 8: 1 } }),
      tracker,
      makeInfo({ real: false }),
      now,
    );
    const hit = pollLivePad(
      makePad({ pressed: { 8: 1, [btn]: 1 } }),
      tracker,
      makeInfo({ real: false }),
      now + 30,
    );
    assert.equal(hit.intent.Signal, signal);
    assert.equal(hit.actions.toggleMute, false);
    assert.equal(hit.actions.elementCode, "");
    const held = pollLivePad(
      makePad({ pressed: { 8: 1, [btn]: 1 } }),
      tracker,
      makeInfo({ real: false }),
      now + 50,
    );
    assert.equal(held.intent.Signal, 0);
    // Releasing within < 240ms after a signal must NOT toggle mute.
    const release = pollLivePad(
      makePad(),
      tracker,
      makeInfo({ real: false }),
      now + 90,
    );
    assert.equal(release.actions.toggleMute, false);
    now += 200;
  }

  // Real mode Create + D-Pad Up emits Signal 2 without toggling Map or selecting weapon.
  const realChord = pollLivePad(
    makePad({ pressed: { 8: 1, 12: 1 } }),
    tracker,
    makeInfo({ real: true }),
    now,
  );
  assert.equal(realChord.intent.Signal, 2);
  assert.equal(realChord.actions.toggleMap, false);
  assert.equal(realChord.intent.Select, 0);
  const realRelease = pollLivePad(
    makePad(),
    tracker,
    makeInfo({ real: true }),
    now + 60,
  );
  assert.equal(realRelease.actions.toggleMute, false);
});

test("reticlePoint stops on solid terrain or caps at max distance", () => {
  const rows = ["....................", "..........#........."];
  const hit = reticlePoint(
    { X: 0, Y: 0 },
    rows,
    { X: 2, Y: 1.5 },
    { X: 1, Y: 0 },
    14,
  );
  assert.ok(hit.X >= 9.5 && hit.X <= 10.5);
  assert.equal(hit.Y, 1.5);

  const open = reticlePoint(
    { X: 0, Y: 0 },
    rows,
    { X: 2, Y: 0.5 },
    { X: 1, Y: 0 },
    14,
  );
  assert.equal(open.X, 16);
  assert.equal(open.Y, 0.5);
});

test("stepSelectIndex skips disabled options and wraps cleanly", () => {
  const opts = [
    { disabled: false },
    { disabled: true },
    { disabled: false },
    { disabled: true },
  ];
  assert.equal(stepSelectIndex(opts, 0, 1), 2);
  assert.equal(stepSelectIndex(opts, 2, 1), 0);
  assert.equal(stepSelectIndex(opts, 0, -1), 2);
  assert.equal(
    stepSelectIndex([{ disabled: false }, { disabled: true }], 0, 1),
    0,
  );
  assert.equal(
    stepSelectIndex([{ disabled: true }, { disabled: false }], -1, -1),
    1,
  );
});

test("seedPadButtons suppresses held-button rising edges across mode transitions", () => {
  const tracker = createPadTracker();
  const held = makePad({ pressed: { 0: 1, 3: 1, 8: 1, 9: 1, 10: 1 } });
  seedPadButtons(tracker, held);
  const res = pollLivePad(held, tracker, makeInfo(), 50);
  assert.equal(res.actions.toggleMap, false);
  assert.equal(res.actions.toggleMute, false);
  assert.equal(res.actions.disarmElement, false);
  assert.equal(res.intent.Select, 0);
  assert.equal(res.intent.UseGadget, false);
  const released = pollLivePad(makePad(), tracker, makeInfo(), 100);
  assert.equal(released.actions.toggleMute, false);
});

test("observePadRumble gates fire haptics on server Fired delta and ignores non-live transitions", () => {
  const prevDoc = globalThis.document;
  globalThis.document = { hidden: false, hasFocus: () => true };
  try {
    const calls = [];
    const pad = {
      vibrationActuator: {
        playEffect: (type, params) => {
          calls.push({ type, ...params });
          return Promise.resolve();
        },
      },
    };
    const st = createHaptics();
    const base = {
      Seed: 7,
      ID: "me",
      CompletedSites: 0,
      Players: {
        me: { Status: "live", HP: 100, Fall: 0, Fired: 2, Beam: null },
      },
    };
    // Holding R2 with no new Fired shot (reloading / empty / cooling) must not rumble.
    observePadRumble(st, pad, true, base, base);
    assert.equal(calls.length, 0);
    // Spawning from ready -> live with a different Seed/HP must not rumble.
    const lobby = {
      ...base,
      Seed: 1,
      Players: {
        me: { Status: "ready", HP: 135, Fall: 0, Fired: 0, Beam: null },
      },
    };
    observePadRumble(st, pad, false, base, lobby);
    assert.equal(calls.length, 0);
    // Server-confirmed Fired increment while live & same seed triggers fire rumble.
    const shot = {
      ...base,
      Players: {
        me: { Status: "live", HP: 100, Fall: 0, Fired: 3, Beam: null },
      },
    };
    observePadRumble(st, pad, true, shot, base);
    assert.equal(calls.length, 1);
    assert.equal(calls[0].duration, 55);
  } finally {
    globalThis.document = prevDoc;
  }
});

test("pickSpatialTarget picks nearest target in direction cone", () => {
  const origin = { left: 100, top: 100, right: 200, bottom: 140 };
  const candidates = [
    { left: 100, top: 160, right: 200, bottom: 200 }, // directly below (idx 0)
    { left: 100, top: 240, right: 200, bottom: 280 }, // farther below (idx 1)
    { left: 240, top: 100, right: 340, bottom: 140 }, // directly right (idx 2)
    { left: 400, top: 160, right: 500, bottom: 200 }, // far diagonal (idx 3)
  ];
  assert.equal(pickSpatialTarget(origin, candidates, "down"), 0);
  assert.equal(pickSpatialTarget(origin, candidates, "right"), 2);
  assert.equal(pickSpatialTarget(origin, candidates, "up"), -1);
  assert.equal(pickSpatialTarget(origin, candidates, "left"), -1);
});

test("padGlyphs returns exact DualSense and Xbox glyph tables and live visual state", () => {
  assert.deepEqual(padGlyphs("ps"), {
    confirm: "✕",
    back: "○",
    pick: "○",
    use: "□",
    reload: "□",
    weapon: "△",
    jump: "L1",
    action: "R1",
    rope: "L2",
    fire: "R2",
    map: "Options",
    mute: "Create",
  });
  assert.deepEqual(padGlyphs("xbox"), {
    confirm: "A",
    back: "B",
    pick: "B",
    use: "X",
    reload: "X",
    weapon: "Y",
    jump: "LB",
    action: "RB",
    rope: "LT",
    fire: "RT",
    map: "Menu",
    mute: "View",
  });
  setPadLiveVisual(true, false);
  assert.deepEqual(padLiveVisual(), { digging: true, firing: false });
  setPadLiveVisual(false, false);
});

test("moveState merges keyboard and gamepad non-destructively with Dig suppression and Select priority", () => {
  assert.equal(isTouchAssist(), false);
  const idle = moveState(
    new Set(["KeyD"]),
    false,
    false,
    false,
    emptyPadIntent(),
  );
  assert.equal(idle.Right, true);
  assert.equal(idle.Left, false);
  assert.equal(idle.Fire, false);

  const merged = moveState(new Set(["KeyA"]), false, false, false, {
    ...emptyPadIntent(),
    Jump: true,
    Fire: true,
    Select: 2,
  });
  assert.equal(merged.Left, true);
  assert.equal(merged.Jump, true);
  assert.equal(merged.Fire, true);
  assert.equal(merged.Select, 2);

  const dig = moveState(new Set(), true, true, false, {
    ...emptyPadIntent(),
    Dig: true,
    Fire: true,
  });
  assert.equal(dig.Dig, true);
  assert.equal(dig.Fire, false);

  const keyDigitWins = moveState(new Set(["Digit2"]), false, false, false, {
    ...emptyPadIntent(),
    Select: 5,
  });
  assert.equal(keyDigitWins.Select, 3);

  const neutral = moveState(new Set(), true, false, false, emptyPadIntent());
  assert.equal(neutral.Left, false);
  assert.equal(neutral.Right, false);
  assert.equal(neutral.Fire, false);
  assert.equal(neutral.Hook, false);
  assert.equal(neutral.Select, 0);
  assert.equal(neutral.UseGadget, false);
  assert.equal(neutral.Signal, 0);

  const keyGadget = moveState(
    new Set(["KeyG", "KeyJ"]),
    true,
    false,
    false,
    emptyPadIntent(),
  );
  assert.equal(keyGadget.UseGadget, true);
  assert.equal(keyGadget.Signal, 2);

  const padGadget = moveState(new Set(), false, false, false, {
    ...emptyPadIntent(),
    UseGadget: true,
    Signal: 4,
  });
  assert.equal(padGadget.UseGadget, true);
  assert.equal(padGadget.Signal, 4);

  const keySignalWins = moveState(new Set(["KeyH"]), false, false, false, {
    ...emptyPadIntent(),
    Signal: 3,
  });
  assert.equal(keySignalWins.Signal, 1);
  assert.equal(moveState(new Set(["KeyK"]), false, false, false).Signal, 3);
  assert.equal(moveState(new Set(["KeyL"]), false, false, false).Signal, 4);
});
