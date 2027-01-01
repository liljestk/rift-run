// M3 Mission Map overlays (Anomaly intel & countdown) and Survey Command Lv 5 2nd Contract.
import type { AnomalyView, SectorDef } from "./catalog";
import { anomalyForSector, sectorLockReasonM3, stationLevel } from "./m3_calc";
import type { MapHooks } from "./mission_map";
import type { Frame } from "./scene";

function formatCountdown(endsUnix: number): string {
  const sec = Math.max(0, Math.floor(endsUnix - Date.now() / 1000));
  return `${Math.floor(sec / 60)}m ${String(sec % 60).padStart(2, "0")}s`;
}

export function buildAnomalyBox(
  anomaly: AnomalyView | undefined,
): HTMLElement | null {
  if (!anomaly) {
    return null;
  }
  const box = document.createElement("div");
  box.className = "intel-anomaly";
  const title = document.createElement("strong");
  title.textContent = `ANOMALY · ${anomaly.Name} (+${anomaly.YieldPct}% YIELD)`;
  const info = document.createElement("span");
  info.textContent = `${anomaly.Detail} · Ends in ${formatCountdown(anomaly.EndsUnix)}`;
  box.append(title, info);
  return box;
}

export function m3MapHooks(f: Frame, offline: boolean): MapHooks {
  return {
    lockFor: (sec: SectorDef) => sectorLockReasonM3(f, sec, offline),
    anomalyFor: (id: string) => anomalyForSector(f, id),
    anomalyBox: (id: string) => buildAnomalyBox(anomalyForSector(f, id)),
  };
}

export function syncSecondMission(
  f: Frame,
  choice: { Mode: number; Mission: number; SecondMission: number },
  real: boolean,
) {
  const wrap = document.getElementById("second-mission-wrap");
  if (!wrap) {
    return;
  }
  const show =
    real &&
    !document.body.classList.contains("p2p") &&
    stationLevel(f.Career, 3) >= 5;
  wrap.hidden = !show;
  if (!show) {
    choice.SecondMission = 0;
    wrap.replaceChildren();
    return;
  }
  if (
    choice.SecondMission - 1 === choice.Mission ||
    (choice.Mode === 1 && f.Contracts[choice.SecondMission - 1]?.Fallback)
  ) {
    choice.SecondMission = 0;
  }
  const select = document.createElement("select");
  select.id = "second-mission";
  select.setAttribute("aria-label", "Second Contract (Survey Command Lv 5)");
  select.add(new Option("None (Single Contract)", "0"));
  f.Contracts.forEach((c, i) => {
    if (i === choice.Mission || (choice.Mode === 1 && c.Fallback)) {
      return;
    }
    select.add(new Option(`${c.Name} (+${c.Bonus} ◆)`, String(i + 1)));
  });
  select.value = String(choice.SecondMission);
  select.onchange = () => {
    choice.SecondMission = Number(select.value);
  };
  const label = document.createElement("label");
  label.htmlFor = "second-mission";
  label.append(
    document.createTextNode("2ND CONTRACT · SURVEY COMMAND LV 5"),
    select,
  );
  wrap.replaceChildren(label);
}

export function secondMissionField(
  latest: Frame | undefined,
  choice: {
    Rules: number;
    Mode: number;
    Mission: number;
    SecondMission: number;
  },
): { SecondMission?: number } {
  const { Rules, Mode, Mission, SecondMission } = choice;
  const vaultFallback =
    Mode === 1 && Boolean(latest?.Contracts?.[SecondMission - 1]?.Fallback);
  const ok =
    Rules === 1 &&
    stationLevel(latest?.Career, 3) >= 5 &&
    SecondMission > 0 &&
    SecondMission - 1 !== Mission &&
    !vaultFallback;
  return ok ? { SecondMission } : {};
}
