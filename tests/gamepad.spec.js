// End-to-end couch-mode W3C Gamepad API tests (lobby, live raid, touch & keyboard handoff, disconnect).
import { test, expect } from "@playwright/test";

const dualSenseId =
  "DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)";

async function installMockPad(page, id = dualSenseId) {
  await page.addInitScript((padId) => {
    const pad = {
      index: 0,
      id: padId,
      connected: false,
      mapping: "standard",
      axes: [0, 0, 0, 0],
      buttons: Array.from({ length: 18 }, () => ({ pressed: false, value: 0 })),
    };
    const emit = (type) => {
      const ev = new Event(type);
      Object.defineProperty(ev, "gamepad", { value: pad });
      window.dispatchEvent(ev);
    };
    Object.defineProperty(navigator, "getGamepads", {
      configurable: true,
      value: () => (pad.connected ? [pad] : []),
    });
    window.__pad = {
      connect() {
        pad.connected = true;
        emit("gamepadconnected");
      },
      disconnect() {
        pad.connected = false;
        emit("gamepaddisconnected");
      },
      setAxes(a0 = 0, a1 = 0, a2 = 0, a3 = 0) {
        pad.axes = [a0, a1, a2, a3];
      },
      setButton(idx, val) {
        const v = typeof val === "number" ? val : val ? 1 : 0;
        pad.buttons[idx] = { pressed: v > 0.25, value: v };
      },
      reset() {
        pad.axes = [0, 0, 0, 0];
        pad.buttons = Array.from({ length: 18 }, () => ({
          pressed: false,
          value: 0,
        }));
      },
    };
  }, id);
}

async function tapButton(page, idx) {
  await page.evaluate((i) => window.__pad.setButton(i, 1), idx);
  await page.waitForTimeout(60);
  await page.evaluate((i) => window.__pad.setButton(i, 0), idx);
  await page.waitForTimeout(60);
}

function observeInputs(page) {
  const sent = [];
  page.on("websocket", (socket) =>
    socket.on("framesent", ({ payload }) => {
      if (typeof payload === "string" && payload.startsWith("{")) {
        sent.push(JSON.parse(payload));
      }
    }),
  );
  return sent;
}

test("couch lobby navigation, select editing, focus survival, and Options drop-in", async ({
  page,
}) => {
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());

  // D-Pad Right wakes gamepad mode, focuses lobby, and moves toward #board.
  await tapButton(page, 15);
  await expect(page.locator("body")).toHaveClass(/gamepad/);
  await expect(page.locator("body")).toHaveAttribute("data-pad", "ps");
  await expect(page.locator("#controls")).toContainText("R2");
  await expect(page.locator("#controls")).toContainText("Options");

  // Focus Real radio, toggle with Cross, and confirm focus survives prepare() rebuild.
  await page.locator('#Rules input[type="radio"]').nth(1).focus();
  await tapButton(page, 0);
  await expect(page.locator('#Rules input[type="radio"]').nth(1)).toBeChecked();
  const survived = await page.evaluate(() =>
    Boolean(document.activeElement?.closest("#Rules")),
  );
  expect(survived).toBe(true);

  // R1 cycles Deploy -> Loadout -> Workshop; Cross edits Research project <select> across rebuilds.
  await tapButton(page, 5);
  await expect(page.locator("#board")).toHaveAttribute("data-tab", "gear");
  await tapButton(page, 5);
  await expect(page.locator("#board")).toHaveAttribute("data-tab", "shop");
  const select = page.locator('#bench select[aria-label="Research project"]');
  await select.focus();
  const before = await select.inputValue();
  await tapButton(page, 0);
  await expect(select).toHaveClass(/pad-editing/);
  await tapButton(page, 13);
  await expect.poll(() => select.inputValue()).not.toBe(before);
  await expect(select).toHaveClass(/pad-editing/);
  await tapButton(page, 0);
  await expect(select).not.toHaveClass(/pad-editing/);

  // Options triggers Drop in directly from Workshop.
  await tapButton(page, 9);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
});

