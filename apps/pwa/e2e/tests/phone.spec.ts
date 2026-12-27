// A phone's pages (below 700 px): Projects, answering in the Inbox, a swipe that deletes, New Project's code page.
// What the tab bar and the overview hold is in navigation/tabs.phone.spec.ts.
import { MOVES } from "../support/pictures.ts";
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test.use(MOVES);

test("Projects shows each project's last news, its Glass at work while a thread runs, and opens the chat", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(broker.url);
  await expect(app.getByTestId("title")).toHaveText("Projects");
  await expect(app.getByTestId("tab-bar")).toBeVisible();
  await expect(app.getByTestId("sidebar")).toHaveCount(0);
  await expect(app.getByTestId("project-card")).toHaveCount(2);

  await startThread(app, broker, p, "start: slow job");
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
  await app.goto(broker.url);
  const card = app.getByTestId("project-card").filter({ hasText: "Billing web" });
  await expect(card.getByTestId("glass")).toHaveAttribute("data-mood", "work");
  await card.tap();
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
  await expect(app.getByTestId("thread-chip")).toContainText("start: slow job");
  await app.getByTestId("back").tap();
  await expect(app.getByTestId("tab-bar")).toBeVisible();
});

test("the Inbox opens its newest item as a card: Allow there lets the thread go on", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("title")).toHaveText("Inbox");
  const card = app.getByTestId("approval-detail");
  await expect(card.getByTestId("command")).toContainText("git push origin main");
  await card.getByRole("button", { name: /^Allow/ }).tap();
  await expect(app.getByTestId("toast")).toContainText("Allowed");
  await expect(app.getByTestId("inbox-clear")).toBeVisible();
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);

  await app.goto(broker.url);
  await app.getByTestId("project-card").tap();
  await app.getByTestId("thread-chip").tap();
  await expect(app.getByTestId("thread-feed").getByTestId("agent-text").last()).toHaveText("Pushed.", {
    timeout: 15_000,
  });
});

test("a swipe to the left offers Delete: the Inbox's count drops, and Undo brings it back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await app.goto(`${broker.url}/inbox`);
  const badge = app.getByTestId("inbox-badge");
  await expect(badge).toHaveText("1");
  const item = app.getByTestId("approval-detail");
  const box = await item.boundingBox();
  if (!box) throw new Error("no item");
  const y = box.y + 20;
  const x = box.x + box.width * 0.7;
  const cdp = await app.context().newCDPSession(app);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", dx: number) =>
    cdp.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: type === "touchEnd" ? [] : [{ x: x - dx, y }],
    });
  // The finger's first move goes out with its touch: on a busy computer it would come so late that it is a hold.
  await Promise.all([touch("touchStart", 0), touch("touchMove", 12)]);
  for (let dx = 20; dx <= 110; dx += 10) {
    await touch("touchMove", dx);
    await app.waitForTimeout(30);
  }
  await app.waitForTimeout(200);
  await touch("touchEnd", 110);
  await app.getByTestId("inbox-swipe-delete").tap();
  await expect(item).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Deleted");
  // Before the delete is sent, so the count comes from the Undo state, not from the broker.
  await expect(badge).toHaveCount(0, { timeout: 2000 });
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).tap();
  await expect(item).toBeVisible();
  await expect(badge).toHaveText("1");
});

test("New Project chooses its code on a sheet of its own", async ({ app, broker }) => {
  await broker.project("Ledger");
  for (const name of ["pricing-study", "billing-web", "checkout"]) await broker.repository(name);
  await app.goto(broker.url);
  await app.getByTestId("new-project-phone").tap();
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await app.getByTestId("project-code").tap();
  const code = app.getByTestId("code-sheet");
  await code.getByTestId("repo-search").fill("bill");
  await expect(code.getByTestId("repo")).toHaveCount(1);
  await expect(code.getByTestId("make-repository")).toBeInViewport({ ratio: 1 });
  await code.getByTestId("repo").tap();
  await expect(code).toHaveCount(0);
  await expect(app.getByTestId("project-code")).toContainText("acme/billing-web");
  await expect(app.getByTestId("project-name")).toHaveValue("Billing web");
  await app.getByTestId("sheet-primary").tap();
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("first-message").first()).toBeVisible();
});
