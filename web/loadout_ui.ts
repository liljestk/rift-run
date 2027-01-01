// Real-mode Paper-Doll Pilot Rig controller and deploy wire payload builder.
import { armor } from "./armor";
import {
  AMMO_LABELS,
  CONSUMABLE_ORDER,
  clampDeployState,
  computePilotStats,
  type DeploySelection,
} from "./loadout_calc";
import { onlineCatalog } from "./rank";
import { syncDropForOverflow, syncRecoveryTray } from "./recovery_tray";
import type { Frame } from "./scene";
import { renderStashBrowser, resetStashNotice } from "./stash_browser";
import type { GameTransport } from "./transport";

export { syncDropForOverflow, syncRecoveryTray } from "./recovery_tray";

export type LoadoutBridge = {
  getSelection: () => { gear: number; suit: number };
  equip: (f: Frame, kind: "weapon" | "armor", id: number) => void;
};

let rigState: DeploySelection = {
  headlamp: false,
  deployBelt: [0, 0, 0],
  deployAmmo: [0, 0, 0, 0],
};
const ammoTouched = [false, false, false, false];
const CALIBER_KIND_GROUPS = [
  "pistol,handgun",
  "shotgun,smg,rifle,burst,spike,skip,spiral,needle,arrow,disc",
  "beam,pulse,lance,flare,nova,prism,laser,orb",
  "grenade,rocket,egg,mortar,meteor,mine,arc,bubble,hail,borer,chicken,swarm",
].map((s) => s.split(","));
let bridge: LoadoutBridge | undefined;

function toolCaliberIndex(f: Frame, gear: number): number {
  const tool = f.Tools?.[gear];
  if (!tool || tool.Clip <= 0) {
    return -1;
  }
  const kind = tool.Kind || "";
  return kind ? CALIBER_KIND_GROUPS.findIndex((g) => g.includes(kind)) : 2;
}

function autoPopulateAmmo(f: Frame) {
  const gear = bridge?.getSelection().gear ?? 0;
  if (gear < 2 || gear === f.RealStarter) {
    return;
  }
  const cal = toolCaliberIndex(f, gear);
  if (
    cal >= 0 &&
    !ammoTouched[cal] &&
    rigState.deployAmmo[cal] === 0 &&
    (f.Career?.AmmoStock?.[cal] ?? 0) > 0
  ) {
    rigState.deployAmmo[cal] = 1;
  }
}

export const setLoadoutBridge = (next: LoadoutBridge) => {
  bridge = next;
};

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  cls = "",
  text = "",
) {
  const n = document.createElement(tag);
  if (cls) {
    n.className = cls;
  }
  if (text) {
    n.textContent = text;
  }
  return n;
}

function btn(text: string, cls: string, onClick: () => void, disabled = false) {
  const n = el("button", cls, text);
  n.type = "button";
  n.disabled = disabled;
  n.onclick = onClick;
  return n;
}

export function realDeployFields(f: Frame | undefined, real: boolean) {
  if (!real || !f || !onlineCatalog(f)) {
    return {};
  }
  autoPopulateAmmo(f);
  const c = (rigState = clampDeployState(f.Career, rigState));
  return {
    ...(c.headlamp ? { Headlamp: true } : {}),
    ...(c.deployBelt.some((v) => v > 0) ? { DeployBelt: c.deployBelt } : {}),
    ...(c.deployAmmo.some((v) => v > 0) ? { DeployAmmo: c.deployAmmo } : {}),
  };
}

function statTile(label: string, value: string, badge = "") {
  const tile = el("div", "pd-stat");
  tile.append(el("small", "", label), el("strong", "", value));
  if (badge) {
    tile.append(el("em", "pd-safe", badge));
  }
  return tile;
}

function beltPicker(f: Frame, slot: number, redraw: () => void) {
  const wrap = el("label", "pd-belt-slot");
  const select = el("select");
  select.setAttribute("aria-label", `Belt slot ${5 + slot}`);
  select.add(new Option("Empty", "0"));
  const used = [0, 0, 0, 0, 0];
  rigState.deployBelt.forEach((code, i) => {
    if (i !== slot && code >= 1 && code <= CONSUMABLE_ORDER.length) {
      used[code - 1] += 1;
    }
  });
  CONSUMABLE_ORDER.forEach((id, idx) => {
    const avail = Math.max(0, (f.Career?.BeltStock?.[idx] ?? 0) - used[idx]);
    const name = f.Loot?.Entries.find((e) => e.ID === id)?.Name ?? id;
    const opt = new Option(`${name} · ×${avail}`, String(idx + 1));
    opt.disabled = avail <= 0 && rigState.deployBelt[slot] !== idx + 1;
    select.add(opt);
  });
  select.value = String(rigState.deployBelt[slot]);
  select.onchange = () => {
    rigState.deployBelt[slot] = Number(select.value);
    redraw();
  };
  wrap.append(el("span", "", `Belt ${5 + slot}`), select);
  return wrap;
}

