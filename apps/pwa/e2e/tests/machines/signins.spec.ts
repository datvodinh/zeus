import { expect, test } from "../../support/stack.ts";

// The stand-in Codex on a test machine is signed in and its Grok Build is not; nothing was ever sent to the broker
// for either.
test("a machine's page says which agents are signed in on it, and allows one it was added without", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  const id = await broker.machine("linux-02", undefined, [], false, [], ["claude-code", "codex"]);
  await app.goto(`${broker.url}/machines/${id}/agents`);
  const codex = app.getByTestId("signin-codex");
  await expect(codex).toHaveText("CodexSigned in");
  await expect(app.getByTestId("signin-grok-build")).toHaveCount(0);
  await expect(app.getByTestId("allow-grok-build")).toContainText("Not allowed here");
  await app.getByTestId("allow-grok-build").click();
  const grok = app.getByTestId("signin-grok-build");
  await expect(grok).toContainText("Not signed in");
  await grok.click();
  await expect(app.getByTestId("sign-in-sheet")).toContainText("Run this on linux-02.");
  await app.getByTestId("sheet-close").click();

  await codex.click();
  await expect(app).toHaveURL(/\/machines\/agents\/codex$/);
  await expect(app.getByTestId("agent-machine").filter({ hasText: "linux-02" })).toContainText("Signed in");
});
