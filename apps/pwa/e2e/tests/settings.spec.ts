import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test, threadMenu } from "../support/stack.ts";

test("Defaults by environment: Ask every step on Dev asks even for work inside the thread's folder", async ({
  app,
  broker,
}) => {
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
  await expect(app.getByTestId("pane").getByTestId("question")).toContainText("echo '2 failed, 38 passed'");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-question").first()).toContainText("echo '2 failed, 38 passed'");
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
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("threads-grid")).toContainText("No agent login has room right now");
  // Pausing the first frees the slot: the second starts.
  await app.getByTestId("thread-card").filter({ hasText: "start: slow one" }).click();
  await threadMenu(app, "pause");
  await expect(app.getByTestId("thread-status")).toContainText("Paused");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").filter({ hasText: "start: slow two" }).click();
  await expect(app.getByTestId("agent-text").first()).toHaveText("Working on it.", { timeout: 20_000 });
});

test("Model for new threads, and no daily brief", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/general`);
  const model = app.getByRole("combobox", { name: "Model for new threads" });
  await model.selectOption("haiku");
  await expect(model).toHaveValue("haiku");
  await startThread(app, broker, p, "start: slow one");
  await openDetails(app);
  await expect(app.getByTestId("model")).toHaveValue("haiku");

  // There is no daily brief: Settings has no row for it and the chat gets none.
  await app.goto(`${broker.url}/settings/approvals`);
  await expect(app.getByText("How you approve")).toBeVisible();
  await expect(app.getByText("Daily brief")).toHaveCount(0);
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("thread-chip").first()).toBeVisible();
  await expect(app.getByTestId("brief")).toHaveCount(0);
});
