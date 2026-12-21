// Pictures of every web screen at the Mac window's size (1440 x 900), in dark and in light, for a side-by-side check
// with the Mac app's pictures. Runs only with SHOTS=<dir>. Each step is kept going when one screen is missing.
import type { Page } from "@playwright/test";
import { coordinator, screenWorker, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

const dir = process.env.SHOTS;
// SHOTS_ONLY=chat,inbox takes only those screens.
const only = process.env.SHOTS_ONLY?.split(",");
test.skip(!dir, "set SHOTS to a folder");
test.use({ viewport: { width: 1440, height: 900 } });

async function each(app: Page, mode: "dark" | "light", steps: [string, () => Promise<void>][]) {
  await app.emulateMedia({ colorScheme: mode });
  for (const [name, go] of steps) {
    if (only && !only.includes(name)) continue;
    try {
      await go();
      await app.waitForTimeout(900);
      await app.screenshot({ path: `${dir}/${mode}-${name}.png` });
    } catch (e) {
      console.log(`skipped ${name}: ${(e as Error).message.split("\n")[0]}`);
    }
  }
}

for (const mode of ["dark", "light"] as const) {
  test(`every screen, ${mode}`, async ({ app, broker }) => {
    test.setTimeout(300_000);
    const p = await broker.project("Billing web");
    const q = await broker.project("Docs site");
    await broker.project("Payments");
    await broker.coordinator(coordinator);
    await broker.machine("linux-02", worker);
    await broker.machine("mac-studio", screenWorker);
    await app.emulateMedia({ colorScheme: mode });
    await app.goto(`${broker.url}/p/${p}`);
    const box = app.getByRole("textbox", { name: "Message" });
    const say = async (m: string) => {
      await box.fill(m);
      await box.press("Enter");
      await app.waitForTimeout(1500);
    };
    await say("start: fix the double submit");
    await say("Here is the plan:\n\n- **Reproduce** the bug\n- Fix `pay.ts`\n- Open the PR");
    await say("which account for refunds?");
    await say("start: push the branch");
    await say("start: screen check");
    await expect(app.getByTestId("thread-chip").first()).toBeVisible();
    await app.waitForTimeout(4000);
    const url = broker.url;
    await each(app, mode, [
      ["chat", async () => {}],
      [
        "thread",
        async () => {
          await app.getByTestId("thread-chip").filter({ hasText: "double submit" }).first().click();
        },
      ],
      [
        "thread-details",
        async () => {
          await app.getByTestId("thread-more").click();
          await app.getByTestId("toggle-details").click();
        },
      ],
      [
        "screen",
        async () => {
          await app.goto(`${url}/p/${p}`);
          await app.getByTestId("thread-chip").filter({ hasText: "screen check" }).first().click();
          await app.getByTestId("pane").getByTestId("screen-open").click();
        },
      ],
      [
        "threads",
        async () => {
          await app.goto(`${url}/p/${p}/threads`);
        },
      ],
      [
        "files",
        async () => {
          await app.goto(`${url}/p/${p}/files`);
        },
      ],
      [
        "schedules",
        async () => {
          await app.goto(`${url}/p/${p}/schedules`);
        },
      ],
      ["new-schedule", () => app.getByTestId("new-schedule").click()],
      [
        "coordinator",
        async () => {
          await app.goto(`${url}/p/${p}/coordinator`);
        },
      ],
      [
        "empty-chat",
        async () => {
          await app.goto(`${url}/p/${q}`);
        },
      ],
      [
        "project-settings",
        async () => {
          await app.goto(`${url}/p/${p}`);
          await app.getByTestId("project-name-capsule").click();
          await expect(app.getByTestId("project-settings")).toBeVisible();
        },
      ],
      [
        "inbox",
        async () => {
          await app.goto(`${url}/inbox`);
        },
      ],
      ["approval", () => app.getByTestId("inbox-row").first().click()],
      [
        "agenda",
        async () => {
          await app.goto(`${url}/schedules`);
        },
      ],
      [
        "machines",
        async () => {
          await app.goto(`${url}/machines`);
        },
      ],
      ["machine", () => app.getByTestId("machine-card").first().click()],
      [
        "add-machine",
        async () => {
          await app.goto(`${url}/machines/new`);
        },
      ],
      [
        "connections",
        async () => {
          await app.goto(`${url}/machines/connections`);
        },
      ],
      ["add-connection", () => app.getByTestId("add-connection").click()],
      [
        "account-menu",
        async () => {
          await app.goto(`${url}/p/${p}`);
          await app.getByTestId("side-account").click();
        },
      ],
      [
        "search",
        async () => {
          await app.goto(`${url}/search`);
        },
      ],
      [
        "settings",
        async () => {
          await app.goto(`${url}/settings`);
        },
      ],
      [
        "settings-general",
        async () => {
          await app.goto(`${url}/settings/general`);
        },
      ],
      [
        "agents",
        async () => {
          await app.goto(`${url}/machines/agents`);
        },
      ],
      [
        "settings-usage",
        async () => {
          await app.goto(`${url}/settings/usage`);
        },
      ],
      [
        "settings-approvals",
        async () => {
          await app.goto(`${url}/settings/approvals`);
        },
      ],
      [
        "settings-backup",
        async () => {
          await app.goto(`${url}/settings/backup`);
        },
      ],
      [
        "settings-account",
        async () => {
          await app.goto(`${url}/settings/accounts`);
        },
      ],
      [
        "new-project",
        async () => {
          await app.goto(`${url}/p/${p}`);
          await app.getByTestId("new-project").click();
        },
      ],
    ]);
  });
}

test("signed out", async ({ page, broker }) => {
  for (const mode of ["dark", "light"] as const) {
    await page.emulateMedia({ colorScheme: mode });
    await page.goto(broker.url);
    await page.waitForTimeout(1500);
    await page.screenshot({ path: `${dir}/${mode}-signin.png` });
  }
});
