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
import {
  buildStashEntries,
  clampDeployState,
  computePilotStats,
  countOverflowItems,
  countStashUsed,
  filterStashEntries,
  tryLoadBeltSlot,
} from "../web/loadout_calc.ts";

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

const fullLootCatalog = {
  Version: 1,
  Entries: [
    ...sampleCatalog.Entries,
    {
      ID: "breaching_charge",
      Name: "Breaching Charge",
      Category: "consumable",
      Detail: "Breaches vault seals.",
      Color: "#ff8366",
      StackMax: 2,
      StashStack: 12,
      Value: 7,
      Power: 6,
    },
    {
      ID: "ammo_sidearm",
      Name: "Sidearm Ammo Box",
      Category: "ammo",
      Caliber: "sidearm",
      Detail: "8 light rounds.",
      Color: "#f5d78e",
      StackMax: 2,
      StashStack: 20,
      Value: 2,
      Power: 8,
    },
  ],
};

function makeLoadoutFrame(overrides = {}) {
  const stash = new Array(341).fill(0);
  stash[2] = 1;
  stash[340] = 0;
  return {
    RealStarter: 340,
    Tools: Array.from({ length: 341 }, (_, i) => ({
      Name: i === 2 ? "Pulse Rifle" : i === 340 ? "Handgun" : `Tool ${i}`,
      Grade: i === 2 ? "Uncommon" : "Common",
      Detail: i === 2 ? "Burst rifle" : "Starter",
      Color: "#6cd9ff",
    })),
    Stash: stash,
    Locker: [1, 0, 2],
    ArmorShop: [
      { Slot: 0, Name: "Helmet", Grade: "Common", Strength: 20, Color: "#9ad" },
      { Slot: 1, Name: "Vest", Grade: "Common", Strength: 35, Color: "#9ad" },
      {
        Slot: 2,
        Name: "Boots",
        Grade: "Uncommon",
        Strength: 25,
        Color: "#6f9",
      },
    ],
    Loot: fullLootCatalog,
    Career: {
      RealXP: 100,
      ActiveTicks: 0,
      Cores: 1,
      Hooks: 1,
      Pinned: "",
      Research: [],
      Gadgets: [1, 0, 0],
      Headlamps: 2,
      Keycards: 1,
      PackTier: 1,
      CutterTier: 1,
      SecureTier: 1,
      MatBank: [41, 0, 0, 0, 0, 0, 0, 0],
      BeltStock: [2, 1, 0, 0, 0],
      AmmoStock: [1, 21, 0, 0],
      SchematicMask: 0b000010,
      RelicMask: 1 << 10,
      Overflow: [],
    },
    ...overrides,
  };
}

test("computePilotStats reflects suit HP, armor total, tiers, dig label and cave light", () => {
  const f = makeLoadoutFrame();
  const base = computePilotStats(f, {
    gear: 0,
    armor: [1, 0, 3],
    suit: 0,
    headlamp: false,
    belt: [1, 0, 2],
    ammo: [1, 2, 0, 0],
  });
  assert.deepEqual(base, {
    hp: 100,
    armor: 45,
    packSlots: 10,
    packTier: 1,
    secureSlots: 1,
    secureTier: 1,
    cutterTier: 1,
    maxDigTier: "Mk I · Tier 1 (Clay/Rock)",
    caveLight: "Standard Suit Light (1.0×)",
    beltLoaded: 2,
    ammoBoxes: 3,
  });

  const upgraded = computePilotStats(
    makeLoadoutFrame({
      Career: {
        ...f.Career,
        PackTier: 4,
        CutterTier: 3,
        SecureTier: 2,
      },
    }),
    {
      gear: 2,
      armor: [1, 0, 0],
      suit: 1,
      headlamp: true,
      belt: [1, 2, 1],
      ammo: [0, 4, 0, 0],
    },
  );
  assert.equal(upgraded.hp, 135);
  assert.equal(upgraded.armor, 20);
  assert.equal(upgraded.packSlots, 20);
  assert.equal(upgraded.secureSlots, 2);
  assert.equal(upgraded.maxDigTier, "Mk III · Tier 3 + Vault Seal");
  assert.equal(upgraded.caveLight, "Headlamp (1.45× Cone + Scan)");
  assert.equal(upgraded.beltLoaded, 3);
  assert.equal(upgraded.ammoBoxes, 4);

  const mid = computePilotStats(
    makeLoadoutFrame({
      Career: { ...f.Career, PackTier: 3, CutterTier: 2 },
    }),
    { gear: 0, armor: [], suit: 0, headlamp: false, belt: [], ammo: [] },
  );
  assert.equal(mid.packSlots, 17);
  assert.equal(mid.maxDigTier, "Mk II · Tier 2 (Granite)");
});

