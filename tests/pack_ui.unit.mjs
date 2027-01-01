import test from "node:test";
import assert from "node:assert/strict";
import {
  containerLabel,
  containerPromptSpec,
  nearestContainer,
} from "../web/loot_containers.ts";
import {
  beltSlotLabels,
  canStowInSecure,
  formatPackItem,
  sortContainersByDist,
} from "../web/loot_drawer.ts";

const sampleCatalog = {
  Version: 1,
  Entries: [
    {
      ID: "scrap_steel",
      Name: "Scrap Steel",
      Category: "material",
      Detail: "Steel plating.",
      Color: "#9aa8b4",
      StackMax: 8,
      StashStack: 40,
      Value: 2,
      SecureAllowed: false,
      Apex: false,
    },
    {
      ID: "schematic_rifle",
      Name: "Kinetic Rifle Schematic",
      Category: "schematic",
      Detail: "Blueprint.",
      Color: "#64e8ff",
      StackMax: 1,
      StashStack: 1,
      Value: 10,
      SecureAllowed: true,
      Apex: false,
    },
    {
      ID: "encrypted_drive",
      Name: "Encrypted Field Drive",
      Category: "intel",
      Detail: "Survey telemetry.",
      Color: "#9ef7c2",
      StackMax: 1,
      StashStack: 1,
      Value: 10,
      SecureAllowed: true,
      Apex: false,
    },
    {
      ID: "vault_keycard",
      Name: "Vault Keycard",
      Category: "keycard",
      Detail: "Opens armored caches.",
      Color: "#ffdf5e",
      StackMax: 1,
      StashStack: 1,
      Value: 15,
      SecureAllowed: true,
      Apex: false,
    },
    {
      ID: "ammo_kinetic",
      Name: "Kinetic Ammo Box",
      Category: "ammo",
      Caliber: "kinetic",
      Detail: "24 rounds.",
      Color: "#c9d496",
      StackMax: 2,
      StashStack: 20,
      Value: 3,
      Power: 24,
      SecureAllowed: false,
      Apex: false,
    },
    {
      ID: "medkit",
      Name: "Field Medkit",
      Category: "consumable",
      Detail: "Restores 45 HP.",
      Color: "#68ffb3",
      StackMax: 2,
      StashStack: 12,
      Value: 4,
      Power: 45,
      SecureAllowed: false,
      Apex: false,
    },
    {
      ID: "chem_flare",
      Name: "Chem Flare",
      Category: "consumable",
      Detail: "30s cave flare.",
      Color: "#ff73b8",
      StackMax: 3,
      StashStack: 12,
      Value: 3,
      Power: 30,
      SecureAllowed: false,
      Apex: false,
    },
    {
      ID: "relic_magma_prism",
      Name: "Magma Prism",
      Category: "relic",
      Detail: "Apex lens.",
      Color: "#ff8f5c",
      StackMax: 1,
      StashStack: 1,
      Value: 34,
      SecureAllowed: false,
      Apex: true,
    },
    {
      ID: "headlamp",
      Name: "Tactical Headlamp",
      Category: "tool",
      Detail: "Wide cave beam.",
      Color: "#ffe89e",
      StackMax: 1,
      StashStack: 1,
      Value: 8,
      Power: 1,
      SecureAllowed: false,
      Apex: false,
    },
  ],
};

const baseItem = {
  DefID: "",
  Category: "",
  ToolID: 0,
  ArmorID: 0,
  Qty: 1,
  Strength: 0,
  Mods: ["", "", "", ""],
  Lining: "",
};

const sampleContainers = [
  {
    ID: 1,
    Kind: "toolbox",
    X: 19,
    Y: 10,
    Locked: false,
    KeyID: "",
    Items: [
      { ...baseItem, DefID: "scrap_steel", Category: "material", Qty: 2 },
    ],
    Corpse: false,
  },
  {
    ID: 2,
    Kind: "vault_safe",
    X: 13,
    Y: 10,
    Locked: true,
    KeyID: "vault_keycard",
    Items: [{ ...baseItem, DefID: "relic_magma_prism", Category: "relic" }],
    Corpse: false,
  },
  {
    ID: 3,
    Kind: "ammo_tin",
    X: 11,
    Y: 10,
    Locked: false,
    KeyID: "",
    Items: [],
    Corpse: false,
  },
  {
    ID: 4,
    Kind: "pilot_pack",
    X: 14,
    Y: 14,
    Locked: false,
    KeyID: "",
    Items: [{ ...baseItem, DefID: "medkit", Category: "consumable" }],
    Corpse: true,
  },
];

