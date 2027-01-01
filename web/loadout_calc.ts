// Pure Node-testable Paper-Doll stat math, Armory Stash builder, and Overflow helpers.
import type { LootCatalog, PackItem } from "./catalog";
import type { Career } from "./rank";
import type { Frame } from "./scene";

export const MAT_ORDER =
  "scrap_steel,copper_wiring,cryo_cells,sandstone_silica,bio_spores,basalt_ore,abyssal_alloy,rift_shards".split(
    ",",
  );
export const CONSUMABLE_ORDER =
  "medkit,breaching_charge,chem_flare,o2_canister,smoke_dampener".split(",");
export const AMMO_DEFS =
  "ammo_sidearm,ammo_kinetic,ammo_energy,ammo_ordnance".split(",");
export const AMMO_LABELS = ["Sidearm", "Kinetic", "Energy", "Ordnance"];
export const SCHEMATIC_ORDER =
  "schematic_pistol,schematic_rifle,schematic_energy,schematic_ordnance,schematic_cutter,encrypted_drive".split(
    ",",
  );
export const RELIC_ORDER = (
  "relic_compass,relic_signal_log,relic_rail_manifest,relic_cryo_heart," +
  "relic_radar_core,relic_desert_gyro,relic_hydro_valve,relic_quarry_seal," +
  "relic_mycelial_sample,relic_echo_prism,relic_magma_prism,relic_thermal_core," +
  "relic_citadel_cipher,relic_rift_monolith"
).split(",");

export type StashCategory =
  | "all"
  | "weapon"
  | "armor"
  | "tool"
  | "consumable"
  | "material"
  | "schematic"
  | "relic";
export type StashEntry = {
  id: string;
  name: string;
  category: Exclude<StashCategory, "all">;
  qty: number;
  detail: string;
  badge: string;
  color: string;
  equipKind?: "weapon" | "armor" | "headlamp" | "belt" | "ammo";
  equipId?: number;
};
export type DeploySelection = {
  headlamp: boolean;
  deployBelt: [number, number, number];
  deployAmmo: [number, number, number, number];
};

type PilotOpts = {
  gear: number;
  armor: number[];
  suit: number;
  headlamp: boolean;
  belt: number[];
  ammo: number[];
};

export const packCapacityFor = (t = 1) =>
  t >= 4 ? 20 : t === 3 ? 17 : t === 2 ? 14 : 10;
export const secureCapacityFor = (t = 1) => (t >= 2 ? 2 : 1);
export const stashCapFor = (lv = 1) =>
  lv >= 5 ? 180 : lv === 4 ? 130 : lv === 3 ? 95 : lv === 2 ? 65 : 40;
export const cutterDigTierLabel = (t = 1) =>
  t >= 3
    ? "Mk III · Tier 3 + Vault Seal"
    : t === 2
      ? "Mk II · Tier 2 (Granite)"
      : "Mk I · Tier 1 (Clay/Rock)";
export const caveLightLabel = (lamp: boolean) =>
  lamp ? "Headlamp (1.45× Cone + Scan)" : "Standard Suit Light (1.0×)";

export function computePilotStats(f: Frame, opts: PilotOpts) {
  const packTier = Math.max(1, f.Career?.PackTier ?? 1);
  const secureTier = Math.max(1, f.Career?.SecureTier ?? 1);
  const cutterTier = Math.max(1, f.Career?.CutterTier ?? 1);
  return {
    hp: 100 + 35 * Math.max(0, opts.suit),
    armor: opts.armor.reduce(
      (s, id) => s + (f.ArmorShop[id - 1]?.Strength ?? 0),
      0,
    ),
    packSlots: packCapacityFor(packTier),
    packTier,
    secureSlots: secureCapacityFor(secureTier),
    secureTier,
    cutterTier,
    maxDigTier: cutterDigTierLabel(cutterTier),
    caveLight: caveLightLabel(opts.headlamp),
    beltLoaded: opts.belt.filter((v) => v > 0).length,
    ammoBoxes: opts.ammo.reduce((s, v) => s + Math.max(0, v), 0),
  };
}

const findDef = (cat: LootCatalog | undefined, id: string) =>
  cat?.Entries.find((e) => e.ID === id);
const sumPos = (arr?: number[]) =>
  (arr ?? []).reduce((s, q) => s + Math.max(0, q ?? 0), 0);
const bankSlots = (
  cat: LootCatalog | undefined,
  ids: string[],
  stock: number[] | undefined,
  fb: number,
) =>
  (stock ?? []).reduce((s, q, i) => {
    const cap = findDef(cat, ids[i])?.StashStack || fb;
    return q > 0 ? s + Math.ceil(q / cap) : s;
  }, 0);

export function countStashUsed(f: Frame): { used: number; cap: number } {
  const c = f.Career;
  const weapons = (f.Stash ?? []).reduce(
    (s, q, id) => (id >= 2 && id !== f.RealStarter ? s + Math.max(0, q) : s),
    0,
  );
  const tools = Math.max(0, c?.Headlamps ?? 0) + Math.max(0, c?.Hooks ?? 0);
  const mats = bankSlots(f.Loot, MAT_ORDER, c?.MatBank, 40);
  const cons = bankSlots(f.Loot, CONSUMABLE_ORDER, c?.BeltStock, 12);
  const ammo = bankSlots(f.Loot, AMMO_DEFS, c?.AmmoStock, 20);
  const used =
    weapons +
    sumPos(f.Locker) +
    sumPos(c?.Gadgets) +
    tools +
    Math.max(0, c?.Keycards ?? 0) +
    mats +
    cons +
    ammo;
  return { used, cap: stashCapFor(1) };
}

