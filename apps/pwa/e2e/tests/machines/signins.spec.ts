import { expect, test } from "../../support/stack.ts";

// The stand-in Codex on a test worker is signed in; nothing was ever sent to the broker for it.
test("a worker's page and Usage say which agents are signed in on it", async ({ app, broker }) => {
  await broker.project("Billing web");
  const id = await broker.machine("linux-02");
  await app.goto(`${broker.url}/workers/${id}`);
  const row = app.getByTestId("machine-signins").getByTestId("signin-codex");
  await expect(row).toContainText("Codex");
  await expect(row).toContainText("Subscription");
  // Grok Build is installed there and nobody signed it in.
  await expect(app.getByTestId("signin-grok-build")).toContainText("Not signed in");

  await app.goto(`${broker.url}/settings/usage`);
  await expect(app.getByTestId("usage-signin-codex")).toContainText("linux-02");
  await expect(app.getByTestId("usage-signin-grok-build")).toHaveCount(0);
});
