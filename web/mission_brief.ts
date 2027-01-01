import { usingHook } from "./loadout";
import { renderRigStats } from "./loadout_rig";
import { isVaultHidden, m3MapHooks, syncSecondMission } from "./mission_dual";
import { renderMissionMap } from "./mission_map";
import { rankCard, rank } from "./rank";
import { contractStandingLock } from "./standing_calc";
import { total } from "./armor";
import type { Frame } from "./scene";
import type { selection } from "./briefing";
import { campaignBrief } from "./objectives";

import { missionNews, mastery } from "./events";
type Choices = typeof selection;

// Keep a Frontier-only choice when previewing Vault. A deliberate new
// selection in Vault takes precedence when going back to Frontier.
let prior: { mission: number; backup: number } | undefined;
export function changeWorld(f: Frame, choice: Choices) {
  const task = f.Contracts[choice.Mission];
  if (choice.Mode === 1 && isVaultHidden(task, true)) {
    const idx = task.Fallback
      ? f.Contracts.findIndex((c) => c.Objective === task.Fallback)
      : 0;
    const backup = idx >= 0 ? idx : 0;
    prior = { mission: choice.Mission, backup };
    choice.Mission = backup;
  } else if (choice.Mode === 0 && prior) {
    if (choice.Mission === prior.backup) {
      choice.Mission = prior.mission;
    }
    prior = undefined;
  }
}

function contractDetail(c: Frame["Contracts"][number], lock: string): string {
  const perks: string[] = [];
  if (c.StandingReward) {
    perks.push(`+${c.StandingReward} Standing`);
  }
  if (c.AlloyReward) {
    perks.push(`+${c.AlloyReward} Alloy`);
  }
  const base = c.Goal + (c.Target > 1 ? " × " + c.Target : "");
  const suffix = perks.length ? " · " + perks.join(" · ") : "";
  return lock ? `${base}${suffix} · ${lock}` : `${base}${suffix}`;
}

function availableJobs(f: Frame, choice: Choices, real: boolean) {
  const vault = choice.Mode === 1;
  const standing = f.Career?.Standing ?? 0;
  const cur = f.Contracts[choice.Mission];
  if (
    contractStandingLock(cur, standing, real, vault) ||
    isVaultHidden(cur, vault)
  ) {
    choice.Mission = 0;
  }
  document
    .querySelectorAll<HTMLLabelElement>("#Mission label")
    .forEach((row, i) => {
      const c = f.Contracts[i];
      const input = row.querySelector("input")!;
      const lock = contractStandingLock(c, standing, real, vault);
      const hidden = isVaultHidden(c, vault);
      row.hidden = hidden;
      row.dataset.locked = lock ? "yes" : "";
      input.disabled = hidden || Boolean(lock);
      input.checked = i === choice.Mission;
      const desc = row.querySelector("span");
      if (desc) {
        desc.textContent = contractDetail(c, lock);
      }
    });
  const story = document.getElementById("campaign")!;
  story.textContent = campaignBrief(f, vault, real);
  const note = document.getElementById("availability")!;
  note.textContent = vault ? "Choose Frontier for the other contracts." : "";
}

function routeReward(f: Frame, choice: Choices) {
  const rates = f.RouteXP;
  if (!rates || document.body.classList.contains("p2p")) {
    return "";
  }
  if (rank(f) === f.Workshop?.Thresholds.length) {
    return "Max rank · Keep earning gear and amber";
  }
  if (!((f.Repeats ?? 0) & (1 << choice.Mission))) {
    return (
      "First " +
      rates.Clears +
      " clears of this contract · +" +
      rates.Full +
      " XP each"
    );
  }
  const task = f.Contracts[choice.Mission].Objective;
  const base =
    task === "finds"
      ? rates.Recovery
      : task === "cores"
        ? rates.Core
        : rates.Explore;
  const extra = choice.Mode === 0 ? " · Jam a hunter +" + rates.Full : "";
  const core = task === "finds" ? " · Core +" + rates.Core : "";
  const site = choice.Mode === 0 ? "Landmark" : "3 kills";
  const explore =
    base < rates.Explore ? " · " + site + " +" + rates.Explore : "";
  return (
    "Repeat XP · Best route counts · Clear +" + base + core + explore + extra
  );
}

export function updateProfileTag(f: Frame, real: boolean, local: boolean) {
  const profile = document.getElementById("profile");
  if (!profile) {
    return;
  }
  const prefix = f.Name ? f.Name.toUpperCase() + "  ·  " : "";
  const status = real
    ? "REAL LV " + rank(f) + " · " + (f.Career?.RealXP ?? 0) + " XP"
    : "FAST LV " +
      (1 + Math.floor(f.XP / 10)) +
      " · " +
      f.XP +
      " XP" +
      mastery(f.XP);
  const text =
    prefix + (local ? "P2P · LOCAL" : status + "   ◆ " + f.Bank + " AMBER");
  if (profile.textContent !== text) {
    profile.textContent = text;
  }
}

function formatMinutes(seconds: number) {
  return seconds >= 120 && seconds % 60 === 0
    ? seconds / 60 + "m"
    : seconds + "s";
}

