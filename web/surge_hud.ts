// Surge escalation banner, collapse overtime pulse, and DigHint transient HUD cue.
import type { Frame } from "./scene";

function soonestSealSec(f: Frame): number {
  let soon = 0;
  for (const g of f.Gates) {
    const s = g.SealSec ?? 0;
    if (!g.Sealed && s > 0 && (soon === 0 || s < soon)) {
      soon = s;
    }
  }
  return soon;
}

function surgeBannerText(f: Frame): string {
  const surge = f.Surge;
  if (!surge || surge.Phase < 2) {
    return "";
  }
  if (surge.Phase === 2) {
    const base = surge.Label || "RIFT SURGE — OUTER BUNKERS SEALING";
    const seal = soonestSealSec(f);
    return seal > 0 ? `${base} (${seal}s)` : base;
  }
  const base = surge.Label || "FINAL EVAC — 2 EXITS OPEN";
  const over = surge.OvertimeSec ?? 0;
  return over > 0 ? `${base} · ${over}s LEFT` : base;
}

export function updateSurgeHud(f: Frame, live: boolean) {
  const banner = document.getElementById("surge-banner");
  if (banner) {
    const text = live ? surgeBannerText(f) : "";
    if (banner.textContent !== text) {
      banner.textContent = text;
    }
    const phase = live ? (f.Surge?.Phase ?? 0) : 0;
    banner.classList.toggle("collapse", phase === 3);
    banner.classList.toggle(
      "overtime",
      phase === 3 && (f.Surge?.OvertimeSec ?? 0) > 0,
    );
  }
  const hint = document.getElementById("dig-hint");
  if (hint) {
    const text = live ? (f.DigHint ?? "") : "";
    if (hint.textContent !== text) {
      hint.textContent = text;
    }
  }
}
