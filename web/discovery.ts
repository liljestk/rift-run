// Show item details briefly on pickup and keep ammo feedback visible during play.
import { needed, cargo, type Parts } from "./rank";
import { checkedCatalog, type GameCatalog } from "./protocol";
import type { Frame } from "./scene";
import "./discovery.css";

export async function catalog(): Promise<GameCatalog> {
  const response = await fetch("./catalog", {
    signal: AbortSignal.timeout(2500),
  });
  const ct = response.headers.get("content-type") ?? "";
  if (!response.ok || !ct.includes("application/json")) {
    throw Error("Catalog unavailable");
  }
  return checkedCatalog(await response.text());
}

export function magazine(f: Frame) {
  const me = f.Players[f.ID];
  const tool = f.Tools[me.Gear];
  const mag = me.Ammo?.[me.Slot - 1];
  if (!mag || !tool.Clip) {
    return "∞";
  }
  if (mag.Wait) {
    return "Reload " + (mag.Wait / f.Hz).toFixed(1) + "s";
  }
  if (!mag.Loaded && !mag.Reserve) {
    return "Empty · 0 backup";
  }
  const field =
    f.Real && me.Slot > 0 && needed(f, "w" + me.Gear) ? " · Field" : "";
  return mag.Loaded + " / " + mag.Reserve + field;
}

export function discovery(f: Frame, prior?: Frame) {
  const me = f.Players[f.ID];
  const node = document.getElementById("discovery");
  if (!node || me.Status !== "live") {
    return;
  }
  const prev = prior?.Players[f.ID];
  if ((me.Bag?.length ?? 0) > (prev?.Bag?.length ?? 0)) {
    reveal(f, node);
    return;
  }
  if (prior && prev && prev.Status === "live") {
    checkSalvageToast(f, prior, node);
  }
}

function gainedParts(now?: Parts, prev?: Parts): Parts {
  const delta = (a?: number, b?: number) => Math.max(0, (a ?? 0) - (b ?? 0));
  return {
    Scrap: delta(now?.Scrap, prev?.Scrap),
    Circuits: delta(now?.Circuits, prev?.Circuits),
    Alloy: delta(now?.Alloy, prev?.Alloy),
  };
}

function checkSalvageToast(f: Frame, prior: Frame, node: HTMLElement) {
  const me = f.Players[f.ID];
  const prev = prior.Players[f.ID];
  const partsText = cargo(gainedParts(me.Parts, prev.Parts));
  const amber = me.Cargo - prev.Cargo;
  const crateAmber =
    f.Real &&
    amber >= 2 &&
    me.Bonus === prev.Bonus &&
    f.CompletedSites === prior.CompletedSites;
  if (!partsText && !crateAmber) {
    return;
  }
  revealSalvage(node, Math.max(0, amber), partsText);
}

function revealSalvage(node: HTMLElement, amber: number, partsText: string) {
  node.style.setProperty("--tier", "#f2c45a");
  const header = document.createElement("small");
  header.textContent = "SALVAGE CRATE";
  const name = document.createElement("strong");
  name.textContent = partsText || "+" + amber + " amber";
  const detail = document.createElement("span");
  detail.textContent =
    amber > 0 && partsText
      ? "+" + amber + " amber  ·  Workshop parts & supplies"
      : "Field supplies recovered";
  node.replaceChildren(header, name, detail);
  animateToast(node, 1900);
}

function formatRevealAmmo(
  t: Frame["Tools"][number],
  mag: { Loaded: number; Reserve: number } | undefined,
  hz: number,
  field: boolean,
) {
  if (!t.Clip) {
    return t.Damage + " damage  ·  Unlimited";
  }
  if (field && mag) {
    return (
      "Field ammo " +
      mag.Loaded +
      " / " +
      mag.Reserve +
      "  ·  " +
      t.Damage +
      " damage  ·  " +
      t.Clip +
      " per mag"
    );
  }
  return (
    t.Damage +
    " damage  ·  " +
    t.Clip +
    " per mag  ·  " +
    (t.Reload / hz).toFixed(1) +
    "s reload"
  );
}

function animateToast(node: HTMLElement, ms: number) {
  for (const a of node.getAnimations()) {
    a.cancel();
  }
  node.animate(
    [
      { opacity: 0, transform: "translateY(8px)" },
      { opacity: 1, transform: "translateY(0)", offset: 0.08 },
      { opacity: 1, offset: 0.81 },
      { opacity: 0 },
    ],
    ms,
  );
}

function reveal(f: Frame, node: HTMLElement) {
  const me = f.Players[f.ID];
  const slot = me.Bag?.length ?? 0;
  const id = me.Bag?.[slot - 1] ?? me.Gear;
  const t = f.Tools[id];
  const mag = me.Ammo?.[slot - 1];
  const lock = f.Real ? needed(f, "w" + id) : "";
  node.style.setProperty("--tier", t.Color);
  const header = document.createElement("small");
  header.textContent =
    t.Grade.toUpperCase() +
    (lock ? "   /   FIELD FIND   /   SLOT " : "   /   SLOT ") +
    slot;
  const name = document.createElement("strong");
  name.textContent = t.Name;
  const stats = document.createElement("span");
  stats.textContent = lock
    ? "Field find · Research to craft/resupply · Requires " + lock
    : t.Detail;
  const ammo = document.createElement("span");
  ammo.textContent = formatRevealAmmo(t, mag, f.Hz, Boolean(lock));
  node.replaceChildren(header, name, stats, ammo);
  animateToast(node, 2700);
}

export function pack(f: Frame) {
  const me = f.Players[f.ID];
  const node = document.getElementById("pack");
  if (!node || me.Status !== "live") {
    return;
  }
  const items = [me.Backup, ...(me.Bag ?? [])];
  const state =
    items.join(",") +
    JSON.stringify(me.PackedArmor) +
    "." +
    me.Slot +
    "." +
    me.Ammo?.map((a) => a.Loaded + "/" + a.Reserve).join(",");
  if (node.dataset.state === state) {
    return;
  }
  node.dataset.state = state;
  const rows = items.map((id, i) => {
    const tool = f.Tools[id];
    const mag = me.Ammo?.[i - 1];
    const row = document.createElement("div");
    row.dataset.slot = String(i);
    row.style.setProperty("--tier", tool.Color);
    row.classList.toggle("active", i === me.Slot);
    const index = document.createElement("b");
    index.textContent = String(i);
    const title = document.createElement("span");
    title.textContent = tool.Name;
    const count = document.createElement("small");
    const ammoText = mag && tool.Clip ? String(mag.Loaded + mag.Reserve) : "∞";
    const field = Boolean(i && f.Real && needed(f, "w" + id));
    count.textContent = field ? ammoText + " · Field" : ammoText;
    row.append(index, title, count);
    return row;
  });
  for (const id of me.PackedArmor ?? []) {
    const row = document.createElement("div");
    row.textContent = f.ArmorShop[id - 1].Name + " · Locked";
    rows.push(row);
  }
  node.replaceChildren(...rows);
}
