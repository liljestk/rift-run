// Controller button glyphs, dynamic HUD/footer labels, and native-DPI overlay aim reticle.
import { scale } from "./art";
import { reticlePoint, type PadStyle } from "./gamepad_map";
import { project, type Paint } from "./marker_icons";
import type { Frame, Point } from "./scene";

export type PadGlyphs = {
  confirm: string;
  back: string;
  pick: string;
  use: string;
  reload: string;
  weapon: string;
  jump: string;
  action: string;
  rope: string;
  fire: string;
  map: string;
  mute: string;
};

const psGlyphs: PadGlyphs = {
  confirm: "✕",
  back: "○",
  pick: "○",
  use: "□",
  reload: "□",
  weapon: "△",
  jump: "L1",
  action: "R1",
  rope: "L2",
  fire: "R2",
  map: "Options",
  mute: "Create",
};

const xboxGlyphs: PadGlyphs = {
  confirm: "A",
  back: "B",
  pick: "B",
  use: "X",
  reload: "X",
  weapon: "Y",
  jump: "LB",
  action: "RB",
  rope: "LT",
  fire: "RT",
  map: "Menu",
  mute: "View",
};

const keyboardElementKeys = ["Z", "X", "C", "B"];
const gamepadElementKeys = ["←", "↓", "→", "↑"];

let savedControls: Node[] | null = null;
let liveVisual = { digging: false, firing: false };

export function isGamepadMode(): boolean {
  return (
    typeof document !== "undefined" &&
    document.body.classList.contains("gamepad")
  );
}

export function padStyle(): PadStyle {
  return typeof document !== "undefined" && document.body.dataset.pad === "ps"
    ? "ps"
    : "xbox";
}

export function padGlyphs(style?: PadStyle): PadGlyphs {
  return (style ?? padStyle()) === "ps" ? psGlyphs : xboxGlyphs;
}

export function setPadLiveVisual(digging: boolean, firing: boolean) {
  liveVisual = { digging, firing };
}

export function padLiveVisual(): { digging: boolean; firing: boolean } {
  return liveVisual;
}

function makeControlHint(keyText: string, labelText: string, cls?: string) {
  const span = document.createElement("span");
  if (cls) {
    span.className = cls;
  }
  const kbd = document.createElement("kbd");
  kbd.textContent = keyText;
  span.append(kbd, " " + labelText);
  return span;
}

function buildFooterHints(g: PadGlyphs): HTMLElement[] {
  return [
    makeControlHint("LS", "Move / Sprint / Climb"),
    makeControlHint("RS", "Aim"),
    makeControlHint(g.fire, "Fire"),
    makeControlHint(g.rope, "Grapple", "fast-only"),
    makeControlHint(g.rope, "Rope", "real-only"),
    makeControlHint(g.confirm + "/" + g.jump, "Jump"),
    makeControlHint(g.action, "Dash", "fast-only"),
    makeControlHint(g.action, "Dig", "real-only dig-only"),
    makeControlHint(g.pick, "Loot"),
    makeControlHint(g.reload, "Reload / Hold Use"),
    makeControlHint(g.weapon, "Weapon"),
    makeControlHint("L3", "Utility"),
    makeControlHint(g.mute + "+D-Pad", "Ping"),
    makeControlHint(g.jump + "/" + g.action, "Lobby Tabs"),
    makeControlHint(g.map, "Map / Drop"),
  ];
}

export function syncElementKeys(bar: HTMLElement) {
  const keys = isGamepadMode() ? gamepadElementKeys : keyboardElementKeys;
  bar.querySelectorAll<HTMLElement>("button kbd").forEach((node, i) => {
    const label = keys[i] ?? "";
    if (node.textContent !== label) {
      node.textContent = label;
    }
  });
}

export function syncPadChrome(active: boolean, style: PadStyle) {
  document.body.classList.toggle("gamepad", active);
  if (active) {
    document.body.dataset.pad = style;
  } else {
    delete document.body.dataset.pad;
  }
  const footer = document.getElementById("controls");
  if (footer) {
    if (active) {
      if (!savedControls) {
        savedControls = Array.from(footer.childNodes);
      }
      footer.replaceChildren(...buildFooterHints(padGlyphs(style)));
    } else if (savedControls) {
      footer.replaceChildren(...savedControls);
      savedControls = null;
    }
  }
  const bar = document.getElementById("element-bar");
  if (bar) {
    syncElementKeys(bar);
  }
}

function drawChevron(
  c: Paint,
  originPt: { x: number; y: number },
  dir: Point,
  sx: number,
  sy: number,
  color: string,
) {
  c.save();
  c.translate(originPt.x + dir.X * 22 * sx, originPt.y + dir.Y * 22 * sy);
  c.rotate(Math.atan2(dir.Y, dir.X));
  c.beginPath();
  c.moveTo(5, 0);
  c.lineTo(-3, -3.5);
  c.lineTo(-3, 3.5);
  c.closePath();
  c.fillStyle = "rgba(8, 18, 25, 0.85)";
  c.strokeStyle = color;
  c.lineWidth = 1.5;
  c.fill();
  c.stroke();
  c.restore();
}

export function drawGamepadReticle(
  c: Paint,
  f: Frame,
  eye: Point,
  kick: { x: number; y: number },
  sx: number,
  sy: number,
  aim: Point,
  digging = liveVisual.digging,
  firing = liveVisual.firing,
) {
  const me = f.Players[f.ID];
  const dx = eye.X + aim.X - me.X;
  const dy = eye.Y + aim.Y - me.Y;
  const dist = Math.hypot(dx, dy);
  const dir =
    dist > 0.01 ? { X: dx / dist, Y: dy / dist } : { X: me.Facing || 1, Y: 0 };
  const target = reticlePoint(f.Origin, f.Rows, me, dir, 14);
  const pt = project(target.X, target.Y, eye, kick, sx, sy, scale);
  const originPt = project(me.X, me.Y, eye, kick, sx, sy, scale);
  const color = digging ? "#ffd472" : firing ? "#ff5cb8" : "#85ffed";
  const rx = Math.round(pt.x);
  const ry = Math.round(pt.y);
  c.save();
  drawChevron(c, originPt, dir, sx, sy, color);
  c.lineCap = "round";
  for (const [stroke, width] of [
    ["rgba(8, 18, 25, 0.9)", 3.4],
    [color, 1.6],
  ] as const) {
    c.strokeStyle = stroke;
    c.lineWidth = width;
    c.beginPath();
    c.arc(rx, ry, 7, 0, Math.PI * 2);
    c.moveTo(rx - 11, ry);
    c.lineTo(rx - 5, ry);
    c.moveTo(rx + 5, ry);
    c.lineTo(rx + 11, ry);
    c.moveTo(rx, ry - 11);
    c.lineTo(rx, ry - 5);
    c.moveTo(rx, ry + 5);
    c.lineTo(rx, ry + 11);
    c.stroke();
  }
  c.fillStyle = color;
  c.beginPath();
  c.arc(rx, ry, 1.7, 0, Math.PI * 2);
  c.fill();
  c.restore();
}
