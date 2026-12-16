// Real input goes through the Go room, profile store and lobby.
import { test, expect } from "@playwright/test";
test("loot, extract, spend, and reconnect", async ({ page }, info) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP");
  for (const key of ["f", "e", "Shift", "d"]) {
    await page.keyboard.down(key);
  }
  await expect(page.locator("#tracker")).toContainText("Extract for");
  await page.screenshot({ path: info.outputPath("route.png") });
  await expect(page.locator("h1")).toHaveText("banked", { timeout: 9000 });
  await expect(page.locator("#debrief")).toBeVisible();
  await expect(page.locator("#debrief")).toContainText("Extraction Status");
  await expect(page.locator("#debrief")).toContainText("Amber Banked");
  for (const key of ["f", "e", "Shift", "d"]) {
    await page.keyboard.up(key);
  }
  await page.getByRole("button", { name: "Shop" }).click();
  await page.getByRole("button", { name: /Nova · Common/ }).click();
  await expect(page.locator("#market button").nth(1)).toContainText("Owned 1");
  await page.getByRole("button", { name: /Helmet/ }).click();
  await expect(page.locator("#plates button").first()).toContainText("Owned 1");
  let shards = false;
  page.on("websocket", (socket) =>
    socket.on("framereceived", ({ payload }) => {
      if (JSON.parse(String(payload)).Chunks?.length) {
        shards = true;
      }
    }),
  );
  await page.reload();
  await page.getByRole("button", { name: "Loadout" }).click();
  await expect(page.locator("#Gear input:enabled")).toHaveCount(4);
  await expect(page.locator("#Gear input").nth(3)).toBeEnabled();
  await page.locator("#Gear label").nth(3).click();
  await page.getByLabel("Helmet").selectOption("1");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("#shield")).toHaveText("Armor 12");
  await page.screenshot({ path: info.outputPath("armor.png") });
  await page.mouse.click(815, 361, { delay: 100 });
  await expect.poll(() => shards).toBe(true);
  await page.screenshot({ path: info.outputPath("collapse.png") });
});
test("vault run has a short clock", async ({ page }) => {
  await page.goto("/");
  await page.getByText("Vault Run", { exact: true }).click();
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("#clock")).toContainText("01:30");
});

test("find, fire, reload and swap a raid weapon", async ({ page }, info) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP");
  await page.keyboard.down("f");
  await page.keyboard.down("d");
  await expect(page.locator("#discovery")).toContainText("per mag");
  await page.keyboard.up("d");
  await page.keyboard.up("f");
  await page.mouse.move(930, 130);
  await page.mouse.down();
  await page.waitForTimeout(140);
  await page.mouse.up();
  await page.screenshot({ path: info.outputPath("reveal.png") });
  await page.keyboard.press("r");
  await expect(page.locator("#tracker")).toContainText("Reload");
  await expect(page.locator("#pack div")).toHaveCount(2);
  await page.keyboard.press("0");
  await expect(page.locator("#tracker")).toContainText("Pulse");
  await page.keyboard.press("1");
  await expect(page.locator("#tracker")).not.toContainText("Pulse");
});