function ammoStepper(f: Frame, cal: number, redraw: () => void) {
  const stock = Math.max(0, f.Career?.AmmoStock?.[cal] ?? 0);
  const maxB = Math.min(4, stock);
  const cur = rigState.deployAmmo[cal];
  const row = el("div", "pd-ammo-row");
  const ctrls = el("div", "pd-stepper");
  const step = (next: number) => () => {
    ammoTouched[cal] = true;
    rigState.deployAmmo[cal] = Math.max(0, Math.min(maxB, next));
    redraw();
  };
  const dec = btn("−", "pd-step-btn", step(cur - 1), cur <= 0);
  const inc = btn("+", "pd-step-btn", step(cur + 1), cur >= maxB);
  dec.setAttribute("aria-label", `Decrease ${AMMO_LABELS[cal]} ammo boxes`);
  inc.setAttribute("aria-label", `Increase ${AMMO_LABELS[cal]} ammo boxes`);
  ctrls.append(dec, el("b", "pd-step-val", `${cur}/${maxB}`), inc);
  row.append(
    el("span", "pd-ammo-name", `${AMMO_LABELS[cal]} (×${stock})`),
    ctrls,
  );
  return row;
}

function renderPaperDoll(f: Frame, host: HTMLElement, redraw: () => void) {
  const sel = bridge?.getSelection() ?? { gear: 0, suit: 0 };
  const s = computePilotStats(f, {
    gear: sel.gear,
    armor,
    suit: sel.suit,
    headlamp: rigState.headlamp,
    belt: rigState.deployBelt,
    ammo: rigState.deployAmmo,
  });
  const head = el("div", "pd-head");
  head.append(
    el("h2", "", "PILOT RIG"),
    el("span", "pd-sub", "REAL EXPEDITION"),
  );
  const grid = el("div", "pd-stats");
  const mk = (t: number) =>
    `Mk ${["I", "II", "III", "IV"][Math.max(1, Math.min(4, t)) - 1]}`;
  const secUnit = s.secureSlots === 1 ? "slot" : "slots";
  const boxUnit = s.ammoBoxes === 1 ? "box" : "boxes";
  grid.append(
    statTile("HP / ARMOR", `${s.hp} / ${s.armor}`),
    statTile(
      "PACK",
      `Pack ${mk(s.packTier)} · ${s.packSlots} slots`,
      "SAFE ON DEATH",
    ),
    statTile("CUTTER", s.maxDigTier, "SAFE ON DEATH"),
    statTile(
      "SECURE",
      `Secure Case ${mk(s.secureTier)} · ${s.secureSlots} ${secUnit}`,
      "SAFE ON DEATH",
    ),
    statTile("CAVE LIGHT", s.caveLight),
    statTile("BELT / AMMO", `${s.beltLoaded}/3 · ${s.ammoBoxes} ${boxUnit}`),
  );
  const lamps = Math.max(0, f.Career?.Headlamps ?? 0);
  const lampTxt = `Headlamp ×${lamps} · ${rigState.headlamp ? "ON (Lost on death)" : "OFF"}`;
  const lampCls = `pd-lamp${rigState.headlamp ? " active" : ""}`;
  const lampBtn = btn(
    lampTxt,
    lampCls,
    () => {
      rigState.headlamp = !rigState.headlamp;
      redraw();
    },
    lamps <= 0,
  );
  lampBtn.setAttribute("aria-pressed", String(rigState.headlamp));
  const belt = el("div", "pd-belt");
  belt.append(
    beltPicker(f, 0, redraw),
    beltPicker(f, 1, redraw),
    beltPicker(f, 2, redraw),
  );
  const ammo = el("div", "pd-ammo");
  AMMO_LABELS.forEach((_, cal) => ammo.append(ammoStepper(f, cal, redraw)));
  host.replaceChildren(head, grid, lampBtn, belt, ammo);
}

export function renderLoadoutHub(
  f: Frame,
  real: boolean,
  transport: GameTransport | undefined,
) {
  syncRecoveryTray(f, real, transport, resetStashNotice);
  syncDropForOverflow(f, real);
  const rig = document.getElementById("paperdoll-rig");
  const stash = document.getElementById("stash-browser");
  const show = real && onlineCatalog(f);
  if (rig) {
    rig.hidden = !show;
  }
  if (stash) {
    stash.hidden = !show;
  }
  if (!show || !rig || !stash) {
    rig?.replaceChildren();
    stash?.replaceChildren();
    return;
  }
  autoPopulateAmmo(f);
  rigState = clampDeployState(f.Career, rigState);
  const redraw = () => renderLoadoutHub(f, real, transport);
  renderPaperDoll(f, rig, redraw);
  renderStashBrowser(f, stash, {
    getState: () => rigState,
    equip: (fr, kind, id) => bridge?.equip(fr, kind, id),
    redraw,
  });
}
