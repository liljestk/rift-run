// Phone UI layout checks for landscape gameplay and portrait lobby/P2P screens.
import { test, expect } from "@playwright/test";

function observeAssist(page) {
  let assisted = false;
  page.on("websocket", (socket) =>
    socket.on("framesent", ({ payload }) => {
      if (typeof payload === "string" && payload.startsWith("{")) {
        const input = JSON.parse(payload);
        if (input.Join) {
          assisted = input.Assist;
        }
      }
    }),
  );
  return () => assisted;
}

test("landscape phone touch UI stays inside viewport without overlapping controls", async ({
  browser,
}, testInfo) => {
  const ctx = await browser.newContext({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  const page = await ctx.newPage();
  const assisted = observeAssist(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.screenshot({ path: testInfo.outputPath("phone-lobby.png") });
  await page.click("#drop");
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(page.locator("#touch-ui")).toBeVisible();
  expect(assisted()).toBe(true);

  await expect(page.locator("#pad-actions button")).toHaveCount(1);
  await expect(page.getByRole("button", { name: "Hold exit" })).toBeHidden();
  await expect(page.locator("#touch-ui button:visible")).toHaveCount(2);
  await expect(page.locator("#tracker")).not.toContainText("Q dash");
  await page.screenshot({ path: testInfo.outputPath("phone-raid.png") });
  await page.getByRole("button", { name: "Map" }).tap();
  await expect(page.getByRole("button", { name: "Map" })).toHaveClass(/on/);
  const layout = await page.evaluate(() => {
    const stick = document.getElementById("pad-move")?.getBoundingClientRect();
    const actions = document
      .getElementById("pad-actions")
      ?.getBoundingClientRect();
    return {
      overflow: document.documentElement.scrollWidth > window.innerWidth,
      stick: stick ? { l: stick.left, r: stick.right, b: stick.bottom } : null,
      actions: actions
        ? { l: actions.left, r: actions.right, b: actions.bottom }
        : null,
      w: window.innerWidth,
      h: window.innerHeight,
    };
  });

  expect(layout.overflow).toBe(false);
  expect(layout.stick).not.toBeNull();
  expect(layout.actions).not.toBeNull();
  expect(layout.stick.r).toBeLessThan(layout.actions.l);
  expect(layout.stick.b).toBeLessThanOrEqual(layout.h);
  expect(layout.actions.r).toBeLessThanOrEqual(layout.w);
  await ctx.close();
});

test("portrait phone lobby and P2P dialog fit without horizontal overflow", async ({
  browser,
}) => {
  const ctx = await browser.newContext({
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
  });
  const page = await ctx.newPage();
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();

  const lobbyOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth,
  );
  expect(lobbyOverflow).toBe(false);

  await page.click("#p2p-open");
  await expect(page.locator("#p2p-dialog")).toBeVisible();
  const dialogFits = await page.evaluate(() => {
    const r = document.getElementById("p2p-dialog")?.getBoundingClientRect();
    return r ? r.width <= window.innerWidth && r.left >= 0 : false;
  });
  expect(dialogFits).toBe(true);
  await ctx.close();
});

test("touch camera and controls survive phone chrome and rotation", async ({
  browser,
}, testInfo) => {
  const context = await browser.newContext({
    hasTouch: true,
    isMobile: true,
    viewport: { width: 768, height: 221 },
  });
  const page = await context.newPage();
  await page.goto("/");
  await page.locator("#drop").tap();
  await expect(page.locator("#kit")).toBeVisible();
  for (const [width, height] of [
    [768, 221],
    [366, 648],
    [320, 568],
    [844, 390],
  ]) {
    await page.setViewportSize({ width, height });
    await expect
      .poll(() => page.evaluate(fitsScreen))
      .toEqual({ overlap: null, covered: true });
    await page.screenshot({
      path: testInfo.outputPath("touch-" + width + ".png"),
    });
    await page.locator("#kit").tap();
    await expect(page.locator("#pack")).toBeVisible();
    await expect(page.locator("#pad-actions")).toBeHidden();
    await page.locator("#pack [data-slot='0']").tap();
    await expect(page.locator("#pack")).toBeHidden();
  }
  await page.mouse.move(195, 300);
  await page.mouse.down();
  await expect(page.locator("#move-zone")).toHaveClass(/moving/);
  await page.mouse.move(240, 300);
  await page.mouse.up();
  await expect(page.locator("#move-zone")).not.toHaveClass(/moving/);
  await context.close();
});

function fitsScreen() {
  const rect = (id) => document.querySelector(id).getBoundingClientRect();
  const world = rect("#view");
  const overlay = rect("#overlay");
  const controls = [
    "aside",
    "#clock",
    "#kit",
    "#tracker",
    "#pad-actions",
    "#pad-move",
    '[data-key="KeyM"]',
  ].map(rect);
  const overlap = controls.find((a, i) =>
    controls
      .slice(i + 1)
      .some(
        (b) =>
          a.left < b.right &&
          a.right > b.left &&
          a.top < b.bottom &&
          a.bottom > b.top,
      ),
  );
  const tracker = document.querySelector("#tracker");
  return {
    overlap: overlap
      ? controls.map((a) => [a.x, a.y, a.width, a.height])
      : null,
    covered:
      tracker.scrollWidth <= tracker.clientWidth + 1 &&
      overlay.width === innerWidth &&
      overlay.height === innerHeight &&
      world.left <= 1 &&
      world.top <= 1 &&
      world.right >= innerWidth - 1 &&
      world.bottom >= innerHeight - 1,
  };
}

// Real concurrent touch points exercise pointer capture and independent release.
test("move, jump and hook while aiming with the other thumb", async ({
  browser,
}) => {
  const context = await browser.newContext({
    hasTouch: true,
    isMobile: true,
    viewport: { width: 844, height: 390 },
  });
  const page = await context.newPage();
  const inputs = [];
  page.on("websocket", (socket) =>
    socket.on("framesent", ({ payload }) => {
      if (typeof payload === "string" && payload.startsWith("{")) {
        inputs.push(JSON.parse(payload));
      }
    }),
  );
  await page.goto("/");
  await page.locator("#drop").tap();
  await expect(page.locator("#aim-pad")).toBeVisible();
  const session = await context.newCDPSession(page);
  const touch = (type, ...touchPoints) =>
    session.send("Input.dispatchTouchEvent", { type, touchPoints });
  const box = await page.locator("#aim-pad").boundingBox();
  const right = {
    id: 2,
    x: box.x + box.width * 0.82,
    y: box.y + box.height / 2,
  };
  const left = { id: 1, x: 110, y: 310 };
  await touch("touchStart", left);
  await touch("touchStart", left, right);
  await expect(page.locator("#aim-pad")).toHaveClass(/shooting/);
  const up = { ...left, x: 135, y: 265 };
  await touch("touchMove", up, right);
  await expect
    .poll(() => inputs.some((i) => i.Jump && i.Fire && i.Up))
    .toBe(true);
  await expect
    .poll(() => inputs.some((i) => i.Climb && i.Fire && i.Right))
    .toBe(true);
  await touch("touchMove", { ...left, y: 350 }, right);
  await expect
    .poll(() => inputs.some((i) => i.Climb && i.Down && i.Fire))
    .toBe(true);
  await touch("touchEnd", left);
  await expect
    .poll(() => inputs.at(-1))
    .toMatchObject({ Climb: false, Fire: true, Down: false });
  await touch("touchEnd");
  await expect
    .poll(() => inputs.at(-1))
    .toMatchObject({ Climb: false, Fire: false });
  await context.close();
});
