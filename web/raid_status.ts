import { canExtract, hasCargo, nearbyExitHint } from "./exits";
import { isGamepadMode, padGlyphs } from "./gamepad_hud";
import { magazine } from "./discovery";
import { campaignStatus } from "./objectives";
import { forGoal } from "./rank";
import type { Frame } from "./scene";

export function resultTitle(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Report?.Retreat) {
    return "Withdrew";
  }
  return !f.Real && me.Status === "banked" ? "Extracted" : me.Status;
}

function slotsUsed(f: Frame) {
  const me = f.Players[f.ID];
  return (me.Bag?.length ?? 0) + (me.PackedArmor?.length ?? 0);
}
function missionStatus(f: Frame) {
  const me = f.Players[f.ID];
  const task = f.Contracts[me.Mission];
  const goal = me.Cell
    ? "Carry the cell to the bunker"
    : me.Standby
      ? "Backup: " + task.Goal
      : task.Goal;
  return me.Bonus
    ? (me.Standby ? "Backup · " : "") +
        "Extract for +" +
        me.Bonus +
        (f.Real || document.body.classList.contains("p2p") ? " ◆" : " XP")
    : goal + " " + me.Progress + "/" + task.Target;
}

function projectedXP(f: Frame) {
  if (!f.Return) {
    return "";
  }
  if (f.Return.Retreat) {
    return f.CanExtract ? " · Withdraw · 0 XP" : "";
  }
  return " · +" + f.Return.XP + " XP on exit";
}

export function tracker(f: Frame) {
  const me = f.Players[f.ID];
  const status = missionStatus(f) + projectedXP(f);
  const dash = me.Dash ? " " + Math.ceil(me.Dash / f.Hz) + "s" : " ready";
  if (document.body.classList.contains("touch")) {
    if (me.StageBlocked) {
      return status + " · Stage unavailable";
    }
    return status + (me.StageDone ? "  ·  Stage ✓" : "");
  }
  const stage = campaignStatus(f);
  const pad = isGamepadMode();
  const ropeKeys = pad ? "LS" : "W S";
  const dashKey = pad ? padGlyphs().action : "Q";
  return (
    status +
    "   /   " +
    f.Tools[me.Gear].Name +
    " · " +
    magazine(f) +
    "  [" +
    slotsUsed(f) +
    "/8] " +
    (f.Real
      ? me.Grapple
        ? "   /   " + ropeKeys + " reel"
        : "   /   " + ropeKeys + " climb"
      : "   /   " + dashKey + " dash" + dash) +
    (stage ? "   /   " + stage : "")
  );
}

export function objective(f: Frame) {
  const me = f.Players[f.ID];
  if (f.Action) {
    return (
      f.Action.Label +
      " " +
      Math.floor((100 * f.Action.Ticks) / f.Action.Total) +
      "%"
    );
  }
  const hint = nearbyExitHint(f);
  if (hint) {
    return hint;
  }
  if (!hasCargo(f)) {
    return f.Real && me.Mission === 0 ? "Recover a weapon" : "Find amber";
  }
  if (!canExtract(f)) {
    return f.Real && !f.Exit.Kind
      ? "Reach bunker " + f.Exit.ID
      : "Reach extraction";
  }
  const action = document.body.classList.contains("touch")
    ? "Hold exit "
    : isGamepadMode()
      ? "Hold " + padGlyphs().use + "  "
      : "Hold E  ";
  return action + Math.floor((100 * me.Hold) / f.HoldTicks) + "%";
}

function bearing(dx: number, dy: number) {
  const horizontal = Math.abs(dx) < 4 ? "" : dx < 0 ? "←" : "→";
  const vertical = Math.abs(dy) < 4 ? "" : dy < 0 ? "↑" : "↓";
  return horizontal + vertical;
}

function jamRoute(f: Frame) {
  const me = f.Players[f.ID];
  let distance = Infinity;
  let hint = "";
  for (const district of f.Chart ?? []) {
    for (const site of district.Sites ?? []) {
      if ((f.CompletedSites ?? 0) & site.Bit) {
        continue;
      }
      const down = (f.FallenSites ?? 0) & site.Bit;
      const target = down && site.Backup ? site.Backup : site.Panel;
      const d = Math.hypot(me.X - target.X, me.Y - target.Y);
      if (d < distance) {
        distance = d;
        hint =
          " · JAM AT CONSOLE " +
          bearing(target.X - me.X, target.Y - me.Y) +
          " " +
          Math.round(d);
      }
    }
  }
  return hint;
}

export function coreWarning(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Jammed) {
    return "JAMMED · NEXT CORE REARMS HUNTER";
  }
  if (me.HunterCleared) {
    return "HUNTER DESTROYED · NEXT CORE REARMS";
  }
  if (me.Hunter) {
    if (me.Hold) {
      return "HUNTER · RELEASE EXIT OR FIRE";
    }
    return "HUNTER  /  DODGE OR FIRE";
  }
  if (me.Cores) {
    if (f.Real && !f.Compact) {
      return "TRACKED" + jamRoute(f);
    }
    return f.Real ? me.Cores + " CORE · TRACKED" : "CORE TRACKED";
  }
  if (
    f.Real &&
    f.CoreHint &&
    Math.hypot(me.X - f.CoreHint.X, me.Y - f.CoreHint.Y) < 20
  ) {
    return forGoal(f, {}, 1)
      ? "GOAL · CORE NEARBY · HUNTER RISK"
      : "CORE NEARBY · ATTRACTS A HUNTER";
  }
  return "";
}

// Remaining time rounds up to the next second; negative ticks show elapsed overtime.
export function raidClock(ticks: number, hz: number) {
  if (hz > 0 && ticks < 0) {
    const over = Math.ceil(-ticks / hz);
    const minutes = Math.floor(over / 60);
    const seconds = over % 60;
    return (
      "OVERTIME " +
      String(minutes).padStart(2, "0") +
      ":" +
      String(seconds).padStart(2, "0")
    );
  }
  const total = hz > 0 && ticks > 0 ? Math.ceil(ticks / hz) : 0;
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  return (
    String(minutes).padStart(2, "0") + ":" + String(seconds).padStart(2, "0")
  );
}
