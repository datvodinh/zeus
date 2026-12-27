// Pictures of every web screen at the Mac window's size (1440 x 900), in dark and in light, for a side-by-side check
// with the design. Runs only with SHOTS=<dir>; SHOTS_ONLY=chat,inbox takes only those screens. Each step is kept
// going when one screen is missing.
import type { Page } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { coordinator, screenWorker, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

const works = JSON.stringify({
  rules: [screenWorker, worker].flatMap((s) => (JSON.parse(s) as { rules: unknown[] }).rules),
});

const dir = process.env.SHOTS;
const only = process.env.SHOTS_ONLY?.split(",");
test.skip(!dir, "set SHOTS to a folder");
test.use({ viewport: { width: 1440, height: 900 } });

type Steps = [string, () => Promise<unknown>][];

async function each(app: Page, mode: "dark" | "light", steps: Steps) {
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
    await broker.machine("linux-02", works);
    await broker.machine("mac-studio", works);
    await app.emulateMedia({ colorScheme: mode });
    await app.goto(`${broker.url}/p/${p}`);
    const box = app.getByRole("textbox", { name: "Message" });
    for (const m of [
      "start: fix the double submit",
      "Here is the plan:\n\n- **Reproduce** the bug\n- Fix `pay.ts`\n- Open the PR",
      "start: screen check",
      "start: push the branch",
    ]) {
      await box.fill(m);
      await box.press("Enter");
      await app.waitForTimeout(1500);
    }
    await expect(app.getByTestId("thread-chip").first()).toBeVisible();
    await app.waitForTimeout(4000);
    const to = (path: string) => () => app.goto(`${broker.url}${path}`);
    const chip = (words: string) => app.getByTestId("thread-chip").filter({ hasText: words }).first();
    await each(app, mode, [
      ["chat", async () => {}],
      ["thread", () => chip("double submit").click()],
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
          await to(`/p/${p}`)();
          await chip("screen check").click();
          await app.getByTestId("screen-open").click();
        },
      ],
      ["threads", to(`/p/${p}/threads`)],
      ["new-thread", to(`/p/${p}/threads/new`)],
      ["files", to(`/p/${p}/files`)],
      ["schedules", to(`/p/${p}/schedules`)],
      ["new-schedule", () => app.getByTestId("new-schedule").click()],
      ["runs-on", to(`/p/${p}/coordinator`)],
      ["empty-chat", to(`/p/${q}`)],
      [
        "project-settings",
        async () => {
          await to(`/p/${p}`)();
          await app.getByTestId("project-name-capsule").click();
          await expect(app.getByTestId("project-settings")).toBeVisible();
        },
      ],
      ["inbox", to("/inbox")],
      ["agenda", to("/schedules")],
      ["machines", to("/machines")],
      ["machine", () => app.getByTestId("machine-card").first().click()],
      ["add-machine", to("/machines/new")],
      ["agents", to("/machines/agents")],
      ["connections", to("/machines/connections")],
      ["add-connection", () => app.getByTestId("add-connection").click()],
      [
        "search",
        async () => {
          await to(`/p/${p}`)();
          await app.getByTestId("side-search").click();
          await app.getByTestId("search").getByRole("textbox").fill("s");
        },
      ],
      ...["accounts", "appearance", "notifications", "approvals", "network", "backup", "advanced"].map(
        (tab): Steps[number] => [`settings-${tab}`, to(`/settings/${tab}`)],
      ),
      [
        "new-project",
        async () => {
          await to(`/p/${p}`)();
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
