// Authoritative Journal tab: weapons, bestiary, landmarks, events, achievements, Real records.
import {
  DYNAMIC_EVENTS,
  ENEMIES,
  FALLBACK_NAMED,
  GRADES,
  LANDMARKS,
  type Entry,
} from "./journal_data";
import type { Frame } from "./scene";

type CardItem = readonly [
  name: string,
  detail: string,
  done: boolean,
  badge: string,
];

type CodexTab = "all" | "weapons" | "bestiary" | "world" | "achievements";
const CODEX_TABS: readonly [CodexTab, string][] = [
  ["all", "All Entries"],
  ["weapons", "Weapons & Named"],
  ["bestiary", "Bestiary"],
  ["world", "Landmarks & Events"],
  ["achievements", "Achievements"],
];
let activeCodex: CodexTab = "all";
let lastSignature = "";

function el(tag: string, text = "", cls = "") {
  const node = document.createElement(tag);
  if (text) {
    node.textContent = text;
  }
  if (cls) {
    node.className = cls;
  }
  return node;
}

const hasBit = (mask: number, bit: number) => ((mask >>> bit) & 1) !== 0;

function weaponSeen(f: Frame, id: number): boolean {
  const word = f.Career?.Journal?.WeaponsSeen?.[id >> 5] ?? 0;
  return (f.Stash?.[id] ?? 0) > 0 || ((word >>> (id & 31)) & 1) !== 0;
}

function sectionHeader(title: string, found: number, total: number) {
  const wrap = el("div", "", "journal-head");
  const h = el("h2", title);
  h.append(el("span", `${found} / ${total}`));
  const bar = document.createElement("progress");
  bar.max = Math.max(1, total);
  bar.value = found;
  bar.setAttribute("aria-label", `${title} discovered`);
  wrap.append(h, bar);
  return wrap;
}

function buildRecords(f: Frame) {
  const j = f.Career?.Journal;
  const box = el("div", "", "journal-records");
  box.append(el("small", "REAL PERSONAL RECORDS"));
  const grid = el("div", "", "journal-record-grid");
  const stats = [
    ["Best Amber", "◆ " + (j?.BestAmber ?? 0)],
    ["Best Kills", String(j?.BestKills ?? 0)],
    ["Guardian Kills", String(j?.BossKills ?? 0)],
  ];
  for (const [label, value] of stats) {
    const stat = el("div", "", "journal-stat");
    stat.append(el("strong", value), el("span", label));
    grid.append(stat);
  }
  box.append(grid);
  return box;
}

function buildWeapons(f: Frame) {
  const byGrade = new Map<string, [number, number]>(
    GRADES.map((g) => [g, [0, 0]]),
  );
  let total = 0;
  let discovered = 0;
  for (let id = 2; id < f.Tools.length; id++) {
    if (id === f.RealStarter) {
      continue;
    }
    total++;
    const seen = weaponSeen(f, id);
    if (seen) {
      discovered++;
    }
    const bucket = byGrade.get(f.Tools[id].Grade);
    if (bucket) {
      bucket[1]++;
      bucket[0] += seen ? 1 : 0;
    }
  }
  const section = el("div", "", "journal-section");
  section.append(sectionHeader("WEAPONS", discovered, total));
  const grades = el("div", "", "journal-grades");
  for (const g of GRADES) {
    const [have, all] = byGrade.get(g) ?? [0, 0];
    const pill = el("div", "", "journal-pill");
    pill.append(el("span", g), el("strong", `${have}/${all}`));
    grades.append(pill);
  }
  section.append(grades, el("h3", "NAMED LEGENDARIES"));
  const namedGrid = el("div", "", "journal-named");
  for (const item of f.Named?.length ? f.Named : FALLBACK_NAMED) {
    const found = weaponSeen(f, item.ID);
    const card = el(
      "div",
      "",
      "journal-card named" + (found ? " discovered" : ""),
    );
    const top = el("div", "", "journal-card-top");
    top.append(
      el("strong", item.Name),
      el("b", found ? "✓ Discovered" : "Undiscovered"),
    );
    card.append(
      top,
      el("small", "Source · " + item.Source),
      el("span", item.Detail),
    );
    namedGrid.append(card);
  }
  section.append(namedGrid);
  return section;
}

