import { coordinator, worker } from "./scenarios.ts";
import { expect, startThread, test, virtualPasskey } from "./stack.ts";

test("dev approval: row, detail, Approve with Undo, and the thread goes on", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  // The thread points to the Inbox (read-only) and the sidebar shows the badge.
  await expect(app.getByTestId("approval-pointer")).toContainText("Waiting for approval");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await app.getByTestId("approval-pointer").click();
  await expect(app).toHaveURL(/\/inbox\//);

  const row = app.getByTestId("inbox-row").first();
  await expect(app.getByTestId("inbox-group-dev")).toBeVisible();
  await expect(row).toContainText("Billing web · start: push the branch");
  await expect(row).toContainText("git push origin main");
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("action-hero")).toContainText("Development");
  await expect(d.getByTestId("action-hero")).toContainText("git push origin main");
  await expect(d.getByTestId("action-hero")).toContainText("Push the branch");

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
  await expect(app.getByTestId("approval-pointer")).toContainText("Approved");
});

test("deny, Ask Why, and Always Allow with a rule that shows in Settings", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push one");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  await app.getByTestId("deny").click();
  await expect(app.getByTestId("toast")).toContainText("Denied");
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);

  await startThread(app, broker, p, "start: push two");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  await app.getByTestId("always-allow").click();
  await expect(app.getByTestId("rule-pattern")).toHaveValue("git push origin*");
  await app.getByTestId("rule-pattern").fill("git push*");
  await app.getByTestId("rule-expires").selectOption("7");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);

  // The next push runs without asking.
  await startThread(app, broker, p, "start: push three");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed.");
  await expect(app.getByTestId("approval-pointer")).toHaveCount(0);

  await app.goto(`${broker.url}/settings/approvals`);
  const rule = app.getByTestId("rule").filter({ hasText: "git push*" });
  await expect(rule).toContainText("Claude Code");
  await expect(rule).toContainText("7 days left");
  await rule.click();
  await app.getByTestId("delete-rule").click();
  await expect(app.getByTestId("rule")).toHaveCount(0);
});

test("production needs Hold to Approve and the passkey", async ({ app, broker, page }) => {
  const p = await broker.project("Payments", { env: "prod" });
  await broker.coordinator(coordinator);
  await broker.machine("prod-01", worker, "prod");
  const pk = await virtualPasskey(page);
  // Add this browser's passkey (Settings, Accounts).
  await app.goto(`${broker.url}/settings/accounts`);
  await app.getByTestId("add-passkey").click();
  // The owner already has a passkey, so this one adds to it (recovery codes come with the first only).
  await expect(app.getByTestId("settings-accounts")).toContainText("2 passkeys");
  expect(await pk.count()).toBe(1);

  await startThread(app, broker, p, "start: push to prod");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-group-production")).toBeVisible();
  await app.getByTestId("inbox-row").first().click();
  await expect(app.getByTestId("approval-detail").getByTestId("action-hero")).toContainText("Production");
  await expect(app.getByTestId("approve")).toHaveCount(0);
  await expect(app.getByTestId("always-allow")).toHaveCount(0);
  const hold = app.getByTestId("hold-to-approve");
  // A tap is not enough.
  await hold.click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(1);
  // Holding fills the button, then the passkey confirms.
  const box = await hold.boundingBox();
  if (!box) throw new Error("no hold button");
  await app.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await app.mouse.down();
  await expect(hold).toContainText("Keep Holding");
  await app.waitForTimeout(1100);
  await app.mouse.up();
  await expect(app.getByTestId("toast")).toContainText("Approved");
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").first().click();
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed.", { timeout: 30_000 });
});

test("Approve All approves every dev request, and identical requests share one row", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await broker.machine("linux-04", worker);
  await startThread(app, broker, p, "start: push a");
  await startThread(app, broker, p, "start: push b");
  // The second identical push waits on the first one's row, and its thread points there too.
  await expect(app.getByTestId("approval-pointer")).toContainText("Waiting for approval");
  await startThread(app, broker, p, "start: tag");
  await app.goto(`${broker.url}/inbox`);
  await expect(app.getByTestId("inbox-row")).toHaveCount(2);
  await app.getByTestId("inbox-group-dev").getByRole("button", { name: "Approve All" }).click();
  await expect(app.getByTestId("toast")).toContainText("Approved 2");
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  for (const [title, said] of [["start: push a", "Pushed."], ["start: push b", "Pushed."], ["start: tag", "Tagged."]] as const) {
    await app.goto(`${broker.url}/p/${p}`);
    await app.getByTestId("thread-chip").filter({ hasText: title }).first().click();
    await expect(app.getByTestId("agent-text").last()).toHaveText(said, { timeout: 30_000 });
  }
});

test("Sign In: a computer's ChatGPT code with Open, gone once you sign in", async ({ app, broker }) => {
  await broker.project("Signing in");
  await broker.machine("linux-07", '{"rules":[]}', "dev", [], false, ["FAKE_CODEX_SIGNED_OUT=1"]);
  await app.goto(`${broker.url}/inbox`);
  const group = app.getByTestId("inbox-group-sign-in");
  await expect(group).toBeVisible();
  const row = group.getByTestId("inbox-row");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("linux-07");
  await expect(row).toContainText("Sign in to ChatGPT");
  await expect(row).toContainText(/FAKE-[A-Z0-9]{4}/);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await app.context().route("https://auth.openai.com/**", (r) => r.fulfill({ body: "sign in" }));
  const popup = app.waitForEvent("popup");
  await row.getByRole("button", { name: "Open" }).click();
  expect((await popup).url()).toContain("auth.openai.com/codex/device");
  await broker.touch("linux-07", "codex-device-ok");
  await expect(group).toHaveCount(0, { timeout: 15_000 });
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
});

test("a Codex thread waiting on the computer's sign-in opens it from the chat card and the thread", async ({ app, broker }) => {
  const p = await broker.project("Codex web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-08", worker, "dev", [], false, ["FAKE_CODEX_SIGNED_OUT=1"], ["claude-code", "codex"]);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: codex build");
  await box.press("Enter");
  const chip = app.getByTestId("thread-chip").filter({ hasText: "start: codex build" });
  await expect(chip).toContainText("Waiting for you to sign in to ChatGPT");
  await expect(chip).not.toContainText("linux-08");
  await expect(app.getByTestId("chat-inspector").getByTestId("open-sign-in")).toBeVisible();
  await app.getByTestId("feed").getByTestId("open-sign-in").click();
  await expect(app).toHaveURL(/\/inbox\/login/);
  const row = app.getByTestId("inbox-group-sign-in").getByTestId("inbox-row");
  await expect(row).toHaveClass(/on/);
  await expect(row).toContainText("linux-08");

  await app.goto(`${broker.url}/p/${p}`);
  await chip.click();
  await expect(app.getByTestId("open-sign-in")).toBeVisible();
  await broker.touch("linux-08", "codex-device-ok");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Signed in and done.", { timeout: 20_000 });
  await expect(app.getByTestId("open-sign-in")).toHaveCount(0);
});
