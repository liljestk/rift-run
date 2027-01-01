// Blueprint detail inspector & fabrication panel for the Workshop workbench.
import { equipRecipe, prepare, selection } from "./briefing";
import { favButton, recipeSellPrice } from "./inventory_manage";
import { chooseGadget, gadgetDetail } from "./loadout";
import { requiredResearchLab, stationLevel } from "./m3_calc";
import * as rnk from "./rank";
import { costRows, detail, node, supplyHint } from "./recipe";
import type { Frame } from "./scene";
import { buildVariantStrip } from "./workshop_catalog";

export type WorkshopSubmit = (op: string, key?: string) => void;

export function benchAction(
  text: string,
  doIt: () => void,
  enabled = true,
  cls = "",
) {
  const button = node("button", text, cls);
  button.type = "button";
  button.disabled = !enabled;
  button.onclick = doIt;
  return button;
}

function routeToMission(f: Frame, mission: string) {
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
  target: string,
  r: rnk.Recipe,
  lock: string,
  send: WorkshopSubmit,
) {
  if (!rnk.owned(f, r)) {
    return;
  }
  const row = node("div", "", "plan-owned-actions");
  if (!lock) {
    row.append(
      benchAction(
        "Equip in Real",
        () => {
          if (r.Kind === "gadget") {
            chooseGadget(true, r.Item);
          }
          equipRecipe(f, r);
        },
        true,
        "btn-primary",
      ),
    );
  }
  const price = recipeSellPrice(f, r);
  if (price > 0) {
    row.append(benchAction(`Sell 1 (+${price} ◆)`, () => send("sell", target)));
  }
  const note = lock
    ? "Stored copy · Meet the requirements to equip it. No build needed."
    : "Equipping this copy costs no parts.";
  box.append(row, node("span", note, "plan-note"));
}

function researchGate(
  f: Frame,
  r: rnk.Recipe,
  lock: string,
  send: WorkshopSubmit,
) {
  const c = f.Career;
  const project = f.Workshop!.Projects[r.Project];
  const gate = node("div", "", "plan-gate");
  if (!c.Research[r.Project]) {
    const cost = rnk.researchCoreCost(f, r.Project, r);
    const needLab = requiredResearchLab(project.Level);
    const labShort = stationLevel(c, 0) < needLab;
    const missing = Math.max(0, cost - c.Cores);
    const ready = !labShort && rnk.rank(f) >= project.Level && c.Cores >= cost;
    const disc = cost < project.Cores ? " (50% schematic discount)" : "";
    const notes = [
      labShort ? `Requires Research Lab Lv ${needLab}` : "",
      missing
        ? "Need " + rnk.cores(missing)
        : rnk.cores(c.Cores - cost) + " left after research",
    ].filter(Boolean);
    gate.append(
      node("strong", "Requires " + lock, "gate-lock"),
      benchAction(
        "Research · " + rnk.cores(cost) + disc,
        () => send("research"),
        ready,
        ready ? "btn-primary" : "",
      ),
      node("span", notes.join(" · ")),
    );
    return gate;
  }
  gate.append(
    node(
      "strong",
      lock ? "Researched · Requires " + lock : "✓ Researched",
      lock ? "gate-lock" : "gate-done",
    ),
  );
  return gate;
}

function buildPanel(
  f: Frame,
  box: HTMLDivElement,
  r: rnk.Recipe,
  lock: string,
  send: WorkshopSubmit,
) {
  const costs = costRows(f, r);
  const canBuild = !lock && !costs.querySelector(".short");
  const label = rnk.owned(f, r) ? "Build spare" : "Build";
  box.append(
    node("h2", "BUILD ONE · HAVE / COST"),
    costs,
    benchAction(
      label,
      () => send("build"),
      canBuild,
      canBuild ? "btn-primary" : "",
    ),
  );
  if (!canBuild) {
    const [mission, hint] = supplyHint(f, r);
    const row = node("div", "", "plan-route");
    row.append(
      node("span", hint),
      benchAction("Choose " + mission, () => routeToMission(f, mission)),
    );
    box.append(row);
  }
}

export function buildBlueprintCard(
  f: Frame,
  target: string,
  variants: [string, rnk.Recipe][],
  send: WorkshopSubmit,
  choose: (key: string) => void,
) {
  const c = f.Career;
  const r = f.Workshop!.Recipes[target];
  const lock = rnk.needed(f, target);
  const box = node("div", "", "blueprint");
  const top = node("div", "", "plan-heading");
  const titleWrap = node("div", "", "plan-title");
  titleWrap.append(
    node("h2", rnk.itemName(f, r)),
    node("strong", `Lv ${r.Level} · Owned ${rnk.owned(f, r)}`),
  );
  const controls = node("div", "", "plan-controls");
  const pin = target === c.Pinned;
  if (r.Kind === "weapon" || r.Kind === "armor") {
    controls.append(
      favButton(f, target, rnk.itemName(f, r), () => send("fav", target)),
    );
  }
  controls.append(
    benchAction(pin ? "Unpin" : "Pin goal", () =>
      send("pin", pin ? "" : target),
    ),
  );
  top.append(titleWrap, controls);
  const info = r.Kind === "gadget" ? gadgetDetail(f, r.Item) : detail(f, r);
  box.append(top);
  const strip = buildVariantStrip(f, variants, target, choose);
  if (strip) {
    box.append(strip);
  }
  box.append(node("p", info, "plan-desc"), researchGate(f, r, lock, send));
  ownedControls(f, box, target, r, lock, send);
  buildPanel(f, box, r, lock, send);
  return box;
}