test("sortContainersByDist sorts ascending without mutating input", () => {
  const sorted = sortContainersByDist(sampleContainers, { X: 10, Y: 10 });
  assert.deepEqual(
    sorted.map((c) => c.ID),
    [3, 2, 4, 1],
  );
  assert.deepEqual(
    sampleContainers.map((c) => c.ID),
    [1, 2, 3, 4],
  );
});

test("nearestContainer filters empty containers and max distance", () => {
  const frame = {
    ID: "p1",
    Players: { p1: { X: 10, Y: 10, Status: "live" } },
    Containers: sampleContainers,
  };
  assert.equal(nearestContainer(frame, 6.0)?.ID, 2);
  assert.equal(nearestContainer(frame, 2.5), undefined);
  assert.equal(
    nearestContainer({ ...frame, Containers: [sampleContainers[2]] }, 6.0),
    undefined,
  );
  assert.equal(
    nearestContainer(
      { ...frame, Players: { p1: { X: 10, Y: 10, Status: "spectating" } } },
      6.0,
    ),
    undefined,
  );
});

test("containerLabel names all eight grounded container kinds", () => {
  const expected = {
    toolbox: "Toolbox",
    armory_case: "Armory Case",
    ore_seam: "Ore Seam",
    server_rack: "Server Rack",
    medical_pouch: "Medical Pouch",
    ammo_tin: "Ammo Tin",
    vault_safe: "Vault Safe",
    pilot_pack: "Pilot Pack",
  };
  for (const [kind, label] of Object.entries(expected)) {
    assert.equal(containerLabel(kind), label);
  }
  assert.equal(containerLabel("mystery_box"), "Container");
});

test("containerPromptSpec suppresses [F] prompt on touch and labels desktop containers", () => {
  assert.equal(containerPromptSpec(sampleContainers[0], true), undefined);
  assert.equal(containerPromptSpec(sampleContainers[1], true), undefined);
  assert.deepEqual(containerPromptSpec(sampleContainers[0], false), {
    key: "F",
    text: "Toolbox",
    accent: "#78f2ff",
  });
  assert.deepEqual(containerPromptSpec(sampleContainers[1], false), {
    key: "F",
    text: "Locked · Keycard",
    accent: "#ff5e82",
  });
  assert.deepEqual(containerPromptSpec(sampleContainers[3], false), {
    key: "F",
    text: "Pilot Pack",
    accent: "#ffd263",
  });
});

test("formatPackItem formats weapons, armor, ammo, materials, consumables, schematics and relics", () => {
  const tools = [
    { Name: "Handgun", Grade: "Common" },
    { Name: "Viper", Grade: "Rare" },
  ];
  const armors = [{ Name: "Plate Vest", Grade: "Uncommon" }];
  const weapon = formatPackItem(
    {
      ...baseItem,
      DefID: "weapon",
      Category: "weapon",
      ToolID: 1,
      Loaded: 6,
      Reserve: 18,
      HasAmmo: true,
    },
    sampleCatalog,
    tools,
    armors,
  );
  assert.equal(weapon.name, "Viper");
  assert.match(weapon.meta, /Rare/);
  assert.match(weapon.meta, /6 \/ 18/);
  assert.equal(weapon.badge, "WPN");

  const armor = formatPackItem(
    {
      ...baseItem,
      DefID: "armor",
      Category: "armor",
      ArmorID: 1,
      Strength: 42,
    },
    sampleCatalog,
    tools,
    armors,
  );
  assert.equal(armor.name, "Uncommon Plate Vest");
  assert.match(armor.meta, /42/);
  assert.equal(armor.badge, "ARM");

  const ammoFull = formatPackItem(
    { ...baseItem, DefID: "ammo_kinetic", Category: "ammo", Qty: 2 },
    sampleCatalog,
  );
  assert.equal(ammoFull.name, "Kinetic Ammo Box");
  assert.match(ammoFull.meta, /×2/);
  assert.match(ammoFull.meta, /24/);
  assert.equal(ammoFull.badge, "AMMO");

  const ammoPartial = formatPackItem(
    {
      ...baseItem,
      DefID: "ammo_kinetic",
      Category: "ammo",
      Qty: 1,
      Loaded: 9,
      HasAmmo: true,
    },
    sampleCatalog,
  );
  assert.match(ammoPartial.meta, /9 \/ 24/);

  const mat = formatPackItem(
    { ...baseItem, DefID: "scrap_steel", Category: "material", Qty: 5 },
    sampleCatalog,
  );
  assert.equal(mat.name, "Scrap Steel");
  assert.match(mat.meta, /×5/);
  assert.equal(mat.badge, "MAT");

  const med = formatPackItem(
    { ...baseItem, DefID: "medkit", Category: "consumable", Qty: 2 },
    sampleCatalog,
  );
  assert.equal(med.name, "Field Medkit");
  assert.equal(med.badge, "BELT");

  const schem = formatPackItem(
    { ...baseItem, DefID: "schematic_rifle", Category: "schematic" },
    sampleCatalog,
  );
  assert.equal(schem.name, "Kinetic Rifle Schematic");
  assert.equal(schem.badge, "SAFE");

  const relic = formatPackItem(
    { ...baseItem, DefID: "relic_magma_prism", Category: "relic" },
    sampleCatalog,
  );
  assert.equal(relic.name, "Magma Prism");
  assert.equal(relic.badge, "APEX");
  assert.equal(relic.color, "#ff8f5c");
});

