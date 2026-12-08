import { expect, test, virtualPasskey } from "../support/stack.ts";

test("GitHub claims the account; after a passkey is added, GitHub sign-in asks for it, and a recovery code works once", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker({ github: true });
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("github").click();
  await expect(page.getByTestId("connect")).toBeVisible();
  await b.adopt(context);
  await b.project("Billing web");

  await page.goto(`${b.url}/settings/accounts`);
  await expect(page.getByTestId("settings-accounts")).toContainText("dana-gh");
  await page.getByTestId("add-passkey").click();
  const codes = page.getByTestId("recovery-codes");
  await expect(codes).toBeVisible();
  const code = ((await codes.locator("span").first().textContent()) ?? "").trim();
  expect(code.length).toBeGreaterThan(5);
  expect(await pk.count()).toBe(1);

  // Sign out, then GitHub again: the passkey is the second step.
  await page.getByTestId("sign-out").click();
  // Claimed: straight to Sign In, no welcome.
  await expect(page.getByTestId("signin")).toBeVisible();
  await page.getByTestId("github").click();
  await expect(page.getByTestId("passkey")).toBeVisible();
  await page.getByTestId("passkey-go").click();
  await expect(page.getByTestId("project-title")).toHaveText("Billing web");

  // Without the passkey: a recovery code, once.
  await page.goto(`${b.url}/settings/accounts`);
  await page.getByTestId("sign-out").click();
  await page.getByTestId("github").click();
  await page.getByRole("button", { name: "Use Recovery Code" }).click();
  await page.getByRole("textbox", { name: "Recovery code" }).fill(code);
  await page.getByTestId("passkey-go").click();
  await expect(page.getByTestId("project-title")).toHaveText("Billing web");
  await page.goto(`${b.url}/settings/accounts`);
  await page.getByTestId("sign-out").click();
  await page.getByTestId("github").click();
  await page.getByRole("button", { name: "Use Recovery Code" }).click();
  await page.getByRole("textbox", { name: "Recovery code" }).fill(code);
  await page.getByTestId("passkey-go").click();
  await expect(page.getByTestId("passkey").locator(".err")).toBeVisible();
});

test("Sign in with Apple claims the account and shows as connected", async ({ page, context, newBroker }) => {
  const b = await newBroker({ apple: true });
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("apple").click();
  await expect(page.getByTestId("connect")).toBeVisible();
  await b.adopt(context);
  await b.project("Billing web");
  await page.goto(`${b.url}/settings/accounts`);
  await expect(page.getByTestId("settings-accounts")).toContainText("dana@example.com");
  await expect(page.getByTestId("settings-accounts")).toContainText("Connected");
});

test("without the setup link nobody can claim the account with GitHub", async ({ page, newBroker }) => {
  const b = await newBroker({ github: true });
  await page.goto(b.url);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("github").click();
  await expect(page.getByTestId("error")).toContainText("setup link");
});
