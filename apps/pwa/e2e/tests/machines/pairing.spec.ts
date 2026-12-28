import { hostname } from "node:os";
import { expect, test } from "../../support/stack.ts";

// The Add a Machine card follows the pairing the broker reports on its setup code (guided-onboarding P3).

test("the sheet shows each stage: the machine asks, you approve, it is ready, Done closes", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("pair-time")).toHaveText(
    "Paste this in its terminal. It works once, for 10 minutes.",
  );
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "stage-box");
  const host = hostname();
  await expect(app.getByTestId("add-machine-sheet")).toContainText(host);
  await expect(app.getByTestId("approve-machine")).toContainText("Does it show this code?");
  await expect(app.getByTestId("machine-fingerprint")).toHaveText(/^[0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$/);
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("approve-add").click();
  await expect(app.getByTestId("pair-online")).toContainText(`${host} is ready`);
  await app.getByTestId("pair-done").click();
  await expect(app.getByTestId("add-machine-sheet")).toHaveCount(0);
  await expect(app.getByTestId("machine-card").filter({ hasText: host })).toContainText("Nothing running");
});

test("a machine you refuse: the sheet says so, and New Command gives a new code", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "denied-box");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await app.getByTestId("reject").click();
  const failed = app.getByTestId("pair-failed");
  await expect(failed).toContainText("was not added");
  await expect(failed).toContainText("run a new command on it");
  await app.getByTestId("new-command").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  await expect(app.getByTestId("command")).not.toHaveText(cmd);
  await expect(app.getByTestId("pair-waiting")).toHaveText("Waiting for your machine");
  await expect(app.getByTestId("pair-expired")).toHaveCount(0);
});

test("a minute with nothing from the machine shows what to check, and the machine's arrival replaces it", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.clock.install();
  await app.goto(`${broker.url}/machines`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  await expect(app.getByTestId("pair-nocontact")).toHaveCount(0);
  await app.clock.fastForward("01:05");
  const hint = app.getByTestId("pair-nocontact");
  await expect(hint).toContainText("An error in the terminal says what went wrong.");
  await expect(hint).toContainText(`curl -I ${new URL(broker.url).origin}`);
  await expect(hint).toContainText("~/.local/state/daemon.log");
  await expect(app.getByTestId("pair-waiting")).toHaveText("Nothing has reached the server yet");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "late-box");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await expect(app.getByTestId("pair-nocontact")).toHaveCount(0);
});
