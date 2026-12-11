import { expect, test } from "../../support/stack.ts";

// A test worker's daemon is started by the stack, not by a service manager: its page says so and gives the command
// that installs the service. The same daemon under a manager (DAEMON_SERVICE) has no such item.
test("a worker's page shows what is left to finish, with the command to copy", async ({ app, broker }) => {
  await broker.project("Billing web");
  const loose = await broker.machine("linux-02");
  await broker.machine("linux-03", '{"rules":[]}', [], false, ["DAEMON_SERVICE=systemd"]);
  await app.goto(`${broker.url}/workers/${loose}`);
  const group = app.getByTestId("machine-setup");
  await expect(group).toContainText("Finish Setup");
  const service = group.getByTestId("setup-service");
  await expect(service).toContainText("It won't come back after a reboot");
  await expect(service).toContainText("Run this once on this computer to start it");
  await expect(group.getByTestId("setup-service-command")).toContainText(
    `curl -fsSL ${broker.url}/v1/install.sh | sh -s -- --service`,
  );
  await expect(app.getByText("Checked when the computer starts and every hour after.")).toBeVisible();

  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("machine-card").filter({ hasText: "linux-03" }).click();
  await expect(app.getByTestId("machine-detail")).toBeVisible();
  await expect(app.getByTestId("setup-service")).toHaveCount(0);
});
