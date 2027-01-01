import { market } from "./store";
import { armory } from "./armor";
import { node, costRows, detail, supplyHint } from "./recipe";
// Server-confirmed balances only. Selections are local until an order commits.
import { equipRecipe, prepare, selection } from "./briefing";
import { chooseGadget, gadgetDetail } from "./loadout";
import {
  dupesButton,
  favButton,
  recipeSellPrice,
  uniqueRequestId,
} from "./inventory_manage";
import { command } from "./protocol";
import * as rnk from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import "./workshop.css";

let target = "";
let pending = "";
let notice = "";
let source: GameTransport | undefined;

type Submit = (op: string, key?: string) => void;

function action(text: string, doIt: () => void, enabled = true) {
  const button = node("button", text);
  button.type = "button";
  button.disabled = !enabled;
  button.onclick = doIt;
  return button;
}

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

function projectMenus(f: Frame, choose: (key: string) => void) {
  const w = f.Workshop!;
  const rec = w.Recipes[target];
  const entries = Object.entries(w.Recipes).sort(
    (a, b) => a[1].Level - b[1].Level || a[1].Item - b[1].Item,
  );
  const plans = w.Projects.map((p, i) => {
    const learned = f.Career.Research[i];
    const ready = rnk.rank(f) >= p.Level && f.Career.Cores >= p.Cores;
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
  return [projects, items];
}

function route(f: Frame, mission: string) {
  selection.Rules = 1;
  selection.Mode = 0;
  selection.Mission = Math.max(
    0,
    f.Contracts.findIndex((c) => c.Name === mission),
  );
  prepare(f);
  document.querySelector<HTMLButtonElement>('#tabs [value="raid"]')?.click();
  document.querySelector("#route-brief")?.scrollIntoView({ block: "center" });
}

function ownedControls(
  f: Frame,
  box: HTMLDivElement,
  r: rnk.Recipe,
  lock: string,
  send: Submit,
) {
  if (!rnk.owned(f, r)) {
    return;
  }
  if (!lock) {
    box.append(
      action("Equip in Real", () => {
        if (r.Kind === "gadget") {
          chooseGadget(true, r.Item);
        }
        equipRecipe(f, r);
      }),
    );
  }
  const price = recipeSellPrice(f, r);
  if (price > 0) {
    box.append(action(`Sell 1 (+${price} ◆)`, () => send("sell", target)));
  }
  const note = lock
    ? "Stored copy · Meet the requirements to equip it. No build needed."
    : "Equipping this copy costs no parts.";
  box.append(node("span", note));
}

function blueprint(f: Frame, send: Submit) {
  const c = f.Career;
  const r = f.Workshop!.Recipes[target];
  const project = f.Workshop!.Projects[r.Project];
  const lock = rnk.needed(f, target);
  const box = node("div", "", "blueprint");
  const top = node("div", "", "plan-heading");
  const controls = node("div", "", "plan-controls");
  const pin = target === c.Pinned;
  if (r.Kind === "weapon" || r.Kind === "armor") {
    controls.append(
      favButton(f, target, rnk.itemName(f, r), () => send("fav", target)),
    );
  }
  controls.append(
    action(pin ? "Unpin" : "Pin goal", () => send("pin", pin ? "" : target)),
  );
  top.append(
    node("strong", `Lv ${r.Level} · Owned ${rnk.owned(f, r)}`),
    controls,
  );
  const info = r.Kind === "gadget" ? gadgetDetail(f, r.Item) : detail(f, r);
  box.append(top, node("span", info));
  if (!c.Research[r.Project]) {
    const missing = Math.max(0, project.Cores - c.Cores);
    const ready = rnk.rank(f) >= project.Level && c.Cores >= project.Cores;
    const rem = missing
      ? "Need " + rnk.cores(missing)
      : rnk.cores(c.Cores - project.Cores) + " left after research";
    box.append(
      node("strong", "Requires " + lock),
      action(
        "Research · " + rnk.cores(project.Cores),
        () => send("research"),
        ready,
      ),
      node("span", rem),
    );
  } else {
    box.append(
      node("strong", lock ? "Researched · Requires " + lock : "✓ Researched"),
    );
  }
  ownedControls(f, box, r, lock, send);
  buildPanel(f, box, r, lock, send);
  return box;
}

function buildPanel(
  f: Frame,
  box: HTMLDivElement,
  r: rnk.Recipe,
  lock: string,
  send: Submit,
) {
  const costs = costRows(f, r);
  const canBuild = !lock && !costs.querySelector(".short");
  const label = rnk.owned(f, r) ? "Build spare" : "Build";
  box.append(
    node("h2", "BUILD ONE · HAVE / COST"),
    costs,
    action(label, () => send("build"), canBuild),
  );
  if (!canBuild) {
    const [mission, hint] = supplyHint(f, r);
    box.append(
      node("span", hint),
      action("Choose " + mission, () => route(f, mission)),
    );
  }
}

function wallet(f: Frame) {
  const c = f.Career;
  const top = node("div", "", "wallet");
  const sec = Math.floor(c.ActiveTicks / f.Hz);
  top.append(
    node("strong", rnk.xpSummary(f)),
    node("span", `${Math.floor(sec / 60)}m ${sec % 60}s active`),
    node("span", rnk.nextGoal(f)),
    node("strong", `${rnk.cores(c.Cores)}  ·  ${f.Bank} amber`),
    node("span", rnk.cargo(c) || "No components stored"),
  );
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
  const send: Submit = (Work, Target = target) => {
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
  const feedback = node("span", notice, "feedback");
  feedback.setAttribute("role", "status");
  const title = node("h2", "REAL WORKSHOP");
  title.append(node("span", "RESEARCH · BUILD · EQUIP"));
  const sellRow = node("div", "", "bench-actions");
  sellRow.append(
    action(
      "Sell 1 Core for 5 amber",
      () => send("sell", "core"),
      f.Career.Cores > 0,
    ),
    dupesButton(f, () => send("sell", "dupes")),
  );
  box.replaceChildren(
    title,
    wallet(f),
    ...projectMenus(f, choose),
    feedback,
    blueprint(f, send),
    sellRow,
  );
  const saving = ["saving", "retrying save"].includes(f.Players[f.ID].Status);
  box.inert = !!pending || saving;
  document.getElementById("supplies")!.inert = box.inert;
}
