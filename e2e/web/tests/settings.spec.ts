import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("Defaults by environment: Ask every step on Dev asks even for work inside the thread's folder", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/approvals`);
  await app.getByRole("combobox", { name: "dev", exact: true }).selectOption("ask_every");
  // The save is on its way when the option is chosen: a reload at once could cut it off, so wait until the broker
  // has it.
  await expect
    .poll(async () => {
      const st = await broker.do<{ settings: { envDefaults?: Record<string, string> } }>({ settingsGet: {} });
      return st.settings.envDefaults?.dev;
    })
    .toBe("ask_every");
  await app.reload();
  await expect(app.getByRole("combobox", { name: "dev", exact: true })).toHaveValue("ask_every");
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("question")).toContainText("echo '2 failed, 38 passed'");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-row").first()).toContainText("echo '2 failed, 38 passed'");
});

test("Approve production with Hold: no passkey needed", async ({ app, broker }) => {
  const p = await broker.project("Payments", { env: "prod" });
  await broker.coordinator(coordinator);
  await broker.machine("prod-01", worker, "prod");
  await app.goto(`${broker.url}/settings/approvals`);
  await app.getByTestId("approve-prod-with").selectOption("hold");
  await expect(app.getByTestId("approve-prod-with")).toHaveValue("hold");
  await startThread(app, broker, p, "start: push to prod");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  const hold = app.getByTestId("hold-to-approve");
  const box = await hold.boundingBox();
  if (!box) throw new Error("no hold button");
  await app.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await app.mouse.down();
  await app.waitForTimeout(1100);
  await app.mouse.up();
  await expect(app.getByTestId("approve-error")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
});

test("Threads at once per subscription: the next thread waits until one stops", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/advanced`);
  // The control shows the saved value, so this waits for the save before the next step.
  const atOnce = app.getByRole("combobox", { name: "Threads at once" });
  await atOnce.selectOption("1");
  await expect(atOnce).toHaveValue("1");
  await startThread(app, broker, p, "start: slow one");
  await startThread(app, broker, p, "start: slow two");
  await expect(app.getByTestId("thread-feed")).not.toContainText("Working on it.");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("chat-inspector")).toContainText("Needs you");
  // Pausing the first frees the slot: the second starts.
  await app.getByTestId("thread-card").filter({ hasText: "start: slow one" }).click();
  await app.getByTestId("pause").click();
  await expect(app.getByTestId("resume")).toBeVisible();
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").filter({ hasText: "start: slow two" }).click();
  await expect(app.getByTestId("agent-text").first()).toHaveText("Working on it.", { timeout: 20_000 });
});

test("Model for new threads, and the daily brief posts in the chat at its time", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/general`);
  const model = app.getByRole("combobox", { name: "Model for new threads" });
  await model.selectOption("haiku");
  await expect(model).toHaveValue("haiku");
  await startThread(app, broker, p, "start: slow one");
  await expect(app.getByTestId("model")).toHaveValue("haiku");

  await app.goto(`${broker.url}/settings/approvals`);
  // Each save is waited for: leaving the page at once could drop the last one, and the brief would never post.
  const topics = app.getByRole("combobox", { name: "Brief topics" });
  await topics.selectOption("threads,approvals,usage,schedules");
  await expect(topics).toHaveValue("threads,approvals,usage,schedules");
  // The brief posts in the hour it is set to. Just before the top of the hour, wait for the next one: the hour
  // chosen here must still be the hour when the brief is due.
  const left = 3_600_000 - (Date.now() % 3_600_000);
  if (left < 30_000) {
    test.setTimeout(test.info().timeout + left + 1_000);
    await app.waitForTimeout(left + 500);
  }
  const hour = `${String(new Date().getUTCHours()).padStart(2, "0")}:00`;
  await app.getByTestId("brief-time").selectOption(hour);
  await expect(app.getByTestId("brief-time")).toHaveValue(hour);
  await app.goto(`${broker.url}/p/${p}`);
  const brief = app.getByTestId("brief");
  await expect(brief).toContainText("Daily brief", { timeout: 10_000 });
  await expect(brief).toContainText("1 thread working");
  // Once a day.
  await app.reload();
  await expect(app.getByTestId("brief")).toHaveCount(1);
});
