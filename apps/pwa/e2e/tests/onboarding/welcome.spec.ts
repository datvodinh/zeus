import { expect, test, virtualPasskey } from "../../support/stack.ts";

test("with the setup link a passkey claims the broker, with no email code, and signs the owner in again", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker();
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);

  const welcome = page.getByTestId("welcome");
  await expect(welcome).toContainText("I run your agents on your own machines.");
  await expect(welcome.getByRole("button")).toHaveText(["Continue with a Passkey", "Use Email Instead"]);
  await expect(page.getByRole("textbox")).toHaveCount(0);

  await welcome.getByTestId("claim-passkey").click();
  await expect(page.getByTestId("recovery-codes").locator("li")).toHaveCount(8);
  expect(await pk.count()).toBe(1);
  await page.getByTestId("codes-saved").click();

  // The passkey is there already: next is the first machine.
  await expect(page.getByTestId("pair")).toBeVisible();
  await expect(page.getByTestId("add-passkey-step")).toHaveCount(0);

  // Signed out, the passkey signs the owner in again: no email on this account.
  await page.context().clearCookies();
  await page.goto(b.url);
  await page.getByTestId("signin").getByTestId("passkey-signin").click();
  await expect(page.getByTestId("pair")).toBeVisible();
});

test("with the setup link: GitHub leads, then the passkey, email and Apple", async ({ page, newBroker }) => {
  const b = await newBroker({ github: true, apple: true });
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  const welcome = page.getByTestId("welcome");
  await expect(welcome.locator(".btn:visible")).toHaveText([
    "Continue with GitHub",
    "Continue with a Passkey",
    "Use Email Instead",
    "Continue with Apple",
  ]);
  await expect(welcome.getByTestId("github")).toHaveAttribute(
    "href",
    `/v1/auth/github/start?setup=${b.setupToken}`,
  );
  await expect(welcome.getByTestId("apple")).toHaveAttribute(
    "href",
    `/v1/auth/apple/start?setup=${b.setupToken}`,
  );
  await welcome.getByTestId("use-email").click();
  await expect(page.getByTestId("email")).toBeFocused();
  await page.getByTestId("sheet-close").click();
  await expect(page.getByTestId("email-sheet")).toHaveCount(0);
  await expect(welcome).toBeVisible();
});

test("without the link: the broker has no owner yet, how to get the link, and nothing to sign in to", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ github: true });
  await page.goto(b.url);
  const none = page.getByTestId("no-owner");
  await expect(none.getByRole("heading")).toHaveText("No owner yet");
  await expect(none).toContainText("setup link");
  await expect(none.getByTestId("setup-link-command")).toContainText("mise run setup-link");
  await expect(page.getByRole("textbox")).toHaveCount(0);
  await expect(page.getByTestId("github")).toHaveCount(0);
  await expect(page.getByTestId("claim-passkey")).toHaveCount(0);
  await expect(page.getByTestId("use-email")).toHaveCount(0);
});

test("a broker with no mail offers no email, to claim it or to sign in", async ({ page, newBroker }) => {
  const b = await newBroker({ noMail: true, github: true });
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  const welcome = page.getByTestId("welcome");
  await expect(welcome.getByTestId("github")).toBeVisible();
  await expect(page.getByTestId("use-email")).toHaveCount(0);

  await welcome.getByTestId("claim-passkey").click();
  await page.getByTestId("codes-saved").click();
  await expect(page.getByTestId("pair")).toBeVisible();
  await page.context().clearCookies();
  await page.goto(b.url);
  await expect(page.getByTestId("passkey-signin")).toBeVisible();
  await expect(page.getByTestId("github")).toBeVisible();
  await expect(page.getByTestId("use-email")).toHaveCount(0);
});
