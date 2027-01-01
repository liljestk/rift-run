// Interactive Lobby Mission Map driven strictly by server catalog.Sectors.
// Keep CSS imports outside this module so Node unit tests can import helpers directly.
import type { SectorDef } from "./catalog";
import type { Frame } from "./scene";

const SVG_NS = "http://www.w3.org/2000/svg";
let previewId = "";
let lastActiveId = "";

export function sectorLockedReason(
  s: SectorDef,
  level: number,
  isP2P: boolean,
): string {
  if (isP2P || level >= s.MinLevel) {
    return "";
  }
  return "Requires Real Level " + s.MinLevel;
}

export function formatPopBand(band?: string): string {
  if (band === "Active" || band === "Contested") {
    return band;
  }
  return "Quiet";
}

export function resolveSectorSelection(
  sectors: SectorDef[],
  current: string,
  level: number,
  isP2P: boolean,
): string {
  if (!sectors.length) {
    return "";
  }
  const cur = sectors.find((s) => s.ID === current);
  if (cur && !sectorLockedReason(cur, level, isP2P)) {
    return cur.ID;
  }
  const firstOpen = sectors.find((s) => !sectorLockedReason(s, level, isP2P));
  return firstOpen?.ID ?? sectors[0].ID;
}

function careerLevel(f: Frame): number {
  const thresholds = f.Workshop?.Thresholds;
  if (!thresholds?.length || !f.Career) {
    return 1;
  }
  return thresholds.filter((xp) => xp <= f.Career.RealXP).length || 1;
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className?: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) {
    node.className = className;
  }
  if (text !== undefined) {
    node.textContent = text;
  }
  return node;
}

function buildTrails(
  sectors: SectorDef[],
  level: number,
  isP2P: boolean,
): SVGSVGElement {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("class", "sector-trails");
  svg.setAttribute("viewBox", "0 0 100 100");
  svg.setAttribute("preserveAspectRatio", "none");
  svg.setAttribute("aria-hidden", "true");
  for (let i = 1; i < sectors.length; i++) {
    const prev = sectors[i - 1];
    const next = sectors[i];
    const open = !sectorLockedReason(next, level, isP2P);
    const line = document.createElementNS(SVG_NS, "line");
    line.setAttribute("x1", String(prev.MapX));
    line.setAttribute("y1", String(prev.MapY));
    line.setAttribute("x2", String(next.MapX));
    line.setAttribute("y2", String(next.MapY));
    line.setAttribute("class", open ? "trail-open" : "trail-locked");
    svg.append(line);
  }
  return svg;
}

function buildNodeButton(
  sec: SectorDef,
  index: number,
  activeId: string,
  shownId: string,
  locked: string,
  onPick: (sec: SectorDef) => void,
): HTMLButtonElement {
  const code = String(index + 1).padStart(2, "0");
  const btn = el("button", "sector-node", code);
  btn.type = "button";
  btn.dataset.sector = sec.ID;
  btn.dataset.locked = locked ? "true" : "false";
  btn.dataset.selected = sec.ID === activeId ? "true" : "false";
  btn.dataset.preview = sec.ID === shownId ? "true" : "false";
  btn.style.left = sec.MapX + "%";
  btn.style.top = sec.MapY + "%";
  btn.setAttribute("aria-pressed", String(sec.ID === shownId));
  const state = locked ? "Locked, " + locked : "Unlocked";
  btn.setAttribute(
    "aria-label",
    `${code} ${sec.Name} — Chapter ${sec.Chapter}, ${sec.Threat}, ${state}`,
  );
  if (sec.HasMagma) {
    const dot = el("span", "pip-magma");
    dot.setAttribute("aria-hidden", "true");
    btn.append(dot);
  }
  if (sec.HasGuardian) {
    const dot = el("span", "pip-guardian");
    dot.setAttribute("aria-hidden", "true");
    btn.append(dot);
  }
  btn.onclick = () => onPick(sec);
  return btn;
}

