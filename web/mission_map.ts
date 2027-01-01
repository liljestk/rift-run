// Interactive Lobby Mission Map driven strictly by server catalog.Sectors.
// Keep runtime imports empty so Node unit tests can import helpers directly.
import type { AnomalyView, SectorDef } from "./catalog";
import type { Frame } from "./scene";

const SVG_NS = "http://www.w3.org/2000/svg";
let previewId = "";
let lastActiveId = "";
let lastP2P: boolean | undefined;

export type MapHooks = {
  lockFor: (sec: SectorDef) => string;
  anomalyFor: (id: string) => AnomalyView | undefined;
  anomalyBox?: (id: string) => HTMLElement | null;
};
type MapCtx = { box: HTMLElement; f: Frame; isP2P: boolean; hooks: MapHooks };

export const sectorLockedReason = (s: SectorDef, lv: number, p2p: boolean) =>
  p2p || lv >= s.MinLevel ? "" : "Requires Real Level " + s.MinLevel;
export const formatPopBand = (b?: string) =>
  b === "Active" || b === "Contested" ? b : "Quiet";

export function resolveSectorSelection(
  s: SectorDef[],
  id: string,
  lv: number,
  p2p: boolean,
) {
  const cur = s.find((x) => x.ID === id);
  return cur && !sectorLockedReason(cur, lv, p2p)
    ? cur.ID
    : (s.find((x) => !sectorLockedReason(x, lv, p2p))?.ID ?? s[0]?.ID ?? "");
}
export function resolvePreviewSector(
  s: SectorDef[],
  prev: string,
  active: string,
  lv: number,
  p2p: boolean,
  reset: boolean,
) {
  const cur = reset ? undefined : s.find((x) => x.ID === prev);
  return !s.length
    ? ""
    : !cur || (cur.ID !== active && !sectorLockedReason(cur, lv, p2p))
      ? active
      : cur.ID;
}
function el<K extends keyof HTMLElementTagNameMap>(
  t: K,
  cls?: string,
  txt?: string,
) {
  const n = document.createElement(t);
  n.className = cls ?? "";
  if (txt !== undefined) {
    n.textContent = txt;
  }
  return n;
}
function svgEl(tag: string, attrs: Record<string, string>) {
  const n = document.createElementNS(SVG_NS, tag);
  Object.entries(attrs).forEach(([k, v]) => n.setAttribute(k, v));
  return n;
}
function buildTrails(sectors: SectorDef[], lockFor: MapHooks["lockFor"]) {
  const svg = svgEl("svg", {
    class: "sector-trails",
    viewBox: "0 0 100 100",
    preserveAspectRatio: "none",
    "aria-hidden": "true",
  });
  sectors.slice(1).forEach((b, i) => {
    const a = sectors[i];
    svg.append(
      svgEl("line", {
        x1: "" + a.MapX,
        y1: "" + a.MapY,
        x2: "" + b.MapX,
        y2: "" + b.MapY,
        class: lockFor(b) ? "trail-locked" : "trail-open",
      }),
    );
  });
  return svg;
}
function addFlag(parent: HTMLElement, on: boolean, cls: string) {
  if (on) {
    const d = el("span", cls);
    d.setAttribute("aria-hidden", "true");
    parent.append(d);
  }
}
function buildNode(
  sec: SectorDef,
  idx: number,
  activeId: string,
  shownId: string,
  locked: string,
  an: AnomalyView | undefined,
  onPick: () => void,
) {
  const code = String(idx + 1).padStart(2, "0");
  const btn = el("button", "sector-node", code);
  const shown = sec.ID === shownId;
  btn.type = "button";
  Object.assign(btn.dataset, {
    sector: sec.ID,
    locked: "" + !!locked,
    selected: "" + (sec.ID === activeId),
    preview: "" + shown,
    anomaly: "" + !!an,
  });
  Object.assign(btn.style, { left: sec.MapX + "%", top: sec.MapY + "%" });
  btn.setAttribute("aria-pressed", "" + shown);
  btn.setAttribute(
    "aria-label",
    `${code} ${sec.Name} — CH ${sec.Chapter}, ${sec.Threat}, ${locked ? "Locked, " + locked : "Unlocked"}${an ? `, ANOMALY +${an.YieldPct}% YIELD` : ""}`,
  );
  if (an) {
    btn.append(el("span", "node-anomaly", `ANOMALY · +${an.YieldPct}% YIELD`));
  }
  addFlag(btn, sec.HasMagma, "pip-magma");
  addFlag(btn, sec.HasGuardian, "pip-guardian");
  btn.onclick = onPick;
  return btn;
}
function buildIntel(
  sec: SectorDef,
  active: SectorDef,
  locked: string,
  band: string,
  extra: HTMLElement | null,
  onReturn: () => void,
) {
  const card = el("article", "sector-intel");
  Object.assign(card.dataset, { previewLocked: "" + !!locked, sector: sec.ID });
  const head = el("header", "intel-head");
  head.append(
    el("h3", "", sec.Name),
    el("span", "sector-threat", `CH ${sec.Chapter} · ${sec.Threat}`),
  );
  const meta = el("div", "intel-meta");
  const pop = el("span", "intel-pop", band);
  pop.dataset.band = band;
  const tags = [
    el(
      "span",
      locked ? "intel-lock" : "intel-ready",
      locked ? "LOCKED · " + locked : "DEPLOY READY",
    ),
    pop,
    el("span", "intel-biome", sec.Biome.toUpperCase()),
    ...(sec.HasMagma ? [el("span", "intel-tag magma", "Magma")] : []),
    ...(sec.HasGuardian ? [el("span", "intel-tag guardian", "Guardian")] : []),
  ];
  meta.append(...tags);
  card.append(head, meta, ...(extra ? [extra] : []));
  const chips = el("div", "sector-chips");
  chips.append(...sec.Materials.map((m) => el("span", "sector-chip", m)));
  card.append(el("p", "intel-detail", sec.Detail), chips);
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
  const list = "open:Unlocked,lock:Locked,magma:Magma,guard:Guardian";
  for (const spec of list.split(",")) {
    const [k, txt] = spec.split(":");
    const item = el("span", "leg-item");
    item.append(el("i", "leg-" + k), txt);
    legend.append(item);
  }
  return legend;
}
function restoreFocus(box: HTMLElement, wasRet: boolean, shownId: string) {
  const ret = wasRet
    ? box.querySelector<HTMLButtonElement>(".sector-return")
    : null;
  const nd = Array.from(
    box.querySelectorAll<HTMLButtonElement>(".sector-node"),
  ).find((b) => b.dataset.sector === shownId);
  (ret ?? nd)?.focus({ preventScroll: true });
}
function pickMapState(
  sectors: SectorDef[],
  selected: string,
  hooks: MapHooks,
  isP2P: boolean,
) {
  const cur = sectors.find((s) => s.ID === selected);
  const activeId =
    cur && !hooks.lockFor(cur)
      ? cur.ID
      : (sectors.find((s) => !hooks.lockFor(s))?.ID ?? sectors[0].ID);
  const prevSec =
    activeId !== lastActiveId || isP2P !== lastP2P
      ? undefined
      : sectors.find((s) => s.ID === previewId);
  previewId =
    !prevSec || (prevSec.ID !== activeId && !hooks.lockFor(prevSec))
      ? activeId
      : prevSec.ID;
  lastActiveId = activeId;
  lastP2P = isP2P;
  return activeId;
}
function paintMap(
  ctx: MapCtx,
  activeId: string,
  onSelect: (id: string) => void,
) {
  const { box, f, isP2P, hooks } = ctx;
  const sectors = f.Sectors ?? [];
  const active = sectors.find((s) => s.ID === activeId) ?? sectors[0];
  const shown = sectors.find((s) => s.ID === previewId) ?? active;
  const hadFocus = box.contains(document.activeElement);
  const wasRet =
    document.activeElement instanceof HTMLElement &&
    document.activeElement.matches(".sector-return");
  const vp = el("div", "sector-viewport");
  vp.setAttribute("role", "group");
  vp.setAttribute("aria-label", "Sector mission map");
  vp.append(buildTrails(sectors, hooks.lockFor));
  sectors.forEach((sec, i) => {
    const locked = hooks.lockFor(sec);
    vp.append(
      buildNode(
        sec,
        i,
        active.ID,
        shown.ID,
        locked,
        hooks.anomalyFor(sec.ID),
        () => {
          previewId = sec.ID;
          if (!locked) {
            lastActiveId = sec.ID;
            lastP2P = isP2P;
            onSelect(sec.ID);
            return;
          }
          paintMap(ctx, active.ID, onSelect);
        },
      ),
    );
  });
  const intel = buildIntel(
    shown,
    active,
    hooks.lockFor(shown),
    formatPopBand(f.SectorPop?.[shown.ID]),
    hooks.anomalyBox?.(shown.ID) ?? null,
    () => {
      previewId = active.ID;
      paintMap(ctx, active.ID, onSelect);
    },
  );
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
  custom?: MapHooks,
): string {
  const box = document.getElementById("sector-map");
  const sectors = f.Sectors ?? [];
  if (!box || !sectors.length) {
    if (box) {
      box.hidden = true;
    }
    return "";
  }
  const th = f.Career && f.Workshop?.Thresholds;
  const lv = th ? th.filter((x) => x <= f.Career.RealXP).length || 1 : 1;
  const hooks = custom ?? {
    lockFor: (s: SectorDef) => sectorLockedReason(s, lv, isP2P),
    anomalyFor: () => undefined,
  };
  const activeId = pickMapState(sectors, selected, hooks, isP2P);
  box.hidden = false;
  paintMap({ box, f, isP2P, hooks }, activeId, onSelect);
  return activeId;
}
