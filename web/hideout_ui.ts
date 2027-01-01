// Hideout Stations Hub, Schematic Decoder, and Fabrication Bench UI inside #shop.
import { selection } from "./briefing";
import type { CraftDef, StationDef } from "./catalog";
import { uniqueRequestId } from "./inventory_manage";
import {
  M3_MAT_ORDER,
  M3_SCHEMATIC_ORDER,
  canCraftM3,
  canUpgradeStation,
  matDisplayName,
  popcount32,
  stationLevel,
} from "./m3_calc";
import { renderModBench, type M3Send } from "./mod_bench";
import { command } from "./protocol";
import { onlineCatalog } from "./rank";
import { node } from "./recipe";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";

type CraftFilter = "all" | "rig" | "consumable" | "ammo";
const CRAFT_FILTERS: readonly [CraftFilter, string][] = [
  ["all", "All"],
  ["rig", "Rigs & Gear"],
  ["consumable", "Consumables"],
  ["ammo", "Ammo"],
];

let pending = "";
let notice = "";
let craftFilter: CraftFilter = "all";
let lastTransport: GameTransport | undefined;

function buildCostStrip(
  f: Frame,
  amber: number,
  cores: number,
  mats: number[],
): HTMLElement {
  const strip = node("div", "", "m3-costs");
  if (amber > 0) {
    strip.append(
      node("span", `${amber} ◆`, f.Bank < amber ? "m3-cost short" : "m3-cost"),
    );
  }
  if (cores > 0) {
    const have = f.Career?.Cores ?? 0;
    const label = `${cores} ${cores === 1 ? "Core" : "Cores"}`;
    strip.append(
      node("span", label, have < cores ? "m3-cost short" : "m3-cost"),
    );
  }
  const bank = f.Career?.MatBank ?? [];
  for (let i = 0; i < M3_MAT_ORDER.length; i++) {
    const need = mats[i] ?? 0;
    if (need <= 0) {
      continue;
    }
    const have = bank[i] ?? 0;
    strip.append(
      node(
        "span",
        `${matDisplayName(f, i)} ${have}/${need}`,
        have < need ? "m3-cost short" : "m3-cost",
      ),
    );
  }
  return strip;
}

function stationCard(
  f: Frame,
  st: StationDef,
  idx: number,
  busy: boolean,
  send: M3Send,
): HTMLElement {
  const cur = stationLevel(f.Career, idx);
  const check = canUpgradeStation(f, idx);
  const card = node("div", "", "m3-card m3-station");
  card.dataset.station = st.ID;
  const head = node("div", "", "m3-card-head");
  head.append(node("h3", st.Name), node("span", `Lv ${cur} / 5`, "m3-tag"));
  const curUnlock = st.Levels[cur - 1]?.Unlock ?? "";
  card.append(
    head,
    node("p", st.Detail, "m3-detail"),
    node("span", `Current: ${curUnlock}`, "m3-unlock"),
  );
  if (!check.next) {
    const maxBtn = node("button", "Max Level (5/5)");
    maxBtn.type = "button";
    maxBtn.disabled = true;
    card.append(maxBtn);
    return card;
  }
  const next = check.next;
  const reqs = [`Rank ${next.MinRank}`];
  if (next.SchematicsReq > 0) {
    reqs.push(
      `Decoded ${popcount32(f.Career?.DecodedMask ?? 0)}/${next.SchematicsReq}`,
    );
  }
  const costs = buildCostStrip(f, next.Amber, next.Cores, next.MatCost);
  const btn = node(
    "button",
    check.ok ? `Upgrade to Lv ${cur + 1}` : check.reason,
    check.ok ? "btn-primary" : "",
  );
  btn.type = "button";
  btn.disabled = busy || !check.ok;
  btn.onclick = () => send("upgrade_station", String(idx));
  card.append(
    node("span", `Next: ${next.Unlock} · ${reqs.join(" · ")}`, "m3-next"),
    costs,
    btn,
  );
  return card;
}

function schematicCard(
  f: Frame,
  id: string,
  bit: number,
  decMask: number,
  busy: boolean,
  send: M3Send,
): HTMLElement {
  const def = f.Loot?.Entries.find((e) => e.ID === id);
  const decoded = (decMask & (1 << bit)) !== 0;
  const card = node("div", "", "m3-card");
  if (decoded) {
    card.dataset.active = "true";
  }
  const head = node("div", "", "m3-card-head");
  const tag = decoded ? "Decoded · -50%" : "Pending";
  head.append(node("strong", def?.Name ?? id), node("span", tag, "m3-tag"));
  const label = decoded
    ? "Decoded (50% Core Discount)"
    : "Decode (50% Core Discount)";
  const action = node("button", label, decoded ? "" : "btn-primary");
  action.type = "button";
  action.disabled = busy || decoded;
  action.onclick = () => send("decode_schematic", id);
  card.append(head, node("p", def?.Detail ?? "", "m3-detail"), action);
  return card;
}

