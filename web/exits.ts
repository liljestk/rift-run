// Browser presentation for standard gates and auxiliary exits. The server
// decides reachability and extraction; these helpers only describe state.
import type { Frame, Gate } from "./scene";

type Paint = CanvasRenderingContext2D;

const inactive = -1;
const hintRange = 14;
const realLiftRange = 24;
const names = {
  lift: "Emergency lift",
  maintenance: "Maintenance hatch",
  recovery: "Recovery beacon",
};

// Mirrors the server rule in exits.go: cargo, gear or a contract bonus permits extraction.
export function hasCargo(f: Frame) {
  const me = f.Players[f.ID];
  return (
    !!me.Case ||
    !!me.StageDone ||
    me.Cargo > 0 ||
    me.Cores > 0 ||
    Boolean(
      me.Grapple ||
      (me.Gadget && me.GadgetCharges) ||
      me.PackedArmor?.length ||
      Object.values(me.Parts ?? {}).some(Boolean),
    ) ||
    me.Bonus > 0 ||
    Boolean(me.Bag?.length) ||
    me.Armor.some(Boolean)
  );
}

// The server reports extraction range so auxiliary line-of-sight rules match.
export function canExtract(f: Frame) {
  return Boolean(f.CanExtract);
}

export function exitName(g: Gate) {
  return g.Kind ? names[g.Kind] : "Extraction gate";
}

export function exitStatus(g: Gate, hz: number, isFinal = false) {
  if (g.Sealed) {
    return "Sealed";
  }
  if ((g.SealSec ?? 0) > 0) {
    return "Sealing " + g.SealSec + "s";
  }
  const wait = g.Wait ?? 0;
  if (wait > 0) {
    return "Arriving " + Math.ceil(wait / Math.max(1, hz)) + "s · Loud";
  }
  if (wait === inactive) {
    return g.Kind === "lift" ? "Call at console" : "Blocked";
  }
  return isFinal ? "Final evac · Open" : "Open";
}

// Mention a nearby lift so players learn the call-and-wait cycle.
export function nearbyExitHint(f: Frame) {
  const me = f.Players[f.ID];
  for (const g of f.Gates) {
    const range = f.Real ? realLiftRange : hintRange;
    if (
      g.Sealed ||
      g.Kind !== "lift" ||
      Math.hypot(me.X - g.X, me.Y - g.Y) >= range
    ) {
      continue;
    }
    if ((g.Wait ?? 0) > 0) {
      return "Lift " + exitStatus(g, f.Hz).toLowerCase();
    }
    if (f.Real && g.Wait === inactive && hasCargo(f) && !canExtract(f)) {
      return g.X < me.X ? "← Call lift" : "Call lift →";
    }
  }
  return "";
}

export function recoveryAlert(f: Frame) {
  const open = f.Gates.some((g) => g.Kind === "recovery");
  return open ? "Routes cut · Recovery beacon open" : "";
}

export function exitLabel(
  c: Paint,
  g: Gate,
  x: number,
  y: number,
  sy: number,
  hz: number,
  inRange: boolean,
  isFinal = false,
) {
  const ready = !g.Sealed && (g.Wait ?? 0) === 0 && !(g.SealSec ?? 0);
  c.save();
  c.textAlign = "center";
  c.font = '700 12px "Space Grotesk",sans-serif';
  c.fillStyle = g.Sealed ? "#ff5a72" : ready ? "#82ffd2" : "#ffc36b";
  c.globalAlpha = inRange || g.Sealed ? 1 : 0.82;
  c.fillText(exitName(g), x, y - 30 * sy);
  c.font = '600 11px "Space Grotesk",sans-serif';
  c.fillText(exitStatus(g, hz, isFinal), x, y - 18 * sy);
  c.restore();
}
