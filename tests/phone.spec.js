// Phone UI layout checks for landscape gameplay and portrait lobby/P2P screens.
import { test, expect } from "@playwright/test";

test("landscape phone touch UI stays inside viewport without overlapping controls", async ({
  browser,
}) => {
  const ctx = await browser.newContext({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  const page = await ctx.newPage();
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.click("#drop");
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(page.locator("#touch-ui")).toBeVisible();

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
