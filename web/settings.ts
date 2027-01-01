// Persisted audio and accessibility settings dialog ("rift.settings.v1").
export type GoreLevel = "full" | "reduced" | "off";

export type Settings = {
  sfx: number;
  ambient: number;
  shake: number;
  reducedFlashes: boolean;
  gore: GoreLevel;
};

export const SETTINGS_KEY = "rift.settings.v1";

type Listener = (s: Readonly<Settings>) => void;

const listeners = new Set<Listener>();
let current: Settings = loadSettings();
let bound = false;

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || !window.matchMedia) {
    return false;
  }
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function defaultSettings(): Settings {
  const reduced = prefersReducedMotion();
  return {
    sfx: 100,
    ambient: 40,
    shake: reduced ? 25 : 100,
    reducedFlashes: reduced,
    gore: "full",
  };
}

function clampPct(value: unknown, fallback: number): number {
  const num = Number(value);
  return Number.isFinite(num)
    ? Math.max(0, Math.min(100, Math.round(num)))
    : fallback;
}

function parseGore(value: unknown, fallback: GoreLevel): GoreLevel {
  return value === "full" || value === "reduced" || value === "off"
    ? value
    : fallback;
}

function sanitize(raw: Partial<Settings>, base: Settings): Settings {
  return {
    sfx: clampPct(raw.sfx, base.sfx),
    ambient: clampPct(raw.ambient, base.ambient),
    shake: clampPct(raw.shake, base.shake),
    reducedFlashes:
      typeof raw.reducedFlashes === "boolean"
        ? raw.reducedFlashes
        : base.reducedFlashes,
    gore: parseGore(raw.gore, base.gore),
  };
}

function loadSettings(): Settings {
  const base = defaultSettings();
  if (typeof localStorage === "undefined") {
    return base;
  }
  try {
    const raw = localStorage.getItem(SETTINGS_KEY);
    const parsed = raw ? (JSON.parse(raw) as Partial<Settings> | null) : null;
    return parsed && typeof parsed === "object" ? sanitize(parsed, base) : base;
  } catch (err) {
    console.warn("Failed to load settings; using defaults", err);
    return base;
  }
}

function saveSettings(next: Settings) {
  if (typeof localStorage === "undefined") {
    return;
  }
  try {
    localStorage.setItem(SETTINGS_KEY, JSON.stringify(next));
  } catch (err) {
    console.warn("Failed to persist settings", err);
  }
}

function syncBodyClass() {
  if (typeof document !== "undefined" && document.body) {
    document.body.classList.toggle("reduced-flashes", current.reducedFlashes);
  }
}

export const settings = (): Readonly<Settings> => current;
export const sfxScale = () => current.sfx / 100;
export const ambientScale = () => current.ambient / 100;
export const shakeScale = () => current.shake / 100;
export const reducedFlashes = () => current.reducedFlashes;
export const goreScale = () =>
  current.gore === "off" ? 0 : current.gore === "reduced" ? 0.5 : 1;
export const goreCount = (n: number) =>
  Math.max(1, Math.round(n * goreScale()));
export const goreEnd = (prev: number, next: number) =>
  goreScale() < 1 ? prev + Math.ceil((next - prev) * goreScale()) : next;
export const vignetteAlpha = (p: number) =>
  current.reducedFlashes ? 0 : current.gore === "off" ? p * 0.45 : p;
export const showSplatter = () =>
  current.gore !== "off" && !current.reducedFlashes;

export function updateSettings(patch: Partial<Settings>): Readonly<Settings> {
  current = sanitize({ ...current, ...patch }, current);
  saveSettings(current);
  syncBodyClass();
  for (const fn of listeners) {
    fn(current);
  }
  return current;
}

