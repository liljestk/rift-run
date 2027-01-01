// Browser E2E tests for mid-raid reconnect, failed-save lockouts, narrow touch/a11y, and RC gamepad parity.
import { test, expect } from "@playwright/test";
import { installMockPad, observeInputs, tapButton } from "./gamepad_harness.js";

const report = {
  Outcome: "extracted",
  XP: 35,
  Amber: 12,
  Bonus: 8,
  Cores: 1,
  Parts: { Scrap: 1, Circuits: 0, Alloy: 0 },
  ActiveTicks: 300,
  StartLevel: 1,
  Grapple: false,
  Cause: "",
  KillerID: "",
  KillerGear: 0,
  Weapons: null,
  Armor: [0, 0, 0],
  Kills: 2,
};

function installStatusBridge(page) {
  let clientWs;
  let lastLobby;
  let maxSeq = 0;
  const ready = page.routeWebSocket("**/raid", (ws) => {
    clientWs = ws;
    const server = ws.connectToServer();
    server.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      maxSeq = Math.max(msg.Seq, maxSeq + 1);
      const out = { ...msg, Seq: maxSeq };
      if (out.Type === "lobby") {
        lastLobby = out;
      }
      ws.send(JSON.stringify(out));
    });
  });
  const push = (status, receipt) => {
    const rev = lastLobby.Revision + 1;
    if (receipt) {
      maxSeq += 1;
      const pkt = { V: 2, Seq: maxSeq, Revision: rev, Type: "receipt" };
      clientWs.send(JSON.stringify({ ...pkt, Receipt: receipt }));
    }
    maxSeq += 1;
    const next = { ...structuredClone(lastLobby), Seq: maxSeq, Revision: rev };
    next.Players[next.ID].Status = status;
    lastLobby = next;
    clientWs.send(JSON.stringify(next));
  };
  return { ready, push, hasLobby: () => Boolean(lastLobby) };
}

function measureTouchUI() {
  const sels = [
    '[data-key="KeyM"]',
    '[data-key="KeyQ"]',
    "#touch-ping",
    "#touch-gadget",
    ...[1, 2, 3, 4].map((i) => `#touch-ping-strip button:nth-child(${i})`),
  ];
  const rects = sels.map((s) =>
    document.querySelector(s).getBoundingClientRect(),
  );
  const strip = document
    .getElementById("touch-ping-strip")
    .getBoundingClientRect();
  const kitH = document.getElementById("kit").getBoundingClientRect().height;
  const [cx, cy] = [window.innerWidth / 2, window.innerHeight / 2];
  return {
    minW: Math.min(...rects.map((r) => r.width)),
    minH: Math.min(...rects.map((r) => r.height), kitH),
    blocks:
      strip.left < cx &&
      strip.right > cx &&
      strip.top < cy &&
      strip.bottom > cy,
  };
}

function measureLobbyA11y() {
  const drop = document.getElementById("drop").getBoundingClientRect();
  const tabs = Array.from(document.querySelectorAll("#tabs button"));
  const minTabH = Math.min(
    ...tabs.map((b) => b.getBoundingClientRect().height),
  );
  return {
    reduced: window.matchMedia("(prefers-reduced-motion: reduce)").matches,
    overflow: document.documentElement.scrollWidth > window.innerWidth,
    dropH: drop.height,
    minTabH,
  };
}

async function routeGadgetRaid(page, sent) {
  await page.routeWebSocket("**/raid", (ws) => {
    const server = ws.connectToServer();
    ws.onMessage((raw) => {
      if (typeof raw === "string" && raw.startsWith("{")) {
        sent.push(JSON.parse(raw));
      }
      server.send(raw);
    });
    server.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (msg.Type === "raid" && msg.Players?.[msg.ID]) {
        msg.Players[msg.ID].Gadget = 1;
        msg.Players[msg.ID].GadgetCharges = 2;
      }
      ws.send(JSON.stringify(msg));
    });
  });
}

test("mid-raid socket drop enters reconnect UI and renders recovery debrief on ready", async ({
  page,
}) => {
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  let conn = 0;
  let active;
  let closedResolve;
  const closed = new Promise((r) => (closedResolve = r));
  await page.routeWebSocket("**/raid", (ws) => {
    conn += 1;
    const id = conn;
    const server = ws.connectToServer();
    let offset = 0;
    let injected = false;
    if (id === 1) {
      active = { ws, server };
      server.onClose(() => closedResolve());
    }
    server.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (id >= 2 && !injected && msg.Type === "lobby") {
        injected = true;
        const pkt = { V: 2, Seq: msg.Seq + offset, Revision: msg.Revision };
        ws.send(JSON.stringify({ ...pkt, Type: "receipt", Receipt: report }));
        offset += 1;
      }
      ws.send(JSON.stringify({ ...msg, Seq: msg.Seq + offset }));
    });
  });
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  active.ws.close();
  active.server.close();
  await closed;
  await expect(page.locator("body")).not.toHaveClass(/live/);
  await expect(page.locator("#info")).toContainText("Disconnected");
  await expect(page.locator("#drop")).toHaveText("Reconnect");
  await page.waitForTimeout(350);
  await page.locator("#drop").click();
  await expect(page.locator("#drop")).toHaveText("Drop in", { timeout: 10000 });
  await expect(page.locator("#info")).toContainText(
    "Extraction recovered after restart. You earned 35 XP.",
  );
  expect(errors).toEqual([]);
});

