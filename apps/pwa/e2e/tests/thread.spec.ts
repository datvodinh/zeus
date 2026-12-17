import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test, threadMenu } from "../support/stack.ts";

test("thread: checklist, one line of calls that opens to output and diff, outputs, details", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, [], false, [], ["claude-code", "computer-use", "codex"]);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const pin = app.getByTestId("checklist");
  await expect(pin).toContainText("Open the PR");
  await expect(pin.locator(".ck.d")).toHaveCount(3, { timeout: 60_000 });
  // The plan hangs under the capsule, which counts its steps and stays while they are open (design system 69).
  const plan = app.getByTestId("thread-capsule");
  await expect(app.getByTestId("plan-count")).toHaveText(/^\d\/\d$/);
  await expect(pin).toBeHidden();
  await plan.click();
  await expect(pin).toBeVisible();
  await expect(plan).toBeVisible();
  await app.keyboard.press("Escape");
  await expect(pin).toBeHidden();
  await expect(app.getByTestId("agent-text").first()).toContainText("Reproduced.");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Patched: listen to pointerup only.");

  // Three tool calls fold into one gray line; agent bookkeeping (checklist, outputs) is not a call.
  const line = app.getByTestId("calls-line");
  await expect(line).toHaveCount(1);
  await expect(line).toHaveText("Ran 2 commands, edited 1 file");
  const panel = app.getByTestId("calls-panel");
  await expect(panel).toHaveCount(0);
  await line.click();
  await expect(panel).toHaveAttribute("data-place", "popover");
  const rows = panel.getByTestId("call-row");
  await expect(rows).toHaveText([
    /Ran the checkout tests.*2 failed/,
    /Wrote pay\.ts.*\+1 −0/,
    /Ran them again.*40 passed/,
  ]);
  await rows.first().click();
  await expect(panel.getByTestId("calls-title")).toHaveText("Ran the checkout tests");
  await expect(panel.getByTestId("call-command")).toContainText("echo '2 failed, 38 passed'");
  await expect(panel.getByTestId("call-output")).toContainText("2 failed, 38 passed");
  await panel.getByTestId("calls-back").click();
  await rows.nth(1).click();
  await expect(panel.getByTestId("call-diff").locator(".dr.add")).toContainText("pointerup");
  await app.keyboard.press("Escape");
  await expect(panel).toHaveCount(0);

  // The finished turn's result is its pull request, and nothing else.
  await expect(app.getByTestId("resolve-capsule")).toBeVisible();
  await expect(app.getByTestId("output-chip")).toHaveCount(1);
  await expect(app.getByTestId("output-chip")).toHaveText("PR #486");
  await expect(app.getByTestId("output-chip")).toHaveAttribute("href", "https://example.com/pr/486");

  // Machine and agent appear only in Details, behind the ··· menu.
  await expect(app.getByTestId("thread-feed")).not.toContainText("linux-02");
  await openDetails(app);
  const d = app.getByTestId("details");
  await expect(d).toContainText("linux-02");
  await expect(d).toContainText("Claude Code");

  // The model menu offers what the thread's own CLI lists; a change shows as a quiet line.
  const model = app.getByTestId("model");
  await expect(model.locator("option")).toHaveText(["Default (recommended)", "Opus", "Sonnet", "Haiku"]);
  await model.selectOption("haiku");
  await threadMenu(app, "toggle-details");
  await expect(app.getByTestId("quiet-line").filter({ hasText: "Model: haiku from now on" })).toBeVisible();

  // Writing to the thread resumes it.
  const box = app.getByTestId("pane").getByRole("textbox", { name: "Message" });
  await box.fill("Also check Firefox");
  await box.press("Enter");
  await expect(app.getByTestId("you-message").last()).toHaveText("Also check Firefox");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Okay.");

  // The model capsule in the input bar names the model and moves the thread to another agent (design system 59).
  const capsule = app.getByTestId("pane").getByTestId("model-capsule");
  await expect(capsule).toHaveText("Haiku");
  await capsule.click();
  await expect(app.getByTestId("model-option").first()).toHaveAttribute("data-model", "default");
  await expect(app.getByTestId("model-option").filter({ hasText: "Haiku" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await app.getByTestId("model-agent").selectOption("codex");
  await expect(app.getByTestId("model-option").filter({ hasText: "Haiku" })).toHaveCount(0);
  await app.getByTestId("model-option").first().click();
  await expect(app.getByTestId("model-popover")).toHaveCount(0);
  await expect(app.getByTestId("quiet-line").filter({ hasText: "Now on Codex" })).toBeVisible();
  await openDetails(app);
  await expect(app.getByTestId("details")).toContainText("Codex");

  // Back goes to the project chat.
  await app.getByTestId("pane").getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
});

test("pause stops the run and keeps it paused until you resume", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  await expect(app.getByTestId("agent-text").first()).toHaveText("Working on it.");
  await threadMenu(app, "pause");
  await expect(app.getByTestId("thread-status")).toContainText("Paused");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("thread-chip").filter({ hasText: "start: slow job" })).toContainText("Paused");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("threads-grid")).toContainText("Paused by you");
  await app.getByTestId("thread-card").filter({ hasText: "start: slow job" }).click();
  await threadMenu(app, "resume");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Picked up again.");
  await app.getByTestId("thread-more").click();
  await expect(app.getByTestId("pause")).toHaveCount(0);
});

test("the Overview groups threads by state and opens a thread in the pane", async ({ app, broker }) => {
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
  await app.getByTestId("pane").getByRole("button", { name: "Back" }).click();
  // The pane is still sliding out, with a threads button of its own.
  await app.getByTestId("main").getByTestId("open-threads").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  const grid = app.getByTestId("threads-grid");
  await expect(grid.getByTestId("thread-card")).toHaveCount(2);
  await expect(grid).toContainText("Working · 1");
  await expect(grid).toContainText("Done · 1");
  await grid.getByTestId("thread-card").filter({ hasText: "slow" }).click();
  await expect(app.getByTestId("pane").getByTestId("title")).toHaveText("start: slow job");
  // The threads button closes the pane.
  await app.getByTestId("pane").getByTestId("open-threads").click();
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

  // Between turns: ready for review with the Resolve capsule above the composer, and no running mark on its row.
  const capsule = app.getByTestId("resolve-capsule");
  await expect(capsule).toBeVisible();
  await expect(capsule).toHaveText("Resolve");
  await app.goto(`${broker.url}/p/${p}/threads`);
  const card = app.getByTestId("threads-grid").getByTestId("thread-card");
  await expect(card).toContainText("start: fix Safari checkout");
  await expect(card.locator(".mk-running")).toHaveCount(0);
  await card.click();

  // Resolve from the capsule, then Undo from the toast: back to ready for review.
  await capsule.click();
  await expect(capsule).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Resolved");
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(capsule).toBeVisible();

  // Resolve from the "…" menu; it then offers Reopen, which brings the thread back.
  await threadMenu(app, "resolve");
  await expect(capsule).toHaveCount(0);
  await app.getByTestId("thread-more").click();
  await expect(app.getByTestId("resolve")).toHaveCount(0);
  await app.getByTestId("reopen").click();
  await expect(capsule).toBeVisible();
});
