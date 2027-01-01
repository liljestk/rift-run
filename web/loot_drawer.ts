// Pure Node-testable loot formatting, Secure Case whitelist, and sorting helpers.
// Zero runtime imports so Node --experimental-strip-types can import this module directly.
import type {
  ContainerView,
  LootCatalog,
  LootItemDef,
  PackItem,
} from "./catalog";
import type { Point } from "./scene";

export type FormattedItem = {
  name: string;
  meta: string;
  badge: string;
  color: string;
};

export type BeltLabel = {
  key: string;
  label: string;
  qty: number;
  empty: boolean;
};

const BADGES: Record<string, string> = {
  material: "MAT",
  schematic: "SAFE",
  intel: "SAFE",
  keycard: "KEY",
  ammo: "AMMO",
  tool: "TOOL",
  consumable: "BELT",
  relic: "RELIC",
};

export function sortContainersByDist(
  containers: ContainerView[],
  pos: Point,
): ContainerView[] {
  return [...containers].sort(
    (a, b) =>
      Math.hypot(a.X - pos.X, a.Y - pos.Y) -
      Math.hypot(b.X - pos.X, b.Y - pos.Y),
  );
}

export function findLootDef(
  catalog: LootCatalog | undefined,
  id: string,
): LootItemDef | undefined {
  return catalog?.Entries.find((e) => e.ID === id);
}

export function canStowInSecure(item: PackItem, cat?: LootCatalog): boolean {
  if (item.ToolID !== 0 || item.ArmorID !== 0 || item.Qty <= 0) {
    return false;
  }
  const def = findLootDef(cat, item.DefID);
  if (
    !def?.SecureAllowed ||
    !["schematic", "intel", "keycard"].includes(def.Category)
  ) {
    return false;
  }
  return !item.Category || item.Category === def.Category;
}

function formatWeapon(
  item: PackItem,
  tools?: { Name: string; Grade?: string }[],
): FormattedItem {
  const tool = tools?.[item.ToolID];
  const ammo = item.HasAmmo
    ? ` · ${item.Loaded ?? 0} / ${item.Reserve ?? 0}`
    : "";
  return {
    name: tool?.Name ?? `Weapon #${item.ToolID}`,
    meta: `${tool?.Grade ?? "Gear"}${ammo}`,
    badge: "WPN",
    color: "#ffbd66",
  };
}

function formatArmor(
  item: PackItem,
  armors?: { Name: string; Grade?: string }[],
): FormattedItem {
  const plate = armors?.[item.ArmorID - 1];
  const grade = plate?.Grade ? `${plate.Grade} ` : "";
  const name = plate ? `${grade}${plate.Name}` : `Armor #${item.ArmorID}`;
  return {
    name,
    meta: `Strength ${item.Strength}`,
    badge: "ARM",
    color: "#7fd4ff",
  };
}

function itemDetail(item: PackItem, cat: string, def?: LootItemDef): string {
  if (cat === "ammo" && def?.Power) {
    return item.HasAmmo && item.Loaded !== undefined
      ? `${item.Loaded} / ${def.Power} rds`
      : `${def.Power} rds`;
  }
  return def?.Value ? `${def.Value} ◆` : "";
}

export function formatPackItem(
  item: PackItem,
  catalog?: LootCatalog,
  tools?: { Name: string; Grade?: string }[],
  armors?: { Name: string; Grade?: string }[],
): FormattedItem {
  if (item.ToolID > 0) {
    return formatWeapon(item, tools);
  }
  if (item.ArmorID > 0) {
    return formatArmor(item, armors);
  }
  const def = findLootDef(catalog, item.DefID);
  const cat = def?.Category ?? item.Category;
  const qty = item.Qty > 1 ? `×${item.Qty}` : "";
  const extra = itemDetail(item, cat, def);
  return {
    name: def?.Name ?? item.DefID,
    meta: [qty, extra].filter(Boolean).join(" · ") || "×1",
    badge: def?.Apex ? "APEX" : (BADGES[cat] ?? "ITEM"),
    color: def?.Color ?? "#cbd6de",
  };
}

export function beltSlotLabels(
  belt: PackItem[] | undefined,
  cat?: LootCatalog,
): BeltLabel[] {
  return [0, 1, 2].map((i) => {
    const item = belt?.[i];
    if (!item?.DefID || item.Qty <= 0) {
      return { key: String(5 + i), label: "Empty", qty: 0, empty: true };
    }
    return {
      key: String(5 + i),
      label: findLootDef(cat, item.DefID)?.Name ?? item.DefID,
      qty: item.Qty,
      empty: false,
    };
  });
}
