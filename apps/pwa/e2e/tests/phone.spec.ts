// iPhone layout (below 700 px): Projects home, tab bar on the top screens only, the Overview, Machines, Settings,
// search on Projects, Inbox on a phone.
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("phone: Projects home, a project's chat without the tab bar, the Overview's Threads and Schedules", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(broker.url);
  await expect(app.getByTestId("title")).toHaveText("Projects");
  await expect(app.locator(".tabsbar")).toBeVisible();
  const card = app.getByTestId("project-card").filter({ hasText: "Billing web" });
  await expect(card).toContainText("Idle");
  await expect(app.getByTestId("sidebar")).toBeHidden();

  await startThread(app, broker, p, "start: slow job");
  await expect(app.locator(".tabsbar")).toHaveCount(0);
  await app.goto(broker.url);
  await expect(card).toContainText("1 working");
  await card.click();
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  await expect(app.locator(".tabsbar")).toHaveCount(0);
  await app.getByTestId("open-threads").click();
  await expect(app.getByTestId("thread-card")).toContainText("start: slow job");
  await app.getByRole("tab", { name: "Schedules" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/schedules$`));
  await app.getByRole("tab", { name: "Threads" }).click();
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
});

test("phone: the Machines tab leads to Machines, Agents and Connections; Settings to the account's passkeys", async ({
  app,
  broker,
}) => {
  await broker.machine("linux-02", worker);
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
  await expect(app.getByTestId("title")).toHaveText("Machines");
  await expect(app.getByTestId("machine-card")).toContainText("linux-02");
  await app.getByTestId("open-agents").click();
  await expect(app.getByTestId("coordinator-detail")).toBeVisible();
  await app.getByRole("button", { name: "Machines" }).click();
  await app.getByTestId("open-connections").click();
  await expect(app.getByTestId("title")).toHaveText("Connections");
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app.getByTestId("title")).toHaveText("Machines");
  await app.getByTestId("tab-bar").getByRole("button", { name: "Projects" }).click();
  await app.getByTestId("open-settings").click();
  await expect(app.getByTestId("title")).toHaveText("Settings");
  await expect(app.getByTestId("profile")).toContainText("Dana");
  await app.getByTestId("profile").click();
  await expect(app.getByTestId("settings-accounts")).toContainText("Passkeys");
});

test("phone: approve from the Inbox, and Projects' search finds the thread", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("title")).toHaveText("Inbox");
  await app.getByTestId("inbox-row").first().click();
  await expect(app.locator(".tabsbar")).toHaveCount(0);
  await app.getByTestId("approve").click();
  await expect(app.getByTestId("toast")).toContainText("Approved");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });

  await app.goto(broker.url);
  await app.getByRole("textbox", { name: "Search" }).fill("push");
  await app.getByTestId("search-thread").click();
  await expect(app.getByTestId("title")).toHaveText("start: push the branch");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed.");
});

test("phone: swiping a confirmation left deletes it, the Inbox tab's count drops, and Undo brings it back", async ({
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
  const item = app.getByTestId("inbox-row");
  const box = await item.boundingBox();
  if (!box) throw new Error("no item");
  const y = box.y + box.height / 2;
  const x = box.x + box.width * 0.7;
  const cdp = await app.context().newCDPSession(app);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", dx: number) =>
    cdp.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: type === "touchEnd" ? [] : [{ x: x - dx, y }],
    });
  await touch("touchStart", 0);
  for (let dx = 10; dx <= 110; dx += 10) {
    await touch("touchMove", dx);
    await app.waitForTimeout(30);
  }
  await expect(app.getByTestId("inbox-swipe-delete")).toBeVisible();
  await app.waitForTimeout(200);
  await touch("touchEnd", 110);
  await app.getByTestId("inbox-swipe-delete").click();
  await expect(item).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Deleted");
  // Before the delete is sent, so the count comes from the Undo state, not from the broker.
  await expect(badge).toHaveCount(0, { timeout: 2000 });
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(item).toBeVisible();
  await expect(badge).toHaveText("1");
});

test("phone: New Project chooses its repository on a page of its own", async ({ app, broker }) => {
  await broker.project("Ledger");
  for (const name of ["pricing-study", "billing-web", "checkout"]) await broker.repository(name);
  await app.goto(broker.url);
  await app.getByTestId("new-project-phone").click();
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await app.getByTestId("repo-open").click();
  const page = app.getByTestId("repo-page");
  await page.getByTestId("repo-search").fill("bill");
  await expect(page.getByTestId("repo")).toHaveCount(1);
  await expect(page.getByTestId("make-repository")).toBeInViewport({ ratio: 1 });
  await page.getByTestId("repo").click();
  await expect(page).toHaveCount(0);
  await expect(app.getByTestId("repo-chosen")).toContainText("acme/billing-web");
  await expect(app.getByTestId("project-name")).toHaveValue("Billing web");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("title")).toHaveText("Billing web");
});
