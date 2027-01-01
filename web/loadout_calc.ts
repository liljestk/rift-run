// Pure Node-testable Paper-Doll stat math, Armory Stash builder, and Overflow helpers.
import type { LootCatalog } from "./catalog";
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

export const packCapacityFor = (t = 1) =>
  t >= 4 ? 20 : t === 3 ? 17 : t === 2 ? 14 : 10;
export const secureCapacityFor = (t = 1) => (t >= 2 ? 2 : 1);
export const stashCapFor = (lv = 1) =>
  [40, 65, 95, 130, 180][Math.max(1, Math.min(5, lv)) - 1];
export const cutterDigTierLabel = (t = 1) =>
  t >= 3
    ? "Mk III · Tier 3 + Vault Seal"
    : t === 2
      ? "Mk II · Tier 2 (Granite)"
      : "Mk I · Tier 1 (Clay/Rock)";
export const caveLightLabel = (lamp: boolean) =>
  lamp ? "Headlamp (1.45× Cone + Scan)" : "Standard Suit Light (1.0×)";

export function computePilotStats(
  f: Frame,
  opts: {
    gear: number;
    armor: number[];
    suit: number;
    headlamp: boolean;
    belt: number[];
    ammo: number[];
  },
) {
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
  c: LootCatalog | undefined,
  ids: string[],
  st: number[] | undefined,
  fb: number,
) =>
  (st ?? []).reduce(
    (s, q, i) =>
      q > 0 ? s + Math.ceil(q / (findDef(c, ids[i])?.StashStack || fb)) : s,
    0,
  );
const unitStash = (f: Frame) =>
  sumPos([
    ...(f.Locker ?? []),
    ...(f.Career?.Gadgets ?? []),
    f.Career?.Headlamps ?? 0,
    f.Career?.Hooks ?? 0,
    f.Career?.Keycards ?? 0,
  ]);
export function countStashUsed(f: Frame): { used: number; cap: number } {
  const c = f.Career;
  const w = (f.Stash ?? []).reduce(
    (s, q, id) => (id >= 2 && id !== f.RealStarter ? s + Math.max(0, q) : s),
    0,
  );
  const b =
    bankSlots(f.Loot, MAT_ORDER, c?.MatBank, 40) +
    bankSlots(f.Loot, CONSUMABLE_ORDER, c?.BeltStock, 12) +
    bankSlots(f.Loot, AMMO_DEFS, c?.AmmoStock, 20);
  return {
    used: w + unitStash(f) + b,
    cap: stashCapFor(Math.max(1, c?.Stations?.[1] ?? 1)),
  };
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

function pushEquip(out: StashEntry[], f: Frame) {
  const add = (e: StashEntry) => out.push(e);
  (f.Stash ?? []).forEach((q, id) => {
    const t = f.Tools?.[id];
    if (id >= 2 && id !== f.RealStarter && q > 0 && t) {
      add({
        id: `w${id}`,
        name: t.Name,
        category: "weapon",
        qty: q,
        detail: t.Detail,
        badge: t.Grade,
        color: t.Color,
        equipKind: "weapon",
        equipId: id,
      });
    }
  });
  (f.Locker ?? []).forEach((q, i) => {
    const a = f.ArmorShop?.[i];
    if (q > 0 && a) {
      add({
        id: `a${i + 1}`,
        name: `${a.Grade} ${a.Name}`,
        category: "armor",
        qty: q,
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
  pushEquip(out, f);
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

export const filterStashEntries = (es: StashEntry[], cat: StashCategory) =>
  cat === "all" ? es : es.filter((e) => e.category === cat);

export function countOverflowItems(career?: Career) {
  const items = (career?.Overflow ?? [])
    .map((item, slot) => ({ slot, item }))
    .filter(({ item }) => item && item.Qty > 0);
  return { count: items.length, items };
}

export function tryLoadBeltSlot(
  belt: [number, number, number],
  stock: number[] | undefined,
  code: number,
): { ok: true; slot: number } | { ok: false; reason: "empty" | "full" } {
  const slot = belt.indexOf(0);
  if (slot < 0) {
    return { ok: false, reason: "full" };
  }
  const owned = Math.max(0, stock?.[code - 1] ?? 0);
  const used = belt.filter((c) => c === code).length;
  if (code < 1 || code > CONSUMABLE_ORDER.length || used >= owned) {
    return { ok: false, reason: "empty" };
  }
  return { ok: true, slot };
}

export function clampDeployState(
  career: Career | undefined,
  state: DeploySelection,
): DeploySelection {
  const deployBelt: [number, number, number] = [0, 0, 0];
  state.deployBelt.forEach((code, s) => {
    if (tryLoadBeltSlot(deployBelt, career?.BeltStock, code).ok) {
      deployBelt[s] = code;
    }
  });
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
