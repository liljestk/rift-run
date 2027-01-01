// Codex Trophy Room mounted inside #journal-panel (#codex-room).
import { uniqueRequestId } from "./inventory_manage";
import { M3_RELIC_ORDER, codexSummary } from "./m3_calc";
import { command } from "./protocol";
import { onlineCatalog } from "./rank";
import { node } from "./recipe";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

let pending = "";
let notice = "";
let lastTransport: GameTransport | undefined;

function buildChapterTracker(
  f: Frame,
  stage: number,
  total: number,
): HTMLElement {
  const sec = node("section", "", "codex-block");
  const head = node("div", "", "codex-head");
  head.append(
    node("h2", "24-MISSION STORY TRACKER"),
    node("span", `${Math.min(stage, total)} / ${total}`, "codex-count"),
  );
  const bar = document.createElement("progress");
  bar.max = Math.max(1, total);
  bar.value = Math.min(stage, total);
  bar.setAttribute("aria-label", "Story chapter progress");
  sec.append(head, bar);
  const active = f.Chapters?.[stage];
  if (!active) {
    const done =
      stage >= total
        ? "All 24 story missions complete · Anomaly Sector mastery active."
        : "Connect to the live server to track story chapters.";
    sec.append(node("p", done, "codex-active-meta"));
    return sec;
  }
  const secName =
    f.Sectors?.find((s) => s.ID === active.SectorID)?.Name ?? active.SectorID;
  const card = node("div", "", "codex-chapter-card");
  const top = node("div", "", "codex-card-top");
  top.append(
    node("strong", `Chapter ${active.Chapter}.${active.Step} · ${active.Name}`),
    node("span", secName, "codex-tag"),
  );
  card.append(
    top,
    node("p", active.Goal, "codex-detail"),
    node(
      "small",
      `Reward: +${active.RewardAmber} ◆ · +${active.RewardXP} XP · ${active.Unlock}`,
      "codex-reward",
    ),
  );
  sec.append(card);
  return sec;
}

function buildSectorMatrix(
  f: Frame,
  visited: number,
  total: number,
): HTMLElement {
  const sec = node("section", "", "codex-block");
  const head = node("div", "", "codex-head");
  head.append(
    node("h2", "SECTOR DISCOVERY MATRIX"),
    node("span", `${visited} / ${total}`, "codex-count"),
  );
  const mask = (f.Career?.SectorsVisited ?? 0) >>> 0;
  const grid = node("div", "", "codex-sector-grid");
  (f.Sectors ?? []).forEach((s, idx) => {
    const ok = (mask & (1 << idx)) !== 0;
    const card = node("div", "", ok ? "codex-tile discovered" : "codex-tile");
    card.append(
      node("strong", s.Name),
      node("span", `CH ${s.Chapter} · ${ok ? "Visited" : "Unvisited"}`),
    );
    grid.append(card);
  });
  sec.append(head, grid);
  return sec;
}

function relicMeta(
  f: Frame,
  def: NonNullable<Frame["Loot"]>["Entries"][number] | undefined,
  id: string,
  ok: boolean,
) {
  if (ok) {
    return {
      label: def?.Name ?? id,
      status: def?.Apex ? "Apex Trophy" : "Extracted",
      detail: def?.Detail ?? "",
    };
  }
  const names = (def?.Sectors ?? []).map(
    (sid) => f.Sectors?.find((s) => s.ID === sid)?.Name ?? sid,
  );
  return {
    label: "Unknown Relic",
    status: "Silhouette",
    detail: `Sector: ${names.join(", ") || "Frostline"}`,
  };
}

function relicCard(
  f: Frame,
  id: string,
  bit: number,
  mask: number,
): HTMLElement {
  const def = f.Loot?.Entries.find((e) => e.ID === id);
  const ok = (mask & (1 << bit)) !== 0;
  const card = node("div", "", ok ? "codex-relic discovered" : "codex-relic");
  if (ok && def?.Color) {
    card.style.setProperty("--relic-color", def.Color);
  }
  const meta = relicMeta(f, def, id, ok);
  const top = node("div", "", "codex-card-top");
  top.append(
    node("strong", meta.label),
    node("span", meta.status, "codex-tag"),
  );
  card.append(top, node("p", meta.detail, "codex-detail"));
  return card;
}

