// Structured post-run debrief showing extracted gains or death losses.
import { starterKit } from "./briefing";
import { openPlan } from "./workshop";
import { prizeDetail } from "./events";
import { cargo, rank, nextGoal, xpSummary } from "./rank";
import type { Frame, RunReport } from "./scene";

export function describeCause(f: Frame, r: RunReport): string {
  if (r.Cause === "pilot" && r.KillerID) {
    const weapon = f.Tools[r.KillerGear]?.Name ?? "Pulse";
    return "Killed by Pilot #" + r.KillerID + " (" + weapon + ")";
  }
  const labels: Record<string, string> = {
    hunter: "Eliminated by a Hunter",
    leviathan: "Eliminated by the Leviathan",
    "mite swarm": "Eliminated by a mite swarm",
    "striker gunship": "Eliminated by a striker gunship",
    "alpine drifter": "Eliminated by an alpine drifter",
    "walker trooper": "Eliminated by a walker trooper",
    "leaper stalker": "Eliminated by a leaper stalker",
    "sniper marksman": "Eliminated by a sniper marksman",
    "defense turret": "Eliminated by a defense turret",
    "colossus slam": "Crushed by a colossus slam",
    "colossus mortar": "Eliminated by a colossus mortar",
    "digger worm": "Eliminated by a digger worm",
    lava: "Burned by lava",
    fire: "Caught fire",
    drowning: "Ran out of air",
    hail: "Caught in a hail burst",
    fall: "Fatal fall impact",
    collapse: "Crushed by collapsing rock",
    gate: "Crushed by falling extraction gate",
    timeout: "Raid timer expired",
    disconnect: "Disconnected from raid",
  };
  if (labels[r.Cause]) {
    return labels[r.Cause];
  }
  if (r.Cause.endsWith("drone")) {
    return "Eliminated by " + r.Cause;
  }
  return "Eliminated in raid";
}

function armorNames(f: Frame, armor: number[]): string {
  const names = armor
    .filter((id) => id > 0 && f.ArmorShop[id - 1])
    .map((id) => {
      const p = f.ArmorShop[id - 1];
      return p.Grade + " " + p.Name;
    });
  return names.length ? names.join(", ") : "None";
}

function weaponNames(f: Frame, ids: number[] | null): string {
  const names = (ids ?? []).map((id) => f.Tools[id]?.Name ?? "Gear #" + id);
  return names.length ? names.join(", ") : "None";
}

function addRow(list: HTMLDListElement, label: string, value: string) {
  const dt = document.createElement("dt");
  dt.textContent = label;
  const dd = document.createElement("dd");
  dd.textContent = value;
  list.append(dt, dd);
}

export function renderDebrief(f: Frame) {
  const box = document.getElementById("debrief");
  if (!box) {
    return;
  }
  const me = f.Players[f.ID];
  const rep = me.Report;
  if (!rep || (me.Status !== "banked" && me.Status !== "lost")) {
    box.hidden = true;
    box.replaceChildren();
    return;
  }
  const won = me.Status === "banked";
  box.hidden = false;
  box.className = won ? "win" : "loss";
  box.replaceChildren();

  if (temporaryRun(f, rep, box, won)) {
    return;
  }
  const heading = document.createElement("h3");
  heading.textContent = rep.Retreat
    ? "Withdrawal · No escape credit"
    : won
      ? "Extraction Status · Gained"
      : "Death Status · Lost";
  box.append(heading);

  if (!won) {
    const cause = document.createElement("div");
    cause.className = "debrief-cause";
    cause.textContent = describeCause(f, rep);
    box.append(cause);
  }

  const list = document.createElement("dl");
  progressRows(f, rep, list, won);
  haulRows(f, rep, list, won);
  nextAction(f, box, rep, won);
  box.append(list);
}

function temporaryRun(
  f: Frame,
  rep: RunReport,
  box: HTMLElement,
  won: boolean,
) {
  if (!f.Real || document.body.classList.contains("p2p")) {
    const stats = document.createElement("h3");
    stats.textContent =
      (won ? "Extracted" : describeCause(f, rep)) +
      " · " +
      rep.Kills +
      " kills" +
      (document.body.classList.contains("p2p") ? "" : " · +" + rep.XP + " XP");
    box.append(stats);
    if (rep.Claim) {
      const prize = document.createElement("div");
      prize.textContent = "Kept · " + prizeDetail(f, rep.Claim.Reward);
      box.append(prize);
      nextAction(f, box, rep, won);
    }
    return true;
  }
  return false;
}

