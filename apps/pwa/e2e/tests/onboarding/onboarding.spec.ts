import { hostname } from "node:os";
import { expect, test, virtualPasskey } from "../../support/stack.ts";

test("first run: claim with the setup link, email code, no passkey on this device, where agents sign in, pair a computer, first project", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  await page.goto(`${b.url}/#setup=${b.setupToken}`);

  // Welcome, then Sign In with an email code.
  await expect(page.getByTestId("welcome")).toBeVisible();
  await expect(page.getByTestId("welcome").getByTestId("mochi")).toBeVisible();
  await page.getByRole("button", { name: "Continue with Email" }).click();
  await expect(page.getByTestId("signin")).toBeVisible();
  await expect(page.getByTestId("github")).toHaveCount(0);
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  const code = await b.mailCode("dana@example.com");
  await page.getByTestId("code").fill(code);
  await page.getByTestId("email-finish").click();

  // Add a Passkey is owed; Not on This Device shows the recovery codes once, and a reload does not ask again.
  const step = page.getByTestId("add-passkey-step");
  await expect(step.getByRole("heading")).toHaveText("Add a Passkey");
  await expect(page.getByTestId("onb-step")).toHaveText("Step 2 of 5");
  await step.getByRole("button", { name: "Not on This Device" }).click();
  await expect(page.getByTestId("recovery-codes").locator("li")).toHaveCount(8);
  await page.getByTestId("codes-continue").click();
  await expect(page.getByTestId("onb-step")).toHaveText("Step 3 of 5");
  await page.reload();
  await expect(page.getByTestId("connect")).toBeVisible();
  await expect(page.getByTestId("add-passkey-step")).toHaveCount(0);

  // Connect: nothing to paste. The page says agents sign in on their workers, then on.
  const connect = page.getByTestId("connect");
  await expect(connect.getByRole("heading")).toHaveText("Agents sign in on your workers");
  await expect(connect.getByTestId("connect-how")).toContainText("sign each agent in on that computer");
  await expect(connect.getByTestId("connect-how")).toContainText("codex login");
  await expect(connect.getByTestId("connect-how")).toContainText("under Signed in");
  await expect(page.getByTestId("add-claude")).toHaveCount(0);
  await expect(page.getByTestId("add-key")).toHaveCount(0);
  // GitHub is the broker's App: its state, nothing to connect and nothing stored.
  await expect(connect.getByTestId("github-row")).toContainText("GitHub App");
  await expect(connect.getByTestId("connected")).toContainText(/Connected · \d+ repositor/);
  await expect(connect.getByTestId("connect-github")).toHaveCount(0);
  await page.getByTestId("continue").click();
  await b.adopt(page.context());
  const creds = await b.do<{ credentials: { credentials?: { kind: string }[] } }>({ credentialList: {} });
  expect((creds.credentials.credentials ?? []).map((c) => c.kind)).not.toContain("github_token");

  // Pair: one command with its code; the machine checks in and waits for approval.
  await expect(page.getByTestId("command")).toContainText("install.sh");
  const cmd = (await page.getByTestId("command").innerText()).trim();
  expect(cmd).toMatch(
    /^curl -fsSL http:\/\/localhost:\d+\/v1\/install\.sh \| sh -s -- [A-Z0-9-]+#[0-9a-z]+$/,
  );
  await expect(page.getByTestId("onb-step")).toHaveText("Step 4 of 5");
  await page.getByRole("tab", { name: "Windows" }).click();
  await expect(page.getByTestId("command")).toContainText("irm ");
  await b.pair(cmd, "linux-02");
  // The machine names itself (its hostname) unless the code was made with a name.
  const host = hostname();
  await expect(page.getByTestId("approve-machine")).toContainText(host);
  await expect(page.getByTestId("approve-machine")).not.toContainText("Script");
  await expect(page.getByTestId("machine-fingerprint")).toHaveText(
    /^Fingerprint [0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$/,
  );
  // No passkey on this device, so step-up passes and the button asks for none.
  await expect(page.getByTestId("approve-add")).toHaveText("Approve and Add");
  await page.getByTestId("approve-agents").click();
  await expect(page.getByTestId("approve-agents-page")).toBeVisible();
  await expect(page.getByTestId("approve-add")).toBeInViewport();
  await page.getByTestId("back").click();
  await expect(page.getByTestId("approve-machine")).toBeVisible();
  await page.getByTestId("approve-add").click();
  await expect(page.getByTestId("pair")).toContainText(host);
  await expect(page.getByTestId("pair-online")).toContainText(
    /Fingerprint[0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}/,
  );
  await expect(page.getByTestId("toast")).toContainText(`${host} is ready`);
  await expect(page.getByTestId("command")).toHaveCount(0);
  await page.getByTestId("continue").click();

  // First project, then its empty chat.
  await page.getByTestId("project-name").fill("Billing web");
  await page.getByTestId("repo-search").click();
  await page.getByTestId("make-repository").click();
  await page.getByTestId("sheet-primary").click();
  await expect(page.getByTestId("project-title")).toHaveText("Billing web");
  await expect(page.getByTestId("sidebar")).toContainText("Billing web");
  await expect(page.getByRole("textbox", { name: "Message" })).toBeVisible();

  // Reloading keeps you signed in and on the project.
  await page.reload();
  await expect(page.getByTestId("project-title")).toHaveText("Billing web");
});

