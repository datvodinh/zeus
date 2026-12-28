import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, runsOn, startThread, test, threadMenu } from "../../support/stack.ts";

test("New Thread from a thread's menu opens the same page as every plus, and starts on the machine you pick", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  await threadMenu(app, "new-thread");
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads/new$`));
  const pane = app.getByTestId("pane");
  await pane.getByTestId("machine-pill").click();
  const machines = app.getByTestId("machine-menu");
  await expect(machines).toContainText("Any machine");
  await machines.getByText("linux-02").click();
  await expect(pane.getByTestId("machine-pill")).toHaveText("linux-02");
  const box = pane.getByRole("textbox", { name: "What should it do?" });
  await box.fill("Email the totals. Use the usual list.");
  await box.press("Enter");

  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  await expect(pane.getByTestId("title")).toHaveText("Email the totals");
  await runsOn(app, "linux-02");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("thread-card").filter({ hasText: "Email the totals" })).toHaveCount(1);
});

test("the plus over the threads opens the empty New Thread page; back leaves nothing; the first message starts it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").click();
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("new-thread").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads/new$`));
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("thread-capsule")).toHaveText("New Thread");
  await expect(pane.getByTestId("machine-pill")).toHaveText("Any machine");
  await expect(pane.getByTestId("model-capsule")).toHaveText("Automatic");
  const box = pane.getByRole("textbox", { name: "What should it do?" });
  await expect(box).toBeFocused();

  await pane.getByTestId("back").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("new-thread").click();
  await box.fill("Check the build. Then report.");
  await box.press("Enter");
  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  await expect(pane.getByTestId("title")).toHaveText("Check the build");
  await app.goBack();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("thread-card").filter({ hasText: "Check the build" })).toHaveCount(1);
});
