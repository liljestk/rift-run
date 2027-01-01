// Server-confirmed Workshop Master-Detail Workbench & Supply Shop orchestration.
import { armory } from "./armor";
import { dupesButton, uniqueRequestId } from "./inventory_manage";
import { requiredResearchLab, stationLevel } from "./m3_calc";
import { command } from "./protocol";
import * as rnk from "./rank";
import { node } from "./recipe";
import type { Frame } from "./scene";
import { market } from "./store";
import type { GameTransport } from "./transport";
import {
  benchAction,
  buildBlueprintCard,
  type WorkshopSubmit,
} from "./workshop_blueprint";
import { buildCatalogList } from "./workshop_catalog";
import "./workshop.css";
import "./workshop_detail.css";

let target = "";
let pending = "";
let notice = "";
let source: GameTransport | undefined;

function picker(
  name: string,
  list: [string, string][],
  value: string,
  change: (k: string) => void,
) {
  const select = node("select");
  select.setAttribute("aria-label", name);
  list.forEach(([key, text]) => select.add(new Option(text, key)));
  select.value = value;
  select.onchange = () => change(select.value);
  return select;
}

function sortedEntries(f: Frame) {
  return Object.entries(f.Workshop!.Recipes).sort(
    (a, b) => a[1].Level - b[1].Level || a[1].Item - b[1].Item,
  );
}

function projectMenus(
  f: Frame,
  entries: [string, rnk.Recipe][],
  choose: (key: string) => void,
) {
  const w = f.Workshop!;
  const rec = w.Recipes[target];
  const plans = w.Projects.map((p, i) => {
    const learned = f.Career.Research[i];
    const rec0 = entries.find(([, r]) => r.Project === i)?.[1];
    const cost = rnk.researchCoreCost(f, i, rec0);
    const labOk = stationLevel(f.Career, 0) >= requiredResearchLab(p.Level);
    const ready = labOk && rnk.rank(f) >= p.Level && f.Career.Cores >= cost;
    const tag = learned ? "✓ " : ready ? "Ready · " : "";
    return {
      i,
      label: `${tag}Lv ${p.Level} · ${p.Name}`,
      order: learned ? 1 : ready ? 0 : 2,
      lv: p.Level,
    };
  }).sort((a, b) => a.order - b.order || a.lv - b.lv);
  const projects = picker(
    "Research project",
    plans.map((p) => [String(p.i), p.label]),
    String(rec.Project),
    (id) => {
      const opts = entries.filter(([, r]) => r.Project === Number(id));
      choose((opts.find(([, r]) => rnk.owned(f, r) > 0) ?? opts[0])[0]);
    },
  );
  const variants = entries.filter(([, r]) => r.Project === rec.Project);
  const items = picker(
    "Blueprint",
    variants.map(([k, r]) => [
      k,
      rnk.itemName(f, r) + (rnk.owned(f, r) ? " ×" + rnk.owned(f, r) : ""),
    ]),
    target,
    choose,
  );
  items.disabled = variants.length === 1;
  return { projects, items, variants };
}

function wallet(f: Frame, send: WorkshopSubmit) {
  const c = f.Career;
  const top = node("div", "", "wallet");
  const sec = Math.floor(c.ActiveTicks / f.Hz);
  const rankBlock = node("div", "", "wallet-rank");
  rankBlock.append(
    node("strong", rnk.xpSummary(f)),
    node(
      "span",
      `${Math.floor(sec / 60)}m ${sec % 60}s active · ${rnk.nextGoal(f)}`,
    ),
  );
  const stockBlock = node("div", "", "wallet-stock");
  stockBlock.append(
    node("strong", `${rnk.cores(c.Cores)} · ${f.Bank} amber`),
    node("span", rnk.cargo(c) || "No components stored"),
  );
  const actions = node("div", "", "bench-actions");
  actions.append(
    benchAction(
      "Sell 1 Core for 5 amber",
      () => send("sell", "core"),
      c.Cores > 0,
    ),
    dupesButton(f, () => send("sell", "dupes")),
  );
  top.append(rankBlock, stockBlock, actions);
  return top;
}

export function openPlan(f: Frame, key: string) {
  if (!source || !f.Workshop?.Recipes[key]) {
    return;
  }
  target = key;
  notice = "";
  workshop(f, source);
  document.querySelector<HTMLButtonElement>('#tabs [value="shop"]')?.click();
  document.querySelector<HTMLSelectElement>("#bench select")?.focus();
}

function syncSource(f: Frame, transport: GameTransport) {
  if (source !== transport) {
    source = transport;
    pending = "";
    notice = "";
    target = f.Workshop!.Recipes[f.Career.Pinned] ? f.Career.Pinned : "a6";
  }
  if (f.WorkAck && f.WorkAck === pending) {
    pending = "";
    notice = f.WorkError || "Saved to your profile";
  }
}

export function workshop(f: Frame, transport: GameTransport | undefined) {
  const box = document.getElementById("bench")!;
  const tab = document.querySelector<HTMLButtonElement>(
    '#tabs [value="shop"]',
  )!;
  tab.disabled = !rnk.onlineCatalog(f);
  if (tab.disabled || !transport) {
    box.replaceChildren();
    return;
  }
  syncSource(f, transport);
  const choose = (key: string) => {
    target = key;
    notice = "";
    workshop(f, transport);
  };
  const send: WorkshopSubmit = (Work, Target = target) => {
    if (pending) {
      return;
    }
    pending = uniqueRequestId();
    notice = "Saving…";
    workshop(f, transport);
    transport.send(command("workshop", { Work, Target, Request: pending }));
  };
  armory(f, (id) => send("buy", "a" + id));
  market(f, (id) => send("buy", "w" + id));
  const entries = sortedEntries(f);
  const rec = f.Workshop!.Recipes[target];
  const { projects, items, variants } = projectMenus(f, entries, choose);
  const feedback = node("span", notice, "feedback");
  feedback.setAttribute("role", "status");
  const split = node("div", "", "bench-split");
  const master = node("div", "", "bench-master");
  const pickers = node("div", "", "bench-pickers");
  pickers.append(projects, items);
  master.append(
    pickers,
    buildCatalogList(f, entries, rec.Project, choose, () =>
      workshop(f, transport),
    ),
  );
  const detailCol = node("div", "", "bench-detail");
  detailCol.append(
    feedback,
    buildBlueprintCard(f, target, variants, send, choose),
  );
  split.append(master, detailCol);
  box.replaceChildren(wallet(f, send), split);
  const saving = ["saving", "retrying save"].includes(f.Players[f.ID].Status);
  box.inert = !!pending || saving;
  document.getElementById("supplies")!.inert = box.inert;
}
