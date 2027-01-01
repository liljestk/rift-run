import test from "node:test";
import assert from "node:assert/strict";
import {
  anomalyForSector,
  canCraftM3,
  canUpgradeStation,
  codexSummary,
  effectiveResearchCores,
  requiredResearchLab,
  sectorLockReasonM3,
  skillPointsForRank,
  skillRespecCost,
  stationLevel,
} from "../web/m3_calc.ts";

const thresholds = Array.from({ length: 50 }, (_, i) => i * 100);

const hideout = {
  Version: 1,
  Stations: [
    {
      ID: "research_lab",
      Name: "Research Lab",
      Detail: "Decodes schematics.",
      Levels: [
        {
          Level: 1,
          MinRank: 1,
          Amber: 0,
          Cores: 0,
          SchematicsReq: 0,
          MatCost: [0, 0, 0, 0, 0, 0, 0, 0],
          Unlock: "Base",
        },
        {
          Level: 2,
          MinRank: 8,
          Amber: 18,
          Cores: 2,
          SchematicsReq: 1,
          MatCost: [6, 4, 2, 0, 0, 0, 0, 0],
          Unlock: "Ch 2",
        },
        {
          Level: 3,
          MinRank: 18,
          Amber: 40,
          Cores: 4,
          SchematicsReq: 2,
          MatCost: [8, 6, 4, 6, 0, 2, 0, 0],
          Unlock: "Ch 3",
        },
        {
          Level: 4,
          MinRank: 28,
          Amber: 70,
          Cores: 7,
          SchematicsReq: 3,
          MatCost: [0, 8, 6, 6, 6, 6, 2, 0],
          Unlock: "Ch 4",
        },
        {
          Level: 5,
          MinRank: 40,
          Amber: 120,
          Cores: 10,
          SchematicsReq: 5,
          MatCost: [0, 0, 8, 8, 8, 8, 6, 4],
          Unlock: "Masterwork",
        },
      ],
    },
    {
      ID: "armory",
      Name: "Armory",
      Detail: "Stash racks.",
      Levels: [1, 2, 3, 4, 5].map((lv) => ({
        Level: lv,
        MinRank: lv,
        Amber: 0,
        Cores: 0,
        SchematicsReq: 0,
        StashCap: [40, 65, 95, 130, 180][lv - 1],
        MatCost: [0, 0, 0, 0, 0, 0, 0, 0],
        Unlock: "Stash",
      })),
    },
    {
      ID: "fabrication_bench",
      Name: "Fabrication Bench",
      Detail: "Crafts gear.",
      Levels: [1, 2, 3, 4, 5].map((lv) => ({
        Level: lv,
        MinRank: lv,
        Amber: 0,
        Cores: 0,
        SchematicsReq: 0,
        MatCost: [0, 0, 0, 0, 0, 0, 0, 0],
        Unlock: "Fab",
      })),
    },
    {
      ID: "survey_command",
      Name: "Survey Command",
      Detail: "Opens sectors.",
      Levels: [1, 2, 3, 4, 5].map((lv) => ({
        Level: lv,
        MinRank: lv,
        Amber: 0,
        Cores: 0,
        SchematicsReq: 0,
        MatCost: [0, 0, 0, 0, 0, 0, 0, 0],
        Unlock: "Survey",
      })),
    },
  ],
  Crafts: [],
  Mods: [],
  Linings: [],
};

const sectors = [
  {
    ID: "outer_ridge",
    Name: "Outer Ridge",
    Chapter: 1,
    MinLevel: 1,
    MinSurveyLv: 1,
    Tier: 1,
    Biome: "alpine",
    SecondaryBiome: "ruins",
    Threat: "Low",
    Materials: [],
    POIs: [],
    MapX: 16,
    MapY: 68,
    HasMagma: false,
    HasGuardian: false,
    Detail: "",
  },
  {
    ID: "blackout_citadel",
    Name: "Blackout Citadel",
    Chapter: 4,
    MinLevel: 40,
    MinSurveyLv: 4,
    Tier: 3,
    Biome: "ruins",
    SecondaryBiome: "volcanic",
    Threat: "Extreme",
    Materials: [],
    POIs: [],
    MapX: 87,
    MapY: 62,
    HasMagma: true,
    HasGuardian: true,
    Detail: "",
  },
];

