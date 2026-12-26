import { expect, test, virtualPasskey } from "../support/stack.ts";

test("GitHub claims the account; after a passkey is added, GitHub sign-in asks for it, and a recovery code works once", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker({ github: true });
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("github").click();
  await expect(page.getByTestId("add-passkey-step")).toBeVisible();
  await b.adopt(context);
  await b.project("Billing web");

  await page.goto(`${b.url}/settings/accounts`);
  await expect(page.getByTestId("settings-accounts")).toContainText("dana-gh");
  await page.getByTestId("add-passkey").click();
  const code = ((await page.getByTestId("recovery-codes").locator("li").first().textContent()) ?? "").trim();
  expect(code.length).toBeGreaterThan(5);
  expect(await pk.count()).toBe(1);
  await page.getByTestId("codes-saved").click();

  const signOut = async () => {
    await page.goto(`${b.url}/settings/accounts`);
    await page.getByTestId("sign-out").click();
    await expect(page.getByTestId("signin")).toBeVisible();
  };
  const recover = async () => {
    await page.getByTestId("github").click();
    await page.getByTestId("use-recovery-code").click();
    await page.getByTestId("recovery-code").fill(code);
    await page.getByTestId("recovery-go").click();
  };

  // Sign out, then GitHub again: the passkey is the second step.
  await signOut();
  await page.getByTestId("github").click();
  await page.getByTestId("passkey").getByTestId("passkey-go").click();
  await expect(page.getByTestId("project-name-capsule")).toContainText("Billing web");

  // Without the passkey: a recovery code, once.
  await signOut();
  await recover();
  await expect(page.getByTestId("project-name-capsule")).toContainText("Billing web");
  await signOut();
  await recover();
  await expect(page.getByTestId("recovery-sheet").getByRole("alert")).toBeVisible();
});

test("Sign in with Apple claims the account and shows as connected", async ({ page, context, newBroker }) => {
  const b = await newBroker({ apple: true });
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("apple").click();
  await expect(page.getByTestId("add-passkey-step")).toBeVisible();
  await b.adopt(context);
  await b.project("Billing web");
  await page.goto(`${b.url}/settings/accounts`);
  await expect(page.getByTestId("settings-accounts")).toContainText("dana@example.com");
  await expect(page.getByTestId("settings-accounts")).toContainText("Connected");
});

test("without the setup link nobody can claim the account with GitHub", async ({ page, newBroker }) => {
  const b = await newBroker({ github: true });
  await page.goto(b.url);
  await expect(page.getByTestId("no-owner")).toBeVisible();
  await expect(page.getByTestId("github")).toHaveCount(0);
  await page.goto(`${b.url}/v1/auth/github/start`);
  await expect(page.getByTestId("error")).toContainText("setup link");
});