function buildCardSection(title: string, items: readonly CardItem[]) {
  const found = items.filter(([, , ok]) => ok).length;
  const section = el("div", "", "journal-section");
  section.append(sectionHeader(title, found, items.length));
  const grid = el("div", "", "journal-grid");
  for (const [name, detail, ok, badge] of items) {
    const card = el("div", "", "journal-card" + (ok ? " discovered" : ""));
    const top = el("div", "", "journal-card-top");
    top.append(el("strong", name), el("b", badge));
    card.append(top, el("span", detail));
    grid.append(card);
  }
  section.append(grid);
  return section;
}

function maskItems(
  entries: readonly Entry[],
  mask: number,
  done: string,
): CardItem[] {
  return entries.map(([, name, detail], idx) => {
    const ok = hasBit(mask, idx);
    return [name, detail, ok, ok ? done : "Undiscovered"];
  });
}

function medalItems(f: Frame): CardItem[] {
  const row = (name: string, detail: string, ok: boolean): CardItem => [
    name,
    detail,
    ok,
    ok ? "★ Unlocked" : "Locked",
  ];
  return [
    row("First Escape", "Extract from a Real expedition", f.Runs >= 1),
    row("Prospector", "Earn 10 total amber in Real", f.Earned >= 10),
    row("Regular", "Complete 5 Real extractions", f.Runs >= 5),
  ];
}

function buildCodexTabs(onPick: () => void) {
  const bar = el("div", "", "codex-tabs");
  for (const [id, label] of CODEX_TABS) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "codex-tab";
    btn.textContent = label;
    btn.setAttribute("aria-pressed", String(activeCodex === id));
    btn.onclick = () => {
      activeCodex = id;
      lastSignature = "";
      onPick();
    };
    bar.append(btn);
  }
  return bar;
}

function showCodex(tab: CodexTab) {
  return activeCodex === "all" || activeCodex === tab;
}

function appendCodexSections(frag: DocumentFragment, f: Frame) {
  const j = f.Career?.Journal;
  const enemies = j ? j.Enemies : 0;
  const landmarks = j ? j.Landmarks : 0;
  const events = j ? j.Events : 0;
  if (showCodex("weapons")) {
    frag.append(buildWeapons(f));
  }
  if (showCodex("bestiary")) {
    frag.append(
      buildCardSection("BESTIARY", maskItems(ENEMIES, enemies, "✓ Defeated")),
    );
  }
  if (showCodex("world")) {
    frag.append(
      buildCardSection(
        "LANDMARKS",
        maskItems(LANDMARKS, landmarks, "✓ Visited"),
      ),
      buildCardSection(
        "DYNAMIC EVENTS",
        maskItems(DYNAMIC_EVENTS, events, "✓ Encountered"),
      ),
    );
  }
  if (showCodex("achievements")) {
    frag.append(buildCardSection("ACHIEVEMENTS", medalItems(f)));
  }
}

export function renderJournal(f: Frame) {
  const panel = document.getElementById("journal-panel");
  if (!panel) {
    return;
  }
  const p2p = document.body.classList.contains("p2p");
  const j = f.Career?.Journal;
  const sig = JSON.stringify([
    activeCodex,
    p2p,
    f.Runs,
    f.Earned,
    f.Tools.length,
    j,
    f.Stash,
  ]);
  if (sig === lastSignature && panel.childElementCount > 0) {
    return;
  }
  lastSignature = sig;
  const frag = document.createDocumentFragment();
  if (p2p) {
    frag.append(
      el(
        "p",
        "Offline P2P keeps local stats only. Online raids save Journal discoveries.",
        "journal-p2p",
      ),
    );
  }
  frag.append(
    buildRecords(f),
    buildCodexTabs(() => renderJournal(f)),
  );
  appendCodexSections(frag, f);
  const existingCodex = panel.querySelector("#codex-room");
  const codex = existingCodex ?? Object.assign(el("div"), { id: "codex-room" });
  frag.append(codex);
  panel.replaceChildren(frag);
}
