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

const { moveState } = await import("../web/field_input.ts");
const {
  clampBountyCircle,
  contactVisorColor,
  contractStandingLock,
  formatBountyZone,
  standingSupplyPrice,
  standingTierInfo,
} = await import("../web/standing_calc.ts");

test("standingTierInfo maps all 5 tier boundaries and clamps out-of-range scores", () => {
  const cases = [
    [-150, "marked", "Marked Man", "#ff385c", "+35% supplies"],
    [-100, "marked", "Marked Man", "#ff385c", "+35% supplies"],
    [-80, "marked", "Marked Man", "#ff385c", "+35% supplies"],
    [-79, "renegade", "Renegade", "#ff7242", "+35% supplies"],
    [-50, "renegade", "Renegade", "#ff7242", "+35% supplies"],
    [-49, "suspicious", "Suspicious", "#ffb84d", "+15% supplies"],
    [-20, "suspicious", "Suspicious", "#ffb84d", "+15% supplies"],
    [-19, "neutral", "Neutral", "#dce8f2", "Standard supplies"],
    [0, "neutral", "Neutral", "#dce8f2", "Standard supplies"],
    [39, "neutral", "Neutral", "#dce8f2", "Standard supplies"],
    [40, "trusted", "Trusted", "#52e5ff", "-15% supplies"],
    [100, "trusted", "Trusted", "#52e5ff", "-15% supplies"],
    [150, "trusted", "Trusted", "#52e5ff", "-15% supplies"],
  ];
  for (const [score, id, label, color, priceNote] of cases) {
    const info = standingTierInfo(score);
    assert.equal(info.id, id, `score ${score}`);
    assert.equal(info.label, label, `score ${score}`);
    assert.equal(info.color, color, `score ${score}`);
    assert.equal(info.priceNote, priceNote, `score ${score}`);
  }
  assert.equal(standingTierInfo(40).liftNote, "-3s lifts");
  assert.equal(standingTierInfo(40).turretNote, "Outpost turrets defend you");
  assert.equal(standingTierInfo(-80).liftNote, "40-tile Bounty Zone active");
  assert.equal(standingTierInfo(-50).turretNote, "Outpost turrets open fire");
  assert.equal(standingTierInfo(0).turretNote, "Outpost turrets hold fire");
});

test("standingSupplyPrice matches Go integer math across all standing bands", () => {
  // Base <= 0 returns unchanged.
  assert.equal(standingSupplyPrice(0, 50), 0);
  assert.equal(standingSupplyPrice(0, -80), 0);
  assert.equal(standingSupplyPrice(-5, 0), -5);

  // Trusted (-15%): floor((base * 85 + 50) / 100), min 1.
  assert.equal(standingSupplyPrice(1, 40), 1);
  assert.equal(standingSupplyPrice(10, 40), 9);
  assert.equal(standingSupplyPrice(20, 100), 17);
  assert.equal(standingSupplyPrice(7, 45), 6);

  // Neutral (0%): base unchanged.
  assert.equal(standingSupplyPrice(10, 39), 10);
  assert.equal(standingSupplyPrice(10, 0), 10);
  assert.equal(standingSupplyPrice(10, -19), 10);

  // Suspicious (+15%): floor((base * 115 + 50) / 100).
  assert.equal(standingSupplyPrice(1, -20), 1);
  assert.equal(standingSupplyPrice(10, -20), 12);
  assert.equal(standingSupplyPrice(20, -49), 23);
  assert.equal(standingSupplyPrice(7, -30), 8);

  // Renegade / Marked (+35%): floor((base * 135 + 50) / 100).
  assert.equal(standingSupplyPrice(1, -50), 1);
  assert.equal(standingSupplyPrice(10, -50), 14);
  assert.equal(standingSupplyPrice(20, -80), 27);
  assert.equal(standingSupplyPrice(7, -100), 9);
});

test("contactVisorColor preserves Fast/Vault and handles Real visor precedence", () => {
  const pactHostile = {
    ID: "p2",
    Visor: "pact",
    Tier: "marked",
    Pact: true,
    Scanned: true,
    Hostile: true,
    Downed: false,
    BleedSec: 0,
    RevivePct: 0,
  };
  assert.equal(contactVisorColor(pactHostile, false), "#ff4078");
  assert.equal(contactVisorColor(pactHostile, true, true), "#ff4078");
  assert.equal(contactVisorColor(undefined, false), "#ff4078");
  assert.equal(contactVisorColor(undefined, true, false), "#dce8f2");

  // Pact takes precedence over hostile and scanned tier.
  assert.equal(contactVisorColor(pactHostile, true), "#52e5ff");
  assert.equal(
    contactVisorColor({ ...pactHostile, Pact: false, Visor: "pact" }, true),
    "#52e5ff",
  );

  // Hostile flash takes precedence over scanned tier.
  assert.equal(
    contactVisorColor(
      { ...pactHostile, Pact: false, Visor: "trusted", Hostile: true },
      true,
    ),
    "#ff385c",
  );
  assert.equal(
    contactVisorColor(
      { ...pactHostile, Pact: false, Hostile: false, Visor: "hostile" },
      true,
    ),
    "#ff385c",
  );

  // Scanned tiers (trusted uses mint #7ef7b8).
  const base = {
    ID: "p3",
    Tier: "neutral",
    Pact: false,
    Scanned: true,
    Hostile: false,
    Downed: false,
    BleedSec: 0,
    RevivePct: 0,
  };
  assert.equal(
    contactVisorColor({ ...base, Visor: "trusted", Tier: "trusted" }, true),
    "#7ef7b8",
  );
  assert.equal(
    contactVisorColor({ ...base, Visor: "neutral", Tier: "neutral" }, true),
    "#dce8f2",
  );
  assert.equal(
    contactVisorColor(
      { ...base, Visor: "suspicious", Tier: "suspicious" },
      true,
    ),
    "#ffb84d",
  );
  assert.equal(
    contactVisorColor({ ...base, Visor: "renegade", Tier: "renegade" }, true),
    "#ff7242",
  );
  assert.equal(
    contactVisorColor({ ...base, Visor: "marked", Tier: "marked" }, true),
    "#ff385c",
  );

  // Unscanned stays neutral steel-white even if Tier field is set.
  assert.equal(
    contactVisorColor(
      { ...base, Scanned: false, Visor: "unknown", Tier: "marked" },
      true,
    ),
    "#dce8f2",
  );
});

