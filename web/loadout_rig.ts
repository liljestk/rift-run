// Live Pilot Rig summary readout bar (#rig-stats) for the Loadout desktop workspace.
import { armor, total } from "./armor";
import { usingHook } from "./loadout";
import type { Frame } from "./scene";

function statCell(label: string, value: string, tone = "") {
  const cell = document.createElement("div");
  cell.className = tone ? `rig-stat ${tone}` : "rig-stat";
  const k = document.createElement("span");
  k.textContent = label;
  const v = document.createElement("strong");
  v.textContent = value;
  cell.append(k, v);
  return cell;
}

function helmetBreathSeconds(): number {
  const helmetId = armor[0];
  if (!helmetId) {
    return 9;
  }
  const grade = ((helmetId - 1) % 5) + 1;
  return 11 + grade;
}

export function renderRigStats(
  f: Frame,
  selection: { Rules: number; Suit: number; Gear: number },
) {
  const box = document.getElementById("rig-stats");
  if (!box) {
    return;
  }
  const real = selection.Rules === 1;
  const suitName = f.Suits[selection.Suit]?.Name ?? "Scout";
  const hp = suitName === "Vanguard" ? "135" : "100";
  const gearIdx =
    real && !selection.Gear ? (f.RealStarter ?? 0) : selection.Gear;
  const weapon = f.Tools[gearIdx]?.Name ?? "Pulse";
  const arm = total(f);
  const mobility = !real ? "Grapple" : usingHook(true) ? "Hook" : "Rope";
  box.replaceChildren(
    statCell("HP", hp, "mint"),
    statCell("ARMOR", arm ? `+${arm}` : "0", arm ? "ice" : ""),
    statCell("BREATH", `${helmetBreathSeconds()}s`),
    statCell("MOBILITY", mobility),
    statCell("WEAPON", weapon, "gold"),
  );
}
