// The locker holds copies. Only the server can consume or restore them.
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
export const armor = [0, 0, 0];
let grade = 0;
export function total(f: Frame) {
  return armor.reduce(
    (sum, id) => sum + (f.ArmorShop[id - 1]?.Strength ?? 0),
    0,
  );
}
function slotMenu(f: Frame, slot: number) {
  const label = document.createElement("label");
  const select = document.createElement("select");
  label.textContent = f.ArmorShop[slot * 5].Name;
  select.add(new Option("Empty", "0"));
  f.ArmorShop.forEach((v, i) => {
    if (v.Slot === slot && f.Locker[i]) {
      select.add(
        new Option(
          v.Grade + " +" + v.Strength + " ×" + f.Locker[i],
          String(i + 1),
        ),
      );
    }
  });
  if (!f.Locker[armor[slot] - 1]) {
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
  const slots = document.getElementById("slots");
  const shop = document.getElementById("plates");
  if (!slots || !shop) {
    throw Error("Armor panels missing");
  }
  slots.replaceChildren(...armor.map((_, slot) => slotMenu(f, slot)));
  const select = document.createElement("select");
  select.setAttribute("aria-label", "Armor grade");
  f.ArmorShop.slice(0, 5).forEach((v) => select.add(new Option(v.Grade)));
  select.selectedIndex = grade;
  select.onchange = () => {
    grade = select.selectedIndex;
    armory(f, buy);
  };
  shop.replaceChildren(select);
  f.ArmorShop.forEach((v, i) => {
    if (i % 5 !== grade) {
      return;
    }
    const b = document.createElement("button");
    b.type = "button";
    b.style.borderBottom = "3px solid " + v.Color;
    b.disabled = f.Bank < v.Price;
    b.textContent = v.Name + " · " + v.Price + " ◆";
    const info = document.createElement("small");
    info.textContent = "+" + v.Strength + " armor · Owned " + f.Locker[i];
    b.append(info);
    b.onclick = () => buy(i + 1);
    shop.append(b);
  });
}
export function vitals(f: Frame) {
  const me = f.Players[f.ID];
  const hp = document.getElementById("hp");
  const shield = document.getElementById("shield");
  if (!hp || !shield) {
    throw Error("Missing vitals");
  }
  const left = me.Plates.reduce((a, b) => a + b, 0);
  const max = me.Capacity;
  hp.textContent = "HP " + me.HP;
  shield.textContent = "Armor " + left;
  hp.style.setProperty("--fill", (100 * me.HP) / (100 + 35 * me.Suit) + "%");
  shield.style.setProperty("--fill", (100 * left) / Math.max(1, max) + "%");
}