test("contractStandingLock enforces Vanguard, Reparation and Outlaw gates in Real Frontier", () => {
  const vanguard = { TierTag: "vanguard", StandingMin: 40 };
  const reparation = { TierTag: "reparation", StandingMax: -20 };
  const outlaw = { TierTag: "outlaw", StandingMax: -50 };
  const normal = {};

  assert.equal(contractStandingLock(undefined, 0, true, false), "");
  assert.equal(contractStandingLock(normal, -90, true, false), "");

  // Fast and Vault bypass standing locks.
  assert.equal(contractStandingLock(vanguard, 0, false, false), "");
  assert.equal(contractStandingLock(vanguard, 0, true, true), "");
  assert.equal(contractStandingLock(outlaw, 0, false, false), "");
  assert.equal(contractStandingLock(outlaw, 0, true, true), "");

  // Vanguard requires >= +40.
  assert.equal(
    contractStandingLock(vanguard, 39, true, false),
    "Requires Trusted Standing (+40)",
  );
  assert.equal(contractStandingLock(vanguard, 40, true, false), "");

  // Reparation requires <= -20.
  assert.equal(
    contractStandingLock(reparation, -19, true, false),
    "Available at Suspicious Standing (-20 or lower)",
  );
  assert.equal(contractStandingLock(reparation, -20, true, false), "");

  // Outlaw requires <= -50.
  assert.equal(
    contractStandingLock(outlaw, -49, true, false),
    "Requires Renegade Standing (-50 or lower)",
  );
  assert.equal(contractStandingLock(outlaw, -50, true, false), "");

  // Defaults apply when StandingMin/StandingMax are omitted.
  assert.equal(
    contractStandingLock({ TierTag: "vanguard" }, 0, true, false),
    "Requires Trusted Standing (+40)",
  );
  assert.equal(
    contractStandingLock({ TierTag: "reparation" }, 0, true, false),
    "Available at Suspicious Standing (-20 or lower)",
  );
  assert.equal(
    contractStandingLock({ TierTag: "outlaw" }, -10, true, false),
    "Requires Renegade Standing (-50 or lower)",
  );

  // Non-finite standing sanitizes to 0 via clampStanding.
  assert.equal(
    contractStandingLock(vanguard, Number.NaN, true, false),
    "Requires Trusted Standing (+40)",
  );
  assert.equal(
    contractStandingLock(reparation, Number.NaN, true, false),
    "Available at Suspicious Standing (-20 or lower)",
  );
  assert.equal(
    contractStandingLock(outlaw, Number.NaN, true, false),
    "Requires Renegade Standing (-50 or lower)",
  );
});

test("formatBountyZone and clampBountyCircle format and clamp safely at borders", () => {
  const z = {
    TargetID: "p9",
    Name: "Ash",
    X: 120,
    Y: 400,
    Radius: 40.2,
    Sec: 18,
  };
  assert.equal(formatBountyZone(z), "BOUNTY ZONE · Ash (~40t · 18s)");

  const mid = clampBountyCircle(
    { ...z, X: 2240, Y: 600, Radius: 40 },
    4480,
    1200,
    200,
    100,
  );
  assert.equal(mid.cx, 100);
  assert.equal(mid.cy, 50);
  assert.ok(mid.rx > 0 && mid.ry > 0);

  const edgeLow = clampBountyCircle(
    { ...z, X: -20, Y: -10, Radius: 40 },
    4480,
    1200,
    200,
    100,
  );
  assert.ok(edgeLow.cx >= edgeLow.rx);
  assert.ok(edgeLow.cy >= edgeLow.ry);

  const edgeHigh = clampBountyCircle(
    { ...z, X: 5000, Y: 2000, Radius: 40 },
    4480,
    1200,
    200,
    100,
  );
  assert.ok(edgeHigh.cx <= 200 - edgeHigh.rx);
  assert.ok(edgeHigh.cy <= 100 - edgeHigh.ry);
});

test("moveState emits Truce only in Real mode when KeyT is held", () => {
  const keys = new Set(["KeyT"]);
  const realMove = moveState(keys, true, false, false);
  assert.equal(realMove.Truce, true);

  const fastMove = moveState(keys, false, false, false);
  assert.equal(fastMove.Truce, undefined);
  assert.equal("Truce" in fastMove, false);

  const realIdle = moveState(new Set(), true, false, false);
  assert.equal(realIdle.Truce, undefined);
  assert.equal("Truce" in realIdle, false);
});
