import { coordinator, talkers } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("a thread set to Ask holds messages from other threads in the Inbox", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", talkers);
  await broker.machine("linux-02", talkers);

  await startThread(app, broker, p, "start: export");
  const target = new URL(app.url()).pathname.split("/").at(-1) ?? "";
  // A thread does as Settings says, and its menu has a row only where it was once given a choice of its own.
  const more = app.getByTestId("thread-more");
  const inbound = app.getByTestId("inbound");
  await more.click();
  await expect(app.getByTestId("new-thread")).toBeVisible();
  await expect(inbound).toHaveCount(0);
  await app.keyboard.press("Escape");
  const own = async () => {
    const d = await broker.do<{ threadDetail: { thread: { inbound?: string } } }>({
      threadGet: { thread: target },
    });
    return d.threadDetail.thread.inbound;
  };
  await broker.do({ threadSetInbound: { thread: target, inbound: "refuse" } });
  await expect(async () => {
    await more.click();
    await expect(inbound).toContainText("No one", { timeout: 1000 });
  }).toPass();
  await inbound.click();
  await app.getByTestId("inbound-menu").getByText("Ask me first").click();
  await expect.poll(own).toBe("ask");

  await startThread(app, broker, p, "start: notes");
  const sender = new URL(app.url()).pathname.split("/").at(-1) ?? "";
  await broker.do({ threadSend: { thread: sender, text: `send now\n${JSON.stringify({ to: target })}` } });

  await app.goto(`${broker.url}/inbox`);
  const detail = app.getByTestId("approval-detail");
  await expect(detail.getByTestId("message-text")).toHaveText(
    "Can you re-run the export?\nThe March one failed.",
    { timeout: 30_000 },
  );
  await expect(detail).toContainText("start: notes");
  await detail.getByTestId("allow-conversation").click();
  await expect(app.getByTestId("inbox-clear")).toBeVisible();
  // The answer goes out once the Undo time is over.
  const pending = async () => {
    const ap = await broker.do<{ approvals: { approvals?: { action: string; status: string }[] } }>({
      approvalList: {},
    });
    return (ap.approvals.approvals ?? []).filter((a) => a.action === "peer_message" && a.status === "pending")
      .length;
  };
  await expect.poll(pending, { timeout: 15_000 }).toBe(0);

  // The target shows the message, with where it came from.
  await app.goto(`${broker.url}/t/${target}`);
  const feed = app.getByTestId("thread-feed");
  await expect(feed).toContainText("From start: notes", { timeout: 30_000 });
  await expect(feed).toContainText("Can you re-run the export?");

  // What fills the pane has its tools over its corner: inside the pane, and not over its words.
  const pane = await app.getByTestId("pane").boundingBox();
  for (const [kind, said] of [
    ["coordinator-message", "Can you re-run the export?"],
    ["agent-text", "Exporting."],
  ] as const) {
    const message = feed.getByTestId(kind).filter({ hasText: said });
    await message.hover();
    const tools = message.getByTestId("message-actions");
    await expect(tools).toBeVisible();
    const at = await tools.boundingBox();
    const words = await message.getByText(said).boundingBox();
    expect(at?.x ?? 0).toBeGreaterThan(pane?.x ?? 0);
    expect((at?.x ?? 0) + (at?.width ?? 0)).toBeLessThan((pane?.x ?? 0) + (pane?.width ?? 0));
    expect((at?.y ?? 0) + (at?.height ?? 0)).toBeLessThanOrEqual((words?.y ?? 0) + 5);
  }
});

test("Settings: messages from threads, accepted by default", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/settings/approvals`);
  const inbound = app.getByTestId("workspace-inbound");
  await expect(inbound).toHaveValue("accept");
  await inbound.selectOption("refuse");
  await expect
    .poll(async () => {
      const s = await broker.do<{ settings: { inbound?: string } }>({ settingsGet: {} });
      return s.settings.inbound;
    })
    .toBe("refuse");
  await app.reload();
  await expect(app.getByTestId("workspace-inbound")).toHaveValue("refuse");
});
