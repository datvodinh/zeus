import { hostname } from "node:os";
import { expect, test } from "../support/stack.ts";

test("first run: claim with the setup link, email code, connect Claude, pair a computer, first project", async ({ page, newBroker }) => {
  const b = await newBroker();
  await page.goto(`${b.url}/#setup=${b.setupToken}`);

  // Welcome, then Sign In with an email code.
  await expect(page.getByTestId("welcome")).toBeVisible();
  await expect(page.getByTestId("welcome").getByTestId("mochi")).toBeVisible();
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByTestId("signin")).toBeVisible();
  await expect(page.getByTestId("github")).toHaveCount(0);
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  const code = await b.mailCode("dana@example.com");
  await page.getByTestId("code").fill(code);
  await page.getByTestId("email-finish").click();

  // Connect: the Claude subscription token, then on.
  await expect(page.getByTestId("connect")).toBeVisible();
  await page.getByTestId("add-claude").click();
  await page.getByTestId("token").fill("sk-ant-oat01-test-token-0000");
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("claude").getByTestId("connected")).toBeVisible();
  await page.getByTestId("continue").click();

  // Pair: one command with its code; the machine checks in and waits for approval.
  await expect(page.getByTestId("command")).toContainText("install.sh");
  const cmd = (await page.getByTestId("command").innerText()).trim();
  expect(cmd).toMatch(/^curl -fsSL http:\/\/localhost:\d+\/v1\/install\.sh \| sh -s -- [A-Z0-9-]+#[0-9a-z]+$/);
  await page.getByRole("tab", { name: "Windows" }).click();
  await expect(page.getByTestId("command")).toContainText("irm ");
  await b.pair(cmd, "linux-02");
  // The machine names itself (its hostname) unless the code was made with a name.
  const host = hostname();
  await expect(page.getByTestId("approve-machine")).toContainText(host);
  await expect(page.getByTestId("approve-machine")).not.toContainText("Script");
  await page.getByRole("tab", { name: "Dev" }).click();
  await page.getByTestId("approve-agents").click();
  await expect(page.getByTestId("approve-agents-page")).toBeVisible();
  await expect(page.getByTestId("approve-add")).toBeInViewport();
  await page.getByTestId("back").click();
  await expect(page.getByTestId("approve-machine")).toBeVisible();
  await page.getByTestId("approve-add").click();
  await expect(page.getByTestId("pair")).toContainText(host);
  await expect(page.getByTestId("toast")).toContainText(`${host} is ready`);
  await expect(page.getByTestId("command")).toHaveCount(0);
  await page.getByTestId("continue").click();

  // First project, then its empty chat.
  await page.getByTestId("project-name").fill("Billing web");
  await page.getByTestId("make-repository").click();
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("title")).toHaveText("Billing web");
  await expect(page.getByTestId("sidebar")).toContainText("Billing web");
  await expect(page.getByRole("textbox", { name: "Message" })).toBeVisible();

  // Reloading keeps you signed in and on the project.
  await page.reload();
  await expect(page.getByTestId("title")).toHaveText("Billing web");
});

test("a wrong code is refused and the setup link is required to claim", async ({ page, newBroker }) => {
  const b = await newBroker();
  await page.goto(b.url);
  await expect(page.getByTestId("welcome")).toBeVisible();
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await expect(page.getByTestId("error")).toContainText("setup link");

  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await b.mailCode("dana@example.com");
  await page.getByTestId("code").fill("000000");
  await page.getByTestId("email-finish").click();
  await expect(page.getByTestId("error")).toContainText("not right");
});
