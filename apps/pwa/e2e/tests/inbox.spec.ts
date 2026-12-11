import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test, virtualPasskey } from "../support/stack.ts";

test("a push to main confirms: Allow and Don't allow in the thread, the Inbox row with Undo, and the thread goes on", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  // The thread shows the confirmation with the exact command, and the sidebar shows the badge.
  const panel = app.getByTestId("pane").getByTestId("question");
  await expect(panel).toContainText("git push origin main");
  await expect(panel.getByTestId("question-option")).toHaveText([/Allow/, /Don't allow/]);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await app.goto(`${broker.url}/inbox`);

  // The Inbox has one row for it: the project, what it asks and its thread; the row opens the step's page.
  const row = app.getByTestId("inbox-row").first();
  await expect(row).toContainText("Billing web");
  await expect(row).toContainText("Push the branch");
  await expect(row).toContainText("start: push the branch");
  await row.click();
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("item-title")).toHaveText("Push the branch");
  await expect(d.getByTestId("command")).toContainText("git push origin main");
  await expect(d).toContainText("Claude Code");

  // Approve, then Undo inside the grace period: it stays pending.
  await d.getByTestId("approve").click();
  await expect(app.getByTestId("toast")).toContainText("Approved");
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(1);

  // Approve for real; after the grace period the worker goes on.
  await app.getByTestId("inbox-row").first().click();
  await app.getByTestId("approve").click();
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  await expect(app.getByTestId("inbox-clear")).toContainText("Nothing needs you");
  await expect(app.getByTestId("inbox-clear").getByTestId("mochi")).toBeVisible();
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").first().click();
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed.");
  await expect(app.getByTestId("pane").getByTestId("question")).toHaveAttribute("data-state", "answered");
});

test("Don't allow from the thread folds the Inbox row; a push to main can't be always allowed", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push one");
  const panel = app.getByTestId("pane").getByTestId("question");
  await panel.getByRole("button", { name: /Don't allow/ }).click();
  await expect(panel).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);

  await startThread(app, broker, p, "start: push two");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  await expect(app.getByTestId("approval-detail").getByTestId("command")).toContainText(
    "git push origin main",
  );
  await expect(app.getByTestId("always-allow")).toHaveCount(0);
});

test("Sign In: a computer's ChatGPT code with Open, gone once you sign in", async ({ app, broker }) => {
  await broker.project("Signing in");
  await broker.machine("linux-07", '{"rules":[]}', [], false, ["FAKE_CODEX_SIGNED_OUT=1"]);
  await app.goto(`${broker.url}/inbox`);
  // A sign-in to finish is a row with the computer, what to sign in to and the code; it opens its page.
  const row = app.getByTestId("inbox-row");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("linux-07");
  await expect(row).toContainText("Sign in to ChatGPT");
  await expect(row).toContainText(/FAKE-[A-Z0-9]{4}/);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await row.click();
  const page = app.getByTestId("sign-in-page");
  await expect(page.getByTestId("sign-in-code")).toHaveText(/FAKE-[A-Z0-9]{4}/);
  await app.context().route("https://auth.openai.com/**", (r) => r.fulfill({ body: "sign in" }));
  const popup = app.waitForEvent("popup");
  await page.getByTestId("open-login").click();
  expect((await popup).url()).toContain("auth.openai.com/codex/device");
  await broker.touch("linux-07", "codex-device-ok");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-row")).toHaveCount(0, { timeout: 15_000 });
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
});

test("a Codex thread waiting on the computer's sign-in opens it from the chat card and the thread", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Codex web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-08", worker, [], false, ["FAKE_CODEX_SIGNED_OUT=1"], ["claude-code", "codex"]);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: codex build");
  await box.press("Enter");
  // The thread's line asks, and Open Sign In sits under it.
  const chip = app.getByTestId("thread-chip").filter({ hasText: "start: codex build" });
  await expect(chip).toContainText("start: codex build asks");
  await expect(chip).not.toContainText("linux-08");
  await app.getByTestId("feed").getByTestId("open-sign-in").click();
  await expect(app).toHaveURL(/\/inbox\/login/);
  await expect(app.getByTestId("sign-in-page")).toContainText("linux-08");

  await app.goto(`${broker.url}/p/${p}`);
  await chip.click();
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("open-sign-in")).toBeVisible();
  await broker.touch("linux-08", "codex-device-ok");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Signed in and done.", { timeout: 20_000 });
  await expect(pane.getByTestId("open-sign-in")).toHaveCount(0);
});

