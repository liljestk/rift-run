// Full Frostline RC E2E suite (Wave 2): Skills, Loadouts, Resale, Journal, Settings, Warden & RC Inputs.
import { test, expect } from "@playwright/test";

function applyWork(p, cmd) {
  if (cmd.Type === "loadout") {
    const kits = p.Career.Loadouts ?? [{}, {}, {}];
    kits[cmd.KitSlot] = { ...cmd, Name: cmd.KitName || "Kit 1" };
    p.Career.Loadouts = kits;
  } else if (cmd.Work === "skill") {
    const sk = p.Career.Skills ?? Array(15).fill(0);
    if (cmd.Target === "reset") {
      sk.fill(0);
    } else {
      sk[+cmd.Target] = Math.min(3, (sk[+cmd.Target] ?? 0) + 1);
    }
    p.Career.Skills = sk;
  } else if (cmd.Work === "sell" && cmd.Target === "dupes") {
    p.Stash[21] = 1;
  }
}

function pushProfile(st, fn, ack = "") {
  if (!st.ws || !st.profile || !st.lobby) {
    return;
  }
  const prof = structuredClone(st.profile);
  fn(prof);
  st.profile = prof;
  const h = { V: 2, Revision: st.lobby.Revision + ++st.rev };
  const pm = { ...h, Seq: ++st.seq, Type: "profile", Profile: prof };
  st.ws.send(JSON.stringify(pm));
  const lob = { ...structuredClone(st.lobby), ...h, Seq: ++st.seq };
  if (ack) {
    lob.WorkAck = ack;
  }
  st.lobby = lob;
  st.ws.send(JSON.stringify(lob));
}

function interceptRaid(page, hooks = {}) {
  const sent = [];
  const st = { ws: null, profile: null, lobby: null, seq: 0, rev: 0 };
  const push = (fn, ack = "") => pushProfile(st, fn, ack);
  const route = page.routeWebSocket("**/raid", (ws) => {
    st.ws = ws;
    const srv = ws.connectToServer();
    ws.onMessage((raw) => {
      if (typeof raw === "string" && raw.startsWith("{")) {
        const cmd = JSON.parse(raw);
        sent.push(cmd);
        const rc =
          cmd.Type === "loadout" || ["skill", "fav", "sell"].includes(cmd.Work);
        if (hooks.handle && rc) {
          push((p) => applyWork(p, cmd), cmd.Request);
          return;
        }
      }
      srv.send(raw);
    });
    srv.onMessage((raw) => {
      const m = JSON.parse(String(raw));
      const out = { ...m, Seq: (st.seq = Math.max(m.Seq, st.seq + 1)) };
      if (out.Type === "profile" && out.Profile) {
        hooks.patchProfile?.(out.Profile);
        st.profile = out.Profile;
      } else if (out.Type === "lobby") {
        st.lobby = out;
      } else if (out.Type === "raid") {
        hooks.patchRaid?.(out);
      }
      ws.send(JSON.stringify(out));
    });
  });
  return { route, sent, push };
}

function seedReal(p, s20, s21, lock0, g = 0) {
  p.Bank = 500;
  p.Career.RealXP = 60005;
  p.Career.Research = Array(29).fill(true);
  p.Career.Gadgets = [g, 0, 0];
  p.Career.Hooks = g;
  p.Stash[20] = s20;
  p.Stash[21] = s21;
  p.Locker[0] = lock0;
}

function patchWarden(f) {
  const pt = { X: f.Origin.X + 94, Y: f.Origin.Y + 28 };
  const b = { ...pt, HP: 540, MaxHP: 900, State: "vent", Kind: "warden" };
  const w = { Name: "The Warden", Phase: 2, WeakPoint: pt };
  f.Boss = { ...b, ...w, WeakKind: "reactor" };
  f.Drones.push({ ...b, ID: 99998, Scale: 3.6, Angle: 0 });
}

function syncSettings(d, mutate) {
  const ch = (el) => el.dispatchEvent(new Event("change", { bubbles: true }));
  const map = (s, fn) => Array.from(d.querySelectorAll(s), fn);
  const set = (el, v) => {
    el.value = v;
    el.dispatchEvent(new Event("input", { bubbles: true }));
    ch(el);
  };
  return {
    ranges: map('input[type="range"]', (el, i) => {
      if (mutate) {
        set(el, String(25 + i * 15));
      }
      return el.value;
    }),
    checks: map('input[type="checkbox"]', (el) => {
      if (mutate) {
        el.checked = !el.checked;
        ch(el);
      }
      return el.checked;
    }),
    selects: map("select", (el) => {
      if (mutate) {
        const o = Array.from(el.options).find((x) => x.value === "reduced");
        set(el, o?.value ?? el.options[1]?.value ?? el.value);
      }
      return el.value;
    }),
    radios: map('input[type="radio"]', (el) => {
      if (mutate && el.value === "reduced") {
        el.checked = true;
        ch(el);
      }
      return el.checked;
    }),
  };
}

function spyOverlay() {
  const orig = CanvasRenderingContext2D.prototype.fillText;
  window.__boss = [];
  CanvasRenderingContext2D.prototype.fillText = function (label, ...args) {
    const s = String(label);
    if (this.canvas.id === "overlay" && /warden|leviathan/i.test(s)) {
      window.__boss.push(s);
    }
    return orig.call(this, label, ...args);
  };
}

