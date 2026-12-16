// Passwordless local profile creation and switching based on cookie + client IP.
import "./profile.css";

type Summary = {
  ID: string;
  Name: string;
  Bank: number;
  Runs: number;
  Active: boolean;
};

async function postProfile(body: { Name?: string; ID?: string }) {
  const res = await fetch("./profiles", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (res.ok) {
    location.reload();
  }
}

function renderList(list: Summary[], box: HTMLElement) {
  if (!list.length) {
    return;
  }
  const wrap = document.createElement("div");
  wrap.className = "pilots";
  for (const p of list) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.textContent = p.Name + " · ◆" + p.Bank;
    btn.classList.toggle("active", p.Active);
    btn.disabled = p.Active;
    btn.onclick = () => {
      void postProfile({ ID: p.ID });
    };
    wrap.append(btn);
  }
  box.append(wrap);
}

export function initProfile() {
  const box = document.getElementById("identity");
  if (!box) {
    return;
  }
  const form = document.createElement("form");
  const input = document.createElement("input");
  input.placeholder = "New callsign…";
  input.maxLength = 18;
  input.autocomplete = "off";
  input.setAttribute("aria-label", "New callsign");
  const create = document.createElement("button");
  create.type = "submit";
  create.textContent = "New profile";
  form.onsubmit = (e) => {
    e.preventDefault();
    const name = input.value.trim();
    if (name) {
      void postProfile({ Name: name });
    }
  };
  form.append(input, create);
  box.replaceChildren(form);
  void fetch("./profiles")
    .then((r) => (r.ok ? r.json() : []))
    .then((list: Summary[] | null) => {
      if (Array.isArray(list)) {
        renderList(list, box);
      }
    })
    .catch(() => {
      return;
    });
}