type Group = [
  string[],
  StashEntry["category"],
  string,
  string,
  ("belt" | "ammo" | "headlamp")?,
];

const GROUPS: Record<string, Group> = {
  lamp: [["headlamp"], "tool", "TOOL", "#ffe89e", "headlamp"],
  hook: [["grapple_winch"], "tool", "TOOL", "#90e4ff"],
  key: [["vault_keycard"], "tool", "KEY", "#ffdf5e"],
  belt: [CONSUMABLE_ORDER, "consumable", "BELT", "#68ffb3", "belt"],
  ammo: [AMMO_DEFS, "consumable", "AMMO", "#c9d496", "ammo"],
  mat: [MAT_ORDER, "material", "MAT", "#9aa8b4"],
  sch: [SCHEMATIC_ORDER, "schematic", "UNLOCKED", "#64e8ff"],
  rel: [RELIC_ORDER, "relic", "RELIC", "#ffca66"],
};

function qtyAt(vals: number[] | number | undefined, i: number): number {
  if (typeof vals === "number") {
    return (vals & (1 << i)) !== 0 ? 1 : 0;
  }
  return vals?.[i] ?? 0;
}

function makeGroupEntry(
  cat: LootCatalog | undefined,
  id: string,
  qty: number,
  g: Group,
  i: number,
): StashEntry {
  const [, category, badge, color, kind] = g;
  const d = findDef(cat, id);
  const equipId = kind === "belt" || kind === "headlamp" ? i + 1 : i;
  return {
    id,
    name: d?.Name ?? id,
    category,
    qty,
    detail: d?.Detail ?? category,
    badge: category === "relic" && d?.Apex ? "APEX" : badge,
    color: d?.Color ?? color,
    ...(kind ? { equipKind: kind, equipId } : {}),
  };
}

function addGroup(
  out: StashEntry[],
  cat: LootCatalog | undefined,
  g: Group,
  vals: number[] | number | undefined,
) {
  g[0].forEach((id, i) => {
    const qty = qtyAt(vals, i);
    if (qty > 0) {
      out.push(makeGroupEntry(cat, id, qty, g, i));
    }
  });
}

function addGear(out: StashEntry[], f: Frame) {
  (f.Stash ?? []).forEach((qty, id) => {
    const t = f.Tools?.[id];
    if (id >= 2 && id !== f.RealStarter && qty > 0 && t) {
      out.push({
        id: `w${id}`,
        name: t.Name,
        category: "weapon",
        qty,
        detail: t.Detail,
        badge: t.Grade,
        color: t.Color,
        equipKind: "weapon",
        equipId: id,
      });
    }
  });
  (f.Locker ?? []).forEach((qty, i) => {
    const a = f.ArmorShop?.[i];
    if (qty > 0 && a) {
      out.push({
        id: `a${i + 1}`,
        name: `${a.Grade} ${a.Name}`,
        category: "armor",
        qty,
        detail: `+${a.Strength} armor`,
        badge: a.Grade,
        color: a.Color,
        equipKind: "armor",
        equipId: i + 1,
      });
    }
  });
}

export function buildStashEntries(f: Frame): StashEntry[] {
  const c = f.Career;
  const out: StashEntry[] = [];
  addGear(out, f);
  addGroup(out, f.Loot, GROUPS.lamp, [c?.Headlamps ?? 0]);
  addGroup(out, f.Loot, GROUPS.hook, [c?.Hooks ?? 0]);
  addGroup(out, f.Loot, GROUPS.key, [c?.Keycards ?? 0]);
  addGroup(out, f.Loot, GROUPS.belt, c?.BeltStock);
  addGroup(out, f.Loot, GROUPS.ammo, c?.AmmoStock);
  addGroup(out, f.Loot, GROUPS.mat, c?.MatBank);
  addGroup(out, f.Loot, GROUPS.sch, c?.SchematicMask ?? 0);
  addGroup(out, f.Loot, GROUPS.rel, c?.RelicMask ?? 0);
  return out;
}

export const filterStashEntries = (
  entries: StashEntry[],
  category: StashCategory,
) =>
  category === "all" ? entries : entries.filter((e) => e.category === category);

export function countOverflowItems(career?: Career) {
  const items: { slot: number; item: PackItem }[] = [];
  (career?.Overflow ?? []).forEach((item, slot) => {
    if (item && item.Qty > 0) {
      items.push({ slot, item });
    }
  });
  return { count: items.length, items };
}

export function clampDeployState(
  career: Career | undefined,
  state: DeploySelection,
): DeploySelection {
  const rem = (career?.BeltStock ?? []).map((n) => Math.max(0, n));
  const deployBelt = [0, 1, 2].map((s) => {
    const code = state.deployBelt[s] ?? 0;
    const valid =
      code >= 1 && code <= CONSUMABLE_ORDER.length && (rem[code - 1] ?? 0) > 0;
    if (valid) {
      rem[code - 1] -= 1;
      return code;
    }
    return 0;
  }) as [number, number, number];
  const deployAmmo = [0, 1, 2, 3].map((cal) =>
    Math.min(
      4,
      Math.max(0, career?.AmmoStock?.[cal] ?? 0),
      Math.max(0, state.deployAmmo[cal] ?? 0),
    ),
  ) as [number, number, number, number];
  return {
    headlamp: state.headlamp && (career?.Headlamps ?? 0) > 0,
    deployBelt,
    deployAmmo,
  };
}