const loot = {
  Version: 1,
  Entries: [
    { ID: "scrap_steel", Name: "Scrap Steel", Category: "material" },
    { ID: "copper_wiring", Name: "Copper Wiring", Category: "material" },
    { ID: "cryo_cells", Name: "Cryo Cells", Category: "material" },
  ],
};

function makeFrame(overrides = {}) {
  return {
    Bank: 100,
    Workshop: { Thresholds: thresholds, Supply: {}, Projects: [], Recipes: {} },
    Hideout: hideout,
    Sectors: sectors,
    Chapters: Array.from({ length: 24 }, (_, i) => ({ ID: "ch" + i })),
    Loot: loot,
    Anomalies: {
      blackout_citadel: {
        ID: "volatile_spores",
        Name: "Volatile Spores",
        Detail: "Spore pockets.",
        YieldPct: 40,
        EndsUnix: 1700003600,
      },
    },
    Career: {
      RealXP: 700, // Rank 8
      Cores: 5,
      Stations: [1, 1, 1, 1],
      MatBank: [10, 10, 10, 10, 10, 10, 10, 10],
      SchematicMask: 0,
      DecodedMask: 1,
      PackTier: 1,
      CutterTier: 1,
      SecureTier: 1,
      SectorsVisited: 0,
      RelicMask: 0,
      ChapterStage: 0,
      CodexClaims: 0,
    },
    ...overrides,
  };
}

test("stationLevel defaults to 1 and clamps to 1..5", () => {
  assert.equal(stationLevel(undefined, 0), 1);
  assert.equal(stationLevel({}, 2), 1);
  assert.equal(stationLevel({ Stations: [0, 3, 9, -2] }, 0), 1);
  assert.equal(stationLevel({ Stations: [0, 3, 9, -2] }, 1), 3);
  assert.equal(stationLevel({ Stations: [0, 3, 9, -2] }, 2), 5);
  assert.equal(stationLevel({ Stations: [0, 3, 9, -2] }, 3), 1);
});

test("canUpgradeStation enforces rank, decoded schematics, amber, cores, mats and max level", () => {
  const ok = canUpgradeStation(makeFrame(), 0);
  assert.equal(ok.ok, true);
  assert.equal(ok.next?.Level, 2);

  const badIdx = canUpgradeStation(makeFrame(), 4);
  assert.equal(badIdx.ok, false);

  const noRank = canUpgradeStation(
    makeFrame({ Career: { ...makeFrame().Career, RealXP: 0 } }),
    0,
  );
  assert.equal(noRank.ok, false);
  assert.match(noRank.reason, /Lv 8/);

  // Extracted (SchematicMask) does NOT count until decoded (DecodedMask).
  const undecoded = canUpgradeStation(
    makeFrame({
      Career: { ...makeFrame().Career, SchematicMask: 1, DecodedMask: 0 },
    }),
    0,
  );
  assert.equal(undecoded.ok, false);
  assert.match(undecoded.reason, /decoded schematic/i);

  const noAmber = canUpgradeStation(makeFrame({ Bank: 5 }), 0);
  assert.equal(noAmber.ok, false);
  assert.match(noAmber.reason, /18 Amber/i);

  const noCores = canUpgradeStation(
    makeFrame({ Career: { ...makeFrame().Career, Cores: 1 } }),
    0,
  );
  assert.equal(noCores.ok, false);
  assert.match(noCores.reason, /2 Cores/i);

  const noMats = canUpgradeStation(
    makeFrame({
      Career: { ...makeFrame().Career, MatBank: [2, 10, 10, 0, 0, 0, 0, 0] },
    }),
    0,
  );
  assert.equal(noMats.ok, false);
  assert.match(noMats.reason, /6 Scrap Steel/i);

  const maxed = canUpgradeStation(
    makeFrame({ Career: { ...makeFrame().Career, Stations: [5, 1, 1, 1] } }),
    0,
  );
  assert.equal(maxed.ok, false);
  assert.match(maxed.reason, /Max/i);
});

