import { coordinator, worker } from "../support/scenarios.ts";
import { expect, runsOn, startThread, test, threadMenu } from "../support/stack.ts";

test("thread: the plan, one line of steps that opens to output and diff, what it made, its machine, models", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, [], false, [], ["claude-code", "computer-use", "codex"]);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const pane = app.getByTestId("pane");
  const feed = app.getByTestId("thread-feed");
  await expect(feed.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.", {
    timeout: 60_000,
  });
  await expect(feed.getByTestId("agent-text").first()).toContainText("Reproduced.");
  await expect(feed.getByTestId("presence")).toHaveText("Ready for review");

  // The title opens the plan.
  const plan = app.getByTestId("plan-panel");
  await app.getByTestId("thread-capsule").click();
  await expect(plan.getByTestId("plan-step")).toHaveText([
    "Reproduce the bug",
    "Fix the handler",
    "Open the PR",
  ]);
  await expect(plan.locator('[data-state="done"]')).toHaveCount(3);
  await app.keyboard.press("Escape");
  await expect(plan).toHaveCount(0);

  // Three steps fold into one line; the agent's own bookkeeping (the plan, what it made) is no step.
  const line = feed.getByTestId("calls-line");
  await expect(line).toHaveCount(1);
  await expect(line).toHaveText("Ran 3 steps");
  const list = feed.getByTestId("calls-list");
  await expect(list).toHaveCount(0);
  await line.click();
  const rows = list.getByTestId("call-row");
  await expect(rows).toHaveText([/^Ran the checkout tests/, /^Wrote pay\.ts\s*\+1$/, /^Ran them again/]);
  await rows.first().click();
  await expect(list.getByTestId("call-command")).toContainText("echo '2 failed, 38 passed'");
  await expect(list.getByTestId("call-output")).toContainText("2 failed, 38 passed");
  await rows.nth(1).click();
  await expect(list.getByTestId("call-diff")).toContainText("pointerup");
  // They are still open once the pane has gone and come back.
  await app.getByTestId("open-threads").click();
  await expect(pane).toHaveCount(0);
  await app.getByTestId("open-threads").click();
  await expect(list.getByTestId("call-diff")).toContainText("pointerup");
  await line.click();
  await expect(list).toHaveCount(0);

  // The finished turn's result is its pull request, and nothing else.
  await expect(feed.getByTestId("resolve-capsule")).toBeVisible();
  await expect(feed.getByTestId("output-chip")).toHaveCount(1);
  await expect(feed.getByTestId("output-chip")).toContainText("PR #486");
  await expect(feed.getByTestId("output-chip")).toHaveAttribute("href", "https://example.com/pr/486");

  // How it stands is under the title, and its machine beside the menu.
  await expect(app.getByTestId("thread-status")).toHaveText("Ready for review");
  await runsOn(app, "linux-02");

  // The model in the message box offers what the thread's own CLI lists; a change shows as a quiet line.
  const pill = pane.getByTestId("model-capsule");
  const choice = app.getByTestId("model-popover");
  await pill.click();
  await expect(choice.getByTestId("model-agent")).toHaveValue("claude-code");
  await expect(choice.getByTestId("model-option")).toHaveText([/^Default/, /^Opus/, /^Sonnet/, /^Haiku/]);
  await choice.getByTestId("model-option").filter({ hasText: "Haiku" }).click();
  await expect(feed.getByTestId("quiet-line").filter({ hasText: "Model: haiku from now on" })).toBeVisible();

  // Writing to the thread resumes it.
  const box = pane.getByRole("textbox", { name: "Message" });
  await box.fill("Also check Firefox");
  await box.press("Enter");
  await expect(feed.getByTestId("you-message").last()).toHaveText("Also check Firefox");
  await expect(feed.getByTestId("agent-text").last()).toHaveText("Okay.");

  // The model in the message box names the model and moves the thread to another agent.
  await expect(pill).toHaveText("Haiku");
  await pill.click();
  await expect(choice.getByTestId("model-option").first()).toHaveAttribute("data-model", "default");
  await expect(choice.getByTestId("model-option").filter({ hasText: "Haiku" })).toHaveAttribute(
    "aria-checked",
    "true",
  );
  await choice.getByTestId("model-agent").selectOption("codex");
  await expect(choice.getByTestId("model-option").filter({ hasText: "Haiku" })).toHaveCount(0);
  await choice.getByTestId("model-option").first().click();
  await expect(choice).toHaveCount(0);
  await expect(feed.getByTestId("quiet-line").filter({ hasText: "Now on Codex" })).toBeVisible();
  await pill.click();
  await expect(choice.getByTestId("model-agent")).toHaveValue("codex");
  await app.keyboard.press("Escape");
  await expect(choice).toHaveCount(0);

  // Back goes to the project's threads, the button beside the title closes the column.
  await pane.getByTestId("back").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await app.getByTestId("open-threads").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
});

