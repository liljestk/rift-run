import test from "node:test";
import assert from "node:assert/strict";
import {
  formatPopBand,
  resolvePreviewSector,
  resolveSectorSelection,
  sectorLockedReason,
} from "../web/mission_map.ts";
import { hasMagma } from "../web/survey_strata.ts";

const sectors = [
  {
    ID: "outer_ridge",
    Name: "Outer Ridge",
    Chapter: 1,
    MinLevel: 1,
    Tier: 1,
    Biome: "alpine",
    SecondaryBiome: "ruins",
    Threat: "Low",
    Materials: ["Scrap Steel"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 16,
    MapY: 68,
    HasMagma: false,
    HasGuardian: false,
    Detail: "Starter ridge.",
  },
  {
    ID: "frostbite_railworks",
    Name: "Frostbite Railworks",
    Chapter: 1,
    MinLevel: 2,
    Tier: 1,
    Biome: "alpine",
    SecondaryBiome: "ruins",
    Threat: "Low-Med",
    Materials: ["Cryo Cells"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 31,
    MapY: 54,
    HasMagma: false,
    HasGuardian: false,
    Detail: "Frozen yard.",
  },
  {
    ID: "red_mesa",
    Name: "Red Mesa Badlands",
    Chapter: 2,
    MinLevel: 3,
    Tier: 2,
    Biome: "canyon",
    SecondaryBiome: "ruins",
    Threat: "Moderate",
    Materials: ["Sandstone Silica"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 45,
    MapY: 36,
    HasMagma: false,
    HasGuardian: false,
    Detail: "Stepped mesas.",
  },
  {
    ID: "sunken_quarry",
    Name: "Sunken Quarry",
    Chapter: 2,
    MinLevel: 4,
    Tier: 2,
    Biome: "ruins",
    SecondaryBiome: "alpine",
    Threat: "Moderate",
    Materials: ["Basalt Ore"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 53,
    MapY: 66,
    HasMagma: false,
    HasGuardian: false,
    Detail: "Flooded galleries.",
  },
  {
    ID: "fungal_abyss",
    Name: "Fungal Abyss",
    Chapter: 3,
    MinLevel: 6,
    Tier: 3,
    Biome: "cavern",
    SecondaryBiome: "ruins",
    Threat: "High",
    Materials: ["Bio-Spores"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 68,
    MapY: 52,
    HasMagma: false,
    HasGuardian: true,
    Detail: "Dark caverns.",
  },
  {
    ID: "cinder_caldera",
    Name: "Cinder Caldera",
    Chapter: 3,
    MinLevel: 7,
    Tier: 3,
    Biome: "volcanic",
    SecondaryBiome: "canyon",
    Threat: "High",
    Materials: ["Abyssal Alloy"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 78,
    MapY: 28,
    HasMagma: true,
    HasGuardian: true,
    Detail: "Active magma.",
  },
  {
    ID: "blackout_citadel",
    Name: "Blackout Citadel",
    Chapter: 4,
    MinLevel: 8,
    Tier: 3,
    Biome: "ruins",
    SecondaryBiome: "volcanic",
    Threat: "Extreme",
    Materials: ["Rift Shards"],
    POIs: ["a", "b", "c", "d", "e", "f"],
    MapX: 87,
    MapY: 62,
    HasMagma: true,
    HasGuardian: true,
    Detail: "Ruined megastructure.",
  },
];

test("sectorLockedReason gates by career level and unlocks all in P2P", () => {
  assert.equal(sectorLockedReason(sectors[0], 1, false), "");
  for (const s of sectors.slice(1)) {
    assert.equal(
      sectorLockedReason(s, 1, false),
      "Requires Real Level " + s.MinLevel,
    );
    assert.equal(sectorLockedReason(s, 1, true), "");
  }
  for (const s of sectors) {
    assert.equal(sectorLockedReason(s, 8, false), "");
  }
});

test("formatPopBand allows only fuzzy labels and hides raw counts", () => {
  assert.equal(formatPopBand("Quiet"), "Quiet");
  assert.equal(formatPopBand("Active"), "Active");
  assert.equal(formatPopBand("Contested"), "Contested");
  assert.equal(formatPopBand(undefined), "Quiet");
  assert.equal(formatPopBand(""), "Quiet");
  assert.equal(formatPopBand("7 pilots"), "Quiet");
  assert.equal(formatPopBand("3"), "Quiet");
});

test("resolveSectorSelection preserves unlocked choice and falls back cleanly", () => {
  assert.equal(
    resolveSectorSelection(sectors, "blackout_citadel", 1, false),
    "outer_ridge",
  );
  assert.equal(
    resolveSectorSelection(sectors, "unknown_sector", 4, false),
    "outer_ridge",
  );
  assert.equal(resolveSectorSelection(sectors, "", 1, false), "outer_ridge");
  assert.equal(
    resolveSectorSelection(sectors, "red_mesa", 3, false),
    "red_mesa",
  );
  assert.equal(
    resolveSectorSelection(sectors, "blackout_citadel", 1, true),
    "blackout_citadel",
  );
  assert.equal(resolveSectorSelection([], "outer_ridge", 1, false), "");
});

test("resolvePreviewSector keeps locked preview and resets on unlock or context shift", () => {
  assert.equal(
    resolvePreviewSector(
      sectors,
      "blackout_citadel",
      "outer_ridge",
      1,
      false,
      false,
    ),
    "blackout_citadel",
  );
  // Leveling up unlocks the previewed sector while activeId is still outer_ridge.
  assert.equal(
    resolvePreviewSector(
      sectors,
      "blackout_citadel",
      "outer_ridge",
      8,
      false,
      false,
    ),
    "outer_ridge",
  );
  // Switching to P2P sets contextChanged=true and snaps back to activeId.
  assert.equal(
    resolvePreviewSector(
      sectors,
      "blackout_citadel",
      "outer_ridge",
      1,
      true,
      true,
    ),
    "outer_ridge",
  );
  // Unknown preview or active change resets to activeId.
  assert.equal(
    resolvePreviewSector(sectors, "removed", "outer_ridge", 1, false, false),
    "outer_ridge",
  );
  assert.equal(
    resolvePreviewSector(sectors, "outer_ridge", "red_mesa", 3, false, true),
    "red_mesa",
  );
  assert.equal(
    resolvePreviewSector([], "outer_ridge", "outer_ridge", 1, false, false),
    "",
  );
});

test("hasMagma respects sector metadata before Tier fallback", () => {
  assert.equal(
    hasMagma({
      Real: true,
      Tier: 3,
      SectorID: "fungal_abyss",
      Sectors: sectors,
    }),
    false,
  );
  assert.equal(
    hasMagma({
      Real: true,
      Tier: 3,
      SectorID: "cinder_caldera",
      Sectors: sectors,
    }),
    true,
  );
  assert.equal(
    hasMagma({
      Real: true,
      Tier: 3,
      SectorID: "blackout_citadel",
      Sectors: sectors,
    }),
    true,
  );
  assert.equal(hasMagma({ Real: false, Tier: 1 }), true);
  assert.equal(hasMagma({ Real: true, Tier: 2 }), false);
  assert.equal(hasMagma({ Real: true, Tier: 3 }), true);
});