function buildIntelCard(
  sec: SectorDef,
  active: SectorDef,
  locked: string,
  popBand: string,
  onReturn: () => void,
): HTMLElement {
  const card = el("article", "sector-intel");
  card.dataset.previewLocked = locked ? "true" : "false";
  card.dataset.sector = sec.ID;

  const head = el("header", "intel-head");
  head.append(
    el("h3", "", sec.Name),
    el("span", "sector-threat", `CH ${sec.Chapter} · ${sec.Threat}`),
  );

  const meta = el("div", "intel-meta");
  const status = el(
    "span",
    locked ? "intel-lock" : "intel-ready",
    locked ? "LOCKED · " + locked : "DEPLOY READY",
  );
  const pop = el("span", "intel-pop", popBand);
  pop.dataset.band = popBand;
  const biome = el("span", "intel-biome", sec.Biome.toUpperCase());
  meta.append(status, pop, biome);
  if (sec.HasMagma) {
    meta.append(el("span", "intel-tag magma", "Magma"));
  }
  if (sec.HasGuardian) {
    meta.append(el("span", "intel-tag guardian", "Guardian"));
  }

  const chips = el("div", "sector-chips");
  for (const mat of sec.Materials) {
    chips.append(el("span", "sector-chip", mat));
  }

  card.append(head, meta, el("p", "intel-detail", sec.Detail), chips);
  if (locked) {
    const foot = el("footer", "intel-foot");
    foot.append(el("span", "", `Deploying to: ${active.Name}`));
    const back = el("button", "sector-return", `Select ${active.Name}`);
    back.type = "button";
    back.onclick = onReturn;
    foot.append(back);
    card.append(foot);
  }
  return card;
}

function buildLegend(): HTMLElement {
  const legend = el("div", "sector-legend");
  legend.setAttribute("aria-hidden", "true");
  const items: [string, string][] = [
    ["leg-open", "Unlocked"],
    ["leg-lock", "Locked"],
    ["leg-magma", "Magma"],
    ["leg-guard", "Guardian"],
  ];
  for (const [cls, text] of items) {
    const item = el("span", "leg-item");
    item.append(el("i", cls), document.createTextNode(text));
    legend.append(item);
  }
  return legend;
}

function paintMap(
  box: HTMLElement,
  f: Frame,
  isP2P: boolean,
  activeId: string,
  level: number,
  onSelect: (id: string) => void,
) {
  const sectors = f.Sectors ?? [];
  const active = sectors.find((s) => s.ID === activeId) ?? sectors[0];
  const shown = sectors.find((s) => s.ID === previewId) ?? active;
  const shownLocked = sectorLockedReason(shown, level, isP2P);

  const viewport = el("div", "sector-viewport");
  viewport.setAttribute("role", "group");
  viewport.setAttribute("aria-label", "Sector mission map");
  viewport.append(buildTrails(sectors, level, isP2P));
  sectors.forEach((sec, i) => {
    const locked = sectorLockedReason(sec, level, isP2P);
    viewport.append(
      buildNodeButton(sec, i, active.ID, shown.ID, locked, (picked) => {
        previewId = picked.ID;
        if (!sectorLockedReason(picked, level, isP2P)) {
          lastActiveId = picked.ID;
          onSelect(picked.ID);
          return;
        }
        paintMap(box, f, isP2P, active.ID, level, onSelect);
      }),
    );
  });

  const band = formatPopBand(f.SectorPop?.[shown.ID]);
  const intel = buildIntelCard(shown, active, shownLocked, band, () => {
    previewId = active.ID;
    paintMap(box, f, isP2P, active.ID, level, onSelect);
  });
  box.replaceChildren(viewport, buildLegend(), intel);
}

export function renderMissionMap(
  f: Frame,
  isP2P: boolean,
  selected: string,
  onSelect: (id: string) => void,
): string {
  const box = document.getElementById("sector-map");
  const sectors = f.Sectors ?? [];
  if (!box || !sectors.length) {
    if (box) {
      box.hidden = true;
    }
    return "";
  }
  const level = careerLevel(f);
  const activeId = resolveSectorSelection(sectors, selected, level, isP2P);
  const hasPreview = sectors.some((s) => s.ID === previewId);
  if (!hasPreview || activeId !== lastActiveId) {
    previewId = activeId;
    lastActiveId = activeId;
  }
  box.hidden = false;
  paintMap(box, f, isP2P, activeId, level, onSelect);
  return activeId;
}