test("pause stops the run and keeps it paused until you resume", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  await expect(app.getByTestId("agent-text").first()).toHaveText("Working on it.");
  await threadMenu(app, "pause");
  await expect(app.getByTestId("thread-status")).toHaveText("Paused");
  const line = app.getByTestId("thread-feed").getByTestId("tail");
  await expect(line).toHaveText("Paused");
  await expect(line.getByTestId("glass")).toBeHidden();
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("thread-chip").filter({ hasText: "start: slow job" })).toContainText("Paused");
  await app.goto(`${broker.url}/p/${p}/threads`);
  const row = app.getByTestId("thread-card").filter({ hasText: "start: slow job" });
  await expect(row).toContainText("Paused by you");
  await row.click();
  await threadMenu(app, "resume");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Picked up again.");
  await expect(app.getByTestId("thread-feed").getByTestId("tail")).toContainText("Done");
  await app.getByTestId("thread-more").click();
  await expect(app.getByTestId("more-menu")).toBeVisible();
  await expect(app.getByTestId("pause")).toHaveCount(0);
});

test("a project's threads: what works stands over what is done, each with its number, a row opens in the column", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.", {
    timeout: 60_000,
  });
  await app.getByTestId("resolve-capsule").click();
  await expect(app.getByTestId("resolve-capsule")).toHaveCount(0);
  await startThread(app, broker, p, "start: slow job");
  await app.getByTestId("pane").getByTestId("back").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  const rows = app.getByTestId("threads-grid").getByTestId("thread-card");
  await expect(rows).toHaveText([/^start: slow job/, /^start: fix Safari checkout/]);
  await expect(rows.first()).toHaveAttribute("data-state", "busy");
  await expect(rows.last()).toHaveAttribute("data-state", "done");
  await expect(app.getByTestId("threads-grid").getByRole("heading")).toHaveText(["Working1", "Done1"]);
  await rows.first().click();
  await expect(app.getByTestId("pane").getByTestId("title")).toHaveText("start: slow job");
  await app.getByTestId("open-threads").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
  await expect(app.getByTestId("pane")).toHaveCount(0);
});

test("a turn that ends leaves the thread ready for review; you resolve it, undo, and reopen it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.", {
    timeout: 60_000,
  });

  // Between turns: ready for review with Mark as Done on its last line, and its row shows no work.
  const resolve = app.getByTestId("resolve-capsule");
  await expect(resolve).toHaveText("Mark as Done");
  await app.goto(`${broker.url}/p/${p}/threads`);
  const row = app.getByTestId("thread-card");
  await expect(row).toContainText("start: fix Safari checkout");
  await expect(row).toHaveAttribute("data-state", "done");
  await row.click();

  // Done on the last line, then Undo from the toast: back to ready for review.
  await resolve.click();
  await expect(resolve).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Marked as done");
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(resolve).toBeVisible();

  // Done from the menu; it then offers Reopen, which brings the thread back.
  await threadMenu(app, "resolve");
  await expect(resolve).toHaveCount(0);
  await app.getByTestId("thread-more").click();
  await expect(app.getByTestId("reopen")).toBeVisible();
  await expect(app.getByTestId("resolve")).toHaveCount(0);
  await app.getByTestId("reopen").click();
  await expect(resolve).toBeVisible();
});
