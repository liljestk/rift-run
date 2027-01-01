// Real input goes through the Go room, profile store and lobby.
import { test, expect } from "@playwright/test";
test("loot, rank up, pin a goal and reconnect", async ({ page }, info) => {
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP");
  for (const key of ["f", "e", "Shift", "d"]) {
    await page.keyboard.down(key);
  }
  await expect(page.locator("#tracker")).toContainText("Extract for");
  await page.screenshot({ path: info.outputPath("route.png") });
  await expect(page.locator("h1")).toHaveText("banked", { timeout: 18000 });
  await expect(page.locator("#debrief")).toBeVisible();
  await expect(page.locator("#debrief")).toContainText("Extraction Status");
  await expect(page.locator("#debrief")).toContainText("Amber Banked");
  for (const key of ["f", "e", "Shift", "d"]) {
    await page.keyboard.up(key);
  }
  await expect(page.locator("#debrief")).toContainText("Level up");
  await expect(page.locator("#debrief")).toContainText("1 scrap");
  await expect(page.locator("#debrief")).toContainText("XP sources");
  await page.locator("#debrief button").click();
  await expect(page.locator("#bench")).toBeVisible();
  await page.getByLabel("Research project").selectOption("20");
  await page.getByLabel("Blueprint").selectOption("a6");
  await page.getByRole("button", { name: "Workshop", exact: true }).click();
  await expect(
    page.getByRole("button", { name: /Research · 1 Core/ }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "Pin goal" }).click();
  await expect(page.getByRole("button", { name: "Unpin" })).toBeVisible();
  await page.reload();
  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#rank")).toContainText("Pinned · Common Vest");
  await page.getByRole("button", { name: "Loadout" }).click();
  await expect(page.locator("#Gear input:enabled")).toHaveCount(1);
  await expect(page.locator("#Gear")).toContainText("Handgun");
  await expect(page.locator("#Gear")).not.toContainText("Pocket Riot");
});

test("Fast offers free temporary gear and terrain effects", async ({
  page,
}, info) => {
  let shards = false;
  page.on("websocket", (socket) =>
    socket.on("framereceived", ({ payload }) => {
      if (JSON.parse(String(payload)).Chunks?.length) {
        shards = true;
      }
    }),
  );
  await page.goto("/");
  await page.getByRole("button", { name: "Loadout" }).click();
  await page.getByRole("radio", { name: /Nova/ }).check();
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
