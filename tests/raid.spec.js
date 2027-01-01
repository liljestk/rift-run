// Exercise client.ts, scene.ts and art.ts against a real Go room.
import { test, expect } from "@playwright/test";
test("two pilots share one world and disconnect cleanly", async ({
  page,
  browser,
}, testInfo) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.goto("/");
  const drop = page.getByRole("button", { name: /Drop in/ });
  await expect(drop).toBeEnabled();
  await expect(page.locator("#Mode b").first()).toHaveText("12m");
  await page.screenshot({ path: testInfo.outputPath("lobby.png") });
  await drop.click();
  await expect(page.locator("aside")).toContainText("HP 100");
  await expect(page.locator("#clock")).toContainText(/12:00|11:5\d/);
  const overlayState = await page.evaluate(() => {
    const view = document.getElementById("view")?.getBoundingClientRect();
    const overlay = document.getElementById("overlay");
    const box = overlay?.getBoundingClientRect();
    const pe = overlay ? getComputedStyle(overlay).pointerEvents : "";
    return {
      aligned:
        Boolean(view && box) &&
        Math.abs(view.left - box.left) < 1 &&
        Math.abs(view.top - box.top) < 1 &&
        Math.abs(view.width - box.width) < 1 &&
        Math.abs(view.height - box.height) < 1,
      pe,
    };
  });
  expect(overlayState).toEqual({ aligned: true, pe: "none" });
  const other = await browser.newPage();
  await other.goto("/");
  await other.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("#clock")).toContainText("2 ONLINE");
  await expect(other.locator("#sector")).toHaveText(
    await page.locator("#sector").innerText(),
  );
  await other.close();
  await expect(page.locator("#clock")).toContainText("1 ONLINE");
  await page.screenshot({ path: testInfo.outputPath("raid.png") });
  await page.mouse.move(656, 79);
  await page.mouse.down({ button: "right" });
  await expect(page.locator("aside")).toContainText("ROPE");
  await page.keyboard.down("w");
  await page.screenshot({ path: testInfo.outputPath("swing.png") });
  await page.mouse.up({ button: "right" });
  await page.keyboard.up("w");
  await expect(page.locator("aside")).not.toContainText("ROPE");
  await page.keyboard.down("Shift");
  await page.keyboard.down("d");
  await page.keyboard.down("m");
  await page.mouse.move(930, 350);
  await page.mouse.down();
  await expect(page.locator("#clock")).not.toContainText("12:00");
  await page.mouse.up();
  await page.keyboard.up("m");
  await page.keyboard.up("d");
  await page.keyboard.up("Shift");
  expect(errors).toEqual([]);
});

test("selected equipment and contract reach the server", async ({ page }) => {
  await page.goto("/");
  await page.getByText("Blackout", { exact: true }).click();
  await page.getByRole("button", { name: "Loadout" }).click();
  await page.getByText("Lance", { exact: true }).click();
  await page.getByText("Vanguard", { exact: true }).click();
  await expect(page.locator("#Gear input").nth(2)).toBeEnabled();
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP 135");
  await expect(page.locator("#tracker")).toContainText("0/3");
  await expect(page.locator("#tracker")).toContainText("Lance");
  await page.keyboard.press("v");
  await expect(page.locator("#sound")).toContainText("MUTED");
  await page.mouse.move(840, 360);
  await page.keyboard.press("q");
  await expect(page.locator("#tracker")).toContainText("dash 3s");
});

test("ipad touch UX and Vault Run multiplayer work together", async ({
  browser,
}, testInfo) => {
  const ipadCtx = await browser.newContext({
    viewport: { width: 1024, height: 768 },
    hasTouch: true,
  });
  const pcCtx = await browser.newContext();
  const ipad = await ipadCtx.newPage();
  const pc = await pcCtx.newPage();
  const errors = [];
  ipad.on("pageerror", (e) => errors.push(e.message));
  pc.on("pageerror", (e) => errors.push(e.message));
  await ipad.goto("/");
  await ipad.getByText("Vault Run", { exact: true }).tap();
  await ipad.getByRole("button", { name: /Drop in/ }).tap();
  await expect(ipad.locator("#pad-move")).toBeVisible();
  await expect(ipad.locator("#pad-actions")).toBeVisible();
  await pc.goto("/");
  await pc.getByText("Vault Run", { exact: true }).click();
  await pc.getByRole("button", { name: /Drop in/ }).click();
  await expect(ipad.locator("#clock")).toContainText("2 ONLINE");
  await expect(pc.locator("#clock")).toContainText("2 ONLINE");
  await expect(ipad.locator("#sector")).toHaveText(
    await pc.locator("#sector").innerText(),
  );
  await ipad.locator('.tbtn[data-key="KeyQ"]').tap();
  await expect(ipad.locator('.tbtn[data-key="KeyQ"]')).toHaveAccessibleName(
    "Dash",
  );
  await expect(ipad.locator("#tracker")).toContainText("Recover");
  await ipad.screenshot({ path: testInfo.outputPath("ipad.png") });
  await ipadCtx.close();
  await pcCtx.close();
  expect(errors).toEqual([]);
});

test("create and switch passwordless local profiles", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("New callsign").fill("Valkyrie");
  await page.getByRole("button", { name: "New profile" }).click();
  await expect(page.locator("#profile")).toContainText("VALKYRIE");
  await page.getByLabel("New callsign").fill("Drifter");
  await page.getByRole("button", { name: "New profile" }).click();
  await expect(page.locator("#profile")).toContainText("DRIFTER");
  await page.getByRole("button", { name: /Valkyrie/ }).click();
  await expect(page.locator("#profile")).toContainText("VALKYRIE");
});
