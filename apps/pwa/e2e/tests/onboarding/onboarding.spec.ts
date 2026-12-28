import { hostname } from "node:os";
import { expect, test, virtualPasskey } from "../../support/stack.ts";

test("first run: claim with the setup link and an email code, no passkey here, add a machine, who works, first project", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  await page.goto(`${b.url}/#setup=${b.setupToken}`);

  // One page says hi; the email and its code stand in a sheet over it.
  const welcome = page.getByTestId("welcome");
  await expect(welcome.getByRole("heading")).toHaveText("Hi, I’m Mochi");
  await expect(welcome.getByTestId("glass")).toBeVisible();
  await expect(page.getByTestId("github")).toHaveCount(0);
  await page.getByTestId("use-email").click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await page.getByTestId("code").fill(await b.mailCode("dana@example.com"));
  await page.getByTestId("email-finish").click();

  // A passkey is asked for once; without one the recovery codes show once, and a reload does not ask again.
  await page.getByTestId("add-passkey-step").getByTestId("no-passkey").click();
  await expect(page.getByTestId("recovery-codes").locator("li")).toHaveCount(8);
  await page.getByTestId("codes-saved").click();
  await expect(page.getByTestId("pair").getByRole("heading")).toHaveText("Add your first machine");
  await page.reload();
  await expect(page.getByTestId("pair")).toBeVisible();
  await expect(page.getByTestId("add-passkey-step")).toHaveCount(0);

  // One command with its code; the machine checks in and shows its own.
  await page.getByTestId("add-first-machine").click();
  const command = page.getByTestId("command");
  await expect(command).toContainText("install.sh");
  const cmd = ((await command.textContent()) ?? "").trim();
  expect(cmd).toMatch(
    /^curl -fsSL http:\/\/localhost:\d+\/v1\/install\.sh \| sh -s -- [A-Z0-9-]+#[0-9a-z]+$/,
  );
  await page.getByRole("tab", { name: "Windows" }).click();
  await expect(command).toContainText("irm ");
  await b.adopt(page.context());
  await b.pair(cmd, "linux-02");
  // The machine names itself (its hostname) unless the code was made with a name.
  const host = hostname();
  const sheet = page.getByTestId("add-machine-sheet");
  await expect(sheet).toContainText(host);
  await expect(page.getByTestId("machine-fingerprint")).toHaveText(/^[0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$/);
  await page.getByTestId("approve-agents").click();
  await expect(page.getByTestId("approve-agents-page")).toBeVisible();
  await page.getByTestId("sheet-back").click();
  await expect(page.getByTestId("approve-machine")).toBeVisible();
  // No passkey on this device, so the press asks for none.
  await page.getByTestId("approve-add").click();
  await expect(page.getByTestId("pair-online")).toContainText(`${host} is ready`);
  await page.getByTestId("pair-done").click();

  // Who works: the agents found there; nothing to paste, nothing stored.
  const connect = page.getByTestId("connect");
  await expect(connect.getByRole("heading")).toHaveText("Who does the work?");
  await expect(connect.getByTestId("first-claude-code")).toContainText(`Found on ${host}`);
  const creds = await b.do<{ credentials: { credentials?: { kind: string }[] } }>({ credentialList: {} });
  expect((creds.credentials.credentials ?? []).map((c) => c.kind)).not.toContain("github_token");
  await page.getByTestId("continue").click();

  // The first project, in a new repository named after it, then its empty chat.
  await page.getByTestId("project-name").fill("Billing web");
  await expect(page.getByTestId("coordinator-row")).toContainText(host);
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("new-chat")).toContainText("Billing web");
  await expect(page.getByTestId("sidebar").getByTestId("project-row")).toContainText("Billing web");
  await expect(page.getByRole("textbox", { name: "Message" })).toBeVisible();

  // Reloading keeps you signed in and on the project.
  await page.reload();
  await expect(page.getByTestId("project-name-capsule")).toContainText("Billing web");
});

test("a wrong code is refused", async ({ page, newBroker }) => {
  const b = await newBroker();
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("use-email").click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await b.mailCode("dana@example.com");
  await page.getByTestId("code").fill("000000");
  await page.getByTestId("email-finish").click();
  await expect(page.getByTestId("email-error")).toContainText("not right");
});

test("an owner who claimed with an email code adds a passkey, then approves a machine in the same visit", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("use-email").click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await page.getByTestId("code").fill(await b.mailCode("dana@example.com"));
  await page.getByTestId("email-finish").click();

  const step = page.getByTestId("add-passkey-step");
  await expect(step).toContainText("Adding a machine or opening VS Code asks for it.");
  await step.getByTestId("add-passkey").click();
  await expect(page.getByTestId("recovery-codes").locator("li")).toHaveCount(8);
  expect(await pk.count()).toBe(1);
  await page.getByTestId("codes-saved").click();

  await page.getByTestId("add-first-machine").click();
  const command = page.getByTestId("command");
  await expect(command).toContainText("install.sh");
  await b.adopt(page.context());
  await b.pair(((await command.textContent()) ?? "").trim(), "linux-02");
  await page.getByTestId("approve-add").click();
  await expect(page.getByTestId("pair-online")).toBeVisible();
  await page.getByTestId("pair-done").click();
  await expect(page.getByTestId("connect")).toBeVisible();
});

test("Not Now on the first machine opens the app; New Project names the missing machine and GitHub App", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noGitHubApp: true });
  await b.signIn(page.context());
  await page.goto(b.url);
  await page.getByTestId("skip").click();

  // The app, not a New Project that cannot be started.
  const first = page.getByTestId("first-run");
  await expect(first).toContainText("Start your first project");
  await expect(first.getByTestId("getting-started")).toBeVisible();
  await page.reload();
  await expect(page.getByTestId("pair")).toHaveCount(0);
  await expect(first).toBeVisible();

  await page.getByTestId("new-project").click();
  await page.getByTestId("project-name").fill("Website");
  await expect(page.getByTestId("coordinator-missing")).toContainText("Add a Machine");
  await expect(page.getByTestId("sheet-primary")).toBeDisabled();
  await page.getByTestId("project-code").click();
  await expect(page.getByTestId("no-github-app")).toContainText("This server has no GitHub App");
  await expect(page.getByTestId("github-app-command")).toContainText("mise run configure --github-app");
  await page.getByTestId("sheet-back").click();

  // Its step is one press away.
  await page.getByTestId("coordinator-missing").click();
  await expect(page).toHaveURL(/\/machines\/new$/);
  await expect(page.getByTestId("command")).toContainText("install.sh");
});