function decoderStrip(f: Frame, busy: boolean, send: M3Send): HTMLElement {
  const sec = node("section", "", "m3-sub");
  sec.append(node("h3", "Schematic Decoder"));
  const extMask = (f.Career?.SchematicMask ?? 0) >>> 0;
  const decMask = (f.Career?.DecodedMask ?? 0) >>> 0;
  const extracted = M3_SCHEMATIC_ORDER.map((id, bit) => ({ id, bit })).filter(
    ({ bit }) => (extMask & (1 << bit)) !== 0,
  );
  if (!extracted.length) {
    const empty =
      "Extract schematics or encrypted drives in Real sectors to unlock 50% Core research discounts.";
    sec.append(node("p", empty, "m3-empty"));
    return sec;
  }
  const row = node("div", "", "m3-grid");
  for (const { id, bit } of extracted) {
    row.append(schematicCard(f, id, bit, decMask, busy, send));
  }
  sec.append(row);
  return sec;
}

function matchesFilter(c: CraftDef): boolean {
  if (craftFilter === "all") {
    return true;
  }
  if (craftFilter === "rig") {
    return ["pack", "cutter", "secure", "headlamp"].includes(c.Kind);
  }
  return c.Kind === craftFilter;
}

function craftSection(
  f: Frame,
  busy: boolean,
  send: M3Send,
  redraw: () => void,
): HTMLElement {
  const sec = node("section", "", "m3-sub");
  sec.append(node("h3", "Fabrication Bench Crafts"));
  const bar = node("div", "", "m3-filters");
  for (const [id, label] of CRAFT_FILTERS) {
    const b = node("button", label, "m3-filter");
    b.type = "button";
    b.setAttribute("aria-pressed", String(craftFilter === id));
    b.onclick = () => {
      craftFilter = id;
      redraw();
    };
    bar.append(b);
  }
  const grid = node("div", "", "m3-grid");
  for (const craft of (f.Hideout?.Crafts ?? []).filter(matchesFilter)) {
    const check = canCraftM3(f, craft);
    const card = node("div", "", "m3-card");
    const head = node("div", "", "m3-card-head");
    head.append(
      node("strong", craft.Name),
      node("span", `Lv ${craft.MinRank}`, "m3-tag"),
    );
    const btn = node(
      "button",
      check.ok ? "Craft" : check.reason,
      check.ok ? "btn-primary" : "",
    );
    btn.type = "button";
    btn.disabled = busy || !check.ok;
    btn.onclick = () => send("craft_m3", craft.ID);
    card.append(
      head,
      node("p", craft.Detail, "m3-detail"),
      buildCostStrip(f, craft.Amber, craft.Cores, craft.Mats),
      btn,
    );
    grid.append(card);
  }
  sec.append(bar, grid);
  return sec;
}

function syncHideoutState(f: Frame, transport: GameTransport | undefined) {
  if (lastTransport !== transport) {
    lastTransport = transport;
    pending = "";
    notice = "";
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Hideout order saved";
  }
}

export function renderHideoutHub(
  f: Frame,
  transport: GameTransport | undefined,
) {
  const host = document.getElementById("hideout-hub");
  if (!host) {
    return;
  }
  syncHideoutState(f, transport);
  const show =
    selection.Rules === 1 &&
    onlineCatalog(f) &&
    Boolean(transport) &&
    Boolean(f.Hideout);
  host.hidden = !show;
  if (!show || !transport || !f.Hideout) {
    host.replaceChildren();
    return;
  }
  const saving = ["saving", "retrying save"].includes(
    f.Players[f.ID]?.Status ?? "",
  );
  const busy = Boolean(pending) || saving;
  const redraw = () => renderHideoutHub(f, transport);
  const send: M3Send = (Work, Target) => {
    if (busy) {
      return;
    }
    pending = uniqueRequestId();
    notice = "Saving…";
    redraw();
    transport.send(command("workshop", { Work, Target, Request: pending }));
  };
  const head = node("div", "", "m3-head");
  const title = node("div", "", "m3-head-title");
  title.append(
    node("h2", "HIDEOUT STATIONS"),
    node(
      "span",
      `◆ ${f.Bank} Amber · ${f.Career?.Cores ?? 0} Cores · ${popcount32(f.Career?.DecodedMask ?? 0)} Decoded`,
      "m3-summary",
    ),
  );
  const status = node("span", notice, "m3-feedback");
  status.setAttribute("role", "status");
  head.append(title, status);
  const stations = node("div", "", "m3-stations");
  f.Hideout.Stations.forEach((st, idx) =>
    stations.append(stationCard(f, st, idx, busy, send)),
  );
  const benchHost = node("div", "", "m3-mod-bench");
  renderModBench(f, benchHost, send, busy, redraw);
  host.replaceChildren(
    head,
    stations,
    decoderStrip(f, busy, send),
    craftSection(f, busy, send, redraw),
    benchHost,
  );
}