test("canStowInSecure accepts only schematic, intel and keycard items", () => {
  assert.equal(
    canStowInSecure(
      { ...baseItem, DefID: "schematic_rifle", Category: "schematic" },
      sampleCatalog,
    ),
    true,
  );
  assert.equal(
    canStowInSecure(
      { ...baseItem, DefID: "encrypted_drive", Category: "intel" },
      sampleCatalog,
    ),
    true,
  );
  assert.equal(
    canStowInSecure(
      { ...baseItem, DefID: "vault_keycard", Category: "keycard" },
      sampleCatalog,
    ),
    true,
  );
  assert.equal(
    canStowInSecure(
      { ...baseItem, DefID: "vault_keycard", Category: "" },
      sampleCatalog,
    ),
    true,
  );

  // Reject all disallowed categories and malformed items.
  const denied = [
    { ...baseItem, DefID: "weapon", Category: "weapon", ToolID: 2 },
    { ...baseItem, DefID: "armor", Category: "armor", ArmorID: 1 },
    { ...baseItem, DefID: "ammo_kinetic", Category: "ammo" },
    { ...baseItem, DefID: "scrap_steel", Category: "material" },
    { ...baseItem, DefID: "medkit", Category: "consumable" },
    { ...baseItem, DefID: "relic_magma_prism", Category: "relic" },
    { ...baseItem, DefID: "headlamp", Category: "tool" },
    { ...baseItem, DefID: "vault_keycard", Category: "keycard", Qty: 0 },
    { ...baseItem, DefID: "vault_keycard", Category: "keycard", ToolID: 1 },
    { ...baseItem, DefID: "vault_keycard", Category: "keycard", ArmorID: 1 },
    { ...baseItem, DefID: "vault_keycard", Category: "material" },
  ];
  for (const item of denied) {
    assert.equal(
      canStowInSecure(item, sampleCatalog),
      false,
      JSON.stringify(item),
    );
  }
  assert.equal(
    canStowInSecure({
      ...baseItem,
      DefID: "vault_keycard",
      Category: "keycard",
    }),
    false,
  );
});

test("beltSlotLabels always returns slots 5, 6 and 7", () => {
  const slots = beltSlotLabels(
    [
      { ...baseItem, DefID: "medkit", Category: "consumable", Qty: 2 },
      { ...baseItem },
      { ...baseItem, DefID: "chem_flare", Category: "consumable", Qty: 3 },
    ],
    sampleCatalog,
  );
  assert.deepEqual(slots, [
    { key: "5", label: "Field Medkit", qty: 2, empty: false },
    { key: "6", label: "Empty", qty: 0, empty: true },
    { key: "7", label: "Chem Flare", qty: 3, empty: false },
  ]);

  const empty = beltSlotLabels(undefined, sampleCatalog);
  assert.deepEqual(empty, [
    { key: "5", label: "Empty", qty: 0, empty: true },
    { key: "6", label: "Empty", qty: 0, empty: true },
    { key: "7", label: "Empty", qty: 0, empty: true },
  ]);
});
