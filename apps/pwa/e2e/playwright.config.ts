import { existsSync, readdirSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { defineConfig } from "@playwright/test";

// Reuse a Chromium already on the machine when one is there (PW_CHROMIUM overrides).
function chromium(): string | undefined {
  if (process.env.PW_CHROMIUM) return process.env.PW_CHROMIUM;
  for (const base of ["/opt/pw-browsers", join(homedir(), ".cache", "ms-playwright")]) {
    if (!existsSync(base)) continue;
    for (const d of readdirSync(base)
      .filter((x) => x.startsWith("chromium-"))
      .toSorted()
      .toReversed()) {
      for (const sub of ["chrome-linux64/chrome", "chrome-linux/chrome"]) {
        const p = join(base, d, sub);
        if (existsSync(p)) return p;
      }
    }
  }
  return undefined;
}

// "1/2" runs the first half of the tests: GitHub runs the halves side by side.
const [part = 1, parts = 1] = (process.env.E2E_WEB_SHARD ?? "1/1").split("/").map(Number);

export default defineConfig({
  testDir: "tests",
  timeout: 120_000,
  expect: { timeout: 20_000 },
  fullyParallel: true,
  workers: process.env.CI ? 2 : 4,
  retries: 0,
  shard: { current: part, total: parts },
  reporter: [["list"]],
  globalSetup: "./setup.ts",
  use: {
    viewport: { width: 1360, height: 860 },
    // Settings > Appearance defaults to System: the tests and pictures run on a dark computer unless one says otherwise.
    colorScheme: "dark",
    launchOptions: { executablePath: chromium() },
    trace: "off",
  },
  projects: [
    { name: "mac", testIgnore: /phone\.spec/ },
    {
      name: "phone",
      testMatch: /phone\.spec/,
      use: { viewport: { width: 393, height: 852 }, isMobile: true, hasTouch: true, deviceScaleFactor: 3 },
    },
  ],
});
