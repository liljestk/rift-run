// Live consumable FX (flares, smoke screens, timed breaching charges) and Belt/Channel HUD.
import { scale } from "./art";
import type { FlareView, SmokeView } from "./catalog";
import { light } from "./effects";
import { beltSlotLabels } from "./loot_drawer";
import type { RemoteChargeView } from "./rc_hooks";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;

const MEDKIT_CHANNEL_TICKS = 75;
const STOW_CHANNEL_TICKS = 45;

export type BeltTrigger = {
  belt?: number;
  scan?: boolean;
  cancelStow?: boolean;
  openPack?: boolean;
};

function drawFlare(c: Paint, fl: FlareView, now: number) {
  const x = fl.X * scale;
  const y = fl.Y * scale;
  const flicker = 0.85 + 0.15 * Math.sin(now * 0.028 + fl.ID * 3.1);
  light(c, x, y, 78 * flicker, "#ff5c77", 0.55 * flicker);
  light(c, x, y, 28 * flicker, "#ffd99a", 0.72 * flicker);
  c.save();
  c.translate(x, y);
  c.rotate(-0.3);
  c.fillStyle = "#2b171b";
  c.fillRect(-5, -1.6, 10, 3.2);
  c.fillStyle = "#ff4d6d";
  c.fillRect(-4, -1.2, 5.5, 2.4);
  c.fillStyle = "#fff1c9";
  c.beginPath();
  c.arc(4.2, 0, 2.4 * flicker, 0, Math.PI * 2);
  c.fill();
  c.restore();
  c.fillStyle = "#ffd68c";
  for (let i = 0; i < 4; i++) {
    const phase = (now * 0.004 + fl.ID + i * 0.27) % 1;
    const sx = x + Math.sin(phase * 9 + i) * 5;
    const sy = y - phase * 18;
    c.globalAlpha = 1 - phase;
    c.fillRect(sx - 1, sy - 1, 2, 2);
  }
  c.globalAlpha = 1;
}

function drawSmoke(c: Paint, sm: SmokeView, now: number) {
  const fade = Math.min(1, sm.Ticks / 45);
  const r = sm.Radius * scale;
  const x = sm.X * scale;
  const y = sm.Y * scale;
  c.save();
  c.globalAlpha = fade;
  const grad = c.createRadialGradient(x, y, r * 0.12, x, y, r);
  grad.addColorStop(0, "rgba(182, 198, 210, 0.78)");
  grad.addColorStop(0.65, "rgba(130, 148, 162, 0.52)");
  grad.addColorStop(1, "rgba(96, 112, 126, 0)");
  c.fillStyle = grad;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
  for (let i = 0; i < 5; i++) {
    const ang = now * 0.0006 + sm.ID + i * 1.25;
    const px = x + Math.cos(ang) * r * 0.36;
    const py = y + Math.sin(ang * 0.8) * r * 0.28;
    c.fillStyle =
      i % 2 === 0 ? "rgba(210, 224, 232, 0.28)" : "rgba(150, 168, 182, 0.24)";
    c.beginPath();
    c.arc(px, py, r * (0.34 + 0.06 * (i % 2)), 0, Math.PI * 2);
    c.fill();
  }
  c.restore();
}

function drawBreachCharge(
  c: Paint,
  ch: RemoteChargeView,
  hz: number,
  now: number,
) {
  const ticks = ch.Ticks ?? 0;
  if (ticks <= 0) {
    return;
  }
  const x = ch.X * scale;
  const y = ch.Y * scale;
  const freq = ticks < hz ? 0.045 : ticks < hz * 2 ? 0.025 : 0.012;
  const blink = Math.sin(now * freq + ch.ID) > 0;
  c.save();
  c.translate(x, y);
  c.fillStyle = "#182026";
  c.fillRect(-5.5, -4, 11, 8);
  c.fillStyle = "#ff8559";
  c.fillRect(-4.5, -3, 9, 1.8);
  c.fillStyle = blink ? "#ff2f55" : "#5e1524";
  c.beginPath();
  c.arc(0, 1, 2.2, 0, Math.PI * 2);
  c.fill();
  c.font = '700 8px "IBM Plex Mono", monospace';
  c.textAlign = "center";
  c.textBaseline = "bottom";
  c.fillStyle = "#ffe5ea";
  c.fillText(`${Math.ceil(ticks / Math.max(1, hz))}s`, 0, -5.5);
  c.restore();
  if (blink) {
    light(c, x, y, 24, "#ff2f55", 0.55);
  }
}