function buildRelicGallery(
  f: Frame,
  found: number,
  total: number,
): HTMLElement {
  const sec = node("section", "", "codex-block");
  const head = node("div", "", "codex-head");
  head.append(
    node("h2", "RELIC TROPHY GALLERY"),
    node("span", `${found} / ${total}`, "codex-count"),
  );
  const mask = (f.Career?.RelicMask ?? 0) >>> 0;
  const grid = node("div", "", "codex-relic-grid");
  M3_RELIC_ORDER.forEach((id, bit) => grid.append(relicCard(f, id, bit, mask)));
  sec.append(head, grid);
  return sec;
}

function buildMilestones(
  summary: ReturnType<typeof codexSummary>,
  busy: boolean,
  canClaim: boolean,
  sendClaim: (idx: number) => void,
): HTMLElement {
  const sec = node("section", "", "codex-block");
  const done = summary.milestones.filter((m) => m.claimed).length;
  const head = node("div", "", "codex-head");
  head.append(
    node("h2", "CODEX MILESTONES"),
    node(
      "span",
      `${done} / ${summary.milestones.length} claimed`,
      "codex-count",
    ),
  );
  const grid = node("div", "", "codex-milestone-grid");
  for (const m of summary.milestones) {
    const card = node(
      "div",
      "",
      m.claimed
        ? "codex-milestone claimed"
        : m.unlocked
          ? "codex-milestone ready"
          : "codex-milestone",
    );
    const top = node("div", "", "codex-card-top");
    top.append(
      node("strong", m.name),
      node("span", `${m.progress} / ${m.target}`, "codex-tag"),
    );
    const reward = node(
      "small",
      `+${m.rewardAmber} ◆ · +${m.rewardXP} XP`,
      "codex-reward",
    );
    const btn = node(
      "button",
      m.claimed ? "✓ Claimed" : m.unlocked ? "Claim" : "Locked",
      m.unlocked && !m.claimed ? "btn-primary" : "",
    );
    btn.type = "button";
    btn.disabled = !canClaim || busy || !m.unlocked || m.claimed;
    btn.onclick = () => sendClaim(m.index);
    card.append(top, node("p", m.detail, "codex-detail"), reward, btn);
    grid.append(card);
  }
  sec.append(head, grid);
  return sec;
}

function syncCodexState(f: Frame, transport: GameTransport | undefined) {
  if (lastTransport !== transport) {
    lastTransport = transport;
    pending = "";
    notice = "";
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Codex milestone claimed";
  }
}

export function renderCodexRoom(
  f: Frame,
  transport: GameTransport | undefined,
) {
  const host = document.getElementById("codex-room");
  if (!host) {
    return;
  }
  syncCodexState(f, transport);
  const summary = codexSummary(f);
  const online = onlineCatalog(f) && Boolean(transport);
  const saving = ["saving", "retrying save"].includes(
    f.Players[f.ID]?.Status ?? "",
  );
  const busy = Boolean(pending) || saving;
  const sendClaim = (idx: number) => {
    if (!online || !transport || busy) {
      return;
    }
    pending = uniqueRequestId();
    notice = "Claiming…";
    renderCodexRoom(f, transport);
    transport.send(
      command("workshop", {
        Work: "claim_codex",
        Target: String(idx),
        Request: pending,
      }),
    );
  };
  const status = node("span", notice, "m3-feedback");
  status.setAttribute("role", "status");
  host.replaceChildren(
    status,
    buildChapterTracker(f, summary.chapterStage, summary.chaptersTotal),
    buildSectorMatrix(f, summary.sectorsVisited, summary.sectorsTotal),
    buildRelicGallery(f, summary.relicsFound, summary.relicsTotal),
    buildMilestones(summary, busy, online, sendClaim),
  );
}