function nextAction(f: Frame, box: HTMLElement, rep: RunReport, won: boolean) {
  const b = document.createElement("button");
  b.type = "button";
  if (!won) {
    b.textContent = "Use free handgun and rope";
    b.onclick = () => starterKit(f);
  } else {
    const key = rep.Claim?.Reward.Target ?? suggestedPlan(f, rep);
    const plan = f.Workshop?.Recipes[key];
    if (!plan) {
      return;
    }
    b.textContent =
      "View " + f.Workshop!.Projects[plan.Project].Name + " in Workshop";
    b.onclick = () => openPlan(f, key);
  }
  box.append(b);
}
function suggestedPlan(f: Frame, rep: RunReport) {
  if (!f.Workshop) {
    return "";
  }
  if (f.Career.Pinned) {
    return f.Career.Pinned;
  }
  const newlyAvailable = Object.entries(f.Workshop.Recipes).find(([, r]) => {
    const level = f.Workshop!.Projects[r.Project].Level;
    return (
      level > rep.StartLevel &&
      r.Level <= rank(f) &&
      !f.Career.Research[r.Project]
    );
  });
  return newlyAvailable?.[0] ?? "a6";
}
function xpLines(rep: RunReport) {
  const lines = Object.entries(rep.Breakdown ?? {}).filter(([, n]) => n > 0);
  const total = lines.reduce((sum, [, n]) => sum + n, 0);
  return (
    lines.map(([s, n]) => s + " +" + n).join(" · ") +
    (total > rep.XP ? " · Rank cap" : "")
  );
}
function progressRows(
  f: Frame,
  rep: RunReport,
  list: HTMLDListElement,
  won: boolean,
) {
  if (f.Workshop && rep.StartLevel) {
    const upgraded = rank(f) > rep.StartLevel;
    addRow(
      list,
      upgraded ? "Level up!" : "Real XP",
      "+" + rep.XP + " · " + xpSummary(f),
    );
    const detail = xpLines(rep);
    if (detail) {
      addRow(list, "XP sources", detail);
    }
    addRow(
      list,
      "Field time",
      "+" +
        Math.floor(rep.ActiveTicks / f.Hz) +
        "s · " +
        Math.floor(f.Career.ActiveTicks / f.Hz / 60) +
        "m " +
        Math.floor((f.Career.ActiveTicks / f.Hz) % 60) +
        "s total",
    );
    if (upgraded) {
      const unlocked = f.Workshop.Projects.filter(
        (project) => project.Level > rep.StartLevel && project.Level <= rank(f),
      ).map((project) => project.Name);
      addRow(list, "New research", unlocked.join(", "));
    }
    addRow(list, "Next goal", nextGoal(f));
    if (cargo(rep.Parts)) {
      addRow(list, won ? "Parts kept" : "Parts lost", cargo(rep.Parts));
    }
    if (rep.Grapple) {
      addRow(list, "Grappling hook", won ? "Recovered" : "Lost");
    }
  }
}
function wonHaulRows(f: Frame, rep: RunReport, list: HTMLDListElement) {
  const coreBonus = rep.CoreBonus ?? 0;
  const bonus = rep.Bonus ? " (+" + rep.Bonus + " contract)" : "";
  addRow(
    list,
    "Amber Banked",
    "+" + (rep.Amber + rep.Bonus + coreBonus) + bonus,
  );
  if (rep.CoreBonus) {
    addRow(list, "Multi-Core Bounty", "+" + rep.CoreBonus + " ◆");
  }
  if (rep.Cores > 0) {
    addRow(list, "Cores Secured", String(rep.Cores));
  }
  addRow(list, "Weapons Kept", weaponNames(f, rep.Weapons));
  addRow(
    list,
    "Armor Kept",
    armorNames(f, [...rep.Armor, ...(rep.PackedArmor ?? [])]),
  );
  if (rep.Kills > 0) {
    addRow(list, "Hostiles Down", String(rep.Kills));
  }
}
function standingRows(rep: RunReport, list: HTMLDListElement) {
  if (rep.StandingDelta) {
    const sign = rep.StandingDelta > 0 ? "+" : "";
    addRow(list, "Standing", sign + rep.StandingDelta);
  }
  if (rep.BountyAmber) {
    addRow(list, "Bounty Reward", "+" + rep.BountyAmber + " ◆");
  }
  if (rep.CoopXPBonus) {
    addRow(list, "Field Pact Bonus", "+" + rep.CoopXPBonus + " XP");
  }
  if (rep.AlloyBonus) {
    addRow(list, "Outlaw Alloy", "+" + rep.AlloyBonus + " Alloy");
  }
}

function haulRows(
  f: Frame,
  rep: RunReport,
  list: HTMLDListElement,
  won: boolean,
) {
  list.className = "debrief-grid";
  for (const piece of rep.Broken ?? []) {
    const cause = piece.Cause ? " · " + piece.Cause : "";
    addRow(list, "Armor broken", armorNames(f, [piece.Item]) + cause);
  }
  if (rep.Jammed) {
    addRow(list, "Hunter", "Jammed at a landmark");
  }
  if (rep.HunterKill) {
    addRow(list, "Hunter", "Destroyed in combat");
  }
  if (rep.DeepCache) {
    addRow(list, "Exploration", "Gallery cache recovered");
  }
  standingRows(rep, list);
  if (won) {
    wonHaulRows(f, rep, list);
  } else {
    addRow(list, "Amber Lost", rep.Amber > 0 ? "-" + rep.Amber : "0");
    if (rep.Cores > 0) {
      addRow(list, "Cores Lost", "-" + rep.Cores);
    }
    addRow(list, "Weapons Dropped", weaponNames(f, rep.Weapons));
    addRow(
      list,
      "Armor Lost",
      armorNames(f, [...rep.Armor, ...(rep.PackedArmor ?? [])]),
    );
  }
}
