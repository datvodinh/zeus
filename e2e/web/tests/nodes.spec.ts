import { coordinator } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

const commands = JSON.stringify({
  commands: [
    { name: "failed_orders", args: [{ name: "hours", type: "int", min: 1, max: 72 }], run: ["sh", "-c", "echo order A-1; echo order A-2; echo {{hours}} >/dev/null"] },
    { name: "refund_order", args: [{ name: "order", type: "string", pattern: "[A-Z]-[0-9]+" }], run: ["echo", "refunded", "{{order}}"], write: true },
    { name: "recent_signups", args: [{ name: "days", type: "int", min: 1, max: 30 }], run: ["seq", "1", "{{days}}"] },
  ],
});

const call = (command: string, args: Record<string, unknown>) => ({ mcp: "capability_call", args: { node: "orders-db", command, args } });

const worker = JSON.stringify({
  rules: [
    { match: ["start: read orders"], steps: [call("failed_orders", { hours: 1 }), { text: "Two failed orders." }] },
    { match: ["start: refund"], steps: [call("refund_order", { order: "A-2" }), { text: "Refunded." }] },
  ],
});

test("capability node: Inbox approvals show the call and the node, the node card and detail list its commands and calls", async ({ app, broker }) => {
  const p = await broker.project("Shop");
  await broker.coordinator(coordinator);
  await broker.machine("dev-box", worker);
  const node = await broker.machine("orders-db", '{"rules":[]}', "dev", [], false, [], [], commands);

  // A read: a normal Inbox row with the call in mono and "node · Read"; the detail shows the resolved command.
  await startThread(app, broker, p, "start: read orders");
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row").first();
  await expect(row).toContainText("Shop · start: read orders");
  await expect(row).toContainText("failed_orders(hours: 1)");
  await expect(row).toContainText("orders-db · Read");
  await row.click();
  const d = app.getByTestId("approval-detail");
  const hero = d.getByTestId("action-hero");
  await expect(hero).toContainText("Development · orders-db");
  await expect(hero).toContainText("failed_orders(hours: 1)");
  await expect(hero).toContainText("Read");
  const facts = d.getByTestId("facts");
  await expect(facts).toContainText("hours = 1");
  await expect(facts).toContainText("credential");
  await expect(facts).toContainText("sh -c 'echo order A-1; echo order A-2; echo 1 >/dev/null'");
  await expect(d.getByTestId("always-allow")).toBeVisible();
  await d.getByTestId("approve").click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });

  // A write: Read becomes Write, and it can't be always-allowed.
  await startThread(app, broker, p, "start: refund");
  await app.goto(`${broker.url}/inbox`);
  await app.getByTestId("inbox-row").first().click();
  await expect(d.getByTestId("action-hero")).toContainText('refund_order(order: "A-2")');
  await expect(d.getByTestId("action-hero")).toContainText("Write");
  await expect(d.getByTestId("always-allow")).toHaveCount(0);
  await expect(d.getByTestId("ask-why")).toBeVisible();
  await d.getByTestId("approve").click();
  await expect(app.getByTestId("inbox-row")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });

  // Machines: the node keeps a card with its command count and a Node pill instead of a screen.
  await app.goto(`${broker.url}/machines`);
  const card = app.getByTestId("machine-card").filter({ hasText: "orders-db" });
  await expect(card.getByTestId("node-face")).toHaveText("3 commands");
  await expect(card).toContainText("Node");
  await expect(card).toContainText("Dev · Idle");
  await card.click();
  await expect(app).toHaveURL(new RegExp(`/machines/${node}$`));
  await expect(app.locator(".tbar").first()).toContainText("Node · Dev");
  const nd = app.getByTestId("node-detail");
  const cmds = nd.getByTestId("node-command");
  await expect(cmds).toHaveCount(3);
  await expect(cmds.nth(0)).toContainText("failed_orders(hours)");
  await expect(cmds.nth(0)).toContainText("Read");
  await expect(cmds.nth(1)).toContainText("refund_order(order)");
  await expect(cmds.nth(1)).toContainText("Write");
  const calls = nd.getByTestId("node-call");
  await expect(calls).toHaveCount(2, { timeout: 20_000 });
  await expect(calls.nth(0)).toContainText("start: refund");
  await expect(calls.nth(0)).toContainText("Succeeded · 1 row");
  await expect(calls.nth(1)).toContainText("start: read orders");
  await expect(calls.nth(1)).toContainText("Succeeded · 2 rows");
  await expect(nd).toContainText("All projects");
  await expect(nd).not.toContainText("LIVE");
  await calls.nth(1).click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("agent-text").last()).toHaveText("Two failed orders.");
});
