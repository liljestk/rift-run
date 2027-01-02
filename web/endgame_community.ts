// Server-Wide Community Project lobby card and Endgame debrief rows.
import type { Frame } from "./scene";
import {
  formatCommunityReward,
  formatProjectCountdown,
  projectProgressPct,
  type CommunityView,
} from "./endgame_types";

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const n = document.createElement(tag);
  if (cls) {
    n.className = cls;
  }
  if (text !== undefined) {
    n.textContent = text;
  }
  return n;
}

function appendCommunityExtras(
  sec: HTMLElement,
  cv: CommunityView,
  busy: boolean,
  onClaim: (cycle: string) => void,
) {
  if (cv.ConsequenceDetail) {
    sec.append(
      el(
        "div",
        "eg-consequence",
        `ACTIVE CONSEQUENCE · ${cv.ConsequenceDetail}`,
      ),
    );
  }
  for (const cl of cv.Claimable ?? []) {
    const btn = el(
      "button",
      "eg-btn claim",
      `Claim ${cl.Name} (${formatCommunityReward(cl.Reward)})`,
    );
    btn.type = "button";
    btn.dataset.claimCycle = String(cl.Cycle);
    btn.disabled = busy;
    btn.onclick = () => onClaim(String(cl.Cycle));
    sec.append(btn);
  }
}

export function buildCommunitySection(
  cv: CommunityView,
  busy: boolean,
  onClaim: (cycle: string) => void,
): HTMLElement {
  const sec = el("div", "eg-card");
  sec.id = "community-card";
  const pct = projectProgressPct(cv.Progress, cv.Target);
  const head = el("div", "eg-head");
  const statusPill =
    cv.Status === "succeeded" ? "COMPLETE" : formatProjectCountdown(cv.EndUnix);
  head.append(
    el("h3", "", "LIVING WORLD · COMMUNITY PROJECT"),
    el(
      "span",
      cv.Status === "succeeded" ? "eg-pill done" : "eg-pill",
      statusPill,
    ),
  );
  const track = el("div", "eg-progress");
  const fill = el("div", "eg-progress-fill");
  fill.style.width = `${pct}%`;
  track.append(fill);
  const plural = cv.ActivePilots === 1 ? "" : "s";
  const stats = `${cv.Progress} / ${cv.Target} (${pct}%) · Frozen for ${cv.ActivePilots} active pilot${plural} · You: ${cv.MyContrib}`;
  sec.append(
    head,
    el("strong", "eg-title", cv.Name),
    el("p", "eg-note", cv.Detail),
    track,
    el("div", "eg-stats", stats),
    el(
      "div",
      "eg-note",
      `Participation reward: ${formatCommunityReward(cv.Reward)}`,
    ),
  );
  appendCommunityExtras(sec, cv, busy, onClaim);
  return sec;
}

export function appendDebriefEndgame(f: Frame) {
  const rep = f.Players[f.ID]?.Report;
  const grid = document.querySelector("#debrief .debrief-grid");
  if (!rep || !grid || grid.querySelector("[data-eg-debrief]")) {
    return;
  }
  const add = (k: string, v: string) => {
    const dt = el("dt", "", k);
    dt.dataset.egDebrief = "1";
    const dd = el("dd", "", v);
    dd.dataset.egDebrief = "1";
    grid.append(dt, dd);
  };
  if (rep.RiftUnlocked) {
    add("Deep Frontier", `Unlocked Rift Rank ${rep.RiftUnlocked}`);
  }
  if (rep.OpDone && rep.OpID) {
    const label = rep.OpCompleted
      ? `Completed (+${rep.OpRewardAmber ?? 0} ◆ · +${rep.OpRewardXP ?? 0} XP)`
      : `Stage ${(rep.OpStage ?? 0) + 1}/3 Cleared (+${rep.OpRewardAmber ?? 0} ◆)`;
    add("Operation", label);
  }
  if (rep.ProjectContrib) {
    add("Community Project", `+${rep.ProjectContrib} contribution`);
  }
}
