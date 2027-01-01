// DOM focus discovery, anchor preservation across rebuilds, and <select> stepping for gamepad menus.
import { stepSelectIndex, type Rect } from "./gamepad_map";

export type FocusAnchor = {
  id: string;
  radioName: string;
  radioIndex: number;
  ariaLabel: string;
  containerId: string;
  index: number;
};

const focusSelector =
  'button, input[type="radio"], select, summary, input:not([type="hidden"]), textarea, a[href]';

export const tabPanelIds: Record<string, string> = {
  raid: "#raid",
  gear: "#armory",
  shop: "#shop",
};

export function activeScope(): HTMLElement | null {
  return (
    document.querySelector<HTMLDialogElement>("#p2p-dialog[open]") ??
    document.querySelector<HTMLElement>("section")
  );
}

export function visualTarget(el: HTMLElement): HTMLElement {
  if (
    el instanceof HTMLInputElement &&
    el.type === "radio" &&
    el.parentElement instanceof HTMLLabelElement
  ) {
    return el.parentElement;
  }
  return el;
}

export function elementRect(el: HTMLElement): Rect {
  const r = visualTarget(el).getBoundingClientRect();
  return { left: r.left, top: r.top, right: r.right, bottom: r.bottom };
}

export function isFocusable(el: HTMLElement): boolean {
  if (
    (el as HTMLButtonElement).disabled ||
    el.closest("[inert], [hidden]") ||
    getComputedStyle(el).visibility === "hidden"
  ) {
    return false;
  }
  const r = visualTarget(el).getBoundingClientRect();
  return r.width > 0 && r.height > 0;
}

export function focusables(scope: HTMLElement): HTMLElement[] {
  return Array.from(scope.querySelectorAll<HTMLElement>(focusSelector)).filter(
    isFocusable,
  );
}

export function markFocus(el: HTMLElement | null) {
  document
    .querySelectorAll(".pad-focus")
    .forEach((n) => n.classList.remove("pad-focus"));
  if (!el) {
    return;
  }
  el.classList.add("pad-focus");
  el.focus({ preventScroll: true });
  visualTarget(el).scrollIntoView({ block: "nearest", inline: "nearest" });
}

export function captureAnchor(
  el: HTMLElement,
  list: HTMLElement[],
): FocusAnchor {
  const radioName =
    el instanceof HTMLInputElement && el.type === "radio" ? el.name : "";
  const radioIndex = radioName
    ? Array.from(
        document.querySelectorAll<HTMLInputElement>(
          `input[type="radio"][name="${radioName}"]`,
        ),
      ).indexOf(el as HTMLInputElement)
    : -1;
  const holder = el.closest<HTMLElement>("[id]");
  const containerId = holder && holder !== el ? holder.id : "";
  return {
    id: el.id,
    radioName,
    radioIndex,
    ariaLabel: el.getAttribute("aria-label") ?? "",
    containerId,
    index: list.indexOf(el),
  };
}

export function findAnchorMatch(
  anchor: FocusAnchor,
  list: HTMLElement[],
): HTMLElement | undefined {
  if (anchor.id) {
    const byId = list.find((el) => el.id === anchor.id);
    if (byId) {
      return byId;
    }
  }
  if (anchor.radioName) {
    const group = list.filter(
      (el): el is HTMLInputElement =>
        el instanceof HTMLInputElement &&
        el.type === "radio" &&
        el.name === anchor.radioName,
    );
    if (group.length) {
      return group[Math.max(0, Math.min(anchor.radioIndex, group.length - 1))];
    }
  }
  if (anchor.ariaLabel) {
    const byLabel = list.find(
      (el) => el.getAttribute("aria-label") === anchor.ariaLabel,
    );
    if (byLabel) {
      return byLabel;
    }
  }
  if (anchor.containerId) {
    const sameBox = list.filter(
      (el) => el.closest<HTMLElement>("[id]")?.id === anchor.containerId,
    );
    if (sameBox.length) {
      return sameBox[0];
    }
  }
  return list[Math.max(0, Math.min(anchor.index, list.length - 1))];
}

export function stepSelect(el: HTMLSelectElement, delta: -1 | 1) {
  const opts = Array.from(el.options).map((o) => ({ disabled: o.disabled }));
  const next = stepSelectIndex(opts, el.selectedIndex, delta);
  if (next !== el.selectedIndex) {
    el.selectedIndex = next;
    el.dispatchEvent(new Event("change", { bubbles: true }));
  }
}

export function cycleLobbyTab(delta: -1 | 1): HTMLElement | null {
  const tabs = Array.from(
    document.querySelectorAll<HTMLButtonElement>("#tabs button"),
  ).filter((b) => !b.disabled);
  if (tabs.length < 2) {
    return null;
  }
  const idx = tabs.findIndex((t) => t.getAttribute("aria-pressed") === "true");
  const next = tabs[(Math.max(0, idx) + delta + tabs.length) % tabs.length];
  next.click();
  const panel = document.querySelector<HTMLElement>(
    tabPanelIds[next.value] ?? "#raid",
  );
  const first = (panel ? focusables(panel) : [])[0] ?? next;
  markFocus(first);
  return first;
}

export function scrollLobbyPanel(ry: number, dialogOpen: boolean) {
  if (Math.abs(ry) <= 0.25) {
    return;
  }
  const box = dialogOpen
    ? document.querySelector<HTMLElement>("#p2p-dialog[open]")
    : document.getElementById("board");
  if (box) {
    box.scrollTop += ry * 14;
  }
}

export function closeBackView(dialogOpen: boolean) {
  if (dialogOpen) {
    document.querySelector<HTMLButtonElement>("#p2p-close")?.click();
    return;
  }
  const board = document.getElementById("board");
  if (board && board.dataset.tab !== "raid") {
    document
      .querySelector<HTMLButtonElement>('#tabs button[value="raid"]')
      ?.click();
    const drop = document.getElementById("drop");
    if (drop) {
      markFocus(drop);
    }
  }
}

export function wirePadHandoff(isActive: () => boolean, onExit: () => void) {
  let anchor: { x: number; y: number } | null = null;
  window.addEventListener("keydown", (e) => {
    const tag = document.activeElement?.tagName;
    if (!e.repeat && tag !== "INPUT" && tag !== "TEXTAREA") {
      anchor = null;
      onExit();
    }
  });
  window.addEventListener("pointermove", (e) => {
    if (!isActive() || e.pointerType !== "mouse") {
      anchor = null;
      return;
    }
    if (!anchor) {
      anchor = { x: e.clientX, y: e.clientY };
    } else if (Math.hypot(e.clientX - anchor.x, e.clientY - anchor.y) > 12) {
      anchor = null;
      onExit();
    }
  });
  window.addEventListener("pointerdown", (e) => {
    if (e.pointerType === "touch") {
      anchor = null;
      onExit();
    }
  });
}