test("a wrong code is refused", async ({ page, newBroker }) => {
  const b = await newBroker();
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByRole("button", { name: "Continue with Email" }).click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await b.mailCode("dana@example.com");
  await page.getByTestId("code").fill("000000");
  await page.getByTestId("email-finish").click();
  await expect(page.getByTestId("error")).toContainText("not right");
});

test("an owner who claimed with an email code adds a passkey as onboarding's first step", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByRole("button", { name: "Continue with Email" }).click();
  await page.getByTestId("email").fill("dana@example.com");
  await page.getByTestId("email-start").click();
  await page.getByTestId("code").fill(await b.mailCode("dana@example.com"));
  await page.getByTestId("email-finish").click();

  const step = page.getByTestId("add-passkey-step");
  await expect(step).toContainText("Approving a computer");
  await step.getByRole("button", { name: "Add Passkey" }).click();
  await expect(page.getByTestId("recovery-codes").locator("li")).toHaveCount(8);
  expect(await pk.count()).toBe(1);
  await page.getByTestId("codes-continue").click();
  await expect(page.getByTestId("connect")).toBeVisible();
  await expect(page.getByTestId("onb-step")).toHaveText("Step 3 of 5");
  await page.reload();
  await expect(page.getByTestId("connect")).toBeVisible();
});

test("Skip on Pair finishes onboarding into Getting started; New Project names the missing computer and GitHub App", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noGitHubApp: true });
  await b.signIn(page.context());
  await page.goto(b.url);
  // Without an App, onboarding's GitHub row says so and gives the command; there is still nothing to connect.
  await expect(page.getByTestId("github-row")).toContainText("This broker has no GitHub App.");
  await expect(page.getByTestId("github-app-command")).toContainText("mise run configure --github-app");
  await expect(page.getByTestId("connect-github")).toHaveCount(0);
  await page.getByTestId("continue").click();
  await expect(page.getByTestId("onb-step")).toHaveText("Step 4 of 5");
  await page.getByTestId("skip").click();

  // The app, not a New Project that cannot be created.
  const list = page.getByTestId("first-run").getByTestId("getting-started");
  await expect(list).toContainText("Getting Started · 2 of 5");
  await expect(page.getByTestId("first-run")).toBeVisible();
  await page.reload();
  await expect(page.getByTestId("pair")).toHaveCount(0);
  await expect(list).toBeVisible();

  await page.getByTestId("new-project").click();
  await page.getByTestId("project-name").fill("Website");
  await expect(page.getByTestId("coordinator-missing")).toContainText(
    "No computer yet. A project’s coordinator runs on one of yours.",
  );
  await expect(page.getByTestId("no-github-app")).toContainText("This broker has no GitHub App.");
  await expect(page.getByTestId("github-app-command")).toContainText("mise run configure --github-app");
  await expect(page.getByTestId("sheet-primary")).toBeDisabled();

  // Its step is one press away.
  await page.getByTestId("coordinator-add").click();
  await expect(page).toHaveURL(/\/machines\/new$/);
  await expect(page.getByTestId("command")).toContainText("install.sh");
});
