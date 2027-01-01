// End-to-end couch-mode W3C Gamepad API tests: lobby navigation and live raid controls.
import { test, expect } from "@playwright/test";
import { installMockPad, observeInputs, tapButton } from "./gamepad_harness.js";

test("couch lobby wake, radio focus survival, keyboard exit, and select editing", async ({
  page,
}) => {
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());

  // Cross wake activates gamepad mode without clicking #drop on the wake frame.
  await tapButton(page, 0);
  await expect(page.locator("body")).toHaveClass(/gamepad/);
  await expect(page.locator("body")).toHaveAttribute("data-pad", "ps");
  await expect(page.locator("body")).not.toHaveClass(/live/);
  await expect(page.locator("#controls")).toContainText("R2");

  // Real radio toggle survives prepare() rebuild; keyboard exits gamepad mode even on a radio.
  await page.locator('#Rules input[type="radio"]').nth(1).focus();
  await tapButton(page, 0);
  await expect(page.locator('#Rules input[type="radio"]').nth(1)).toBeChecked();
  expect(
    await page.evaluate(() =>
      Boolean(document.activeElement?.closest("#Rules")),
    ),
  ).toBe(true);
  await page.keyboard.press("KeyM");
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);

  // Re-wake on Fast Loadout -> edit 2nd armor select (Vest) and keep focus on Vest.
  await page.locator('#Rules input[type="radio"]').nth(0).check();
  await tapButton(page, 15);
  await tapButton(page, 5);
  await expect(page.locator("#board")).toHaveAttribute("data-tab", "gear");
  const vest = page.locator("#slots select").nth(1);
  await vest.focus();
  const vestBefore = await vest.inputValue();
  await tapButton(page, 0);
  await expect(vest).toHaveClass(/pad-editing/);
  await tapButton(page, 13);
  await expect.poll(() => vest.inputValue()).not.toBe(vestBefore);
  expect(
    await page.evaluate(
      () =>
        document.activeElement ===
        document.querySelectorAll("#slots select")[1],
    ),
  ).toBe(true);
  await tapButton(page, 0);
});

test("Workshop select edit survives rebuild and Options drops in without phantom map", async ({
  page,
}) => {
  const sent = observeInputs(page);
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 15);
  await tapButton(page, 5);
  await tapButton(page, 5);
  await expect(page.locator("#board")).toHaveAttribute("data-tab", "shop");

  const proj = page.locator('#bench select[aria-label="Research project"]');
  await proj.focus();
  const before = await proj.inputValue();
  await tapButton(page, 0);
  await tapButton(page, 13);
  await expect.poll(() => proj.inputValue()).not.toBe(before);
  await expect(proj).toHaveClass(/pad-editing/);

  // Hold Options across drop-in transition -> map must remain closed on spawn.
  await tapButton(page, 9, 100);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect
    .poll(() => sent.some((m) => m.Join && m.Assist === false))
    .toBe(true);
  await page.waitForTimeout(120);
  expect(await page.evaluate(() => window.__mapDrawn)).toBe(false);

  // Explicit Options press in live raid toggles map on and back off.
  await tapButton(page, 9);
  await expect.poll(() => page.evaluate(() => window.__mapDrawn)).toBe(true);
  await tapButton(page, 9);
  await page.evaluate(() => {
    window.__mapDrawn = false;
  });
  await page.waitForTimeout(100);
  expect(await page.evaluate(() => window.__mapDrawn)).toBe(false);
});

async function dropInWithPad(page) {
  await installMockPad(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(() => window.__pad.connect());
  await tapButton(page, 13);
  await tapButton(page, 9);
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
}

test("live raid twin-stick controls, aim vector, elements, dash, and mouse click handoff", async ({
  page,
}) => {
  const sent = observeInputs(page);
  await dropInWithPad(page);

  await page.evaluate(() => {
    window.__pad.setAxes(0.85, 0, 1, 0);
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
  const aimRight = sent.filter((m) => m.Type === "move" && m.Fire).at(-1).Aim.X;
  await page.evaluate(() => window.__pad.setAxes(0, 0, -1, 0));
  await expect
    .poll(() => {
      const m = sent.filter((x) => x.Type === "move" && x.Fire).at(-1);
      return m ? aimRight - m.Aim.X : 0;
    })
    .toBeGreaterThan(40);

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
    .poll(() => !sent.filter((m) => m.Type === "move").at(-1)?.Element)
    .toBe(true);
  await page.mouse.down({ button: "left" });
  await expect(page.locator("body")).not.toHaveClass(/gamepad/);
  await page.mouse.up({ button: "left" });
});
