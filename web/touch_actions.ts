import { canExtract } from "./exits";
// The same hold gesture serves gates and nearby landmark controls.
import { magazine } from "./discovery";
import type { Frame } from "./scene";
export const buttons: [string, string, string][] = [
  ["KeyE", "Hold exit", "M13 4H4V20H13M9 12H21M17 8L21 12L17 16"],
  ["KeyQ", "Dash", "M4 5L11 12L4 19M13 5L20 12L13 19"],
  ["KeyM", "Map", "M3 5L9 3L15 5L21 3V19L15 21L9 19L3 21ZM9 3V19M15 5V21"],
];

export const pingToggleIcon =
  "M5 12A7 7 0 0 1 19 12M8.5 12A3.5 3.5 0 0 1 15.5 12M12 12V19";

export const pingSignals: readonly [string, string, string][] = [
  [
    "KeyH",
    "Friendly",
    "M12 3L4 7V12C4 16.5 7.4 20.4 12 22C16.6 20.4 20 16.5 20 12V7ZM9 12L11 14L15 10",
  ],
  ["KeyJ", "Danger", "M12 3L2 20H22ZM12 9V14M12 17H12.01"],
  ["KeyK", "Help", "M12 5V19M5 12H19"],
  ["KeyL", "Extract", "M13 4H4V20H13M9 12H21M17 8L21 12L17 16"],
];

const gadgetIcons: Record<number, string> = {
  1: "M12 5V19M5 12H19",
  2: "M12 4A8 8 0 1 0 12 20A8 8 0 1 0 12 4M12 8A4 4 0 1 0 12 16A4 4 0 1 0 12 8",
  3: "M13 2L4 14H11L10 22L20 10H13Z",
};

const touchRCStyle = [
  "#touch-rc{display:none;position:absolute;top:calc(var(--top,6px) + 52px);right:var(--right,8px);z-index:5;",
  "pointer-events:none;flex-direction:column;align-items:flex-end;gap:6px}",
  ".touch.live #touch-rc{display:flex}",
  ".touch.live.pack-open #touch-rc{visibility:hidden}",
  "#touch-rc-row,#touch-ping-strip{display:flex;flex-direction:row-reverse;align-items:center;gap:6px;pointer-events:none}",
  "#touch-rc [hidden]{display:none!important}",
  "#touch-rc .rc-tbtn{min-width:44px;min-height:44px;height:44px;padding:0 8px;border-radius:12px;",
  'background:var(--hud,#0b2138ed);border:var(--rim-light,1px solid #c1e9ff5e);color:#fff;font:700 11px "Space Grotesk",sans-serif;',
  "display:inline-flex;align-items:center;justify-content:center;gap:4px;pointer-events:auto;touch-action:none;",
  "clip-path:none;text-transform:none;letter-spacing:0.02em;box-shadow:0 2px 6px #04132766}",
  "#touch-rc .rc-tbtn::after{content:none}",
  "#touch-rc .rc-tbtn svg{width:20px;height:20px;fill:none;stroke:currentColor;stroke-width:2.2;",
  "stroke-linecap:round;stroke-linejoin:round;flex-shrink:0}",
  '#touch-rc .rc-tbtn.on,#touch-rc .rc-tbtn[aria-expanded="true"]{background:#ffd364;color:#102139;border-color:#fff3bd}',
  "#touch-gadget{border-color:#83edffaa;color:#dffaff}",
  "#touch-rc .rc-tbtn:focus-visible{outline:3px solid #ffd263;outline-offset:2px}",
  "#touch-ping-strip .rc-tbtn{width:44px;padding:0}",
].join("\n");

export function gadgetIcon(id: number): string {
  return gadgetIcons[id] ?? gadgetIcons[1];
}

export function installTouchRCStyle() {
  if (document.getElementById("touch-rc-style")) {
    return;
  }
  const style = document.createElement("style");
  style.id = "touch-rc-style";
  style.textContent = touchRCStyle;
  document.head.append(style);
}

export function icon(path: string) {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const line = document.createElementNS(ns, "path");
  line.setAttribute("d", path);
  svg.append(line);
  return svg;
}

