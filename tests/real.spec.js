import { test, expect } from "@playwright/test";

test("Real offers one free weapon and remembers the Fast selection", async ({
  page,
}, info) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Loadout" }).click();
  await page.getByText("Lance", { exact: true }).click();
  await page.getByRole("button", { name: "Deploy" }).click();
  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#route-brief")).toContainText("Salvage");
  await expect(page.locator("#outfit")).toContainText("Handgun");
  await expect(page.locator("#profile")).toContainText("REAL LV 1 · 0 XP");
  await expect(page.locator("#stakes")).toHaveText("FREE STARTER KIT");
  await page.screenshot({ path: info.outputPath("real-brief.png") });
  await page.getByRole("button", { name: "Loadout" }).click();
  await expect(page.locator("#Gear input:enabled")).toHaveCount(1);
  await expect(page.locator("#Gear")).not.toContainText("Lance");
  await page.getByRole("button", { name: "Deploy" }).click();
  await page.getByText("Fast", { exact: true }).click();
  await expect(page.locator("#route-brief")).toBeHidden();
  await expect(page.locator("#outfit")).toContainText("Lance");
  await page.getByText("Real", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("#tracker")).toContainText("Handgun");
  await expect(page.locator("#pack")).toContainText("Handgun");
  await page.keyboard.down("Shift");
  await page.keyboard.down("d");
  await expect(page.locator("#route")).toContainText("Reach bunker");
  await page.keyboard.up("d");
  await page.keyboard.up("Shift");
  await page.screenshot({ path: info.outputPath("bunker.png") });
});

test("Real touch switches between digging and firing", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  const moves = [];
  page.on("websocket", (socket) =>
    socket.on("framesent", ({ payload }) => {
      const input = JSON.parse(String(payload));
      if (input.Type === "move") {
        moves.push(input);
      }
    }),
  );
  await page.goto("/");
  await page.getByText("Real", { exact: true }).tap();
  await expect(page.locator("#route-brief")).toContainText("Walk over");
  await page.locator("#drop").tap();
  await expect(page.locator("#kit")).toContainText("Handgun");
  const dig = page.getByRole("button", { name: "Dig" });
  await dig.tap();
  await expect(dig).toHaveAttribute("aria-pressed", "true");
  await page.screenshot({ path: info.outputPath("touch-dig.png") });
  await page.touchscreen.tap(420, 250);
  await expect
    .poll(() => moves.some((m) => m.Dig && !m.Fire && !m.Dash))
    .toBe(true);
  await dig.tap();
  await page.touchscreen.tap(420, 180);
  await expect
    .poll(() => moves.some((m) => m.Fire && !m.Dig && !m.Dash))
    .toBe(true);
  await page.close();
});
