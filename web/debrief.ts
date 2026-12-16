// Structured post-run debrief showing extracted gains or death losses.
import type { Frame, RunReport } from "./scene";

export function describeCause(f: Frame, r: RunReport): string {
  if (r.Cause === "pilot" && r.KillerID) {
    const weapon = f.Tools[r.KillerGear]?.Name ?? "Pulse";
    return "Killed by Pilot #" + r.KillerID + " (" + weapon + ")";
  }
  const labels: Record<string, string> = {
    hunter: "Eliminated by a Hunter",
    fall: "Fatal fall impact",
    collapse: "Crushed by collapsing rock",
    gate: "Crushed by falling extraction gate",
    timeout: "Raid timer expired",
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

  const heading = document.createElement("h3");
  heading.textContent = won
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
  list.className = "debrief-grid";
  if (won) {
    const bonus = rep.Bonus ? " (+" + rep.Bonus + " contract)" : "";
    addRow(list, "Amber Banked", "+" + (rep.Amber + rep.Bonus) + bonus);
    if (rep.Cores > 0) {
      addRow(list, "Cores Secured", String(rep.Cores));
    }
    addRow(list, "Weapons Kept", weaponNames(f, rep.Weapons));
    addRow(list, "Armor Kept", armorNames(f, rep.Armor));
    if (rep.Kills > 0) {
      addRow(list, "Hostiles Down", String(rep.Kills));
    }
  } else {
    addRow(list, "Amber Lost", rep.Amber > 0 ? "-" + rep.Amber : "0");
    if (rep.Cores > 0) {
      addRow(list, "Cores Lost", "-" + rep.Cores);
    }
    addRow(list, "Weapons Dropped", weaponNames(f, rep.Weapons));
    addRow(list, "Armor Lost", armorNames(f, rep.Armor));
  }
  box.append(list);
}
