// The locker holds copies. Only the server can consume or restore them.
import { needed, onlineCatalog } from "./rank";
import { applySupplyFee } from "./endgame_types";
import { standingSupplyPrice } from "./standing_calc";
import type { Frame } from "./scene";
import "./armor.css";
export type Protection = {
  Capacity: number;
  Armor: number[];
  Plates: number[];
};
export type Locker = {
  Locker: number[];
  ArmorShop: {
    Slot: number;
    Name: string;
    Color: string;
    Grade: string;
    Strength: number;
    Price: number;
  }[];
};
export const armorRoles = [
  "Debris/sniper guard · extra breath",
  "Gunfire & blast plating",
  "Fall, fire & lava guard",
];

// Mirrors armor.go breathLimit: 9s base plus 3-7s while an intact helmet is worn.
export function breathSeconds(me: Frame["Players"][string]) {
  if (!me.Armor[0] || !me.Plates[0]) {
    return 9;
  }
  const grade = ((me.Armor[0] - 1) % 5) + 1;
  return 11 + grade;
}

const outfits = [
  [0, 0, 0],
  [0, 0, 0],
];
export let armor = outfits[0];
export function chooseOutfit(f: Frame, rules: number) {
  armor = outfits[rules];
  const slots = document.getElementById("slots");
  slots?.replaceChildren(
    ...armor.map((_, slot) =>
      slotMenu(f, slot, rules === 0 && onlineCatalog(f)),
    ),
  );
}

export function total(f: Frame) {
  return armor.reduce(
    (sum, id) => sum + (f.ArmorShop[id - 1]?.Strength ?? 0),
    0,
  );
}
function slotMenu(f: Frame, slot: number, free: boolean) {
  const label = document.createElement("label");
  const select = document.createElement("select");
  label.textContent = f.ArmorShop[slot * 5].Name;
  label.title = armorRoles[slot];
  select.add(new Option("Empty", "0"));
  f.ArmorShop.forEach((v, i) => {
    if (v.Slot === slot && (free || f.Locker[i])) {
      const lock = free ? "" : needed(f, "a" + (i + 1));
      const option = new Option(
        v.Grade +
          " +" +
          v.Strength +
          (free ? " · Free" : " ×" + f.Locker[i]) +
          (lock ? " · " + lock : ""),
        String(i + 1),
      );
      option.disabled = !!lock;
      select.add(option);
    }
  });
  if (!free && (!f.Locker[armor[slot] - 1] || needed(f, "a" + armor[slot]))) {
    armor[slot] = 0;
  }
  select.value = String(armor[slot]);
  const equip = () => {
    armor[slot] = Number(select.value);
    label.style.borderLeftColor =
      f.ArmorShop[armor[slot] - 1]?.Color ?? "#415761";
  };
  select.onchange = equip;
  equip();
  label.append(select);
  return label;
}
export function armory(f: Frame, buy: (id: number) => void) {
  const shop = document.getElementById("plates");
  if (!shop) {
    throw Error("Armor panels missing");
  }
  shop.replaceChildren();
  const standing = f.Career?.Standing ?? 0;
  f.ArmorShop.forEach((v, i) => {
    const base = f.Workshop?.Supply["a" + (i + 1)];
    if (!base) {
      return;
    }
    const price = applySupplyFee(
      standingSupplyPrice(base, standing),
      f.Community?.ConsequenceKind,
    );
    const b = document.createElement("button");
    b.type = "button";
    b.style.borderBottom = "3px solid " + v.Color;
    b.disabled = f.Bank < price || !!needed(f, "a" + (i + 1));
    b.textContent = v.Name + " · " + price + " ◆";
    const info = document.createElement("small");
    info.textContent =
      "+" + v.Strength + " · " + armorRoles[v.Slot] + " · Owned " + f.Locker[i];
    b.append(info);
    b.onclick = () => buy(i + 1);
    shop.append(b);
  });
}
let lastVitals = "";
export function vitals(f: Frame) {
  const me = f.Players[f.ID];
  const left = me.Plates.reduce((a, b) => a + b, 0);
  const max = me.Capacity;
  const key = `${me.HP}:${me.Suit}:${left}:${max}`;
  if (key === lastVitals) {
    return;
  }
  lastVitals = key;
  const hp = document.getElementById("hp");
  const shield = document.getElementById("shield");
  if (!hp || !shield) {
    throw Error("Missing vitals");
  }
  hp.textContent = "HP " + me.HP;
  shield.textContent = "Armor " + left;
  hp.style.setProperty("--fill", (100 * me.HP) / (100 + 35 * me.Suit) + "%");
  shield.style.setProperty("--fill", (100 * left) / Math.max(1, max) + "%");
}
