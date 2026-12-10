import { expect, test } from "../../support/stack.ts";

// W2, D6: a setup code is never replaced silently. When it runs out unused, the card shows a new command and says
// the one copied before has expired; a code a computer already used is never replaced.

test("a code that runs out is replaced with the old command marked expired, until you copy the new one", async ({
  app,
  broker,
}) => {
  await app.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await broker.project("Billing web");
  await app.clock.install();
  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const before = (await app.getByTestId("command").innerText()).trim();
  await expect(app.getByTestId("pair-expired")).toHaveCount(0);
  await app.clock.fastForward("10:05");
  await expect(app.getByTestId("pair-expired")).toHaveText(
    "The command you copied before has expired. Use this one.",
  );
  await expect(app.getByTestId("command")).toContainText("install.sh");
  await expect(app.getByTestId("command")).not.toHaveText(before);
  await expect(app.getByTestId("pair-time")).toContainText("for 10 more minutes");
  await app.getByTestId("copy-command").click();
  await expect(app.getByTestId("pair-expired")).toHaveCount(0);
});

test("a code a computer used is not replaced when its ten minutes run out", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.clock.install();
  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "slow-approver");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await app.clock.fastForward("11:00");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await expect(app.getByTestId("pair-expired")).toHaveCount(0);
});