export function drawConsumableFX(c: Paint, f: Frame, _eye: Point, now: number) {
  for (const fl of f.Flares ?? []) {
    if (fl.Ticks > 0) {
      drawFlare(c, fl, now);
    }
  }
  for (const sm of f.Smokes ?? []) {
    if (sm.Ticks > 0) {
      drawSmoke(c, sm, now);
    }
  }
  for (const ch of f.Charges ?? []) {
    if (!ch.Armed && (ch.Ticks ?? 0) > 0) {
      drawBreachCharge(c, ch, f.Hz || 30, now);
    }
  }
}

function makeButton(
  cls: string,
  kbd: string,
  text: string,
  sub: string,
  disabled: boolean,
  onClick: () => void,
) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = cls;
  btn.disabled = disabled;
  const k = document.createElement("kbd");
  k.textContent = kbd;
  const name = document.createElement("strong");
  name.textContent = text;
  btn.append(k, name);
  if (sub) {
    const qty = document.createElement("span");
    qty.textContent = sub;
    btn.append(qty);
  }
  btn.onclick = () => onClick();
  return btn;
}

function syncOneChannel(
  host: HTMLElement,
  mode: "med" | "stow",
  rem: number,
  max: number,
  label: string,
  onTrigger: (action: BeltTrigger) => void,
) {
  const sel = `.belt-channel[data-mode="${mode}"]`;
  let row = host.querySelector<HTMLElement>(sel);
  if (rem <= 0) {
    row?.remove();
    return;
  }
  if (!row) {
    row = document.createElement("div");
    row.className = "belt-channel";
    row.dataset.mode = mode;
    const text = document.createElement("span");
    text.textContent = label;
    const bar = document.createElement("progress");
    bar.max = max;
    row.append(text, bar);
    if (mode === "stow") {
      const cancel = document.createElement("button");
      cancel.type = "button";
      cancel.textContent = "Cancel";
      cancel.onclick = () => onTrigger({ cancelStow: true });
      row.append(cancel);
    }
    host.append(row);
  }
  const bar = row.querySelector("progress");
  if (bar) {
    bar.value = Math.max(0, max - rem);
  }
}

function syncChannelRow(
  host: HTMLElement,
  medTicks: number,
  stowTicks: number,
  onTrigger: (action: BeltTrigger) => void,
) {
  syncOneChannel(
    host,
    "med",
    medTicks,
    MEDKIT_CHANNEL_TICKS,
    "Applying Medkit…",
    onTrigger,
  );
  syncOneChannel(
    host,
    "stow",
    stowTicks,
    STOW_CHANNEL_TICKS,
    "Stowing to Secure Case…",
    onTrigger,
  );
}

function buildBeltStrip(
  slots: ReturnType<typeof beltSlotLabels>,
  headlamp: boolean,
  scanActive: boolean,
  fill: number,
  cap: number,
  onTrigger: (action: BeltTrigger) => void,
) {
  const strip = document.createElement("div");
  strip.className = "belt-strip";
  slots.forEach((slot, i) => {
    const cls = slot.empty ? "belt-slot empty" : "belt-slot";
    const text = slot.empty ? "—" : slot.label;
    const qty = slot.empty ? "" : `×${slot.qty}`;
    strip.append(
      makeButton(cls, slot.key, text, qty, slot.empty, () =>
        onTrigger({ belt: i + 1 }),
      ),
    );
  });
  if (headlamp) {
    const cls = scanActive ? "belt-scan active" : "belt-scan";
    strip.append(
      makeButton(cls, "N", scanActive ? "Scanning" : "Scan", "", false, () =>
        onTrigger({ scan: true }),
      ),
    );
  }
  strip.append(
    makeButton("belt-pack", "I", "Pack", `${fill}/${cap}`, false, () =>
      onTrigger({ openPack: true }),
    ),
  );
  return strip;
}

export function updateBeltHud(
  f: Frame,
  onTrigger: (action: BeltTrigger) => void,
) {
  const host = document.getElementById("belt-hud");
  if (!host) {
    return;
  }
  const pack = f.Pack;
  if (!f.Real || !pack || f.Players[f.ID]?.Status !== "live") {
    host.hidden = true;
    host.dataset.sig = "";
    return;
  }
  host.hidden = false;
  const slots = beltSlotLabels(pack.Belt, f.Loot);
  const scanActive = (f.ScanUntil ?? 0) > 0;
  const fill = pack.Items?.length ?? 0;
  const sig = JSON.stringify([
    slots,
    pack.Headlamp,
    scanActive,
    fill,
    pack.Capacity,
  ]);
  if (host.dataset.sig !== sig) {
    host.dataset.sig = sig;
    const strip = buildBeltStrip(
      slots,
      pack.Headlamp,
      scanActive,
      fill,
      pack.Capacity,
      onTrigger,
    );
    const channels = [...host.querySelectorAll(".belt-channel")];
    host.replaceChildren(strip, ...channels);
  }
  syncChannelRow(host, pack.MedTicks, pack.StowTicks, onTrigger);
}
