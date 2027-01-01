// Lobby-only shop. The server verifies funds, ownership and deployment status.
import { needed } from "./rank";
import type { Frame } from "./scene";

export function market(f: Frame, buy: (id: number) => void) {
  const shop = document.getElementById("market");
  if (!shop) {
    throw Error("Shop unavailable");
  }
  const list = document.createDocumentFragment();
  f.Tools.forEach((item, id) => {
    const price = f.Workshop?.Supply["w" + id];
    if (!price) {
      return;
    }
    const row = document.createElement("button");
    row.type = "button";
    row.disabled = f.Bank < price || !!needed(f, "w" + id);
    row.style.borderLeftColor = item.Color;
    row.textContent = item.Name + " · " + item.Grade + "  /  " + price + " ◆";
    row.title = item.Detail;
    row.onclick = () => buy(id);
    const info = document.createElement("small");
    info.textContent = item.Detail + " · Owned " + f.Stash[id];
    row.append(info);
    list.append(row);
  });
  shop.replaceChildren(list);
}

export function initTabs() {
  const tabs = document.querySelectorAll<HTMLButtonElement>("#tabs button");
  const selectTab = (value: string) => {
    const board = document.getElementById("board");
    if (!board) {
      return;
    }
    board.dataset.tab = value;
    board.scrollTop = 0;
    board.querySelectorAll<HTMLElement>(":scope > article").forEach((panel) => {
      panel.scrollTop = 0;
    });
    tabs.forEach((t) =>
      t.setAttribute("aria-pressed", String(t.value === value)),
    );
  };
  tabs.forEach((tab) => {
    tab.onclick = () => selectTab(tab.value);
  });
  const outfit = document.getElementById("outfit");
  if (outfit) {
    outfit.onclick = () => selectTab("gear");
  }
}