test("live raid twin-stick controls, elements, dash, map, and Assist:false", async ({
  page,
}) => {
  const sent = observeInputs(page);
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 13);
  await tapButton(page, 9);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect
    .poll(() => sent.some((m) => m.Join && m.Assist === false))
    .toBe(true);

  // Twin-stick sprint right, aim up-right, fire, grapple, jump.
  await page.evaluate(() => {
    window.__pad.setAxes(0.85, 0, 0.7, -0.7);
    window.__pad.setButton(7, 1);
    window.__pad.setButton(6, 1);
    window.__pad.setButton(4, 1);
  });
  await expect
    .poll(() =>
      sent.some(
        (m) =>
          m.Type === "move" &&
          m.Right &&
          m.Boost &&
          m.Fire &&
          m.Hook &&
          m.Jump &&
          m.Assist === false,
      ),
    )
    .toBe(true);

  // Fast R1 Dash, D-Pad Left arms Water with arrow kbd, Triangle disarms.
  await page.evaluate(() => {
    window.__pad.reset();
    window.__pad.setButton(5, 1);
  });
  await expect
    .poll(() => sent.some((m) => m.Type === "move" && m.Dash))
    .toBe(true);
  await page.evaluate(() => window.__pad.setButton(5, 0));

  await expect(page.locator("#element-bar button kbd").first()).toHaveText("←");
  await tapButton(page, 14);
  await expect
    .poll(() => sent.some((m) => m.Type === "move" && m.Element === 1))
    .toBe(true);
  await tapButton(page, 3);
  await expect
    .poll(() => {
      const last = sent.filter((m) => m.Type === "move").at(-1);
      return last && !last.Element;
    })
    .toBe(true);
});

test("touch device suspends touch UI on DualSense input and restores on tap", async ({
  browser,
}) => {
  const ctx = await browser.newContext({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  const page = await ctx.newPage();
  const sent = observeInputs(page);
  await installMockPad(page);
  await page.goto("/");
  await page.locator("#drop").tap();
  await expect(page.locator("body")).toHaveClass(/touch/);
  await expect(page.locator("#touch-ui")).toBeVisible();

  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 4);
  await expect(page.locator("body")).toHaveClass(/gamepad/);
  await expect(page.locator("body")).not.toHaveClass(/touch/);
  await expect(page.locator("#touch-ui")).toBeHidden();
  await expect
    .poll(() => sent.filter((m) => m.Type === "move").at(-1)?.Assist)
    .toBe(false);

  await page.locator("#view").tap({ position: { x: 420, y: 200 } });
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await expect(page.locator("body")).toHaveClass(/touch/);
  await ctx.close();
});

test("keyboard stays un-clobbered by idle pad and disconnect clears held inputs", async ({
  page,
}) => {
  const sent = observeInputs(page);
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 13);
  await tapButton(page, 9);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });

  // Pressing keyboard exits gamepad mode while keeping keyboard Right active.
  await page.keyboard.down("KeyD");
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await expect
    .poll(() => sent.filter((m) => m.Type === "move").at(-1)?.Right)
    .toBe(true);
  await page.keyboard.up("KeyD");

  // Re-activate pad, hold movement + fire + hook, then disconnect -> neutral packet.
  await page.evaluate(() => {
    window.__pad.setAxes(0.9, 0, 1, 0);
    window.__pad.setButton(7, 1);
    window.__pad.setButton(6, 1);
  });
  await expect
    .poll(() => {
      const m = sent.filter((x) => x.Type === "move").at(-1);
      return Boolean(m?.Right && m?.Fire && m?.Hook);
    })
    .toBe(true);
  await page.evaluate(() => window.__pad.disconnect());
  await expect
    .poll(() => {
      const m = sent.filter((x) => x.Type === "move").at(-1);
      return Boolean(m && !m.Right && !m.Fire && !m.Hook);
    })
    .toBe(true);
});