test("canCraftM3 enforces station level, rank, materials, and pack/cutter/secure tiers", () => {
  const packMk2 = {
    ID: "pack_mk2",
    Name: "Expedition Pack Mk II",
    Kind: "pack",
    DefID: "pack_mk2",
    Tier: 2,
    Station: 2,
    StationLv: 2,
    MinRank: 6,
    Amber: 14,
    Cores: 0,
    Mats: [5, 3, 1, 0, 0, 0, 0, 0],
    Detail: "14 slots",
  };
  const packMk3 = {
    ...packMk2,
    ID: "pack_mk3",
    Tier: 3,
    StationLv: 3,
    MinRank: 16,
  };
  assert.equal(canCraftM3(makeFrame(), packMk2).ok, false);
  assert.match(
    canCraftM3(makeFrame(), packMk2).reason,
    /Fabrication Bench Lv 2/,
  );

  const fab2 = makeFrame({
    Career: { ...makeFrame().Career, Stations: [1, 1, 2, 1], PackTier: 1 },
  });
  assert.equal(canCraftM3(fab2, packMk2).ok, true);

  const ownedMk2 = makeFrame({
    Career: { ...makeFrame().Career, Stations: [1, 1, 3, 1], PackTier: 2 },
  });
  assert.equal(canCraftM3(ownedMk2, packMk2).ok, false);
  assert.match(canCraftM3(ownedMk2, packMk2).reason, /Owned/i);

  const lowRankMk3 = canCraftM3(ownedMk2, packMk3);
  assert.equal(lowRankMk3.ok, false);
  assert.match(lowRankMk3.reason, /Lv 16/);

  const highRankMk3 = makeFrame({
    Career: {
      ...makeFrame().Career,
      RealXP: 1600,
      Stations: [1, 1, 3, 1],
      PackTier: 2,
    },
  });
  assert.equal(canCraftM3(highRankMk3, packMk3).ok, true);
});

test("effectiveResearchCores applies 50% ceil discount only when decoded schematic matches", () => {
  assert.equal(effectiveResearchCores(3, 0, 5, "rifle"), 3);
  // Sidearm bit 0, kinetic bit 1, energy bit 2, ordnance bit 3, cutter bit 4, encrypted_drive bit 5.
  assert.equal(effectiveResearchCores(3, 1 << 0, 4, "pistol"), 2);
  assert.equal(effectiveResearchCores(3, 1 << 1, 5, "rifle"), 2);
  assert.equal(effectiveResearchCores(5, 1 << 2, 0), 3);
  assert.equal(effectiveResearchCores(1, 1 << 2, 6, "laser"), 1);
  assert.equal(effectiveResearchCores(4, 1 << 3, 7, "rocket"), 2);
  // Mismatched schematic gives full cost.
  assert.equal(effectiveResearchCores(3, 1 << 1, 6, "laser"), 3);
  assert.equal(effectiveResearchCores(4, 1 << 1, 20), 4);
  // Cutter discounts hook (25) & gadgets (26..28), not armor (20).
  assert.equal(effectiveResearchCores(2, 1 << 4, 25), 1);
  assert.equal(effectiveResearchCores(3, 1 << 4, 27), 2);
  assert.equal(effectiveResearchCores(3, 1 << 4, 20), 3);
  // Encrypted drive discounts everything including armor.
  assert.equal(effectiveResearchCores(5, 1 << 5, 24), 3);
  // Out of bounds project index.
  assert.equal(effectiveResearchCores(3, 1 << 5, -1), 0);
  assert.equal(effectiveResearchCores(3, 1 << 5, 29), 0);
});

test("requiredResearchLab matches server thresholds and gates discounted research", () => {
  const cases = [
    [0, 1],
    [1, 1],
    [13, 1],
    [14, 2],
    [24, 2],
    [25, 3],
    [36, 3],
    [37, 4],
    [50, 4],
  ];
  for (const [lv, want] of cases) {
    assert.equal(requiredResearchLab(lv), want, `lv ${lv}`);
  }
  const f = makeFrame({
    Career: {
      ...makeFrame().Career,
      RealXP: 3900,
      Cores: 2,
      Stations: [2, 1, 1, 1],
      DecodedMask: 1 << 1, // schematic_rifle
    },
  });
  const discounted = effectiveResearchCores(
    4,
    f.Career.DecodedMask,
    5,
    "rifle",
  );
  assert.equal(discounted, 2);
  assert.equal(f.Career.Cores >= discounted, true);
  assert.equal(stationLevel(f.Career, 0) >= requiredResearchLab(14), true);
  assert.equal(stationLevel(f.Career, 0) >= requiredResearchLab(25), false);
});