test("deleting a confirmation from the Inbox: Undo brings it back, then it closes as Don't allow and the thread says so", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await app.goto(`${broker.url}/inbox`);
  const item = app.getByTestId("inbox-row");
  await item.hover();
  await app.getByTestId("inbox-delete").click();
  await expect(item).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Deleted");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(item).toBeVisible();
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");

  // Delete on the item's page does the same, and back on the list the row is gone.
  await item.click();
  await app.getByTestId("item-delete").click();
  await expect(app).toHaveURL(/\/inbox$/);
  await expect(item).toHaveCount(0);
  await expect(app.getByTestId("inbox-clear")).toContainText("Nothing needs you");
  // The delete is sent when the toast's five seconds end; going on inside the app keeps it on its way.
  await expect(app.getByTestId("toast")).toHaveCount(0, { timeout: 10_000 });
  await app.getByTestId("project-row").first().click();
  await app.getByTestId("thread-chip").first().click();
  await expect(app.getByTestId("pane").getByTestId("question-closed")).toHaveText("Deleted in the Inbox");
});

test("a step's page has Deny and Approve alone; a rule saved before still lists and deletes in Settings", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  const st = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({ settingsSet: { ...st.settings, agentMode: "ask_every" } });
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("pane").getByTestId("question")).toContainText("echo '2 failed, 38 passed'");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("approve")).toBeVisible();
  await expect(d.getByTestId("deny")).toBeVisible();
  await expect(d.getByText(/Always Allow|Allow This Host/)).toHaveCount(0);

  // A rule an older app saved: listed with its pattern, and Delete Rule takes it away.
  const ap = await broker.do<{ approvals: { approvals?: { id: string; status: string }[] } }>({
    approvalList: {},
  });
  const id = (ap.approvals.approvals ?? []).find((a) => a.status === "pending")?.id ?? "";
  await broker.do({
    approvalResolve: { id, decision: "allow", scope: "always", rule: { pattern: "echo*" } },
  });
  await app.goto(`${broker.url}/settings/approvals`);
  const rule = app.getByTestId("rule");
  await expect(rule).toContainText("echo*");
  await rule.click();
  await app.getByTestId("delete-rule").click();
  await expect(app.getByTestId("rules")).toHaveCount(0);
});

test("a pair card shows the computer's fingerprint and approves with the passkey at the tap, with no undo hold", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker();
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await page.getByTestId("codes-continue").click();
  await b.adopt(context);
  await b.project("Billing web");
  const sc = await b.do<{ setupCode: { code: string } }>({
    setupCodeCreate: { name: "card-box", role: "computer" },
  });
  await b.pair(sc.setupCode.code, "card-box");

  await page.goto(`${b.url}/inbox`);
  await page.getByTestId("inbox-row").first().click();
  const d = page.getByTestId("approval-detail");
  await expect(d.getByTestId("fingerprint")).toHaveText(/^Fingerprint [0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$/);
  await expect(d.getByTestId("fingerprint-hint")).toHaveText(
    "Approve only if the computer you set up prints the same",
  );
  const stepped = page.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await d.getByTestId("approve").click();
  await stepped;
  await expect(page.getByTestId("toast")).toHaveText("Approved");
  await expect(page.getByTestId("toast").getByRole("button", { name: "Undo" })).toHaveCount(0);
  await expect(page.getByTestId("inbox-row")).toHaveCount(0);
  await expect
    .poll(async () => {
      const r = await b.do<{ machines: { machines?: { name: string; status: string }[] } }>({
        machineList: {},
      });
      return r.machines.machines?.find((m) => m.name === "card-box")?.status;
    })
    .toBe("approved");
});
