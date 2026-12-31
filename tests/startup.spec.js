import { test, expect } from "@playwright/test";

test("mobile lobby and world render when WebGL2 is unavailable", async ({
  browser,
}) => {
  const context = await browser.newContext({
    hasTouch: true,
    isMobile: true,
    viewport: { width: 366, height: 648 },
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.addInitScript(() => {
    const original = HTMLCanvasElement.prototype.getContext;
    HTMLCanvasElement.prototype.getContext = function (kind, ...args) {
      return kind === "webgl2" ? null : original.call(this, kind, ...args);
    };
  });
  await page.goto("/");
  await expect(page.locator("#view")).toHaveAttribute("data-renderer", "2d");
  await page.locator("#drop").tap();
  await expect(page.locator("#aim-pad")).toBeVisible();
  await expect
    .poll(() =>
      page.locator("#view").evaluate((canvas) => {
        const pixels = canvas
          .getContext("2d")
          .getImageData(0, 0, canvas.width, canvas.height).data;
        return pixels.some((channel, i) => i % 4 === 3 && channel > 0);
      }),
    )
    .toBe(true);
  expect(errors).toEqual([]);
  await context.close();
});

test("online navigation bypasses stale HTML and offline launch keeps cached assets", async ({
  page,
  context,
}) => {
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    const name = (await caches.keys()).find((key) =>
      key.startsWith("rift-run-"),
    );
    const cache = await caches.open(name);
    await cache.put("./", new Response("stale page"));
  });
  await page.reload();
  await expect(page.locator("#drop")).toBeEnabled();
  await page.evaluate(async () => {
    const name = (await caches.keys()).find((key) =>
      key.startsWith("rift-run-"),
    );
    const cache = await caches.open(name);
    await cache.put("./", await cache.match("./index.html"));
  });
  await context.setOffline(true);
  await page.goto("/?reload=1");
  await expect(page.locator("#p2p-dialog")).toBeVisible();
});
