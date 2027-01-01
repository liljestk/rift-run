import { test, expect } from "@playwright/test";

test("Redline to research, build and deploy a vest", async ({ page }, info) => {
  test.setTimeout(52000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto("/");
  await page.getByRole("button", { name: "Workshop", exact: true }).click();
  await expect(page.getByLabel("Blueprint")).toHaveValue("a6");
  await page.screenshot({ path: info.outputPath("first-project.png") });
  await page.getByRole("button", { name: "Choose Redline" }).click();
  await expect(page.locator("#route-brief")).toContainText("Redline");
  await page.locator("#drop").click();
  await expect(page.locator("aside")).toContainText("HP");
  for (const key of ["f", "Shift", "d"]) {
    await page.keyboard.down(key);
  }
  await expect(page.locator("#discovery")).toContainText("SALVAGE CRATE");
  await expect(page.locator("#tracker")).toContainText("Handgun");
  await expect(page.locator("#tracker")).toContainText("Extract for +9", {
    timeout: 18000,
  });
  await page.keyboard.up("d");
  await page.keyboard.down("a");
  await page.keyboard.down("e");
  await expect(page.locator("h1")).toHaveText("banked", { timeout: 14000 });
  for (const key of ["e", "a", "Shift", "f"]) {
    await page.keyboard.up(key);
  }
  await expect(page.locator("#debrief")).toContainText("Cores Secured");
  await page.screenshot({ path: info.outputPath("debrief.png") });
  await page.getByRole("button", { name: "Workshop", exact: true }).click();
  await page.getByRole("button", { name: "Research · 1 Core" }).click();
  await expect(page.locator("#bench")).toContainText("✓ Researched");
  await page.getByRole("button", { name: "Build", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Equip in Real" }),
  ).toBeVisible();
  await page.screenshot({ path: info.outputPath("built.png") });
  await page.locator("#supplies summary").click();
  await page.getByRole("button", { name: /Helmet · 6/ }).click();
  await expect(page.locator("#plates button").first()).toContainText("Owned 1");
  await page.reload();
  await page.getByRole("button", { name: "Workshop", exact: true }).click();
  await page.getByRole("button", { name: "Equip in Real" }).click();
  await expect(
    page.getByRole("combobox", { name: "Vest", exact: true }),
  ).toHaveValue("6");
  await page.locator("#drop").click();
  await expect(page.locator("#shield")).toHaveText("Armor 14");
  expect(errors).toEqual([]);
});

test("touch pilots can inspect, pin and follow a locked hook", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 375, height: 720 },
    hasTouch: true,
    isMobile: true,
  });
  await page.goto("/");
  await page.getByText("Real", { exact: true }).tap();
  await page.locator("#rank").tap();
  await page.getByLabel("Research project").selectOption("25");
  await expect(page.locator("#bench")).toContainText("Requires Lv 13");
  await expect(
    page.getByRole("button", { name: "Research · 2 Cores" }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "Pin goal" }).tap();
  await expect(page.locator("#bench")).toContainText("Pinned · Grappling hook");
  await page.locator("#bench").scrollIntoViewIfNeeded();
  await page.screenshot({ path: info.outputPath("hook.png") });
  for (const viewport of [
    { width: 375, height: 720 },
    { width: 844, height: 390 },
  ]) {
    await page.setViewportSize(viewport);
    const excess = await page
      .locator("#board")
      .evaluate((el) => el.scrollWidth - el.clientWidth);
    expect(excess).toBeLessThan(3);
  }
  await page.getByRole("button", { name: "Choose Redline" }).tap();
  await expect(page.locator("#rank")).toContainText("Pinned · Grappling hook");
  await page.close();
});

test("a fresh Fast pilot can borrow a laser and Legendary armor without Real unlocks", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Loadout" }).click();
  await page
    .getByLabel("Weapon family")
    .selectOption({ label: "Glass Choir family" });
  await page.getByRole("radio", { name: /Vampire Duet Glass Choir/ }).check();
  await page.getByRole("combobox", { name: "Helmet" }).selectOption("5");
  await page.getByRole("button", { name: "Deploy", exact: true }).click();
  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#outfit")).toContainText("Handgun");
  await expect(page.locator("#outfit")).toContainText("0 armor");
  await page.getByText("Fast", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("#tracker")).toContainText(
    "Vampire Duet Glass Choir",
  );
  await expect(page.locator("#shield")).toHaveText("Armor 36");
});

test("lobby menus keep desktop command deck layout, readable typography, touch targets and heading levels", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled();
  const deck = await page.evaluate(() => {
    const board = document.querySelector("#board");
    const input = document.querySelector("#identity input");
    const button = document.querySelector("#identity button");
    return {
      boardW: board.getBoundingClientRect().width,
      inputH: input.getBoundingClientRect().height,
      buttonH: button.getBoundingClientRect().height,
      buttonFont: parseFloat(getComputedStyle(button).fontSize),
    };
  });
  expect(deck.boardW).toBeGreaterThanOrEqual(900);
  expect(deck.inputH).toBeGreaterThanOrEqual(44);
  expect(deck.buttonH).toBeGreaterThanOrEqual(44);
  expect(deck.buttonFont).toBeGreaterThanOrEqual(12);

  await page.getByText("Real", { exact: true }).click();
  await page.getByRole("button", { name: "Loadout", exact: true }).click();
  const gadget = await page.evaluate(() => {
    const label = document.querySelector("#gadget-slot label");
    const hint = document.querySelector("#gadget-slot .gadget-hint");
    return {
      bg: getComputedStyle(label).backgroundColor,
      tracking: getComputedStyle(hint).letterSpacing,
      font: parseFloat(getComputedStyle(hint).fontSize),
    };
  });
  expect(gadget.bg).toBe("rgb(15, 30, 46)");
  expect(gadget.tracking).toBe("normal");
  expect(gadget.font).toBeGreaterThanOrEqual(12);

  await page.getByRole("button", { name: "Skills", exact: true }).click();
  await expect(page.locator("#skills-panel h2")).toBeVisible();
  await expect(page.locator("#skills-panel h3").first()).toBeVisible();

  await page.getByRole("button", { name: "Journal", exact: true }).click();
  const journal = await page.evaluate(() => {
    const section = document.querySelector(".journal-section");
    const card = document.querySelector(".journal-card");
    return {
      sectionDisplay: getComputedStyle(section).display,
      cardDisplay: getComputedStyle(card).display,
    };
  });
  expect(journal.sectionDisplay).toBe("flex");
  expect(journal.cardDisplay).toBe("flex");
});
