import type { Page } from "@playwright/test";
import { type Broker, expect, test } from "../../support/stack.ts";

// The coordinator's machine answers every message.
const host = JSON.stringify({
  rules: [{ match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] }],
});

/** Signs the owner in (with a passkey) and leaves the first run at its first machine. */
async function skipFirstRun(page: Page, b: Broker) {
  await b.signIn(page.context());
  await page.goto(b.url);
  await page.getByTestId("skip").click();
}

test("Getting started lists the five items, ticks them as they happen, and stays gone once dismissed", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noGitHubApp: true });
  await skipFirstRun(page, b);

  const list = page.getByTestId("first-run").getByTestId("getting-started");
  const done = (item: string, is: boolean) =>
    expect(list.getByTestId(`gs-${item}`)).toHaveAttribute("data-done", String(is));
  for (const k of ["claim", "passkey"]) await done(k, true);
  for (const k of ["computer", "github", "project"]) await done(k, false);

  // The owner makes the App from the item; the command stays below it for whoever runs the broker.
  await list.getByTestId("gs-github").click();
  const app = page.getByTestId("github-app-sheet");
  await expect(app.getByTestId("create-github-app")).toBeVisible();
  await expect(app.getByTestId("github-app-command")).toContainText("mise run configure --github-app");
  await app.getByTestId("sheet-close").click();

  // A machine approved elsewhere ticks its item without a reload.
  await b.machine("linux-01", host);
  await done("computer", true);

  // Start a project opens New Project, whose Code page names what is missing.
  await list.getByTestId("gs-project").click();
  await expect(page.getByTestId("sheet-primary")).toBeDisabled();
  await page.getByTestId("project-code").click();
  await expect(page.getByTestId("no-github-app")).toContainText("This broker has no GitHub App");
  await page.getByTestId("sheet-back").click();
  await page.getByTestId("sheet-close").click();

  await list.getByTestId("gs-dismiss").click();
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
  await page.reload();
  await expect(page.getByTestId("first-run")).toBeVisible();
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
});

test("the first machine and the first project start from it, and with a project it is gone", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  await skipFirstRun(page, b);
  const list = page.getByTestId("first-run").getByTestId("getting-started");
  await expect(list.getByTestId("gs-github")).toHaveAttribute("data-done", "true");

  await list.getByTestId("gs-computer").click();
  await expect(page.getByTestId("command")).toContainText("install.sh");
  await b.machine("linux-01", host);
  await page.goto(b.url);
  await expect(list.getByTestId("gs-computer")).toHaveAttribute("data-done", "true");

  await list.getByTestId("gs-project").click();
  await page.getByTestId("project-name").fill("Billing web");
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("project-name-capsule")).toContainText("Billing web");
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
});

test("on a phone it heads Projects", async ({ page, newBroker }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const b = await newBroker({ noGitHubApp: true });
  await skipFirstRun(page, b);
  const list = page.getByTestId("projects").getByTestId("getting-started");
  await expect(list.locator('[data-done="true"]')).toHaveCount(2);
  await list.getByTestId("gs-computer").click();
  await expect(page).toHaveURL(/\/machines\/new$/);
  await expect(page.getByTestId("command")).toContainText("install.sh");
});
