// Lobby-only shop. The server verifies funds, ownership and deployment status.
import type { Frame } from "./scene";

export function market(f: Frame, buy: (id: number) => void) {
  const shop = document.getElementById("market");
  if (!shop) {
    throw Error("Shop unavailable");
  }
  const list = document.createDocumentFragment();
  f.Tools.forEach((item, id) => {
    if (id < 2 || item.Price === 0) {
      return;
    }
    const row = document.createElement("button");
    row.type = "button";
    row.disabled = f.Bank < item.Price;
    row.style.borderLeftColor = item.Color;
    row.textContent =
      item.Name + " · " + item.Grade + "  /  " + item.Price + " ◆";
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
  tabs.forEach((tab) => {
    tab.onclick = () => {
      const board = document.getElementById("board");
      if (!board) {
        return;
      }
      board.dataset.tab = tab.value;
      board.scrollTop = 0;
      tabs.forEach((t) => t.setAttribute("aria-pressed", String(t === tab)));
    };
  });
}