export function onSettingsChange(fn: Listener): () => void {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

function makeRange(
  id: string,
  title: string,
  key: "sfx" | "ambient" | "shake",
  syncs: (() => void)[],
  focus = false,
) {
  const row = document.createElement("div");
  row.className = "set-row";
  const head = document.createElement("div");
  head.className = "set-head";
  const lbl = document.createElement("label");
  lbl.htmlFor = id;
  lbl.textContent = title;
  const out = document.createElement("output");
  out.htmlFor = id;
  const input = document.createElement("input");
  Object.assign(input, { id, type: "range", min: "0", max: "100", step: "1" });
  input.autofocus = focus;
  input.oninput = () => {
    const val = clampPct(input.value, 0);
    out.textContent = val + "%";
    updateSettings({ [key]: val });
  };
  syncs.push(() => {
    input.value = String(current[key]);
    out.textContent = current[key] + "%";
  });
  head.append(lbl, out);
  row.append(head, input);
  return row;
}

function makeFlashesRow(syncs: (() => void)[]) {
  const row = document.createElement("label");
  row.className = "set-toggle";
  row.htmlFor = "set-flashes";
  const text = document.createElement("span");
  const title = document.createElement("strong");
  title.textContent = "Reduced Flashes";
  const hint = document.createElement("small");
  hint.textContent = "Suppress bright blast, lightning, and hit screen flashes";
  text.append(title, hint);
  const input = document.createElement("input");
  input.id = "set-flashes";
  input.type = "checkbox";
  input.onchange = () => updateSettings({ reducedFlashes: input.checked });
  syncs.push(() => (input.checked = current.reducedFlashes));
  row.append(text, input);
  return row;
}

function makeGoreRow(syncs: (() => void)[]) {
  const row = document.createElement("div");
  row.className = "set-row";
  const lbl = document.createElement("label");
  lbl.htmlFor = "set-gore";
  lbl.textContent = "Gore Level";
  const select = document.createElement("select");
  select.id = "set-gore";
  for (const [val, label] of [
    ["full", "Full"],
    ["reduced", "Reduced"],
    ["off", "Off"],
  ]) {
    select.add(new Option(label, val));
  }
  select.onchange = () =>
    updateSettings({ gore: parseGore(select.value, "full") });
  syncs.push(() => (select.value = current.gore));
  row.append(lbl, select);
  return row;
}

function enableLightDismiss(dialog: HTMLDialogElement) {
  dialog.setAttribute("closedby", "any");
  if ("closedBy" in HTMLDialogElement.prototype) {
    return;
  }
  const outside = (e: PointerEvent) => {
    const r = dialog.getBoundingClientRect();
    return (
      e.clientX < r.left ||
      e.clientX > r.right ||
      e.clientY < r.top ||
      e.clientY > r.bottom
    );
  };
  let downOutside = false;
  dialog.addEventListener("pointerdown", (e) => (downOutside = outside(e)));
  dialog.addEventListener("pointerup", (e) => {
    if (downOutside && outside(e)) {
      dialog.close();
    }
  });
}

function buildDialog(dialog: HTMLDialogElement): () => void {
  const syncs: (() => void)[] = [];
  const syncAll = () => syncs.forEach((fn) => fn());
  const head = document.createElement("div");
  head.className = "set-dialog-head";
  const title = document.createElement("h2");
  title.id = "settings-title";
  title.textContent = "Settings";
  head.append(title);

  const body = document.createElement("div");
  body.className = "set-body";
  body.append(
    makeRange("set-sfx", "SFX Volume", "sfx", syncs, true),
    makeRange("set-ambient", "Ambient Volume", "ambient", syncs),
    makeRange("set-shake", "Camera Shake", "shake", syncs),
    makeFlashesRow(syncs),
    makeGoreRow(syncs),
  );

  const footer = document.createElement("form");
  footer.method = "dialog";
  footer.className = "set-actions";
  const reset = document.createElement("button");
  reset.type = "button";
  reset.className = "set-sec";
  reset.textContent = "Reset Defaults";
  reset.onclick = () => {
    updateSettings(defaultSettings());
    syncAll();
  };
  const close = document.createElement("button");
  close.type = "submit";
  close.value = "close";
  close.className = "set-close";
  close.textContent = "Close";
  footer.append(reset, close);
  dialog.replaceChildren(head, body, footer);
  return syncAll;
}

export function initSettings() {
  current = loadSettings();
  syncBodyClass();
  if (bound || typeof document === "undefined") {
    return;
  }
  const openBtn = document.getElementById("settings-open");
  const dialog = document.getElementById(
    "settings-dialog",
  ) as HTMLDialogElement | null;
  if (!openBtn || !dialog) {
    return;
  }
  bound = true;
  const syncAll = buildDialog(dialog);
  syncAll();
  enableLightDismiss(dialog);
  dialog.addEventListener("close", () => (dialog.returnValue = ""));
  openBtn.onclick = () => {
    if (!dialog.open) {
      syncAll();
      dialog.showModal();
    }
  };
}