test("buildStashEntries and filterStashEntries cover all stash categories", () => {
  const f = makeLoadoutFrame();
  const all = buildStashEntries(f);
  const byCat = (cat) => filterStashEntries(all, cat);

  assert.equal(byCat("all").length, all.length);
  assert.equal(byCat("weapon").length, 1);
  assert.equal(byCat("weapon")[0].equipKind, "weapon");
  assert.equal(byCat("weapon")[0].equipId, 2);

  assert.equal(byCat("armor").length, 2);
  assert.equal(byCat("armor")[0].equipKind, "armor");
  assert.equal(byCat("armor")[0].equipId, 1);

  assert.deepEqual(
    byCat("tool").map((e) => e.id),
    ["headlamp", "grapple_winch", "vault_keycard"],
  );
  assert.equal(byCat("tool")[0].equipKind, "headlamp");

  const consumables = byCat("consumable");
  assert.equal(consumables.length, 4);
  assert.deepEqual(
    consumables.map((e) => [e.id, e.equipKind, e.equipId]),
    [
      ["medkit", "belt", 1],
      ["breaching_charge", "belt", 2],
      ["ammo_sidearm", "ammo", 0],
      ["ammo_kinetic", "ammo", 1],
    ],
  );

  assert.equal(byCat("material").length, 1);
  assert.equal(byCat("material")[0].name, "Scrap Steel");
  assert.equal(byCat("material")[0].qty, 41);

  assert.equal(byCat("schematic").length, 1);
  assert.equal(byCat("schematic")[0].name, "Kinetic Rifle Schematic");

  assert.equal(byCat("relic").length, 1);
  assert.equal(byCat("relic")[0].name, "Magma Prism");
  assert.equal(byCat("relic")[0].badge, "APEX");
});

test("countOverflowItems skips empty slots and preserves original indices", () => {
  assert.deepEqual(countOverflowItems(undefined), { count: 0, items: [] });
  assert.deepEqual(countOverflowItems({ Overflow: [] }), {
    count: 0,
    items: [],
  });
  const res = countOverflowItems({
    Overflow: [
      { ...baseItem, Qty: 0 },
      { ...baseItem, DefID: "medkit", Category: "consumable", Qty: 2 },
      { ...baseItem, Qty: 0 },
      { ...baseItem, DefID: "scrap_steel", Category: "material", Qty: 5 },
    ],
  });
  assert.equal(res.count, 2);
  assert.deepEqual(
    res.items.map((x) => [x.slot, x.item.DefID, x.item.Qty]),
    [
      [1, "medkit", 2],
      [3, "scrap_steel", 5],
    ],
  );
});

test("countStashUsed matches server stacked slot accounting and clampDeployState enforces stock", () => {
  const f = makeLoadoutFrame();
  // 1 weapon + 3 armor + 2 headlamps + 1 hook + 1 keycard + 1 gadget
  // + ceil(41/40)=2 mat + ceil(2/12)=1 + ceil(1/12)=1 belt + ceil(1/20)=1 + ceil(21/20)=2 ammo = 16
  assert.deepEqual(countStashUsed(f), { used: 16, cap: 40 });

  const clamped = clampDeployState(
    {
      ...f.Career,
      Headlamps: 0,
      BeltStock: [1, 0, 0, 0, 0],
      AmmoStock: [2, 0, 9, 0],
    },
    {
      headlamp: true,
      deployBelt: [1, 1, 2],
      deployAmmo: [4, 2, 5, 1],
    },
  );
  assert.deepEqual(clamped, {
    headlamp: false,
    deployBelt: [1, 0, 0],
    deployAmmo: [2, 0, 4, 0],
  });
});

test("tryLoadBeltSlot enforces remaining BeltStock before assigning a belt slot", () => {
  const stock = [1, 2, 0, 0, 0];
  assert.deepEqual(tryLoadBeltSlot([0, 0, 0], stock, 1), { ok: true, slot: 0 });
  assert.deepEqual(tryLoadBeltSlot([1, 0, 0], stock, 1), {
    ok: false,
    reason: "empty",
  });
  assert.deepEqual(tryLoadBeltSlot([1, 0, 0], stock, 2), { ok: true, slot: 1 });
  assert.deepEqual(tryLoadBeltSlot([1, 2, 0], stock, 2), { ok: true, slot: 2 });
  assert.deepEqual(tryLoadBeltSlot([1, 2, 2], stock, 2), {
    ok: false,
    reason: "full",
  });
  assert.deepEqual(tryLoadBeltSlot([0, 0, 0], stock, 0), {
    ok: false,
    reason: "empty",
  });
  assert.deepEqual(tryLoadBeltSlot([0, 0, 0], stock, 3), {
    ok: false,
    reason: "empty",
  });
});