test("retrying save and save failed lock drop and workshop until retry clears", async ({
  page,
}) => {
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const { ready, push, hasLobby } = installStatusBridge(page);
  await ready;
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await expect.poll(hasLobby).toBe(true);
  push("retrying save");
  await expect(page.locator("#drop")).toBeDisabled();
  await expect(page.locator("#bench")).toHaveJSProperty("inert", true);
  await expect(page.locator("#info")).toContainText(
    "Save failed. The server will retry automatically.",
  );
  push("save failed");
  await expect(page.locator("h1")).toHaveText("save failed");
  await expect(page.locator("#info")).toContainText(
    "Profile save failed on the server. Try again.",
  );
  push("banked", report);
  await expect(page.locator("#drop")).toBeEnabled();
  await expect(page.locator("#drop")).toHaveText("Drop again");
  await expect(page.locator("#bench")).toHaveJSProperty("inert", false);
  await expect(page.locator("#info")).not.toContainText("Save failed");
  expect(errors).toEqual([]);
});

test("narrow-landscape touch targets, focus rings, reduced motion, and gadget/ping controls", async ({
  browser,
}) => {
  const ctx = await browser.newContext({
    viewport: { width: 667, height: 375 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: "reduce",
  });
  const page = await ctx.newPage();
  const errors = [];
  const sent = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await routeGadgetRaid(page, sent);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  const a11y = await page.evaluate(measureLobbyA11y);
  expect(a11y).toMatchObject({ reduced: true, overflow: false });
  expect(a11y.dropH).toBeGreaterThanOrEqual(44);
  expect(a11y.minTabH).toBeGreaterThanOrEqual(44);
  await page.locator('#Rules input[type="radio"]').first().focus();
  await page.keyboard.press("ArrowRight");
  const ring = await page.evaluate(() => {
    const cs = getComputedStyle(document.activeElement.closest("label"));
    return { style: cs.outlineStyle, w: parseFloat(cs.outlineWidth) };
  });
  expect(ring.style).not.toBe("none");
  expect(ring.w).toBeGreaterThan(0);
  await page.locator("#drop").tap();
  await expect(page.locator("#touch-gadget")).toContainText("2", {
    timeout: 10000,
  });
  await page.locator("#touch-ping").tap();
  const box = await page.evaluate(measureTouchUI);
  expect(box.minW).toBeGreaterThanOrEqual(44);
  expect(box.minH).toBeGreaterThanOrEqual(44);
  expect(box.blocks).toBe(false);
  await page.locator('#touch-ping-strip [data-key="KeyH"]').tap();
  await expect.poll(() => sent.some((m) => m.Signal === 1)).toBe(true);
  await page.locator("#touch-gadget").tap();
  await expect.poll(() => sent.some((m) => m.UseGadget)).toBe(true);
  await expect
    .poll(() => sent.filter((m) => m.Type === "move").at(-1)?.UseGadget)
    .toBe(false);
  expect(errors).toEqual([]);
  await ctx.close();
});

test("gamepad RC parity: footer hints, tabs, settings dialog, L3 utility, Create+D-Pad", async ({
  page,
}) => {
  const sent = observeInputs(page);
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 15);
  await expect(page.locator("#controls")).toContainText("L3 Utility");
  await expect(page.locator("#controls")).toContainText("Create+D-Pad Ping");
  for (const tab of ["gear", "shop", "skills", "journal", "raid"]) {
    await tapButton(page, 5);
    await expect(page.locator("#board")).toHaveAttribute("data-tab", tab);
  }
  await page.evaluate(() => {
    const d = document.getElementById("settings-dialog");
    const c = document.createElement("button");
    c.id = "settings-close";
    c.textContent = "Close";
    c.onclick = () => d.close();
    d.replaceChildren(c);
    d.showModal();
  });
  await tapButton(page, 1);
  await expect(page.locator("#settings-dialog")).not.toHaveAttribute(
    "open",
    "",
  );
  await tapButton(page, 9);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await tapButton(page, 10);
  await expect.poll(() => sent.some((m) => m.UseGadget && !m.Boost)).toBe(true);
  await page.evaluate(() => window.__pad.setButton(8, 1));
  await page.waitForTimeout(40);
  await tapButton(page, 14, 40);
  await page.evaluate(() => window.__pad.setButton(8, 0));
  await expect.poll(() => sent.some((m) => m.Signal === 1)).toBe(true);
  await page.waitForTimeout(50);
  await expect(page.locator("#sound")).toHaveText("");
  await tapButton(page, 8, 60);
  await expect(page.locator("#sound")).toContainText("MUTED");
});
