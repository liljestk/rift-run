// End-to-end offline P2P WebRTC pairing, offline startup fallback, and invalid code checks.
import { test, expect } from "@playwright/test";

test("two browsers pair over offline WebRTC P2P and deploy into one raid", async ({
  browser,
}) => {
  const hostCtx = await browser.newContext();
  const peerCtx = await browser.newContext();
  const host = await hostCtx.newPage();
  const peer = await peerCtx.newPage();

  await host.goto("/");
  await host.click("#p2p-open");
  await host.fill("#p2p-callsign", "HostOne");
  await host.click("#p2p-start-host");
  await expect(host.locator("#p2p-count")).toHaveText("1 / 10 PLAYERS", {
    timeout: 15000,
  });

  await host.click("#p2p-add-peer");
  const offerCode = host.locator("#p2p-offer-code");
  await expect(offerCode).toHaveValue(/^RIFT1:/, { timeout: 10000 });
  const offer = await offerCode.inputValue();

  await peer.goto("/");
  await peer.click("#p2p-open");
  await peer.fill("#p2p-callsign", "PeerTwo");
  await peer.click("#p2p-start-join");
  await peer.fill("#p2p-join-offer", offer);
  await peer.click("#p2p-join-submit");
  const answerCode = peer.locator("#p2p-join-answer-code");
  await expect(answerCode).toHaveValue(/^RIFT1:/, { timeout: 10000 });
  const answer = await answerCode.inputValue();

  await host.fill("#p2p-answer-input", answer);
  await host.click("#p2p-accept-answer");
  await expect(host.locator("#p2p-count")).toHaveText("2 / 10 PLAYERS", {
    timeout: 15000,
  });
  await expect(peer.locator("#p2p-dialog")).toBeHidden({ timeout: 15000 });

  await host.click("#p2p-host-done");
  await expect(host.locator("#p2p-banner")).toBeVisible();
  await expect(peer.locator("#p2p-banner")).toBeVisible();
  await expect(host.locator('#tabs button[value="shop"]')).toBeDisabled();

  await host.click("#drop");
  await peer.click("#drop");
  await expect(host.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(peer.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(host.locator("#clock")).toContainText("2/10 ONLINE");
  await expect(peer.locator("#clock")).toContainText("2/10 ONLINE");

  await hostCtx.close();
  await peerCtx.close();
});

test("offline startup opens P2P dialog cleanly and rejects corrupt invite codes", async ({
  page,
}) => {
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await page.route("**/catalog", (route) => route.abort());
  await page.goto("/");

  await expect(page.locator("#p2p-dialog")).toBeVisible({ timeout: 10000 });
  await page.click("#p2p-start-join");
  await page.fill("#p2p-join-offer", "NOT_A_VALID_CODE");
  await page.click("#p2p-join-submit");
  await expect(page.locator("#p2p-status")).toContainText(/invalid/i);
  expect(errors).toEqual([]);
});