export function updateTouch(f: Frame) {
  if (!document.body.classList.contains("touch")) {
    return;
  }
  const exit = document.querySelector<HTMLButtonElement>('[data-key="KeyE"]');
  const me = f.Players[f.ID];
  showAction(f.Real, Math.ceil(me.Dash / f.Hz));
  const title = document.querySelector("#kit strong");
  const count = document.querySelector("#kit span");
  const ammo = magazine(f);
  if (title && title.textContent !== f.Tools[me.Gear].Name) {
    title.textContent = f.Tools[me.Gear].Name;
  }
  if (count && count.textContent !== ammo) {
    count.textContent = ammo;
  }
  if (exit) {
    showUse(exit, f);
  }
  showGadget(f);
}

function gadgetBtnMeta(f: Frame, id: number, charges: number, armed: boolean) {
  const name = f.Gadgets?.find((g) => g.ID === id)?.Name ?? "Utility";
  return {
    label: armed ? "Detonate Remote Charge" : `${name} (${charges})`,
    count: armed ? "DET" : String(charges),
    glyphId: armed ? 3 : id,
  };
}

function showGadget(f: Frame) {
  const btn = document.querySelector<HTMLButtonElement>("#touch-gadget");
  if (!btn) {
    return;
  }
  const me = f.Players[f.ID];
  const id = me.Gadget ?? 0;
  const charges = me.GadgetCharges ?? 0;
  const armed = f.Charges?.some((c) => c.Armed && c.Owner === f.ID) ?? false;
  btn.hidden = !armed && (!id || !charges);
  if (btn.hidden) {
    return;
  }
  const { label, count, glyphId } = gadgetBtnMeta(f, id, charges, armed);
  if (btn.getAttribute("aria-label") !== label) {
    btn.setAttribute("aria-label", label);
  }
  const span = btn.querySelector("span");
  if (span && span.textContent !== count) {
    span.textContent = count;
  }
  if (btn.dataset.gadget !== String(glyphId)) {
    btn.dataset.gadget = String(glyphId);
    btn.querySelector("svg")?.replaceWith(icon(gadgetIcon(glyphId)));
  }
}

function showUse(btn: HTMLButtonElement, f: Frame) {
  btn.hidden = !canExtract(f) && !f.Action;
  const label = f.Action ? "Hold use" : "Hold exit";
  const span = btn.querySelector("span");
  if (span && span.textContent !== label) {
    span.textContent = label;
    btn.setAttribute("aria-label", label);
    btn.classList.toggle("station", !!f.Action);
    const path = f.Action
      ? "M12 2L22 12L12 22L2 12ZM9 12L11 14L16 9"
      : buttons[0][2];
    btn.querySelector("svg")?.replaceWith(icon(path));
  }
}

export function fullscreen() {
  const btn = document.querySelector<HTMLButtonElement>("#expand");
  if (!btn || !document.fullscreenEnabled) {
    return;
  }
  btn.hidden = false;
  document.addEventListener("fullscreenchange", () => {
    btn.textContent = document.fullscreenElement ? "Windowed" : "Fullscreen";
  });
  btn.onclick = async () => {
    try {
      if (document.fullscreenElement) {
        await document.exitFullscreen();
      } else {
        await document.documentElement.requestFullscreen({
          navigationUI: "hide",
        });
      }
    } catch {
      btn.textContent = "Fullscreen unavailable";
      btn.disabled = true;
    }
  };
}

function showAction(real: boolean, remaining: number) {
  const btn = document.querySelector<HTMLButtonElement>('[data-key="KeyQ"]');
  const caption = btn?.querySelector("span");
  if (!btn || !caption) {
    return;
  }
  const label = real ? "Dig" : "Dash";
  if (btn.getAttribute("aria-label") !== label) {
    btn.setAttribute("aria-label", label);
    btn
      .querySelector("svg")
      ?.replaceWith(
        icon(real ? "M4 5Q15 1 21 15L13 9L5 21L3 19L11 7Z" : buttons[1][2]),
      );
  }
  const text = !real && remaining ? remaining + "s" : label;
  if (caption.textContent !== text) {
    caption.textContent = text;
    btn.classList.toggle("cooling", !real && remaining > 0);
  }
}
