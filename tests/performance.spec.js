// Measure actual #view compositor submissions during a moving, drilling raid.
import { test, expect } from "@playwright/test";
test("sustained movement and drilling", async ({ page }, info) => {
  await page.addInitScript(() => {
    const c2d = CanvasRenderingContext2D.prototype;
    const draw = c2d.drawImage;
    window.framesMs = [];
    let now = 0;
    const tick = (t) => {
      now = t;
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
    c2d.drawImage = function (...args) {
      if (this.canvas?.id === "view" && now !== window.framesMs.at(-1)) {
        window.framesMs.push(now);
      }
      return draw.apply(this, args);
    };
  });
  await page.goto("/");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP");
  await page.mouse.move(840, 490);
  await page.mouse.down();
  await page.keyboard.down("d");
  await page.keyboard.down("Shift");
  await page.waitForTimeout(600);
  await page.evaluate(() => (window.framesMs.length = 0));
  await page.waitForTimeout(4000);
  const times = await page.evaluate(() => window.framesMs);
  const ms = times
    .slice(1)
    .map((v, i) => v - times[i])
    .sort((a, b) => a - b);
  const fps = (1000 * ms.length) / (times.at(-1) - times[0]);
  console.log({
    fps,
    p95ms: ms[Math.floor(0.95 * ms.length)],
    worstMs: ms.at(-1),
  });
  expect(times.length).toBeGreaterThan(60);
  await page.screenshot({ path: info.outputPath("action.png") });
});
