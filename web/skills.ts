// Real skill tree lobby UI: point budget, 3 branches, live numeric previews and free respec.
import { selection } from "./briefing";
import { command } from "./protocol";
import { onlineCatalog, rank } from "./rank";
import { node } from "./recipe";
import type { Frame, SkillDef } from "./scene";
import type { GameTransport } from "./transport";

const branches = ["Excavator", "Ranger", "Enforcer"] as const;
const skillUnlockOffset = 2;
const baseDigTicks = 8;
const minDigTicks = 4;

const skillScale: Record<string, [string, number, string]> = {
  reinforced_suit: ["-", 5, "% blast dmg"],
  demolition: ["+", 10, "% structural"],
  rope_handling: ["+", 8, "% rope speed"],
  sure_footing: ["+", 5, "% safe fall"],
  ascender: ["+", 8, "% climb speed"],
  quick_hands: ["-", 5, "% reload time"],
  reinforcement: ["+", 5, "% plate HP"],
  targeting: ["+", 5, "% weak-point"],
};

let pending = "";
let notice = "";
let source: GameTransport | undefined;
let latestFrame: Frame | undefined;
let synced = false;

function digTicks(cur: number): number {
  return Math.max(minDigTicks, Math.floor(baseDigTicks * (1 - 0.1 * cur)));
}

function effectText(def: SkillDef, cur: number): string {
  if (def.ID === "cutting_edge") {
    const now = digTicks(cur);
    if (cur >= def.MaxRank) {
      return `Now: ${now} ticks · Max (8 → 7 → 6 → 5)`;
    }
    return `Now: ${now} → Next: ${digTicks(cur + 1)} ticks (8 → 7 → 6 → 5)`;
  }
  const [sign, step, suffix] = skillScale[def.ID] ?? ["+", 5, "%"];
  const now = cur === 0 ? "0%" : `${sign}${cur * step}%`;
  if (cur >= def.MaxRank) {
    return `Now: ${now}${suffix} · Max`;
  }
  return `Now: ${now} → Next: ${sign}${(cur + 1) * step}%${suffix}`;
}

function rankPips(cur: number, maxRank: number): HTMLElement {
  const glyphs = Array.from({ length: maxRank }, (_, i) =>
    i < cur ? "●" : "○",
  ).join(" ");
  const pips = node("span", glyphs, "skill-pips");
  pips.setAttribute("aria-label", `Rank ${cur} of ${maxRank}`);
  return pips;
}

function skillCard(
  def: SkillDef,
  cur: number,
  canSpend: boolean,
  send: (target: string) => void,
): HTMLElement {
  const card = node("div", "", "skill-card");
  card.dataset.skill = def.ID;
  card.dataset.rank = String(cur);
  const top = node("div", "", "skill-row");
  top.append(node("strong", def.Name), rankPips(cur, def.MaxRank));
  const detail = node("span", def.Detail, "skill-detail");
  const effect = node("span", effectText(def, cur), "skill-effect");
  const maxed = cur >= def.MaxRank;
  const btn = node("button", maxed ? "Max Rank" : "+ Rank", "skill-up");
  btn.type = "button";
  btn.disabled = !canSpend || maxed;
  btn.dataset.skillIndex = String(def.Index);
  btn.onclick = () => send(String(def.Index));
  card.append(top, detail, effect, btn);
  return card;
}

function branchColumn(
  branch: string,
  defs: SkillDef[],
  ranks: number[],
  canSpend: boolean,
  send: (target: string) => void,
): HTMLElement {
  const col = node("div", "", "skill-branch");
  col.dataset.branch = branch.toLowerCase();
  col.append(node("h3", branch));
  for (const def of defs) {
    if (def.Tree === branch) {
      col.append(skillCard(def, ranks[def.Index] ?? 0, canSpend, send));
    }
  }
  return col;
}

function headerBar(
  lv: number,
  avail: number,
  total: number,
  canReset: boolean,
  send: (target: string) => void,
): HTMLElement {
  const head = node("div", "", "skills-head");
  const summary = node("div", "", "skills-summary");
  summary.append(
    node(
      "strong",
      `Real Lv ${lv} · ${avail} / ${total} skill points available`,
    ),
    node("span", "Earn 1 point per Real level (Lv 3–10, max 8). Free respec."),
  );
  const reset = node("button", "Reset Skills (Free)", "skills-reset");
  reset.type = "button";
  reset.disabled = !canReset;
  reset.onclick = () => send("reset");
  head.append(summary, reset);
  return head;
}

function modeNote(online: boolean): HTMLElement | null {
  if (!online) {
    const p = node(
      "p",
      "Offline P2P active · Skills apply to online Real expeditions only.",
      "skills-note",
    );
    p.setAttribute("role", "note");
    return p;
  }
  if (selection.Rules === 0) {
    const p = node(
      "p",
      "Fast mode selected · Skills apply only to Real expeditions (you can still plan your Real build here).",
      "skills-note",
    );
    p.setAttribute("role", "note");
    return p;
  }
  return null;
}

function syncModeListeners() {
  if (synced) {
    return;
  }
  synced = true;
  document.getElementById("board")?.addEventListener("change", (ev) => {
    if (ev.target instanceof HTMLInputElement && ev.target.name === "Rules") {
      if (latestFrame) {
        renderSkills(latestFrame, source);
      }
    }
  });
  document.getElementById("tabs")?.addEventListener("click", () => {
    if (latestFrame) {
      renderSkills(latestFrame, source);
    }
  });
}

function syncTransportState(f: Frame, transport: GameTransport | undefined) {
  latestFrame = f;
  if (source !== transport) {
    source = transport;
    pending = "";
    notice = "";
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Skills saved to your profile";
  }
}

function isSaving(f: Frame): boolean {
  const status = f.Players[f.ID]?.Status;
  return Boolean(pending) || status === "saving" || status === "retrying save";
}

function buildGrid(
  defs: SkillDef[],
  ranks: number[],
  canSpend: boolean,
  send: (target: string) => void,
): HTMLElement {
  const grid = node("div", "", "skills-grid");
  for (const branch of branches) {
    grid.append(branchColumn(branch, defs, ranks, canSpend, send));
  }
  return grid;
}

export function renderSkills(f: Frame, transport: GameTransport | undefined) {
  const panel = document.getElementById("skills-panel");
  if (!panel) {
    return;
  }
  syncModeListeners();
  syncTransportState(f, transport);
  const online = onlineCatalog(f) && Boolean(transport);
  const lv = rank(f);
  const total = Math.max(0, lv - skillUnlockOffset);
  const ranks = f.Career?.Skills ?? [];
  const spent = ranks.reduce((sum, n) => sum + n, 0);
  const avail = Math.max(0, total - spent);
  const active = online && !isSaving(f);
  const send = (Target: string) => {
    if (pending || !transport || !online) {
      return;
    }
    pending = Array.from(crypto.getRandomValues(new Uint32Array(4))).join("-");
    notice = "Saving…";
    renderSkills(f, transport);
    transport.send(
      command("workshop", { Work: "skill", Target, Request: pending }),
    );
  };
  const feedback = node("span", notice, "skills-feedback");
  feedback.setAttribute("role", "status");
  const items: Node[] = [
    headerBar(lv, avail, total, active && spent > 0, send),
  ];
  const note = modeNote(online);
  if (note) {
    items.push(note);
  }
  items.push(
    feedback,
    buildGrid(f.Skills ?? [], ranks, active && avail > 0, send),
  );
  panel.replaceChildren(...items);
}
