// Interactive Lobby Mission Map driven strictly by server catalog.Sectors.
// Keep CSS imports outside this module so Node unit tests can import helpers directly.
import type { SectorDef } from "./catalog";
import type { Frame } from "./scene";

const SVG_NS = "http://www.w3.org/2000/svg";
let previewId = "";
let lastActiveId = "";
let lastP2P: boolean | undefined;

type MapCtx = { box: HTMLElement; f: Frame; isP2P: boolean; level: number };

export function sectorLockedReason(s: SectorDef, level: number, p2p: boolean) {
  return p2p || level >= s.MinLevel ? "" : "Requires Real Level " + s.MinLevel;
}

export function formatPopBand(band?: string) {
  return band === "Active" || band === "Contested" ? band : "Quiet";
}

export function resolveSectorSelection(
  sectors: SectorDef[],
  curId: string,
  lv: number,
  p2p: boolean,
) {
  if (!sectors.length) {
    return "";
  }
  const cur = sectors.find((s) => s.ID === curId);
  if (cur && !sectorLockedReason(cur, lv, p2p)) {
    return cur.ID;
  }
  const open = sectors.find((s) => !sectorLockedReason(s, lv, p2p));
  return open?.ID ?? sectors[0].ID;
}

export function resolvePreviewSector(
  sectors: SectorDef[],
  prev: string,
  activeId: string,
  lv: number,
  p2p: boolean,
  reset: boolean,
) {
  const cur = reset ? undefined : sectors.find((s) => s.ID === prev);
  if (!sectors.length) {
    return "";
  }
  if (!cur || (cur.ID !== activeId && !sectorLockedReason(cur, lv, p2p))) {
    return activeId;
  }
  return cur.ID;
}

function careerLevel(f: Frame): number {
  const th = f.Workshop?.Thresholds;
  return th?.length && f.Career
    ? th.filter((xp) => xp <= f.Career.RealXP).length || 1
    : 1;
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls?: string,
  text?: string,
) {
  const node = document.createElement(tag);
  if (cls) {
    node.className = cls;
  }
  if (text !== undefined) {
    node.textContent = text;
  }
  return node;
}

function svgEl(tag: string, attrs: Record<string, string>) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    node.setAttribute(k, v);
  }
  return node;
}

function addPip(btn: HTMLElement, cls: string) {
  const dot = el("span", cls);
  dot.setAttribute("aria-hidden", "true");
  btn.append(dot);
}

function buildTrails(sectors: SectorDef[], lv: number, p2p: boolean) {
  const svg = svgEl("svg", {
    class: "sector-trails",
    viewBox: "0 0 100 100",
    preserveAspectRatio: "none",
    "aria-hidden": "true",
  });
  sectors.slice(1).forEach((b, i) => {
    const a = sectors[i];
    const cls = !sectorLockedReason(b, lv, p2p) ? "trail-open" : "trail-locked";
    const [x1, y1, x2, y2] = [a.MapX, a.MapY, b.MapX, b.MapY].map(String);
    svg.append(svgEl("line", { x1, y1, x2, y2, class: cls }));
  });
  return svg;
}

function buildNode(
  sec: SectorDef,
  idx: number,
  activeId: string,
  shownId: string,
  locked: string,
  onPick: () => void,
) {
  const code = String(idx + 1).padStart(2, "0");
  const btn = el("button", "sector-node", code);
  const shown = sec.ID === shownId;
  btn.type = "button";
  Object.assign(btn.dataset, {
    sector: sec.ID,
    locked: String(!!locked),
    selected: String(sec.ID === activeId),
    preview: String(shown),
  });
  Object.assign(btn.style, { left: sec.MapX + "%", top: sec.MapY + "%" });
  btn.setAttribute("aria-pressed", String(shown));
  const st = locked ? "Locked, " + locked : "Unlocked";
  btn.setAttribute(
    "aria-label",
    `${code} ${sec.Name} — CH ${sec.Chapter}, ${sec.Threat}, ${st}`,
  );
  if (sec.HasMagma) {
    addPip(btn, "pip-magma");
  }
  if (sec.HasGuardian) {
    addPip(btn, "pip-guardian");
  }
  btn.onclick = onPick;
  return btn;
}

