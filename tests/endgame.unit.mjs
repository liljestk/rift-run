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
  applySupplyFee,
  computeEffectiveRiftRank,
  formatCommunityReward,
  formatProjectCountdown,
  operationLockReason,
  projectProgressPct,
  riftRankLockReason,
} = await import("../web/endgame_types.ts");

test("computeEffectiveRiftRank mirrors Go eligibility rules", () => {
  assert.equal(computeEffectiveRiftRank(undefined, 1), 0);
  assert.equal(computeEffectiveRiftRank({ RealXP: 0 }, 39), 0);
  assert.equal(computeEffectiveRiftRank({ RealXP: 0 }, 40), 1);
  assert.equal(
    computeEffectiveRiftRank({ RealXP: 0, ChapterStage: 24 }, 12),
    1,
  );
  assert.equal(
    computeEffectiveRiftRank({ RealXP: 0, Journal: { BossKills: 1 } }, 10),
    1,
  );
  assert.equal(computeEffectiveRiftRank({ RealXP: 0, RiftRank: 4 }, 40), 4);
  assert.equal(computeEffectiveRiftRank({ RealXP: 0, RiftRank: 9 }, 50), 5);
});

test("riftRankLockReason enforces progression online and unlocks in P2P sandbox", () => {
  assert.equal(riftRankLockReason(0, 0, false), "");
  assert.match(riftRankLockReason(0, 1, false), /Rank 40/i);
  assert.equal(riftRankLockReason(1, 1, false), "");
  assert.match(riftRankLockReason(1, 2, false), /Rift Rank 1/i);
  assert.equal(riftRankLockReason(0, 5, true), "");
});

test("operationLockReason enforces rank and Survey Command level", () => {
  const op = {
    ID: "op_blackout_spire",
    Name: "Operation Blackout Spire",
    SectorID: "blackout_citadel",
    MinRank: 40,
    MinSurveyLv: 4,
    Detail: "",
    Stages: ["a", "b", "c"],
    StageRewards: [
      { Amber: 10, XP: 10 },
      { Amber: 10, XP: 10 },
      { Amber: 10, XP: 10 },
    ],
  };
  assert.match(operationLockReason(op, 25, 4, false), /Rank 40/);
  assert.match(operationLockReason(op, 40, 3, false), /Survey Command Lv 4/);
  assert.equal(operationLockReason(op, 40, 4, false), "");
  assert.equal(operationLockReason(op, 1, 1, true), "");
});

test("project helpers compute clamped progress, countdown, reward text and supply fee", () => {
  assert.equal(projectProgressPct(0, 12), 0);
  assert.equal(projectProgressPct(6, 12), 50);
  assert.equal(projectProgressPct(30, 12), 100);
  assert.equal(projectProgressPct(5, 0), 0);
  assert.equal(formatProjectCountdown(3725, 0), "1h 02m");
  assert.equal(formatProjectCountdown(90, 0), "1m 30s");
  assert.equal(formatProjectCountdown(0, 100), "0m 00s");
  assert.equal(
    formatCommunityReward({ Amber: 60, Alloy: 2, Shards: 2 }),
    "+60 ◆ · +2 Alloy · +2 Shards",
  );
  assert.equal(applySupplyFee(10, "supply_fee"), 11);
  assert.equal(applySupplyFee(10, "early_surge"), 10);
  assert.equal(applySupplyFee(10, undefined), 10);
});
