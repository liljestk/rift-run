// Server-supplied catalog, drop choices and live contract progress.
import { total } from "./armor";
import { magazine } from "./discovery";
import type { Frame } from "./scene";
import "./briefing.css";
import "./store.css";
type Item = {
  Kind: string;
  Blast: number;
  Damage: number;
  Clip: number;
  Reload: number;
  Grade: string;
  Price: number;
  Name: string;
  Detail: string;
  Color: string;
  Reach: number;
};
export type Catalog = {
  Contracts: { Name: string; Goal: string; Target: number; Bonus: number }[];
  Tools: Item[];
  Suits: { Name: string; Detail: string }[];
  Earned: number;
  Stash: number[];

  Completed: number;
};
export const selection = { Mode: 0, Mission: 0, Gear: 0, Suit: 0 };
function group(
  key: keyof typeof selection,
  entries: string[][],
  stash?: number[],
) {
  const box = document.getElementById(key);
  if (!box) {
    throw Error(key);
  }
  box.replaceChildren();
  entries.forEach(([name, detail, badge], i) => {
    if (stash && i >= 4 && !stash[i]) {
      return;
    }
    const label = document.createElement("label");
    if (stash && i >= 4) {
      label.dataset.find = "yes";
      label.style.setProperty("--tier", entries[i][3]);
    }
    const input = document.createElement("input");
    input.type = "radio";
    input.name = key;
    input.checked = selection[key] === i;
    input.disabled = Boolean(stash && i >= 2 && !stash[i]);
    input.onchange = () => {
      selection[key] = i;
    };
    const title = document.createElement("strong");
    title.textContent = name;
    const hint = document.createElement("span");
    hint.textContent = detail;
    const tag = document.createElement("b");
    tag.textContent = badge;
    label.append(input, title, hint, tag);
    box.append(label);
  });
}

function summary(f: Frame) {
  const node = document.getElementById("outfit");
  if (node) {
    node.textContent =
      f.Tools[selection.Gear].Name +
      "  /  " +
      f.Suits[selection.Suit].Name +
      "  /  " +
      total(f) +
      " armor · Change in Loadout";
  }
}
export function prepare(f: Frame) {
  if (selection.Gear >= 2 && !f.Stash[selection.Gear]) {
    selection.Gear = 0;
  }
  group("Mode", [
    ["Frontier", "Spread out · Shelters & bases", "4m"],
    ["Vault Run", "Race to the center · Return to edge", "90s"],
  ]);
  const box = document.getElementById("board");
  if (box) {
    box.onchange = () => summary(f);
  }
  summary(f);
  group(
    "Mission",
    f.Contracts.map((v, i) => [
      (f.Completed & (1 << i) ? "✓ " : "") + v.Name,
      v.Goal + (v.Target > 1 ? " × " + v.Target : ""),
      "+" + v.Bonus + " ◆",
    ]),
  );
  group(
    "Gear",
    f.Tools.map((v, i) => [
      v.Name,
      v.Detail + " · " + v.Grade,
      i < 2 ? "Loaner" : "× " + f.Stash[i],
      v.Color,
    ]),
    f.Stash,
  );
  group(
    "Suit",
    f.Suits.map((v) => [v.Name, v.Detail, ""]),
  );
}

export function report(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Status === "closing") {
    return "Extraction is closing. Try again when the next world opens.";
  }
  if (me.Status === "save failed") {
    return "Profile save failed. Check local storage.";
  }
  if (me.Status !== "banked") {
    return "You lost your pack. Gear left in your stash is safe.";
  }
  const finds = (me.Bag ?? []).map((id) => f.Tools[id].Name);
  const reward = me.Cargo + " amber + " + me.Bonus + " contract bonus.";
  return (
    reward + (finds.length ? " Recovered " + finds.join(" and ") + "." : "")
  );
}

export function tracker(f: Frame) {
  const me = f.Players[f.ID];
  const task = f.Contracts[me.Mission];
  const status = me.Bonus
    ? "Extract for +" + me.Bonus + " ◆"
    : task.Goal + " " + me.Progress + "/" + task.Target;
  const dash = me.Dash ? " " + Math.ceil(me.Dash / f.Hz) + "s" : " ready";
  if (document.body.classList.contains("touch")) {
    return (
      status +
      "  /  " +
      f.Tools[me.Gear].Name +
      " · " +
      magazine(f) +
      "  /  dash" +
      dash
    );
  }
  return (
    status +
    "   /   " +
    f.Tools[me.Gear].Name +
    " · " +
    magazine(f) +
    "  [" +
    (me.Bag?.length ?? 0) +
    "/8] " +
    "   /   Q dash" +
    dash
  );
}

export function objective(f: Frame) {
  const me = f.Players[f.ID];
  if (!me.Cargo && !me.Bag?.length && !me.Armor.some(Boolean)) {
    return "Find amber";
  }
  if (Math.hypot(me.X - f.Exit.X, me.Y - f.Exit.Y) >= 8) {
    return "Reach extraction";
  }
  const action = document.body.classList.contains("touch")
    ? "Hold exit "
    : "Hold E  ";
  return action + Math.floor((100 * me.Hold) / f.HoldTicks) + "%";
}
