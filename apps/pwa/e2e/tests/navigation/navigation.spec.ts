import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("sidebar as on the Mac: Machines has its three tabs, Settings opens from the account, old addresses still work", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  await expect(side.getByTestId("side-projects").getByTestId("project-row")).toContainText("Billing web");

  await side.getByTestId("side-machines").click();
  await expect(app).toHaveURL(/\/machines$/);
  await expect(
    app.getByTestId("machines-page").getByTestId("machine-card").filter({ hasText: "linux-02" }),
  ).toBeVisible();

  // The plus at the window's edge adds a machine.
  await app.getByTestId("machines-page").getByTestId("add-machine").click();
  await expect(app.getByTestId("pair-command")).toBeVisible();
  await app.keyboard.press("Escape");

  await app.getByTestId("machines-tab-connections").click();
  await expect(app).toHaveURL(/\/machines\/connections$/);
  await app.getByTestId("machines-tab-agents").click();
  await expect(app).toHaveURL(/\/machines\/agents$/);

  // Usage: in Settings, opened from the account row.
  await side.getByTestId("side-account").click();
  await app.getByTestId("side-settings").click();
  await expect(app.getByTestId("settings")).toBeVisible();
  await app.getByTestId("go-usage").click();
  await expect(app).toHaveURL(/\/settings\/usage$/);
  await expect(app.getByTestId("settings-usage").getByTestId("usage-meters")).toBeVisible();
  await expect(app.getByRole("combobox", { name: "Threads at once" })).toBeVisible();

  // Addresses from the web-only layout open the Mac's pages.
  await app.goto(`${broker.url}/workers`);
  await expect(app).toHaveURL(/\/machines$/);
  await app.goto(`${broker.url}/connections`);
  await expect(app).toHaveURL(/\/machines\/connections$/);
  await app.goto(`${broker.url}/machines/credentials`);
  await expect(app).toHaveURL(/\/machines\/connections$/);
  await app.goto(`${broker.url}/settings/agents`);
  await expect(app).toHaveURL(/\/machines\/agents$/);

  // Add a Machine by its address, on a fresh page: the computers already there don't count as the new one.
  await app.goto(`${broker.url}/machines/new`);
  await expect(app.getByTestId("pair-command")).toBeVisible();
  await expect(app).toHaveURL(/\/machines\/new$/);
});

test("Overview Files lists the project's folder, and Outputs what its threads made", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #486", { timeout: 20_000 });

  await app.goto(`${broker.url}/p/${p}/threads`);
  await app.getByTestId("overview-files").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("files-list")).toBeVisible();
  await expect(pane.getByTestId("files-path")).toContainText("Billing web");
  await expect(pane.getByTestId("library-tile")).toHaveCount(0);
  await app.getByTestId("overview-outputs").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/outputs$`));
  await expect(pane.getByTestId("library-tile")).toContainText("PR #486");

  // A project's old Artifacts address opens Files, its old Library address Outputs.
  await app.goto(`${broker.url}/p/${p}/artifacts`);
  await expect(app.getByTestId("overview-files")).toHaveAttribute("aria-selected", "true");
  await app.goto(`${broker.url}/p/${p}/library`);
  await expect(app.getByTestId("overview-outputs")).toHaveAttribute("aria-selected", "true");
});
