import type { Locator, Page } from "@playwright/test";
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test, virtualPasskey } from "../support/stack.ts";

const option = (at: Page | Locator, words: RegExp) =>
  at.getByTestId("question-option").filter({ hasText: words });

test("a push to main asks in its chat and in the Inbox; Allow there can be undone, then the thread goes on", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  // The chat asks for its thread, with the exact command, and the sidebar counts it.
  const asks = app.getByTestId("question");
  await expect(asks).toContainText("start: push the branch");
  await expect(asks.getByTestId("command")).toContainText("git push origin main");
  await expect(app.getByTestId("question-option")).toHaveText([/^Don’t Allow/, /^Allow/]);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");

  // The Inbox opens it beside the list: the thread's page, asking.
  await app.getByTestId("side-inbox").click();
  const row = app.getByTestId("inbox-row");
  await expect(row).toContainText("Billing web");
  await expect(row).toContainText("Push the branch");
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("title")).toHaveText("start: push the branch");
  await expect(d.getByTestId("item-title")).toHaveText("Push the branch");
  await expect(d.getByTestId("command")).toContainText("git push origin main");

  // Allow, then Undo while it still waits: it asks again.
  await option(d, /^Allow/).click();
  await expect(app.getByTestId("toast")).toContainText("Allowed");
  await expect(row).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(row).toHaveCount(1);

  // Allow for real; when Undo is over the thread goes on.
  await option(d, /^Allow/).click();
  await expect(app.getByTestId("inbox-clear")).toContainText("Nothing needs you");
  await expect(app.getByTestId("inbox-clear").getByTestId("glass")).toBeVisible();
  await app.getByTestId("project-row").click();
  await app.getByTestId("thread-chip").click();
  const feed = app.getByTestId("thread-feed");
  await expect(feed.getByTestId("agent-text").last()).toHaveText("Pushed.", { timeout: 15_000 });
  await expect(feed.getByTestId("question")).toHaveAttribute("data-state", "answered");
});

test("Don’t Allow in the chat clears the Inbox; a push to main can't be always allowed", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push one");
  await option(app, /^Don’t Allow/).click();
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await expect(app.getByTestId("thread-feed").getByTestId("question")).toHaveAttribute(
    "data-state",
    "answered",
    { timeout: 15_000 },
  );
  await app.getByTestId("side-inbox").click();
  await expect(app.getByTestId("inbox-clear")).toBeVisible();

  await startThread(app, broker, p, "start: push two");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await app.getByTestId("side-inbox").click();
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("command")).toContainText("git push origin main");
  await expect(d.getByTestId("question-option")).toHaveCount(2);
});

test("a machine's ChatGPT sign-in shows its code and opens its page, gone once you sign in", async ({
  app,
  broker,
}) => {
  await broker.project("Signing in");
  await broker.machine("linux-07", '{"rules":[]}', [], false, ["FAKE_CODEX_SIGNED_OUT=1"]);
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Sign in to ChatGPT on linux-07");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  const page = app.getByTestId("sign-in-page");
  await expect(page.getByTestId("sign-in-code")).toHaveText(/FAKE-[A-Z0-9]{4}/);
  await app.context().route("https://auth.openai.com/**", (r) => r.fulfill({ body: "sign in" }));
  const popup = app.waitForEvent("popup");
  await page.getByTestId("open-login").click();
  expect((await popup).url()).toContain("auth.openai.com/codex/device");
  await broker.touch("linux-07", "codex-device-ok");
  await expect(app.getByTestId("inbox-clear")).toBeVisible({ timeout: 20_000 });
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
});

