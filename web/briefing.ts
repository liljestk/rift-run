// Server-supplied catalog, drop choices and live contract progress.
import {
  utility,
  weaponList,
  chooseHook,
  notifyLoadoutRefresh,
  usingHook,
} from "./loadout";
import { realDeployFields, syncDropForOverflow } from "./loadout_ui";
import { endgameJoinFields } from "./endgame_lobby";
import { secondMissionField } from "./mission_dual";
import { needed, onlineCatalog, type Recipe } from "./rank";
import { prizeDetail } from "./events";
import { changeWorld, summary } from "./mission_brief";
import { armor, chooseOutfit } from "./armor";

import type { Frame, RunReport } from "./scene";

import "./briefing.css";
import "./mission_map.css";
import "./store.css";
export type { Catalog } from "./catalog";
export const selection = {
  Rules: 0,
  Mode: 0,
  Mission: 0,
  SecondMission: 0,
  Gear: 0,
  Suit: 0,
  SectorID: "",
};

export function joinFields(
  latest: Frame | undefined,
  server: boolean,
  gadget: object,
  assist: boolean,
) {
  const { Rules, SectorID, SecondMission, ...loadout } = selection;
  const real = Rules === 1;
  void SecondMission;
  return {
    ...loadout,
    ...gadget,
    ...(usingHook(real) ? { Grapple: true } : {}),
    ...(server ? realDeployFields(latest, real) : {}),
    ...(real && loadout.Mode === 0 && SectorID ? { SectorID } : {}),
    ...endgameJoinFields(latest, real, loadout.Mode === 0),
    ...(server ? secondMissionField(latest, selection) : {}),
    Join: true,
    Posting: real ? undefined : latest?.Board?.Current.ID,
    Real: real,
    Armor: server ? armor : [0, 0, 0],
    Assist: assist,
  };
}
const weapons = [0, 0];
function wrapGearCard(l: HTMLLabelElement, e: string[], s?: number[], i = 0) {
  const card = document.createElement("div");
  card.className = "gear-card";
  if (s && i >= 4) {
    card.dataset.find = "yes";
    card.style.setProperty("--tier", e[3]);
  }
  card.append(l);
  return card;
}
function shouldSkip(i: number, stash?: number[]) {
  if (!stash) {
    return false;
  }
  const handgun = document.body.classList.contains("handgun");
  return (selection.Rules === 1 && i === 1 && handgun) || (i >= 2 && !stash[i]);
}
function group(
  key: "Rules" | "Mode" | "Mission" | "Gear" | "Suit",
  entries: string[][],
  stash?: number[],
) {
  const box = document.getElementById(key);
  if (!box) {
    throw Error(key);
  }
  box.replaceChildren();
  entries.forEach((entry, i) => {
    if (shouldSkip(i, stash)) {
      return;
    }
    const label = document.createElement("label");
    if (stash && i >= 4) {
      label.dataset.find = "yes";
      label.style.setProperty("--tier", entry[3]);
    }
    const input = document.createElement("input");
    input.type = "radio";
    input.name = key;
    input.checked = selection[key] === i;
    input.disabled = !!(
      stash &&
      i >= 2 &&
      (!stash[i] || entry[4] === "locked")
    );
    input.onchange = () => {
      selection[key] = i;
      if (key === "Gear") {
        weapons[selection.Rules] = i;
      }
    };
    const [t, h, b] = ["strong", "span", "b"].map((g) =>
      document.createElement(g),
    );
    [t.textContent, h.textContent, b.textContent] = entry;
    label.append(input, t, h, b);
    box.append(key === "Gear" ? wrapGearCard(label, entry, stash, i) : label);
  });
}

