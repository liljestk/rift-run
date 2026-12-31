import { market } from "./store";
import { armory } from "./armor";
import { node, costRows, detail, supplyHint } from "./recipe";
// Server-confirmed balances only. Selections are local until an order commits.
import { equipRecipe, prepare, selection } from "./briefing";
import { command } from "./protocol";
import {
  cargo,
  cores,
  itemName,
  needed,
  nextGoal,
  onlineCatalog,
  owned,
  rank,
  xpSummary,
  type Recipe,
} from "./rank";
import type { Frame } from "./scene";
import type { GameTransport } from "./transport";
import "./workshop.css";

let target = "";
let pending = "";
let notice = "";
let source: GameTransport | undefined;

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
  change: (key: string) => void,
) {
  const select = node("select");
  select.setAttribute("aria-label", name);
  for (const [key, text] of list) {
    select.add(new Option(text, key));
  }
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
    const available = rank(f) >= p.Level && f.Career.Cores >= p.Cores;
    const status = learned ? "✓ " : available ? "Ready · " : "";
    return {
      i,
      label: status + "Lv " + p.Level + " · " + p.Name,
      order: learned ? 1 : available ? 0 : 2,
      level: p.Level,
    };
  });
  plans.sort((a, b) => a.order - b.order || a.level - b.level);
  const projects = picker(
    "Research project",
    plans.map((p) => [String(p.i), p.label]),
    String(rec.Project),
    (id) => {
      const options = entries.filter(([, r]) => r.Project === Number(id));
      const stock = options.find(([, r]) => owned(f, r) > 0);
      choose((stock ?? options[0])[0]);
    },
  );
  const variants = entries.filter(([, r]) => r.Project === rec.Project);
  const items = picker(
    "Blueprint",
    variants.map(([k, r]) => [
      k,
      itemName(f, r) + (owned(f, r) ? " ×" + owned(f, r) : ""),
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

type Submit = (op: string, key?: string) => void;

function blueprint(f: Frame, send: Submit) {
  const c = f.Career;
  const r = f.Workshop!.Recipes[target];
  const project = f.Workshop!.Projects[r.Project];
  const learned = c.Research[r.Project];
  const lock = needed(f, target);
  const ready = rank(f) >= project.Level && c.Cores >= project.Cores;
  const box = node("div", "", "blueprint");
  const top = node("div", "", "plan-heading");
  const pin = target === c.Pinned;
  top.append(
    node("strong", "Lv " + r.Level + " · Owned " + owned(f, r)),
    action(pin ? "Unpin" : "Pin goal", () => send("pin", pin ? "" : target)),
  );
  box.append(top, node("span", detail(f, r)));
  if (!learned) {
    const missing = Math.max(0, project.Cores - c.Cores);
    box.append(
      node("strong", "Requires " + lock),
      action(
        "Research · " + cores(project.Cores),
        () => send("research"),
        ready,
      ),
    );
    box.append(
      node(
        "span",
        missing
          ? "Need " + cores(missing)
          : cores(c.Cores - project.Cores) + " left after research",
      ),
    );
  } else {
    box.append(
      node("strong", lock ? "Researched · Requires " + lock : "✓ Researched"),
    );
  }
  if (owned(f, r) && !lock) {
    box.append(action("Equip in Real", () => equipRecipe(f, r)));
  }
  if (owned(f, r)) {
    box.append(
      node(
        "span",
        lock
          ? "Stored copy · Meet the requirements to equip it. No build needed."
          : "Equipping this copy costs no parts.",
      ),
    );
  }
  buildPanel(f, box, r, lock, send);
  return box;
}
function buildPanel(
  f: Frame,
  box: HTMLDivElement,
  r: Recipe,
  lock: string,
  send: Submit,
) {
  const costs = costRows(f, r);
  const canBuild = !lock && !costs.querySelector(".short");
  box.append(
    node("h2", "BUILD ONE · HAVE / COST"),
    costs,
    action(
      owned(f, r) ? "Build spare" : "Build",
      () => send("build"),
      canBuild,
    ),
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
  const seconds = Math.floor(c.ActiveTicks / f.Hz);
  top.append(
    node("strong", xpSummary(f)),
    node("span", Math.floor(seconds / 60) + "m " + (seconds % 60) + "s active"),
  );
  top.append(
    node("span", nextGoal(f)),
    node("strong", cores(c.Cores) + "  ·  " + f.Bank + " amber"),
  );
  top.append(node("span", cargo(c) || "No components stored"));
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
export function workshop(f: Frame, transport: GameTransport | undefined) {
  const box = document.getElementById("bench")!;
  const tab = document.querySelector<HTMLButtonElement>(
    '#tabs [value="shop"]',
  )!;
  tab.disabled = !onlineCatalog(f);
  if (tab.disabled || !transport) {
    box.replaceChildren();
    return;
  }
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
  const choose = (key: string) => {
    target = key;
    notice = "";
    workshop(f, transport);
  };
  const send: Submit = (Work, Target = target) => {
    if (pending) {
      return;
    }
    pending = Array.from(crypto.getRandomValues(new Uint32Array(4))).join("-");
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
  const sell = action(
    "Sell 1 Core for 5 amber",
    () => send("sell", "core"),
    f.Career.Cores > 0,
  );
  box.replaceChildren(
    title,
    wallet(f),
    ...projectMenus(f, choose),
    feedback,
    blueprint(f, send),
    sell,
  );
  const saving = ["saving", "retrying save"].includes(f.Players[f.ID].Status);
  box.inert = !!pending || saving;
  document.getElementById("supplies")!.inert = box.inert;
}
