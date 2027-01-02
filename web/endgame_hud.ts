// Live in-raid Endgame HUD (Rift Rank I-V modifiers, Dual Anomalies, Operation Stage & Hold)
// and world-space Operation Facility / Defense Console marker.
import type { Paint } from "./marker_icons";
import type { RCLayer } from "./rc_hooks";
import type { Frame } from "./scene";
import type { DeepView, OperationView } from "./endgame_types";

let hudLayer: HTMLElement | null = null;
let lastKey = "";

function ensureHud(): HTMLElement | null {
  if (hudLayer && hudLayer.isConnected) {
    return hudLayer;
  }
  const main = document.querySelector("main");
  if (!main) {
    return null;
  }
  hudLayer = document.createElement("div");
  hudLayer.id = "endgame-hud-layer";
  hudLayer.hidden = true;
  main.append(hudLayer);
  return hudLayer;
}

export function hideEndgameHud() {
  if (hudLayer) {
    hudLayer.hidden = true;
    hudLayer.replaceChildren();
  }
  lastKey = "";
}

function endgameHudKey(
  deep: DeepView | null | undefined,
  op: OperationView | null | undefined,
): string {
  const dk = deep
    ? `${deep.Rank}:${(deep.Anomalies ?? []).map((a) => a.ID).join(",")}`
    : "";
  const ok = op
    ? `${op.OpID}:${op.Stage}:${op.Done ? 1 : 0}:${op.HoldPct ?? 0}:${op.SectorActive ? 1 : 0}`
    : "";
  return `${dk}|${ok}`;
}

function buildDeepBadge(deep: DeepView): HTMLElement {
  const badge = document.createElement("div");
  badge.className = "eg-hud-deep";
  const mods = (deep.Anomalies ?? []).map((a) => a.Name).join(" + ");
  const extras = [
    `+${deep.YieldPct}% YIELD`,
    deep.RestrictExits ? "OUTER EXITS SEALED" : "",
    deep.ApexBoss ? "APEX WARDEN" : "",
  ]
    .filter(Boolean)
    .join(" · ");
  badge.textContent = `RIFT ${deep.Code} · ${extras}${mods ? ` · ${mods}` : ""}`;
  return badge;
}

function buildOpBadge(op: OperationView): HTMLElement {
  const box = document.createElement("div");
  box.className = op.Done ? "eg-hud-op done" : "eg-hud-op";
  const state = op.Done
    ? "STAGE COMPLETE — EXTRACT TO SETTLE"
    : op.SectorActive
      ? op.StageGoal
      : `Deploy to ${op.SectorID.replaceAll("_", " ")} for Stage ${op.Stage + 1}/3`;
  box.textContent = `${op.Name.toUpperCase()} · STAGE ${op.Stage + 1}/3 · ${state}`;
  if (op.HoldPct && op.HoldPct > 0 && !op.Done) {
    const prog = document.createElement("progress");
    prog.max = 100;
    prog.value = op.HoldPct;
    box.append(prog);
  }
  return box;
}

export function updateEndgameHud(_c: Paint, f: Frame) {
  const layer = ensureHud();
  if (!layer) {
    return;
  }
  const me = f.Players[f.ID];
  const live = Boolean(f.Real && !f.Compact && me?.Status === "live");
  if (!live || (!f.Deep && !f.Op)) {
    hideEndgameHud();
    return;
  }
  const key = endgameHudKey(f.Deep, f.Op);
  if (key === lastKey) {
    return;
  }
  lastKey = key;
  layer.hidden = false;
  const kids: HTMLElement[] = [];
  if (f.Deep) {
    kids.push(buildDeepBadge(f.Deep));
  }
  if (f.Op) {
    kids.push(buildOpBadge(f.Op));
  }
  layer.replaceChildren(...kids);
}

export function drawEndgameWorld(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  const op = f.Op;
  const me = f.Players[f.ID];
  if (
    !op ||
    !op.SectorActive ||
    !op.Target ||
    op.Done ||
    !me ||
    me.Status !== "live"
  ) {
    return;
  }
  const tx = (op.Target.X - layer.eye.X) * layer.sx + layer.x + layer.kick.x;
  const ty = (op.Target.Y - layer.eye.Y) * layer.sy + layer.y + layer.kick.y;
  const pad = 26;
  const onScreen =
    tx >= layer.x + pad &&
    tx <= layer.x + layer.w - pad &&
    ty >= layer.y + pad &&
    ty <= layer.y + layer.h - pad;
  const cx = Math.max(layer.x + pad, Math.min(layer.x + layer.w - pad, tx));
  const cy = Math.max(layer.y + pad, Math.min(layer.y + layer.h - pad, ty));
  const pulse = 0.72 + 0.28 * Math.sin(now * 0.007);
  const dist = Math.round(Math.hypot(op.Target.X - me.X, op.Target.Y - me.Y));

  c.save();
  c.translate(cx, cy);
  c.fillStyle = `rgba(255, 200, 77, ${0.24 * pulse})`;
  c.strokeStyle = "#ffc84d";
  c.lineWidth = 2;
  c.beginPath();
  c.moveTo(0, -10);
  c.lineTo(10, 0);
  c.lineTo(0, 10);
  c.lineTo(-10, 0);
  c.closePath();
  c.fill();
  c.stroke();

  c.font = '700 11px "IBM Plex Mono",monospace';
  c.textAlign = "center";
  c.fillStyle = "#ffe6a3";
  const label = onScreen
    ? `${op.TargetLabel ?? "OP TARGET"} · ${dist}t`
    : `OP ${dist}t`;
  c.fillText(label, 0, -14);
  c.restore();
}
