import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test, threadMenu } from "../support/stack.ts";

test("Agents ask every step: a thread asks even for work inside its own folder", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/approvals`);
  await app.getByTestId("mode-ask_every").click();
  // The save is on its way when the option is chosen: a reload at once could cut it off.
  await expect
    .poll(async () => {
      const st = await broker.do<{ settings: { agentMode?: string } }>({ settingsGet: {} });
      return st.settings.agentMode;
    })
    .toBe("ask_every");
  await app.reload();
  await expect(app.getByTestId("agent-mode")).toHaveAttribute("data-mode", "ask_every");
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("question")).toContainText("echo '2 failed, 38 passed'");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("approval-detail")).toContainText("echo '2 failed, 38 passed'");
});

test("Threads at once: the next thread waits until one stops", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/advanced`);
  const atOnce = app.getByRole("combobox", { name: "Threads at once" });
  await atOnce.selectOption("1");
  await expect
    .poll(async () => {
      const st = await broker.do<{ settings: { maxParallelPerSubscription?: number } }>({ settingsGet: {} });
      return st.settings.maxParallelPerSubscription;
    })
    .toBe(1);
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

test("New threads use the model you picked", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/general`);
  const model = app.getByRole("combobox", { name: "New threads use" });
  await model.selectOption("haiku");
  await expect(model).toHaveValue("haiku");
  await startThread(app, broker, p, "start: slow one");
  await openDetails(app);
  await expect(app.getByTestId("model")).toHaveValue("haiku");
});

test("Settings opens over the page you were on, keeps its last tab and closes back to it", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines/agents`);
  await app.getByTestId("side-account").click();
  await app.getByTestId("go-notifications").click();
  await expect(app).toHaveURL(/\/settings\/notifications$/);
  await expect(app.getByTestId("machines-page")).toBeVisible();
  await app.keyboard.press("Escape");
  await expect(app).toHaveURL(/\/machines\/agents$/);
  await app.getByTestId("side-account").click();
  await expect(app.getByTestId("settings-notifications")).toBeVisible();
});