function formatSecondsFor(f: Frame, mode: number, real: boolean) {
  const fmt = f.Formats[mode];
  return real && fmt.RealSeconds ? fmt.RealSeconds : fmt.Seconds;
}

function routeBrief(f: Frame, choice: Choices, real: boolean) {
  const box = document.getElementById("route-brief");
  if (!box) {
    return;
  }
  box.hidden = !real;
  if (!real) {
    return;
  }
  const task = f.Contracts[choice.Mission];
  const format = f.Formats[choice.Mode];
  const sec = formatSecondsFor(f, choice.Mode, true);
  const starter = choice.Mode === 0 && task.Objective === "finds";
  const touch = document.body.classList.contains("touch");
  const pickup = touch
    ? "Walk over the first cache"
    : "Press F at the first cache";
  const count = task.Target > 1 ? " × " + task.Target : "";
  const goal = starter
    ? pickup +
      " and follow mint arrows to the exit. Dig through the practice shaft west of spawn to explore."
    : task.Goal + count + ". Reach a bunker and hold to extract.";
  box.querySelector("strong")!.textContent =
    task.Name +
    " · " +
    format.Name +
    " · " +
    Math.floor(sec / 60) +
    "m" +
    (sec % 60 ? " " + (sec % 60) + "s" : "");
  box.querySelector("b")!.textContent = document.body.classList.contains("p2p")
    ? "Local"
    : "+" + task.Bonus + " ◆";
  box.querySelector("span")!.textContent =
    choice.Mode === 0 && task.Objective === "cores"
      ? "Pass the bunker for a violet Core. Return under pursuit or hold " +
        (touch ? "Use" : "E") +
        " at an unused landmark console to jam the hunter."
      : goal;
  box.querySelector("small")!.textContent = routeReward(f, choice);
}

function kitRisk(f: Frame, choice: Choices, local: boolean) {
  if (local) {
    return "LOCAL STATS ONLY";
  }
  if (choice.Rules === 0) {
    return "NO GEAR LOSS";
  }
  return choice.Gear || total(f) || usingHook(true)
    ? "CARRIED GEAR AT RISK"
    : "FREE STARTER KIT";
}

function syncSectorMap(
  f: Frame,
  choice: Choices,
  real: boolean,
  offline: boolean,
) {
  if (real && choice.Mode === 0 && f.Sectors?.length) {
    choice.SectorID = renderMissionMap(
      f,
      offline,
      choice.SectorID,
      (id) => {
        choice.SectorID = id;
        summary(f, choice);
      },
      m3MapHooks(f, offline),
    );
    return;
  }
  const map = document.getElementById("sector-map");
  if (map) {
    map.hidden = true;
  }
}

export function summary(f: Frame, selection: Choices) {
  const real = selection.Rules === 1;
  availableJobs(f, selection, real);
  syncSecondMission(f, selection, real);
  document.body.classList.toggle("real", real);
  routeBrief(f, selection, real && f.RealStarter !== undefined);
  const offline = document.body.classList.contains("p2p");
  syncSectorMap(f, selection, real, offline);
  updateProfileTag(f, real, offline);
  rankCard(f, real);
  missionNews(f, real, selection.Mode);
  const scout = document.querySelector("#Suit span");
  if (scout) {
    scout.textContent = real
      ? "Stealth · faster climb & safe falls"
      : f.Suits[0].Detail;
  }
  helpText(f, selection, real, offline);
  document.querySelectorAll("#Mode b").forEach((tag, i) => {
    tag.textContent = formatMinutes(formatSecondsFor(f, i, real));
  });
  document.querySelectorAll("#Mission b").forEach((tag, i) => {
    tag.textContent =
      "+" + f.Contracts[i].Bonus + (real || offline ? " ◆" : " XP");
  });

  const node = document.getElementById("outfit");
  if (node) {
    node.textContent =
      f.Tools[real && !selection.Gear ? (f.RealStarter ?? 0) : selection.Gear]
        .Name +
      "  /  " +
      f.Suits[selection.Suit].Name +
      "  /  " +
      total(f) +
      " armor" +
      (usingHook(real) ? " / Grappling hook" : "") +
      " · Change in Loadout";
  }
  renderRigStats(f, selection);
}

function helpText(
  f: Frame,
  selection: Choices,
  real: boolean,
  offline: boolean,
) {
  const help = document.getElementById("rules-help");
  const stakes = document.getElementById("stakes");
  if (help && stakes) {
    stakes.textContent = kitRisk(f, selection, offline);
    const rope = document.body.classList.contains("touch")
      ? "Hold up to climb or down at a ledge to descend. Release to detach. Tap Dig to switch tools. "
      : "Hold RMB to throw, S + RMB to drop. Climb with W / S. Release RMB to detach. Dig with Q. ";
    const controls = usingHook(real)
      ? "Grapple and reel across gaps. "
      : f.RealStarter === undefined
        ? "Use the short rope to climb. "
        : rope;
    help.textContent = real
      ? controls +
        (offline
          ? ""
          : "Extract to keep loot. Death costs only what you carry.")
      : offline
        ? "Local practice case · Long grapple and dash. Gear and prizes last one run."
        : "One permanent prize per room, even solo. All other gear is temporary. Arm an element, then fire. Select it again to switch back.";
  }
}
