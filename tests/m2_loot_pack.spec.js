// E2E verification for Milestone 2: Paper-Doll rig, Armory Stash, Belt HUD, Loot Drawer, and Fast/Vault isolation.
import { test, expect } from "@playwright/test";

const STASH_TABS = [
  "All",
  "Weapons",
  "Armor",
  "Tools",
  "Consumables",
  "Materials",
  "Schematics",
  "Relics",
];

function trackErrors(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(`pageerror: ${err.message}`));
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      errors.push(`console: ${msg.text()}`);
    }
  });
  return errors;
}

async function observeRaid(page) {
  const state = { enter: null, latest: null, seq: 0, srv: null };
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    state.srv = srv;
    ws.onMessage((raw) => srv.send(raw));
    srv.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (msg.Type === "enter") {
        state.enter = msg;
      }
      if (msg.Type === "enter" || msg.Type === "raid") {
        state.latest = msg;
        state.seq = msg.Seq ?? state.seq + 1;
      }
      ws.send(raw);
    });
  });
  return state;
}

async function assertPaperDollAndLegacy(page) {
  const rig = page.locator("#paperdoll-rig");
  await expect(rig).toBeVisible();
  await expect(rig).toContainText("Pack Mk I");
  await expect(rig).toContainText("10 slots");
  await expect(rig).toContainText("CUTTER");
  await expect(rig).toContainText("Mk I");
  await expect(rig).toContainText("Secure Case Mk I");
  await expect(rig).toContainText("1 slot");
  await expect(rig).toContainText("HP / ARMOR");
  await expect(rig).toContainText("CAVE LIGHT");
  for (const key of [5, 6, 7]) {
    await expect(
      rig.locator(`select[aria-label="Belt slot ${key}"]`),
    ).toBeVisible();
  }
  for (const id of [
    "#Gear",
    "#slots",
    "#Suit",
    "#loadout-kits",
    "#utility",
    "#gadget-slot",
  ]) {
    await expect(page.locator(id)).toBeAttached();
  }
}

async function assertStashFilters(page) {
  const stash = page.locator("#stash-browser");
  await expect(stash).toBeVisible();
  await expect(stash).toContainText("/ 40");
  for (const label of STASH_TABS) {
    const chip = stash.getByRole("button", { name: label, exact: true });
    await expect(chip).toBeVisible();
  }
  for (const label of ["Materials", "Relics", "All"]) {
    const chip = stash.getByRole("button", { name: label, exact: true });
    await chip.click();
    await expect(chip).toHaveAttribute("aria-pressed", "true");
  }
}

test("Paper-Doll rig, filterable Armory Stash, and Fast mode isolation", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await page.locator('#tabs button[value="gear"]').click();
  await assertPaperDollAndLegacy(page);
  await assertStashFilters(page);

  await page.locator('#tabs button[value="raid"]').click();
  await page.getByText("Fast", { exact: true }).click();
  await page.locator('#tabs button[value="gear"]').click();
  await expect(page.locator("#paperdoll-rig")).toBeHidden();
  await expect(page.locator("#stash-browser")).toBeHidden();
  await expect(page.locator("#recovery-tray")).toBeHidden();

  const family = page.locator("#families select");
  await expect(family).toBeVisible();
  const options = await family.locator("option").count();
  expect(options).toBeGreaterThan(1);
  const nextVal = await family.locator("option").nth(1).getAttribute("value");
  await family.selectOption(nextVal);
  await expect(family).toHaveValue(nextVal);
  expect(errors).toEqual([]);
});

test("Outer Ridge live raid shows Belt HUD, containers, Pack drawer, and rejects invalid stow", async ({
  page,
}) => {
  const errors = trackErrors(page);
  const state = await observeRaid(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });

  await expect
    .poll(() => state.latest?.Pack, { timeout: 10000 })
    .toMatchObject({ Capacity: 10, SecureCap: 1, CutterTier: 1 });
  if (state.latest?.Containers !== undefined) {
    expect(Array.isArray(state.latest.Containers)).toBe(true);
  }

  const belt = page.locator("#belt-hud");
  await expect(belt).toBeVisible();
  for (const key of ["5", "6", "7"]) {
    await expect(belt.locator("kbd", { hasText: key })).toBeVisible();
  }
  await expect(belt.locator(".belt-pack")).toContainText("Pack");

  await page.keyboard.press("i");
  const drawer = page.locator("#loot-drawer");
  await expect(drawer).toBeVisible();
  await expect(drawer.locator(".ld-pack")).toContainText("/ 10");
  await expect(drawer.locator(".ld-secure")).toContainText("SAFE ON DEATH");

  const seqBefore = state.seq;
  state.srv?.send(
    JSON.stringify({ V: 2, Type: "loot", LootAction: "stow", PackSlot: 0 }),
  );
  state.srv?.send(
    JSON.stringify({
      V: 2,
      Type: "loot",
      LootAction: "take",
      LootContainer: 999999,
      LootSlot: 0,
    }),
  );
  await expect.poll(() => state.seq > seqBefore + 2).toBe(true);
  expect(state.latest?.Pack?.Secure ?? []).toHaveLength(0);
  expect(state.latest?.Pack?.StowTicks ?? 0).toBe(0);

  await page.keyboard.press("Escape");
  await expect(drawer).toBeHidden();
  expect(errors).toEqual([]);
});

test("Fast Frontier and Vault Run keep Belt HUD and Loot Drawer hidden", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Fast", { exact: true }).click();
  await page.getByText("Frontier", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await expect(page.locator("#belt-hud")).toBeHidden();
  await page.keyboard.press("i");
  await expect(page.locator("#loot-drawer")).toBeHidden();

  await page.goto("/");
  await page.getByText("Fast", { exact: true }).click();
  await page.getByText("Vault Run", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await expect(page.locator("#belt-hud")).toBeHidden();
  await page.keyboard.press("i");
  await expect(page.locator("#loot-drawer")).toBeHidden();
  expect(errors).toEqual([]);
});
