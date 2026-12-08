import { coordinator, talkers } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test } from "../support/stack.ts";

test("a thread set to Ask holds messages from other threads in the Inbox, under Setup", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", talkers);
  await broker.machine("linux-02", talkers);

  await startThread(app, broker, p, "start: export");
  const target = new URL(app.url()).pathname.split("/").at(-1) ?? "";
  // Details: the thread inherits Accept from Dev; set it to Ask for this thread only.
  await openDetails(app);
  const inbound = app.getByTestId("details").getByTestId("inbound");
  await expect(inbound.locator("option:checked")).toHaveText("Accept · Dev");
  await inbound.selectOption("ask");
  await expect(inbound).toHaveValue("ask");
  // The select shows the choice before the broker has it: leaving the page at once could drop the save, and the
  // message would then be accepted instead of held.
  await expect
    .poll(async () => {
      const d = await broker.do<{ threadDetail: { thread: { inbound?: string } } }>({
        threadGet: { thread: target },
      });
      return d.threadDetail.thread.inbound;
    })
    .toBe("ask");

  await startThread(app, broker, p, "start: notes");
  const sender = new URL(app.url()).pathname.split("/").at(-1) ?? "";
  await broker.do({ threadSend: { thread: sender, text: `send now\n${JSON.stringify({ to: target })}` } });

  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-list").getByText("Can you re-run the export?");
  await expect(row).toBeVisible({ timeout: 30_000 });
  await expect(app.getByTestId("inbox-group-setup")).toContainText("Can you re-run the export?");
  await expect(app.getByTestId("inbox-list")).toContainText("from start: notes");
  await expect(app.getByTestId("inbox-list")).toContainText("To start: export");
  await row.click();
  const detail = app.getByTestId("approval-detail");
  await expect(detail.getByTestId("message-text")).toHaveText(
    "Can you re-run the export?\nThe March one failed.",
  );
  await expect(detail.getByTestId("allow-conversation")).toHaveText("Allow This Conversation");
  await expect(detail.locator(".hold")).toHaveCount(0);
  await detail.getByTestId("allow-conversation").click();
  await expect(app.getByTestId("inbox-list").getByText("Can you re-run the export?")).toHaveCount(0);
  await expect(app.getByTestId("approve-error")).toHaveCount(0);
  // The answer goes out once the Undo time is over.
  const pending = async () => {
    const ap = await broker.do<{ approvals: { approvals?: { action: string; status: string }[] } }>({
      approvalList: {},
    });
    return (ap.approvals.approvals ?? []).filter((a) => a.action === "peer_message" && a.status === "pending")
      .length;
  };
  await expect.poll(pending, { timeout: 15_000 }).toBe(0);

  // The target shows the message, labeled with where it came from.
  await app.goto(`${broker.url}/t/${target}`);
  const feed = app.getByTestId("pane").getByTestId("feed");
  await expect(feed).toContainText("from start: notes (peer)", { timeout: 30_000 });
  await expect(feed).toContainText("Can you re-run the export?");
});

test("Settings: messages from threads per environment, accepted by default", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/settings/approvals`);
  const g = app.getByTestId("env-inbound");
  await expect(g.getByTestId("inbound-prod")).toHaveValue("accept");
  await expect(g.getByTestId("inbound-dev")).toHaveValue("accept");
  await g.getByTestId("inbound-dev").selectOption("refuse");
  await app.reload();
  await expect(app.getByTestId("env-inbound").getByTestId("inbound-dev")).toHaveValue("refuse");
  const s = await broker.do<{ settings: { envInbound?: Record<string, string> } }>({ settingsGet: {} });
  expect(s.settings.envInbound?.dev).toBe("refuse");
});