export function starterKit(f: Frame) {
  selection.Rules = 1;
  weapons[1] = 0;
  chooseHook(false);
  chooseOutfit(f, 1);
  armor.fill(0);
  prepare(f);
  document.querySelector<HTMLButtonElement>('#tabs [value="raid"]')?.click();
}
export function equipRecipe(f: Frame, r: Recipe) {
  selection.Rules = 1;
  chooseOutfit(f, 1);
  if (r.Kind === "armor") {
    armor[f.ArmorShop[r.Item - 1].Slot] = r.Item;
  }
  if (r.Kind === "weapon") {
    weapons[1] = r.Item;
  }
  if (r.Kind === "hook") {
    chooseHook(true);
  }
  prepare(f);
  document.querySelector<HTMLButtonElement>('#tabs [value="gear"]')?.click();
}
function showWeapons(f: Frame) {
  chooseOutfit(f, selection.Rules);
  const real = selection.Rules === 1;
  const free = !real && onlineCatalog(f);
  utility(f, real);
  const counts = weaponList(f, real, () => {
    weapons[0] = 0;
    showWeapons(f);
    summary(f, selection);
  });
  const saved = weapons[selection.Rules];
  selection.Gear =
    saved < 2 || (counts[saved] && (!real || !needed(f, "w" + saved)))
      ? saved
      : 0;
  const items = f.Tools.slice(0, f.Stash.length);
  if (selection.Rules === 1 && f.RealStarter !== undefined) {
    items[0] = f.Tools[f.RealStarter];
    if (selection.Gear === 1) {
      selection.Gear = 0;
    }
  }
  group(
    "Gear",
    items.map((v, i) => {
      const lock = real && i >= 2 ? needed(f, "w" + i) : "";
      const state = lock ? "locked" : "";
      return [
        v.Name,
        lock
          ? "Requires " + lock + " to deploy, craft & resupply"
          : v.Detail + " · " + v.Grade,
        i < 2 || free ? "Free" : "× " + counts[i],
        v.Color,
        state,
      ];
    }),
    counts,
  );
}
function onBoardChange(f: Frame, event: Event) {
  if (
    event.target instanceof HTMLSelectElement &&
    event.target.closest("#slots")
  ) {
    notifyLoadoutRefresh(f, selection.Rules === 1);
    summary(f, selection);
    return;
  }
  if (!(event.target instanceof HTMLInputElement)) {
    return;
  }
  if (event.target.name === "Mode") {
    changeWorld(f, selection);
  }
  if (event.target.name === "Rules") {
    showWeapons(f);
  } else if (event.target.name === "Suit" || event.target.name === "Gear") {
    notifyLoadoutRefresh(f, selection.Rules === 1);
  }
  summary(f, selection);
  syncDropForOverflow(f, selection.Rules === 1);
}

export function prepare(f: Frame) {
  group("Rules", [
    ["Fast", "Long rope · Dash", ""],
    [
      "Real",
      f.RealStarter === undefined
        ? "Short rope · Climb"
        : "Handgun · Climbing rope",
      "",
    ],
  ]);
  group(
    "Mode",
    f.Formats.map(({ Name, Seconds }, i) => [
      Name,
      i === 0
        ? "Spread out · Shelters & bases"
        : "Race to the center · Return to edge",
      Seconds >= 120 && Seconds % 60 === 0 ? Seconds / 60 + "m" : Seconds + "s",
    ]),
  );
  const box = document.getElementById("board");
  if (box) {
    box.onchange = (event) => onBoardChange(f, event);
  }
  group(
    "Mission",
    f.Contracts.map((v, i) => [
      (f.Completed & (1 << i) ? "✓ " : "") + v.Name,
      v.Goal + (v.Target > 1 ? " × " + v.Target : ""),
      "+" + v.Bonus + " ◆",
    ]),
  );
  showWeapons(f);
  group(
    "Suit",
    f.Suits.map((v) => [v.Name, v.Detail, ""]),
  );
  summary(f, selection);
  syncDropForOverflow(f, selection.Rules === 1);
}

export function report(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Status === "saving") {
    return "Saving your run…";
  }
  if (me.Status === "retrying save") {
    return "Save failed. The server will retry automatically.";
  }
  if (me.Status === "save failed") {
    return "Profile save failed on the server. Try again.";
  }
  if (document.body.classList.contains("p2p")) {
    return "Local stats only. Gear lasts one run.";
  }
  if (!f.Real) {
    return "+" + (me.Report?.XP ?? 0) + " XP · Your gear is safe.";
  }
  if (me.Status !== "banked") {
    return "You lost what you carried. Your bank and stored gear are safe.";
  }
  if (me.Report?.Retreat) {
    return "Gear returned · 0 XP · Recover loot or complete an objective to earn an escape.";
  }
  const reward = me.Cargo + " amber + " + me.Bonus + " contract bonus.";
  const research = me.Cores > 0 ? " Spend Cores in the Workshop." : "";
  return reward + research;
}

export function recoveryNotice(rep: RunReport, f: Frame) {
  if (rep.Retreat) {
    return "Withdrawal saved · Gear returned · 0 XP";
  }
  if (rep.Claim) {
    return "Prize recovered · " + prizeDetail(f, rep.Claim.Reward);
  }
  if (rep.Outcome === "interrupted") {
    return "Raid interrupted by a restart. Your original loadout is safe.";
  }
  if (rep.Outcome === "extracted") {
    const gain = rep.XP ? rep.XP + " XP" : rep.Amber + rep.Bonus + " amber";
    return "Extraction recovered after restart. You earned " + gain + ".";
  }
  return (
    "Last run recovered after restart. " +
    (rep.XP ? "You earned " + rep.XP + " XP." : "No loot extracted.")
  );
}
