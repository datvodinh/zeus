import { expect, test, virtualPasskey } from "../../support/stack.ts";

test("the owner link from the server adds a new passkey for the owner and signs in, once", async ({
  page,
  newBroker,
}) => {
  const b = await newBroker({ noMail: true });
  const pk = await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("claim-passkey").click();
  await page.getByTestId("codes-saved").click();
  await expect(page.getByTestId("pair")).toBeVisible();

  // The passkey is lost with this browser's session: the operator prints an owner link on the server.
  await page.context().clearCookies();
  const link = await b.ownerLink();
  expect(link).toMatch(new RegExp(`^${b.url}/#recover=\\S+$`));
  await page.goto(link);
  const screen = page.getByTestId("recover");
  await expect(screen.getByRole("heading")).toHaveText("Add a new passkey");
  await screen.getByTestId("recover-add").click();
  await expect(page.getByTestId("pair")).toBeVisible();
  // The broker holds both passkeys; the virtual authenticator keeps one per owner, so it replaced its own.
  const state = await page.evaluate(async () => (await fetch("/v1/auth/state")).json());
  expect(state.passkeys).toBe(2);
  expect(await pk.count()).toBe(1);

  // Used once: the same link is refused.
  await page.context().clearCookies();
  await page.goto("about:blank");
  await page.goto(link);
  await page.getByTestId("recover-add").click();
  await expect(page.getByTestId("error")).toContainText("owner link was used or has expired");
});
