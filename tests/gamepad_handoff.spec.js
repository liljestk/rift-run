// End-to-end gamepad mode handoff tests: touch/tablet, keyboard, window.blur, and disconnect.
import { test, expect } from "@playwright/test";
import { installMockPad, observeInputs, tapButton } from "./gamepad_harness.js";

test("touch device restores body.touch on Lobby tap and clears #view transform on DualSense", async ({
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
  await expect(page.locator("#drop")).toBeEnabled();

  // Wake DualSense in Lobby, then tap #drop -> restores body.touch & Assist:true.
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 13);
  await expect(page.locator("body")).toHaveClass(/gamepad/);
  await expect(page.locator("body")).not.toHaveClass(/touch/);
  await page.locator("#drop").tap();
  await expect(page.locator("body")).toHaveClass(/touch/);
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await expect(page.locator("#touch-ui")).toBeVisible();
  await expect
    .poll(() => sent.some((m) => m.Join && m.Assist === true))
    .toBe(true);

  // Switch to DualSense mid-raid -> #view inline translate3d transform clears cleanly.
  await expect
    .poll(() =>
      page.evaluate(() => document.getElementById("view").style.transform),
    )
    .not.toBe("");
  await tapButton(page, 4);
  await expect(page.locator("body")).toHaveClass(/gamepad/);
  await expect(page.locator("body")).not.toHaveClass(/touch/);
  await expect(page.locator("#touch-ui")).toBeHidden();
  await expect
    .poll(() =>
      page.evaluate(() => document.getElementById("view").style.transform),
    )
    .toBe("");
  await expect
    .poll(() => sent.filter((m) => m.Type === "move").at(-1)?.Assist)
    .toBe(false);
  await ctx.close();
});

test("keyboard stays un-clobbered, window.blur pauses polling, and disconnect exits gamepad mode", async ({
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

  await page.keyboard.down("KeyD");
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await expect
    .poll(() => sent.filter((m) => m.Type === "move").at(-1)?.Right)
    .toBe(true);
  await page.keyboard.up("KeyD");

  // Hold movement + fire + hook, fire window.blur -> stays neutral across subsequent frames.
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
  await page.evaluate(() => window.dispatchEvent(new Event("blur")));
  await page.waitForTimeout(100);
  const afterBlur = sent.filter((x) => x.Type === "move").at(-1);
  expect(afterBlur).toMatchObject({ Right: false, Fire: false, Hook: false });

  // Focus resumes polling; disconnecting last pad sends neutral and exits body.gamepad.
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect
    .poll(() => {
      const m = sent.filter((x) => x.Type === "move").at(-1);
      return Boolean(m?.Right && m?.Fire && m?.Hook);
    })
    .toBe(true);
  await page.evaluate(() => window.__pad.disconnect());
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await expect
    .poll(() => {
      const m = sent.filter((x) => x.Type === "move").at(-1);
      return Boolean(m && !m.Right && !m.Fire && !m.Hook);
    })
    .toBe(true);
});
