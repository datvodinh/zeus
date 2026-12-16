// Screenshots of every screen for a side-by-side check with the canvas boards. Runs only with SHOTS=<dir>.
import { coordinator, screenWorker, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

const dir = process.env.SHOTS;
test.skip(!dir, "set SHOTS to a folder");

test("screens", async ({ app, broker }) => {
  test.setTimeout(240_000);
  const shot = (name: string) => app.screenshot({ path: `${dir}/${name}.png` });
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("mac-studio", screenWorker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  for (const m of [
    "start: fix Safari checkout",
    "start: risky cleanup",
    "which account for refunds?",
    "start: screen check",
  ]) {
    await box.fill(m);
    await box.press("Enter");
    await app.waitForTimeout(1500);
  }
  await expect(app.getByTestId("thread-chip").first()).toBeVisible();
  await app.waitForTimeout(3000);
  await shot("chat");
  await app.getByTestId("thread-chip").filter({ hasText: "fix Safari" }).click();
  await app.waitForTimeout(1500);
  await shot("thread");
  await app.getByTestId("calls-line").first().click();
  await shot("thread-tool");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await app.waitForTimeout(1500);
  await shot("threads");
  await app.getByTestId("thread-card").filter({ hasText: "screen" }).click();
  await app.waitForTimeout(3000);
  await shot("thread-screen");
  await app.goto(`${broker.url}/inbox`);
  await app.waitForTimeout(1500);
  await shot("inbox");
  await app.goto(`${broker.url}/workers`);
  await app.waitForTimeout(1500);
  await shot("machines");
  await app.getByTestId("machine-card").first().click();
  await shot("machine");
  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("add-machine").click();
  await shot("add-machine");
  await app.goto(`${broker.url}/settings/agents`);
  await shot("agents");
  await app.goto(`${broker.url}/connections`);
  await shot("connections");
  await app.getByTestId("add-connection").click();
  await shot("add-connection");
  await app.goto(`${broker.url}/p/${p}/schedules`);
  await app.getByTestId("new-schedule").click();
  await shot("new-schedule");
  await app.goto(`${broker.url}/settings/approvals`);
  await shot("settings");
  await app.goto(`${broker.url}/p/${p}/outputs`);
  await shot("library");
});
