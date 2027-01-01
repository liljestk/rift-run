// Weapon Mod and Elemental Armor Lining bench rendered inside #hideout-hub.
import { M3_MAT_ORDER, matDisplayName, stationLevel } from "./m3_calc";
import { node } from "./recipe";
import type { Frame } from "./scene";

export type M3Send = (work: string, target: string) => void;
const MOD_SLOTS = ["Barrel", "Mag", "Optic", "Masterwork"] as const;
let selectedTool = 0;
let selectedArmor = 0;

function costStrip(f: Frame, amber: number, mats: number[]): HTMLElement {
  const wrap = node("div", "", "m3-costs");
  wrap.append(
    node("span", `${amber} ◆`, f.Bank < amber ? "m3-cost short" : "m3-cost"),
  );
  const bank = f.Career?.MatBank ?? [];
  M3_MAT_ORDER.forEach((_, i) => {
    const need = mats[i] ?? 0;
    if (need > 0) {
      const have = bank[i] ?? 0;
      const cls = have < need ? "m3-cost short" : "m3-cost";
      wrap.append(node("span", `${matDisplayName(f, i)} ${have}/${need}`, cls));
    }
  });
  return wrap;
}

function ownedIds(
  arr: number[] | undefined,
  ok: (id: number, q: number) => boolean,
): number[] {
  const out: number[] = [];
  (arr ?? []).forEach((q, i) => {
    if (ok(i, q ?? 0)) {
      out.push(i);
    }
  });
  return out;
}

function modCopyFor(f: Frame, kind: "weapon" | "armor", itemID: number) {
  return (f.Career?.ModCopies ?? []).find(
    (mc) => mc.Kind === kind && mc.ItemID === itemID,
  );
}

function installReason(
  f: Frame,
  isSet: boolean,
  lvHave: number,
  lvNeed: number,
  lvLabel: string,
  amber: number,
  mats: number[],
): string {
  if (isSet) {
    return "Installed";
  }
  if (lvHave < lvNeed) {
    return `${lvLabel} Lv ${lvNeed}`;
  }
  if (f.Bank < amber) {
    return `Need ${amber} ◆`;
  }
  const bank = f.Career?.MatBank ?? [];
  const shortIdx = M3_MAT_ORDER.findIndex(
    (_, i) => (mats[i] ?? 0) > (bank[i] ?? 0),
  );
  if (shortIdx >= 0) {
    return `Need ${mats[shortIdx]} ${matDisplayName(f, shortIdx)}`;
  }
  return "";
}

type OptionProps = {
  f: Frame;
  name: string;
  tag: string;
  detail: string;
  amber: number;
  mats: number[];
  isSet: boolean;
  reason: string;
  action: string;
  busy: boolean;
  onClick: () => void;
};

function optionCard(p: OptionProps): HTMLElement {
  const card = node("div", "", "m3-card");
  if (p.isSet) {
    card.dataset.active = "true";
  }
  const head = node("div", "", "m3-card-head");
  head.append(node("strong", p.name), node("span", p.tag, "m3-tag"));
  const btn = node(
    "button",
    p.reason || p.action,
    p.reason ? "" : "btn-primary",
  );
  btn.type = "button";
  btn.disabled = p.busy || Boolean(p.reason);
  btn.onclick = p.onClick;
  card.append(
    head,
    node("p", p.detail, "m3-detail"),
    costStrip(p.f, p.amber, p.mats),
    btn,
  );
  return card;
}

function makeSelect(
  aria: string,
  opts: [number, string][],
  value: number,
  onPick: (id: number) => void,
): HTMLSelectElement {
  const sel = node("select");
  sel.setAttribute("aria-label", aria);
  opts.forEach(([id, label]) => sel.add(new Option(label, String(id))));
  sel.value = String(value);
  sel.onchange = () => onPick(Number(sel.value));
  return sel;
}

function slotChip(text: string, filled: boolean): HTMLElement {
  const chip = node("span", text, "m3-slot-chip");
  if (filled) {
    chip.dataset.filled = "true";
  }
  return chip;
}

function weaponModGrid(f: Frame, slots: string[], busy: boolean, send: M3Send) {
  const grid = node("div", "", "m3-grid");
  const lv = stationLevel(f.Career, 1);
  for (const mod of f.Hideout?.Mods ?? []) {
    const isSet = (slots[mod.Slot] ?? "") === mod.ID;
    const reason = installReason(
      f,
      isSet,
      lv,
      mod.ArmoryLv,
      "Armory",
      mod.Amber,
      mod.Mats,
    );
    const tag = MOD_SLOTS[mod.Slot] ?? `Slot ${mod.Slot}`;
    const onClick = () => send("install_mod", `${selectedTool}:${mod.ID}`);
    grid.append(
      optionCard({
        f,
        name: mod.Name,
        tag,
        detail: mod.Detail,
        amber: mod.Amber,
        mats: mod.Mats,
        isSet,
        reason,
        action: "Install Mod",
        busy,
        onClick,
      }),
    );
  }
  return grid;
}