test("a Codex thread waiting on its machine's sign-in leads to it, and goes on once you signed in", async ({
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
  const row = app.getByTestId("thread-chip").filter({ hasText: "start: codex build" });
  await expect(row).toHaveAttribute("data-state", "asks");
  await row.click();
  const pane = app.getByTestId("pane");
  await pane.getByTestId("open-sign-in").click();
  await expect(app).toHaveURL(/\/inbox\/login/);
  await expect(app.getByTestId("sign-in-page").getByTestId("sign-in-code")).toBeVisible();
  await expect(app.getByTestId("inbox-row")).toContainText("linux-08");

  // Closed, its card is gone from the Inbox; Sign In in the thread asks for a new code and brings it back.
  await app.getByTestId("sign-in-close").click();
  await expect(app.getByTestId("inbox-clear")).toBeVisible();
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await expect(app.getByTestId("toast")).toHaveCount(0, { timeout: 10_000 });
  await app.goBack();
  await pane.getByTestId("open-sign-in").click();
  await expect(app).toHaveURL(/\/inbox\/login/);
  await expect(app.getByTestId("sign-in-page").getByTestId("sign-in-code")).toBeVisible();

  await app.goBack();
  await expect(pane.getByTestId("open-sign-in")).toBeVisible();
  await broker.touch("linux-08", "codex-device-ok");
  await expect(pane.getByTestId("agent-text").last()).toHaveText("Signed in and done.", { timeout: 20_000 });
  await expect(pane.getByTestId("open-sign-in")).toHaveCount(0);
});

test("deleting a question in the Inbox: Undo brings it back, then it closes and its thread says so", async ({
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

  // Delete in the open item's menu does the same.
  await app.getByTestId("item-more").click();
  await app.getByTestId("item-delete").click();
  await expect(item).toHaveCount(0);
  await expect(app.getByTestId("inbox-clear")).toContainText("Nothing needs you");
  // The delete is sent when its Undo is over; going on inside the app keeps it on its way.
  await expect(app.getByTestId("toast")).toHaveCount(0, { timeout: 10_000 });
  await app.getByTestId("project-row").click();
  await app.getByTestId("thread-chip").click();
  await expect(app.getByTestId("thread-feed").getByTestId("question-closed")).toHaveText(
    "Push the branch, deleted in the Inbox",
  );
});

test("a step offers Don’t Allow and Allow alone; a rule saved before still lists and deletes in Settings", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  const st = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({ settingsSet: { ...st.settings, agentMode: "ask_every" } });
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("question")).toContainText("echo '2 failed, 38 passed'");
  await app.getByTestId("side-inbox").click();
  const d = app.getByTestId("approval-detail");
  await expect(d.getByTestId("question-option")).toHaveText([/^Don’t Allow/, /^Allow/]);
  await expect(d.getByText(/Always Allow|Allow This Host/)).toHaveCount(0);

  // A rule an older app saved: listed with its pattern, and its button takes it away.
  const ap = await broker.do<{ approvals: { approvals?: { id: string; status: string }[] } }>({
    approvalList: {},
  });
  const id = (ap.approvals.approvals ?? []).find((a) => a.status === "pending")?.id ?? "";
  await broker.do({
    approvalResolve: { id, decision: "allow", scope: "always", rule: { pattern: "echo*" } },
  });
  await app.goto(`${broker.url}/settings/approvals`);
  await expect(app.getByTestId("rule")).toContainText("echo*");
  await app.getByTestId("delete-rule").click();
  await expect(app.getByTestId("rule")).toHaveCount(0);
  await expect(app.getByTestId("rules")).toContainText("Nothing yet");
});

test("a new machine shows its code and joins with the passkey at the press, with nothing to undo", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker();
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("claim-passkey").click();
  await page.getByTestId("codes-saved").click();
  await expect(page.getByTestId("pair")).toBeVisible();
  await b.adopt(context);
  await b.project("Billing web");
  const sc = await b.do<{ setupCode: { code: string } }>({
    setupCodeCreate: { name: "card-box", role: "computer" },
  });
  await b.pair(sc.setupCode.code, "card-box");

  await page.goto(`${b.url}/inbox`);
  await expect(page.getByTestId("inbox-row")).toContainText("card-box");
  const d = page.getByTestId("approval-detail");
  await expect(d.getByTestId("item-title")).toHaveText("Does card-box show this code?");
  await expect(d.getByTestId("fingerprint")).toHaveText(/^[0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$/);
  const stepped = page.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await d.getByTestId("approve").click();
  await stepped;
  await expect(page.getByTestId("toast")).toHaveText("card-box joined");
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
