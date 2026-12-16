// Isolate test profiles and the test HTTP port from the local game.
import { defineConfig } from "@playwright/test";
const addr = "127.0.0.1:18317";
const url = "http://" + addr;
export default defineConfig({
  workers: 1,
  use: {
    baseURL: url,
    launchOptions: { args: ["--enable-unsafe-swiftshader"] },
  },
  webServer: {
    command: "go run .",
    url,
    env: { RIFT_ADDR: addr, RIFT_DATA: "test-results" },
  },
});
