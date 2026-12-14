// Phone screenshots of every iPhone board's screen. Runs only with SHOTS=<dir>.
import { coordinator, screenWorker, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

const dir = process.env.SHOTS;
test.skip(!dir, "set SHOTS to a folder");

test("phone screens", async ({ app, broker }) => {
  test.setTimeout(240_000);
  const shot = (name: string) => app.screenshot({ path: `${dir}/P-${name}.png` });
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("mac-studio", screenWorker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  for (const m of [
    "start: fix Safari checkout",
    "start: push the branch",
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
  await app.goto(broker.url);
  await app.waitForTimeout(1000);
  await shot("projects");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await app.waitForTimeout(1000);
  await shot("threads");
  await app.getByTestId("thread-card").filter({ hasText: "fix Safari" }).click();
  await app.waitForTimeout(1500);
  await shot("thread");
  await app.goto(`${broker.url}/inbox`);
  await app.waitForTimeout(1000);
  await shot("inbox");
  await app.getByTestId("inbox-row").first().click();
  await app.waitForTimeout(500);
  await shot("approval");
  await app.goto(`${broker.url}/settings`);
  await app.waitForTimeout(800);
  await shot("settings");
  await app.goto(`${broker.url}/settings/approvals`);
  await app.waitForTimeout(800);
  await shot("settings-approvals");
  await app.goto(`${broker.url}/machines`);
  await app.waitForTimeout(1000);
  await shot("machines");
  await app.goto(`${broker.url}/machines/agents`);
  await app.waitForTimeout(1000);
  await shot("agents");
  await app.goto(`${broker.url}/machines/connections`);
  await app.waitForTimeout(1000);
  await shot("connections");
  await app.goto(`${broker.url}/schedules`);
  await app.waitForTimeout(1000);
  await shot("schedules");
  await app.goto(`${broker.url}/p/${p}/schedules`);
  await app.waitForTimeout(1000);
  await shot("overview-schedules");
  await app.goto(`${broker.url}/p/${p}/files`);
  await app.waitForTimeout(1000);
  await shot("overview-files");
  await app.goto(`${broker.url}/search`);
  await app.getByRole("textbox", { name: "Search" }).fill("start");
  await shot("search");
});
