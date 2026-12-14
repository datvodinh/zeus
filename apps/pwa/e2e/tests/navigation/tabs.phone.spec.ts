// The phone's tab bar copies the iPhone's: Projects, Inbox, Schedules, Machines; search on Projects; the Overview
// pushed from the chat with the Library in Outputs; Agents and Connections on Machines, not in Settings.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("four tabs with the Inbox's count, and no Search button", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await app.goto(broker.url);
  const bar = app.getByTestId("tab-bar");
  await expect(bar.getByRole("button")).toHaveText(["Projects", "Inbox1", "Schedules", "Machines"]);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await expect(app.getByRole("button", { name: "Search", exact: true })).toHaveCount(0);
  await expect(app.getByRole("button", { name: "Library" })).toHaveCount(0);

  await bar.getByRole("button", { name: "Schedules" }).click();
  await expect(app).toHaveURL(/\/schedules$/);
  await expect(app.getByTestId("agenda")).toBeVisible();
  await bar.getByRole("button", { name: "Inbox" }).click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(1);
  await bar.getByRole("button", { name: "Projects" }).click();
  await expect(app.getByTestId("title")).toHaveText("Projects");
});

test("Projects' field finds projects and threads; /search opens it focused", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await app.goto(broker.url);
  const field = app.getByRole("textbox", { name: "Search" });
  await expect(field).toBeVisible();
  await expect(field).not.toBeFocused();
  await field.fill("data");
  await expect(app.getByTestId("project-card")).toHaveCount(0);
  await expect(app.getByTestId("search-project")).toHaveText(["Data reports"]);
  await field.fill("safari");
  await app.getByTestId("search-thread").click();
  await expect(app.getByTestId("title")).toHaveText("start: fix Safari checkout");

  await app.goto(`${broker.url}/search`);
  await expect(app.getByRole("textbox", { name: "Search" })).toBeFocused();
  await expect(app.getByTestId("tab-bar")).toBeVisible();
  await expect(app.getByTestId("tab-bar").getByRole("button", { name: "Projects" })).toHaveClass(/on/);
});

test("the chat's threads button pushes the Overview; Outputs holds the Library; /library opens Projects", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #486", { timeout: 20_000 });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("title")).toHaveText("Overview");
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
  await expect(app.getByTestId("thread-card")).toContainText("start: fix the button");
  await expect(app.getByRole("button", { name: "New thread" })).toBeVisible();

  await app.getByTestId("overview-files").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  await expect(app.getByTestId("files-list")).toBeVisible();
  await expect(app.getByTestId("add-file")).toHaveCount(1);
  await expect(app.getByTestId("library-tile")).toHaveCount(0);
  await app.getByTestId("overview-outputs").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/outputs$`));
  await expect(app.getByTestId("library-tile")).toContainText("PR #486");
  await app.getByTestId("overview-schedules").click();
  await expect(app.getByTestId("schedules-empty")).toBeVisible();
  await app.getByRole("button", { name: "New Schedule" }).click();
  await expect(app.getByTestId("new-schedule-sheet")).toBeVisible();
  await app.goto(`${broker.url}/p/${p}/threads`);
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));

  await app.goto(`${broker.url}/library`);
  await expect(app).toHaveURL(new RegExp(`${broker.url}/$`));
  await expect(app.getByTestId("title")).toHaveText("Projects");
});

test("Machines lists Agents and Connections rows over the machines; Settings has neither", async ({
  app,
  broker,
}) => {
  await broker.machine("linux-02", worker);
  await broker.project("Billing web");
  await app.goto(broker.url);
  await app.getByTestId("tab-bar").getByRole("button", { name: "Machines" }).click();
  await expect(app.getByTestId("title")).toHaveText("Machines");
  await expect(app.getByTestId("machines-label")).toHaveText("Machines");
  await expect(app.getByTestId("machine-card")).toContainText("linux-02");
  await app.getByTestId("open-agents").click();
  await expect(app.getByTestId("coordinator-detail")).toBeVisible();
  await app.getByRole("button", { name: "Machines" }).click();
  await expect(app).toHaveURL(/\/machines$/);
  await app.getByTestId("open-connections").click();
  await expect(app.getByTestId("title")).toHaveText("Connections");
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(/\/machines$/);

  await app.goto(broker.url);
  await app.getByTestId("open-settings").click();
  await expect(app.getByTestId("title")).toHaveText("Settings");
  await expect(app.getByTestId("profile")).toBeVisible();
  for (const row of ["go-machines", "go-agents", "go-connections"])
    await expect(app.getByTestId(row)).toHaveCount(0);
});