test("skillPointsForRank and skillRespecCost follow M3 Rank 1-50 curve", () => {
  const cases = [
    [1, 0],
    [2, 0],
    [3, 1],
    [10, 4],
    [25, 12],
    [40, 19],
    [49, 24],
    [50, 24],
  ];
  for (const [lv, want] of cases) {
    assert.equal(skillPointsForRank(lv), want, `lv ${lv}`);
  }
  assert.equal(skillRespecCost(1), 0);
  assert.equal(skillRespecCost(15), 0);
  assert.equal(skillRespecCost(16), 15);
  assert.equal(skillRespecCost(50), 15);
});

test("sectorLockReasonM3 checks both rank and Survey Command level and P2P bypasses both", () => {
  const lv1 = makeFrame({
    Career: { ...makeFrame().Career, RealXP: 0, Stations: [1, 1, 1, 1] },
  });
  assert.equal(sectorLockReasonM3(lv1, sectors[0], false), "");
  assert.equal(
    sectorLockReasonM3(lv1, sectors[1], false),
    "Requires Real Level 40",
  );
  assert.equal(sectorLockReasonM3(lv1, sectors[1], true), "");

  const rank40LowSurvey = makeFrame({
    Career: { ...makeFrame().Career, RealXP: 4000, Stations: [1, 1, 1, 3] },
  });
  assert.equal(
    sectorLockReasonM3(rank40LowSurvey, sectors[1], false),
    "Requires Survey Command Lv 4",
  );
  assert.equal(sectorLockReasonM3(rank40LowSurvey, sectors[1], true), "");

  const unlocked = makeFrame({
    Career: { ...makeFrame().Career, RealXP: 4000, Stations: [1, 1, 1, 4] },
  });
  assert.equal(sectorLockReasonM3(unlocked, sectors[1], false), "");

  assert.equal(anomalyForSector(unlocked, "blackout_citadel")?.YieldPct, 40);
  assert.equal(anomalyForSector(unlocked, "outer_ridge"), undefined);
  assert.equal(anomalyForSector(unlocked, ""), undefined);
});

test("codexSummary counts visited sectors, 14 relics, decoded schematics, chapters, and 8 milestones", () => {
  const empty = codexSummary(makeFrame({ Career: { RealXP: 0 } }));
  assert.equal(empty.sectorsVisited, 0);
  assert.equal(empty.sectorsTotal, 2);
  assert.equal(empty.relicsFound, 0);
  assert.equal(empty.relicsTotal, 14);
  assert.equal(empty.schematicsDecoded, 0);
  assert.equal(empty.chapterStage, 0);
  assert.equal(empty.chaptersTotal, 24);
  assert.equal(empty.milestones.length, 8);
  assert.equal(
    empty.milestones.every((m) => !m.unlocked && !m.claimed),
    true,
  );

  const full = codexSummary(
    makeFrame({
      Sectors: Array.from({ length: 7 }, (_, i) => ({ ID: "s" + i })),
      Career: {
        RealXP: 0,
        SectorsVisited: (1 << 7) - 1,
        RelicMask: (1 << 14) - 1,
        DecodedMask: 1 | 2 | 4,
        ChapterStage: 24,
        CodexClaims: (1 << 0) | (1 << 4),
      },
    }),
  );
  assert.equal(full.sectorsVisited, 7);
  assert.equal(full.sectorsTotal, 7);
  assert.equal(full.relicsFound, 14);
  assert.equal(full.schematicsDecoded, 3);
  assert.equal(full.chapterStage, 24);
  assert.equal(
    full.milestones.every((m) => m.unlocked),
    true,
  );
  assert.equal(full.milestones[0].claimed, true);
  assert.equal(full.milestones[1].claimed, false);
  assert.equal(full.milestones[4].claimed, true);
  assert.equal(full.milestones[7].name, "Citadel Master");
});
