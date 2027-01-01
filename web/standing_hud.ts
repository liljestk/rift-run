// Milestone 4 live DOM HUD (Truce offers, Field Pact, Downed banner) and Lobby Standing badge.
import type { Paint } from "./marker_icons";
import { onlineCatalog } from "./rank";
import type { Frame } from "./scene";
import { clampStanding, standingTierInfo } from "./standing_calc";

let lastHudKey = "";
let lastBadgeKey = "";

function pulseTruceKey() {
  window.dispatchEvent(
    new KeyboardEvent("keydown", { code: "KeyT", key: "t" }),
  );
  window.setTimeout(() => {
    window.dispatchEvent(
      new KeyboardEvent("keyup", { code: "KeyT", key: "t" }),
    );
  }, 60);
}

function getHudLayer(): HTMLElement | null {
  const existing = document.getElementById("standing-hud-layer");
  if (existing) {
    return existing;
  }
  const main = document.querySelector("main");
  if (!main) {
    return null;
  }
  const layer = document.createElement("div");
  layer.id = "standing-hud-layer";
  layer.hidden = true;
  main.append(layer);
  return layer;
}

export function hideStandingHud() {
  const layer = document.getElementById("standing-hud-layer");
  if (layer) {
    layer.hidden = true;
    layer.replaceChildren();
  }
  lastHudKey = "";
}

function buildOfferToast(offer: NonNullable<Frame["TruceOffers"]>[number]) {
  const row = document.createElement("div");
  row.className = "truce-toast";
  const text = document.createElement("span");
  text.textContent = `${offer.FromName} offered Field Truce (${offer.Sec}s)`;
  const btn = document.createElement("button");
  btn.type = "button";
  btn.textContent = "[T] Accept";
  btn.onclick = () => {
    btn.blur();
    pulseTruceKey();
  };
  row.append(text, btn);
  return row;
}

function buildPactStrip(f: Frame) {
  const pact = f.Pact!;
  const box = document.createElement("div");
  box.className = "pact-strip";
  const partners = pact.Members.filter((id) => id !== f.ID).map(
    (id) => f.Players[id]?.Name || id,
  );
  const title = document.createElement("strong");
  title.textContent = `FIELD PACT · ${pact.Members.length}/3`;
  const names = document.createElement("span");
  names.textContent = partners.length ? partners.join(" · ") : "Active";
  box.append(title, names);
  return box;
}

function buildDownedBanner(downed: NonNullable<Frame["Downed"]>) {
  const box = document.createElement("div");
  box.className = "downed-banner";
  const title = document.createElement("strong");
  title.textContent = `DOWNED · BLEEDOUT ${downed.BleedSec}s`;
  box.append(title);
  if (downed.RevivePct > 0) {
    const label = document.createElement("span");
    const who = downed.Reviver ? ` (${downed.Reviver})` : "";
    label.textContent = `Stabilizing${who} ${downed.RevivePct}%`;
    const bar = document.createElement("progress");
    bar.max = 100;
    bar.value = Math.min(100, downed.RevivePct);
    box.append(label, bar);
  }
  return box;
}

function isLiveRealSector(f: Frame): boolean {
  return Boolean(f.Real && !f.Compact && f.Players[f.ID]?.Status === "live");
}

function buildHudNodes(f: Frame): HTMLElement[] {
  const nodes: HTMLElement[] = [];
  if (f.Downed) {
    nodes.push(buildDownedBanner(f.Downed));
  }
  for (const offer of f.TruceOffers ?? []) {
    nodes.push(buildOfferToast(offer));
  }
  if (f.Pact && f.Pact.Members.length > 0) {
    nodes.push(buildPactStrip(f));
  }
  return nodes;
}

export function updateStandingHud(_c: Paint, f: Frame) {
  if (!isLiveRealSector(f)) {
    hideStandingHud();
    return;
  }
  const nodes = buildHudNodes(f);
  if (!nodes.length) {
    hideStandingHud();
    return;
  }
  const layer = getHudLayer();
  if (!layer) {
    return;
  }
  const key = JSON.stringify([f.TruceOffers, f.Pact, f.Downed]);
  if (key === lastHudKey && !layer.hidden) {
    return;
  }
  lastHudKey = key;
  layer.hidden = false;
  layer.replaceChildren(...nodes);
}

function getStandingBadge(): HTMLElement | null {
  const existing = document.getElementById("standing-lobby-badge");
  if (existing) {
    return existing;
  }
  const rankEl = document.getElementById("rank");
  const parent =
    rankEl?.parentElement ?? document.querySelector(".deploy-orders");
  if (!parent) {
    return null;
  }
  const badge = document.createElement("div");
  badge.id = "standing-lobby-badge";
  badge.hidden = true;
  if (rankEl) {
    rankEl.after(badge);
  } else {
    parent.prepend(badge);
  }
  return badge;
}

export function renderStandingBadge(f: Frame, real: boolean) {
  const badge = getStandingBadge();
  if (!badge) {
    return;
  }
  const show = real && onlineCatalog(f);
  badge.hidden = !show;
  if (!show) {
    lastBadgeKey = "";
    return;
  }
  const score = clampStanding(f.Career?.Standing ?? 0);
  const key = String(score);
  if (key === lastBadgeKey && badge.childElementCount > 0) {
    return;
  }
  lastBadgeKey = key;
  const tier = standingTierInfo(score);
  const head = document.createElement("div");
  head.className = "standing-head";
  const label = document.createElement("strong");
  label.textContent = `STANDING ${score > 0 ? "+" : ""}${score}`;
  const pill = document.createElement("span");
  pill.className = "standing-tier-pill";
  pill.textContent = tier.label;
  pill.style.setProperty("--tier-color", tier.color);
  head.append(label, pill);

  const track = document.createElement("div");
  track.className = "standing-track";
  track.setAttribute("aria-label", `Standing ${score} out of -100 to +100`);
  const mid = document.createElement("i");
  mid.className = "standing-mid";
  const pin = document.createElement("i");
  pin.className = "standing-pin";
  pin.style.left = `${(score + 100) / 2}%`;
  pin.style.background = tier.color;
  track.append(mid, pin);

  const perks = document.createElement("small");
  perks.className = "standing-perks";
  perks.textContent = `${tier.priceNote} · ${tier.liftNote} · ${tier.turretNote}`;
  badge.style.setProperty("--tier-color", tier.color);
  badge.replaceChildren(head, track, perks);
}
