import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("sidebar sections: Workers, Connections and Usage open their pages; an old address opens the renamed page", async ({ app, broker }) => {
  await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  await expect(side.getByTestId("workers-online")).toHaveText(/^\d+ of \d+ online$/);

  await side.getByRole("link", { name: /^Workers/ }).click();
  await expect(app).toHaveURL(/\/workers$/);
  await expect(app.getByTestId("title")).toHaveText("Workers");
  await expect(app.getByTestId("machine-card").filter({ hasText: "linux-02" })).toBeVisible();

  // The plus beside Workers opens the sheet that adds one; closing it leaves the list.
  await side.getByTestId("side-add-worker").click();
  await expect(app).toHaveURL(/\/workers\/new$/);
  await expect(app.getByTestId("pair-command")).toBeVisible();

  await side.getByRole("link", { name: /^Connections/ }).click();
  await expect(app).toHaveURL(/\/connections$/);
  await expect(app.getByTestId("title")).toHaveText("Connections");

  // Usage: the meters your computers report, then the limits.
  await side.getByTestId("side-usage").click();
  await expect(app).toHaveURL(/\/settings\/usage$/);
  await expect(app.getByTestId("settings-usage").getByTestId("usage-meters")).toBeVisible();
  await expect(app.getByRole("combobox", { name: "Threads at once" })).toBeVisible();
  await app.getByTestId("tab-agents").click();
  await expect(app).toHaveURL(/\/settings\/agents$/);
  await expect(app.getByTestId("coordinator-detail")).toBeVisible();

  // Addresses from before the rename still work.
  await app.goto(`${broker.url}/machines`);
  await expect(app).toHaveURL(/\/workers$/);
  await app.goto(`${broker.url}/credentials`);
  await expect(app).toHaveURL(/\/connections$/);
});

test("Artifacts: Files lists the project's folder and Assets what its threads made", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #486", { timeout: 20_000 });

  await app.getByTestId("sidebar").getByRole("link", { name: "Artifacts", exact: true }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/artifacts/files$`));
  await expect(app.getByTestId("files-list")).toBeVisible();
  await expect(app.getByTestId("files-path")).toContainText("Billing web");

  await app.getByTestId("artifacts-assets").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/artifacts/assets$`));
  await expect(app.getByTestId("library-tile")).toContainText("PR #486");
  await app.getByTestId("artifacts-files").click();
  await expect(app.getByTestId("files-list")).toBeVisible();

  // A project's old Library address opens its assets.
  await app.goto(`${broker.url}/p/${p}/library`);
  await expect(app).toHaveURL(new RegExp(`/p/${p}/artifacts/assets$`));
});

test("agents beside the chat: each thread is a row, a row opens its chat, Coordinator goes back", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  // On the agent's own page the list stays beside it, with that agent chosen.
  const list = app.getByTestId("chat-agents");
  const row = list.getByTestId("chat-agent").filter({ hasText: "start: slow job" });
  await expect(row).toHaveClass(/\bon\b/);
  // No computer or tool name in the list: an agent is known by its task.
  await expect(list).not.toContainText("linux-02");
  await expect(list).not.toContainText("Claude Code");

  await list.getByTestId("agent-coordinator").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
  await expect(app.getByTestId("agent-coordinator")).toHaveClass(/\bon\b/);
  await app.getByTestId("chat-agents").getByTestId("chat-agent").filter({ hasText: "start: slow job" }).click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("title")).toHaveText("start: slow job");
});
