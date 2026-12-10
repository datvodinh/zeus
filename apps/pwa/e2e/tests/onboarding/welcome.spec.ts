import { expect, test, virtualPasskey } from "../../support/stack.ts";

test("with the setup link: Welcome says what this is, and Create a Passkey claims the broker with no email code", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);

  const welcome = page.getByTestId("welcome");
  await expect(welcome).toContainText("Agents that work on your own computers");
  await expect(welcome).toContainText("you're about to become its owner");
  const actions = welcome.getByRole("button");
  await expect(actions.first()).toHaveText("Create a Passkey");
  await expect(welcome.getByRole("button", { name: "Continue with Email" })).toBeVisible();
  await expect(page.getByRole("textbox")).toHaveCount(0);

  await welcome.getByRole("button", { name: "Create a Passkey" }).click();
  const codes = page.getByTestId("recovery-codes");
  await expect(codes.locator("li")).toHaveCount(8);
  expect(await pk.count()).toBe(1);
  await page.getByTestId("codes-continue").click();

  // The passkey step is done already: onboarding starts at Connect, step 3 of 5.
  await expect(page.getByTestId("connect")).toBeVisible();
  await expect(page.getByTestId("onb-step")).toHaveText("Step 3 of 5");
  await expect(page.getByTestId("add-passkey-step")).toHaveCount(0);

  // Signed out, the passkey signs the owner in again: no email on this account.
  await page.context().clearCookies();
  await page.goto(b.url);
  await expect(page.getByTestId("signin")).toBeVisible();
  await page.getByTestId("passkey-signin").click();
  await expect(page.getByTestId("connect")).toBeVisible();
});

test("with the setup link: Continue with Email, GitHub and Apple stay below the passkey", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ github: true, apple: true });
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  const welcome = page.getByTestId("welcome");
  await expect(welcome.getByRole("button").first()).toHaveText("Create a Passkey");
  await expect(welcome.getByTestId("github")).toHaveAttribute(
    "href",
    `/v1/auth/github/start?setup=${b.setupToken}`,
  );
  await expect(welcome.getByTestId("apple")).toHaveAttribute(
    "href",
    `/v1/auth/apple/start?setup=${b.setupToken}`,
  );
  await welcome.getByRole("button", { name: "Continue with Email" }).click();
  await expect(page.getByTestId("signin")).toBeVisible();
  await expect(page.getByTestId("email")).toBeVisible();
  await page.getByRole("button", { name: "Back" }).click();
  await expect(page.getByTestId("welcome")).toBeVisible();
});

test("without the link: the broker has no owner yet, how to get the link, and nothing to sign in to", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ github: true });
  await page.goto(b.url);
  const none = page.getByTestId("no-owner");
  await expect(none.getByRole("heading")).toHaveText("This Broker Has No Owner Yet");
  await expect(none).toContainText("setup link");
  await expect(none.getByTestId("setup-link-command")).toHaveText("mise run setup-link");
  await expect(page.getByRole("textbox")).toHaveCount(0);
  await expect(page.getByTestId("github")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Create a Passkey" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Continue with Email" })).toHaveCount(0);
});

test("a broker with no mail offers no email: Welcome leads with the passkey, Sign In has no email field", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noMail: true, github: true });
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  const welcome = page.getByTestId("welcome");
  await expect(welcome.getByRole("button", { name: "Create a Passkey" })).toBeVisible();
  await expect(welcome.getByTestId("github")).toBeVisible();
  await expect(page.getByRole("button", { name: "Continue with Email" })).toHaveCount(0);

  await welcome.getByRole("button", { name: "Create a Passkey" }).click();
  await page.getByTestId("codes-continue").click();
  await expect(page.getByTestId("connect")).toBeVisible();
  await page.context().clearCookies();
  await page.goto(b.url);
  await expect(page.getByTestId("passkey-signin")).toBeVisible();
  await expect(page.getByTestId("github")).toBeVisible();
  await expect(page.getByTestId("email")).toHaveCount(0);
  await expect(page.getByTestId("email-start")).toHaveCount(0);
});
