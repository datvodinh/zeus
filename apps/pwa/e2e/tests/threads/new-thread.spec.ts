// Starting work at Mac width: New Thread from a thread's menu, and the Overview's plus with its empty thread page.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../../support/stack.ts";

test("New Thread from a thread's menu: goal, title from it, Runs on; Start opens the new thread", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  const from = new URL(app.url()).pathname;

  await threadMenu(app, "new-thread");
  const sheet = app.getByRole("dialog", { name: "New Thread" });
  const start = sheet.getByTestId("sheet-primary");
  await expect(start).toHaveText("Start");
  await expect(start).toBeDisabled();
  await expect(sheet.getByTestId("new-thread-goal")).toBeFocused();
  await sheet.getByTestId("new-thread-goal").fill("Email the totals. Use the usual list.");
  await expect(sheet.getByTestId("new-thread-title")).toHaveValue("Email the totals");
  await expect(sheet.getByTestId("new-thread-runs-on").locator("option")).toHaveText([
    "Coordinator picks",
    "linux-02",
  ]);
  await sheet.getByTestId("new-thread-runs-on").selectOption("linux-02");
  await start.click();

  await expect(sheet).toHaveCount(0);
  await expect(app).not.toHaveURL(new RegExp(`${from}$`));
  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  await expect(app.getByTestId("pane").getByTestId("title")).toHaveText("Email the totals");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("thread-card").filter({ hasText: "Email the totals" })).toHaveCount(1);
});

test("the Overview's plus opens the empty New thread page; back leaves nothing; the first message starts it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").first().click();
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("overview").getByRole("button", { name: "New thread" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads/new$`));
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("thread-capsule")).toHaveText("New thread");
  await expect(pane.getByTestId("screen-strip")).toContainText("Waiting for a computer");
  await expect(pane.getByTestId("model-capsule")).toHaveText("Automatic");
  const box = pane.getByRole("textbox", { name: "Message thread" });
  await expect(box).toBeFocused();

  await pane.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("overview").getByRole("button", { name: "New thread" }).click();
  await box.fill("Check the build. Then report.");
  await box.press("Enter");
  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  await expect(app.getByTestId("pane").getByTestId("title")).toHaveText("Check the build");
  await app.goBack();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("thread-card").filter({ hasText: "Check the build" })).toHaveCount(1);
});