function buildWeaponSection(
  f: Frame,
  busy: boolean,
  send: M3Send,
  redraw: () => void,
): HTMLElement {
  const sec = node("section", "", "m3-sub");
  sec.append(node("h3", "Weapon Mod Bench"));
  const ids = ownedIds(
    f.Stash,
    (id, q) => id >= 2 && id !== f.RealStarter && q > 0 && Boolean(f.Tools[id]),
  );
  if (!ids.length) {
    sec.append(
      node("p", "Extract or build a physical weapon to fit mods.", "m3-empty"),
    );
    return sec;
  }
  selectedTool = ids.includes(selectedTool) ? selectedTool : ids[0];
  const opts: [number, string][] = ids.map((id) => [
    id,
    `${f.Tools[id].Grade} ${f.Tools[id].Name} (×${f.Stash[id]})`,
  ]);
  const select = makeSelect("Weapon to mod", opts, selectedTool, (v) => {
    selectedTool = v;
    redraw();
  });
  const slots = modCopyFor(f, "weapon", selectedTool)?.Mods ?? ["", "", "", ""];
  const slotRow = node("div", "", "m3-slot-strip");
  MOD_SLOTS.forEach((lbl, i) => {
    const nm = f.Hideout?.Mods.find((m) => m.ID === slots[i])?.Name ?? "Empty";
    slotRow.append(slotChip(`${lbl}: ${nm}`, Boolean(slots[i])));
  });
  sec.append(select, slotRow, weaponModGrid(f, slots, busy, send));
  return sec;
}

function liningGrid(f: Frame, curLining: string, busy: boolean, send: M3Send) {
  const grid = node("div", "", "m3-grid");
  const lv = stationLevel(f.Career, 2);
  for (const lin of f.Hideout?.Linings ?? []) {
    const isSet = curLining === lin.ID;
    const reason = installReason(
      f,
      isSet,
      lv,
      lin.FabLv,
      "Fab",
      lin.Amber,
      lin.Mats,
    );
    const onClick = () => send("install_lining", `${selectedArmor}:${lin.ID}`);
    grid.append(
      optionCard({
        f,
        name: lin.Name,
        tag: `Fab Lv ${lin.FabLv}`,
        detail: lin.Detail,
        amber: lin.Amber,
        mats: lin.Mats,
        isSet,
        reason,
        action: "Install Lining",
        busy,
        onClick,
      }),
    );
  }
  return grid;
}

function buildLiningSection(
  f: Frame,
  busy: boolean,
  send: M3Send,
  redraw: () => void,
): HTMLElement {
  const sec = node("section", "", "m3-sub");
  sec.append(node("h3", "Elemental Armor Lining Bench"));
  const ids = ownedIds(
    f.Locker,
    (i, q) => q > 0 && Boolean(f.ArmorShop[i]),
  ).map((i) => i + 1);
  if (!ids.length) {
    sec.append(
      node("p", "Extract or craft an armor plate to fit linings.", "m3-empty"),
    );
    return sec;
  }
  selectedArmor = ids.includes(selectedArmor) ? selectedArmor : ids[0];
  const opts: [number, string][] = ids.map((id) => {
    const a = f.ArmorShop[id - 1];
    return [id, `${a.Grade} ${a.Name} (×${f.Locker[id - 1]})`];
  });
  const select = makeSelect("Armor to line", opts, selectedArmor, (v) => {
    selectedArmor = v;
    redraw();
  });
  const curLining = modCopyFor(f, "armor", selectedArmor)?.Lining ?? "";
  const curName =
    f.Hideout?.Linings.find((l) => l.ID === curLining)?.Name ?? "None";
  const badge = node("div", "", "m3-slot-strip");
  badge.append(slotChip(`Installed Lining: ${curName}`, Boolean(curLining)));
  sec.append(select, badge, liningGrid(f, curLining, busy, send));
  return sec;
}

export function renderModBench(
  f: Frame,
  host: HTMLElement,
  send: M3Send,
  busy: boolean,
  redraw: () => void,
) {
  host.replaceChildren(
    buildWeaponSection(f, busy, send, redraw),
    buildLiningSection(f, busy, send, redraw),
  );
}
