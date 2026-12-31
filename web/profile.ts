// Passwordless local profile creation and switching based on cookie + client IP.
import "./profile.css";

// Matches the callsign limit in profile_types.go.
const maxCallsign = 18;

type Summary = {
  ID: string;
  Name: string;
  Bank: number;
  Runs: number;
  Active: boolean;
};

// The server answers non-OK statuses with a short plain-text reason.
async function postProfile(
  body: { Name?: string; ID?: string },
  status: HTMLElement,
) {
  try {
    const res = await fetch("./profiles", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (res.ok) {
      location.reload();
      return;
    }
    status.textContent = "Profile change failed: " + (await res.text()).trim();
  } catch (err) {
    console.warn("profile request failed", err);
    status.textContent = "Profile change failed. Check the connection.";
  }
}

function renderList(list: Summary[], box: HTMLElement, status: HTMLElement) {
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
      void postProfile({ ID: p.ID }, status);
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
  input.maxLength = maxCallsign;
  input.autocomplete = "off";
  input.setAttribute("aria-label", "New callsign");
  const create = document.createElement("button");
  create.type = "submit";
  create.textContent = "New profile";
  const status = document.createElement("p");
  status.setAttribute("role", "status");
  form.onsubmit = (e) => {
    e.preventDefault();
    const name = input.value.trim();
    if (name) {
      void postProfile({ Name: name }, status);
    }
  };
  form.append(input, create);
  box.replaceChildren(form, status);
  void fetch("./profiles")
    .then((r) => (r.ok ? r.json() : []))
    .then((list: Summary[] | null) => {
      if (Array.isArray(list)) {
        renderList(list, box, status);
      }
    })
    .catch((err: unknown) => {
      console.warn("profile list unavailable", err);
    });
}