function buildIntel(
  sec: SectorDef,
  active: SectorDef,
  locked: string,
  band: string,
  onReturn: () => void,
) {
  const card = el("article", "sector-intel");
  card.dataset.previewLocked = String(Boolean(locked));
  card.dataset.sector = sec.ID;
  const head = el("header", "intel-head");
  head.append(
    el("h3", "", sec.Name),
    el("span", "sector-threat", `CH ${sec.Chapter} · ${sec.Threat}`),
  );
  const meta = el("div", "intel-meta");
  const pop = el("span", "intel-pop", band);
  pop.dataset.band = band;
  meta.append(
    el(
      "span",
      locked ? "intel-lock" : "intel-ready",
      locked ? "LOCKED · " + locked : "DEPLOY READY",
    ),
    pop,
    el("span", "intel-biome", sec.Biome.toUpperCase()),
  );
  if (sec.HasMagma) {
    meta.append(el("span", "intel-tag magma", "Magma"));
  }
  if (sec.HasGuardian) {
    meta.append(el("span", "intel-tag guardian", "Guardian"));
  }
  const chips = el("div", "sector-chips");
  sec.Materials.forEach((m) => chips.append(el("span", "sector-chip", m)));
  card.append(head, meta, el("p", "intel-detail", sec.Detail), chips);
  if (sec.ID !== active.ID) {
    const foot = el("footer", "intel-foot");
    const back = el("button", "sector-return", `Select ${active.Name}`);
    back.type = "button";
    back.onclick = onReturn;
    foot.append(el("span", "", `Deploying to: ${active.Name}`), back);
    card.append(foot);
  }
  return card;
}

function buildLegend() {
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

function restoreFocus(box: HTMLElement, wasRet: boolean, shownId: string) {
  const ret = wasRet
    ? box.querySelector<HTMLButtonElement>(".sector-return")
    : null;
  const node = Array.from(
    box.querySelectorAll<HTMLButtonElement>(".sector-node"),
  ).find((btn) => btn.dataset.sector === shownId);
  (ret ?? node)?.focus({ preventScroll: true });
}

function paintMap(
  ctx: MapCtx,
  activeId: string,
  onSelect: (id: string) => void,
) {
  const { box, f, isP2P, level } = ctx;
  const sectors = f.Sectors ?? [];
  const active = sectors.find((s) => s.ID === activeId) ?? sectors[0];
  const shown = sectors.find((s) => s.ID === previewId) ?? active;
  const prev = document.activeElement;
  const hadFocus = box.contains(prev);
  const wasRet = prev instanceof HTMLElement && prev.matches(".sector-return");
  const vp = el("div", "sector-viewport");
  vp.setAttribute("role", "group");
  vp.setAttribute("aria-label", "Sector mission map");
  vp.append(buildTrails(sectors, level, isP2P));
  sectors.forEach((sec, i) => {
    const locked = sectorLockedReason(sec, level, isP2P);
    vp.append(
      buildNode(sec, i, active.ID, shown.ID, locked, () => {
        previewId = sec.ID;
        if (!locked) {
          lastActiveId = sec.ID;
          lastP2P = isP2P;
          onSelect(sec.ID);
          return;
        }
        paintMap(ctx, active.ID, onSelect);
      }),
    );
  });
  const band = formatPopBand(f.SectorPop?.[shown.ID]);
  const lock = sectorLockedReason(shown, level, isP2P);
  const intel = buildIntel(shown, active, lock, band, () => {
    previewId = active.ID;
    paintMap(ctx, active.ID, onSelect);
  });
  box.replaceChildren(vp, buildLegend(), intel);
  if (hadFocus) {
    restoreFocus(box, wasRet, shown.ID);
  }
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
  const lv = careerLevel(f);
  const activeId = resolveSectorSelection(sectors, selected, lv, isP2P);
  const reset = activeId !== lastActiveId || isP2P !== lastP2P;
  previewId = resolvePreviewSector(
    sectors,
    previewId,
    activeId,
    lv,
    isP2P,
    reset,
  );
  lastActiveId = activeId;
  lastP2P = isP2P;
  box.hidden = false;
  paintMap({ box, f, isP2P, level: lv }, activeId, onSelect);
  return activeId;
}
