// Show item details briefly on pickup and keep ammo feedback visible during play.
import { needed, cargo } from "./rank";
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
  return mag.Loaded + " / " + mag.Reserve;
}

export function discovery(f: Frame, prior?: Frame) {
  const me = f.Players[f.ID];
  const node = document.getElementById("discovery");
  if (
    !node ||
    me.Status !== "live" ||
    me.Finds <= (prior?.Players[f.ID]?.Finds ?? 0)
  ) {
    return;
  }
  reveal(f, node);
}
function reveal(f: Frame, node: HTMLElement) {
  const me = f.Players[f.ID];
  const slot = me.Bag?.length ?? 0;
  const t = f.Tools[me.Bag?.[slot - 1] ?? me.Gear];
  node.style.setProperty("--tier", t.Color);
  const header = document.createElement("small");
  header.textContent = t.Grade.toUpperCase() + "   /   SLOT " + slot;
  const name = document.createElement("strong");
  name.textContent = t.Name;
  const stats = document.createElement("span");
  const lock = f.Real ? needed(f, "w" + me.Bag?.[slot - 1]) : "";
  stats.textContent = lock ? "Cargo only · Requires " + lock : t.Detail;
  const ammo = document.createElement("span");
  ammo.textContent =
    t.Damage +
    " damage  ·  " +
    (t.Clip
      ? t.Clip + " per mag  ·  " + (t.Reload / f.Hz).toFixed(1) + "s reload"
      : "Unlimited");
  if (lock) {
    ammo.textContent = cargo(me.Parts) || "Extract to keep this copy";
  }
  node.replaceChildren(header, name, stats, ammo);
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
    2700,
  );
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
    me.Ammo?.map((a) => a.Loaded + a.Reserve).join(",");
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
    count.textContent =
      mag && tool.Clip ? String(mag.Loaded + mag.Reserve) : "∞";
    if (i && f.Real && needed(f, "w" + id)) {
      count.textContent = "Locked";
      row.removeAttribute("data-slot");
    }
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