const openTab = (p, v) => p.locator(`#tabs button[value="${v}"]`).click();
const saw = (sent, fn) => expect.poll(() => sent.some(fn)).toBe(true);
const favSel =
  '#armory button[aria-label*="fav" i], #armory button[title*="fav" i], #armory button:has-text("★"), #armory button:has-text("☆")';
const sigKeys = ["KeyH", "KeyJ", "KeyK", "KeyL"];

test("Skills tab gates Real level 1 and allocates/respecs when unlocked", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await openTab(page, "skills");
  const panel = page.locator("#skills-panel");
  for (const t of ["Excavator", "Ranger", "Enforcer", "Cutting Edge"]) {
    await expect(panel).toContainText(t);
  }
  const btns = panel.locator("button:not(:disabled)");
  const nonReset = (xs) =>
    xs.filter((b) => !/reset/i.test(b.textContent ?? "")).length;
  expect(await btns.evaluateAll(nonReset)).toBe(0);
  await expect(panel.locator(".skill-card")).toHaveCount(15);
  const { route, sent } = interceptRaid(page, {
    handle: true,
    patchProfile: (p) => (p.Career.RealXP = 4088),
  });
  await route;
  await page.reload();
  await openTab(page, "skills");
  await btns.filter({ hasNotText: /reset/i }).first().click();
  await saw(
    sent,
    (m) => m.Work === "skill" && /^(?:[0-9]|1[0-4])$/.test(m.Target),
  );
  await panel.getByRole("button", { name: /reset/i }).click();
  await saw(sent, (m) => m.Work === "skill" && m.Target === "reset");
});

test("Saved Loadouts fallback (zero auto-buy), favorites, and duplicate sell", async ({
  page,
}) => {
  const { route, sent, push } = interceptRaid(page, {
    handle: true,
    patchProfile: (p) => seedReal(p, 3, 2, 2, 1),
  });
  await route;
  await page.goto("/");
  await page.locator('#Rules input[type="radio"]').nth(1).check();
  await openTab(page, "gear");
  await page.locator("#slots select").first().selectOption("1");
  const kits = page.locator("#loadout-kits");
  await kits.getByRole("button", { name: /save/i }).first().click();
  await saw(sent, (m) => m.Type === "loadout" && m.KitSlot === 0);
  await page.locator(favSel).first().click();
  await saw(sent, (m) => m.Work === "fav");
  const dupes = page
    .locator("#armory, #shop")
    .getByRole("button", { name: /sell.*dup/i });
  if (!(await dupes.first().isVisible())) {
    await openTab(page, "shop");
  }
  await dupes.first().click();
  await saw(sent, (m) => m.Work === "sell" && m.Target === "dupes");
  await openTab(page, "gear");
  push((p) => seedReal(p, 0, 0, 0));
  await kits
    .getByRole("button", { name: /load|restore|equip/i })
    .first()
    .click();
  await openTab(page, "raid");
  await expect(page.locator("#outfit")).toContainText(/Handgun.*0 armor/);
  expect(sent.some((m) => m.Type === "shop" || m.Work === "buy")).toBe(false);
});

test("Journal sections & Named Legendaries; Settings persist across reload", async ({
  page,
}) => {
  await page.goto("/");
  await openTab(page, "journal");
  const panel = page.locator("#journal-panel");
  await expect(panel).toBeVisible();
  const pats = [/weapon/i, /bestiary|enem/i, /landmark/i, /event/i];
  for (const pat of [...pats, "Last Avalanche", "Landlord", "Dinner Bell"]) {
    await expect(panel).toContainText(pat);
  }
  await page.locator("#settings-open").click();
  const dlg = page.locator("#settings-dialog");
  await expect(dlg).toBeVisible();
  const expected = await dlg.evaluate(syncSettings, true);
  expect(expected.ranges.length).toBeGreaterThanOrEqual(2);
  const raw = await page.evaluate(() =>
    localStorage.getItem("rift.settings.v1"),
  );
  expect(JSON.parse(String(raw))).toBeTruthy();
  await page.reload();
  await page.locator("#settings-open").click();
  await expect(dlg).toBeVisible();
  expect(await dlg.evaluate(syncSettings, false)).toEqual(expected);
});

test("Warden HUD with weak point and live KeyG / KeyH-L move payloads", async ({
  page,
}) => {
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.addInitScript(spyOverlay);
  let inject = false;
  const { route, sent } = interceptRaid(page, {
    patchRaid: (f) => inject && patchWarden(f),
  });
  await route;
  await page.goto("/");
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  inject = true;
  const hasWarden = () =>
    page.evaluate(() =>
      window.__boss.some((s) => /warden/i.test(s) && s.includes("540")),
    );
  await expect.poll(hasWarden).toBe(true);
  await page.keyboard.down("KeyG");
  await saw(sent, (m) => m.UseGadget);
  await page.keyboard.up("KeyG");
  const lastMove = () => sent.filter((m) => m.Type === "move").at(-1);
  await expect.poll(() => lastMove()?.UseGadget).toBe(false);
  for (let i = 0; i < sigKeys.length; i++) {
    await page.keyboard.down(sigKeys[i]);
    await saw(sent, (m) => m.Signal === i + 1);
    await page.keyboard.up(sigKeys[i]);
  }
  expect(errors).toEqual([]);
});
