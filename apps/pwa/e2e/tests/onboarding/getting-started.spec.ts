import type { Page } from "@playwright/test";
import { type Broker, expect, test } from "../../support/stack.ts";

// The coordinator's computer answers every message.
const host = JSON.stringify({
  rules: [{ match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] }],
});

/** Signs the owner in (with a passkey) and leaves onboarding from the Pair step with Skip. */
async function skipOnboarding(page: Page, b: Broker) {
  await b.signIn(page.context());
  await page.goto(b.url);
  await page.getByTestId("continue").click();
  await expect(page.getByTestId("pair")).toBeVisible();
  await page.getByTestId("skip").click();
}

test("Getting started lists the five items, ticks them as they happen, and stays gone once dismissed", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noGitHubApp: true });
  await skipOnboarding(page, b);

  // On the desk it is a card in the main column, under the welcome, never a section of the sidebar.
  const list = page.getByTestId("first-run").getByTestId("getting-started");
  await expect(list).toContainText("Getting Started · 2 of 5");
  await expect(page.getByTestId("sidebar").getByTestId("getting-started")).toHaveCount(0);
  for (const k of ["claim", "passkey"])
    await expect(list.getByTestId(`gs-${k}`)).toHaveAttribute("data-done", "true");
  for (const k of ["computer", "github", "project"])
    await expect(list.getByTestId(`gs-${k}`)).toHaveAttribute("data-done", "false");

  // The owner makes the App from the item; the command stays below it for whoever runs the broker.
  await list.getByTestId("gs-github").click();
  await expect(list.getByTestId("create-github-app")).toBeVisible();
  await expect(list.getByTestId("github-app-command")).toContainText("mise run configure --github-app");

  // A computer approved elsewhere ticks its item without a reload.
  await b.machine("linux-01", host);
  await expect(list).toContainText("3 of 5");
  await expect(list.getByTestId("gs-computer")).toHaveAttribute("data-done", "true");

  // Create a project opens New Project, which names what is missing.
  await list.getByTestId("gs-project").click();
  await expect(page.getByTestId("no-github-app")).toContainText("This broker has no GitHub App.");
  await expect(page.getByTestId("sheet-primary")).toBeDisabled();
  await page.getByTestId("new-project-close").click();

  await list.getByTestId("gs-dismiss").click();
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
  await page.reload();
  await expect(page.getByTestId("first-run")).toBeVisible();
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
});

test("with every item done the list shows ticked once, then goes", async ({ page, newBroker }) => {
  const b = await newBroker();
  await skipOnboarding(page, b);
  const welcome = page.getByTestId("first-run").getByTestId("getting-started");
  await expect(welcome).toContainText("3 of 5");
  await expect(welcome.getByTestId("gs-github")).toHaveAttribute("data-done", "true");

  await welcome.getByTestId("gs-computer").click();
  await expect(page.getByTestId("command")).toContainText("install.sh");
  await b.machine("linux-01", host);
  // Away from the welcome, the list is over Inbox while nothing waits there.
  await page.goto(`${b.url}/inbox`);
  const list = page.getByTestId("inbox-list").getByTestId("getting-started");
  await expect(list).toContainText("4 of 5");

  await list.getByTestId("gs-project").click();
  await page.getByTestId("project-name").fill("Billing web");
  await page.getByTestId("repo-search").click();
  await page.getByTestId("make-repository").click();
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("project-title")).toHaveText("Billing web");
  await page.getByTestId("side-inbox").click();
  await expect(list).toContainText("Getting Started · 5 of 5");
  await expect(list.getByTestId("gs-project")).toHaveAttribute("data-done", "true");

  await page.reload();
  await expect(page.getByTestId("inbox-list")).toBeVisible();
  await expect(page.getByTestId("getting-started")).toHaveCount(0);
});

test("on a phone it heads Projects", async ({ page, newBroker }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const b = await newBroker({ noGitHubApp: true });
  await skipOnboarding(page, b);
  const list = page.getByTestId("projects").getByTestId("getting-started");
  await expect(list).toContainText("2 of 5");
  await list.getByTestId("gs-computer").click();
  await expect(page).toHaveURL(/\/machines\/new$/);
  await expect(page.getByTestId("command")).toContainText("install.sh");
});
