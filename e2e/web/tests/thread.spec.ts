import { coordinator, worker } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

test("thread: checklist, collapsed tools that open to output and diff, outputs, details", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const pin = app.getByTestId("checklist");
  await expect(pin).toContainText("Open the PR");
  await expect(pin.locator(".ck.d")).toHaveCount(3, { timeout: 60_000 });
  await expect(app.getByTestId("agent-text").first()).toContainText("Reproduced.");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.");

  // Three tool calls fold into one row; agent bookkeeping (checklist, outputs) is not a tool row.
  const tool = app.getByTestId("tool");
  await expect(tool).toHaveCount(1);
  await expect(tool).toContainText("Used 3 tools");
  await expect(tool).toContainText("40 passed");
  await expect(app.getByTestId("tool-body")).toHaveCount(0);
  await tool.click();
  await expect(app.getByTestId("tool-body")).toHaveCount(3);
  await expect(app.getByTestId("tool-body").first()).toContainText("2 failed, 38 passed");
  await expect(app.getByTestId("tool-body").nth(1)).toContainText("pay.ts");
  await expect(app.getByTestId("tool-body").nth(1).locator(".ln.add")).toContainText("pointerup");
  await tool.click();
  await expect(app.getByTestId("tool-body")).toHaveCount(0);

  await expect(app.getByTestId("output-chip")).toHaveText("PR #486");
  await expect(app.getByTestId("output-chip")).toHaveAttribute("href", "https://example.com/pr/486");

  // Machine and agent appear only in Details.
  const d = app.getByTestId("details");
  await expect(d).toContainText("linux-02");
  await expect(d).toContainText("Claude Code");
  await expect(app.getByTestId("thread-feed")).not.toContainText("linux-02");

  // The model menu offers the same provider only; a change shows as a quiet line.
  const model = app.getByTestId("model");
  const options = await model.locator("option").allTextContents();
  expect(options.every((o) => o.startsWith("Claude"))).toBe(true);
  await model.selectOption("haiku");
  await expect(app.getByTestId("quiet-line").filter({ hasText: "Model: haiku from now on" })).toBeVisible();

  // Writing to the thread resumes it.
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Also check Firefox");
  await box.press("Enter");
  await expect(app.getByTestId("you-message").last()).toHaveText("Also check Firefox");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Okay.");

  // Back goes to the project chat.
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
});

test("pause stops the run and keeps it paused until you resume", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  await expect(app.getByTestId("agent-text").first()).toHaveText("Working on it.");
  await app.getByTestId("pause").click();
  await expect(app.getByTestId("resume")).toBeVisible();
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("thread-chip").filter({ hasText: "start: slow job" })).toContainText("Paused by you");
  await expect(app.getByTestId("chat-inspector")).toContainText("Needs you");
  await app.getByTestId("thread-chip").filter({ hasText: "start: slow job" }).click();
  await app.getByTestId("resume").click();
  await expect(app.getByTestId("agent-text").last()).toHaveText("Picked up again.");
  await expect(app.getByTestId("pause")).toHaveCount(0);
});

test("threads grid filters by state and opens a thread", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.", { timeout: 60_000 });
  await startThread(app, broker, p, "start: slow job");
  await app.goto(`${broker.url}/p/${p}/threads`);
  const grid = app.getByTestId("threads-grid");
  await expect(grid.getByTestId("thread-card")).toHaveCount(2);
  await app.getByTestId("filter-working").click();
  await expect(grid.getByTestId("thread-card")).toHaveCount(1);
  await expect(grid).toContainText("start: slow job");
  await app.getByTestId("filter-done").click();
  await expect(grid.getByTestId("thread-card")).toHaveCount(1);
  await expect(grid).toContainText("start: fix Safari checkout");
  await app.getByTestId("filter-all").click();
  await grid.getByTestId("thread-card").filter({ hasText: "slow" }).click();
  await expect(app.getByTestId("title")).toHaveText("start: slow job");
});
