// Authoritative Journal tab: weapons, bestiary, landmarks, events, achievements, Real records.
import type { NamedDef } from "./rc_hooks";
import type { Frame } from "./scene";

type Entry = readonly [id: string, name: string, detail: string];
type CardItem = readonly [
  name: string,
  detail: string,
  done: boolean,
  badge: string,
];

// Order matches journal.go bit positions 0..16.
const ENEMIES: readonly Entry[] = [
  ["mite", "Mite", "Swarming subterranean crawler"],
  ["scout", "Scout", "Fast alpine reconnaissance drone"],
  ["leaper", "Leaper", "Spring-legged ambush hunter"],
  ["walker", "Walker", "Bipedal patrol automaton"],
  ["digger", "Digger", "Burrowing rock-excavation rig"],
  ["sentry", "Sentry", "Hovering perimeter gunship"],
  ["striker", "Striker", "Heavy twin-cannon assault flyer"],
  ["sniper", "Sniper", "Long-range railgun marksman"],
  ["turret", "Turret", "Armored floor or ceiling emplacement"],
  ["colossus", "Colossus", "Siege walker with heavy plating"],
  ["drifter", "Drifter", "Neutral ore-scanning alpine nomad"],
  ["leviathan", "Leviathan", "Vault hovering siege guardian"],
  ["shield_carrier", "Shield Carrier", "Directional energy-barrier unit"],
  ["repair_drone", "Repair Drone", "Aerial field-repair support unit"],
  ["warden", "The Warden", "Frostline depot walker guardian"],
  ["sweeper", "Sweeper", "Fast Surge perimeter interceptor"],
  ["stalker", "Stalker", "Relentless Surge ambush hunter"],
];

// Order matches journal.go bit positions 0..5.
const LANDMARKS: readonly Entry[] = [
  ["relay_station", "Relay Station", "Village · Transmitter or control room"],
  ["mining_camp", "Mining Camp", "Quarry · Hut supplies or buried store"],
  ["freight_bridge", "Freight Bridge", "Pass · Carriage or severed cables"],
  ["machine_depot", "Machine Depot", "Facility · Gantry or cut supports"],
  [
    "research_bunker",
    "Research Bunker",
    "Facility · Hatch power or roof breach",
  ],
  ["excavation_pit", "Excavation Pit", "Quarry · Drill shaft or side tunnel"],
];

// Order matches journal.go bit positions 0..2.
const DYNAMIC_EVENTS: readonly Entry[] = [
  ["supply_drop", "Crashed Supply Transport", "Escorted surface drop & parts"],
  ["exposed_vault", "Exposed Underground Vault", "Cracked cavern vault & Core"],
  ["escaped_elite", "Escaped Elite Machine", "Roaming named high-value target"],
];

const FALLBACK_NAMED: readonly NamedDef[] = [
  {
    ID: 343,
    Name: "Last Avalanche",
    Source: "The Warden wreckage",
    Detail: "Triggers overhead avalanche and overhang fracture",
  },
  {
    ID: 344,
    Name: "Landlord",
    Source: "Machine depot cache",
    Detail: "2× structural collapse, masonry breach and gate damage",
  },
  {
    ID: 345,
    Name: "Dinner Bell",
    Source: "Research bunker cache",
    Detail: "2 kills within 6s spawn explosive mechanical chickens",
  },
];

const GRADES = ["Common", "Uncommon", "Rare", "Epic", "Legendary"] as const;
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

export function renderJournal(f: Frame) {
  const panel = document.getElementById("journal-panel");
  if (!panel) {
    return;
  }
  const p2p = document.body.classList.contains("p2p");
  const j = f.Career?.Journal;
  const sig = JSON.stringify([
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
    buildWeapons(f),
    buildCardSection(
      "BESTIARY",
      maskItems(ENEMIES, j?.Enemies ?? 0, "✓ Defeated"),
    ),
    buildCardSection(
      "LANDMARKS",
      maskItems(LANDMARKS, j?.Landmarks ?? 0, "✓ Visited"),
    ),
    buildCardSection(
      "DYNAMIC EVENTS",
      maskItems(DYNAMIC_EVENTS, j?.Events ?? 0, "✓ Encountered"),
    ),
    buildCardSection("ACHIEVEMENTS", medalItems(f)),
  );
  panel.replaceChildren(frag);
}
