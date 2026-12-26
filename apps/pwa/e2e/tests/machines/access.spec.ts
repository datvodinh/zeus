import type { Page } from "@playwright/test";
import { coordinator, worker } from "../../support/scenarios.ts";
import { type Broker, expect, startThread, test, virtualPasskey } from "../../support/stack.ts";

type Row = { id: string; machines?: string[]; machinesOnce?: string[] };

async function access(b: Broker, project: string): Promise<{ always: string[]; once: string[] }> {
  const r = await b.do<{ projects: { projects: Row[] } }>({ projectList: {} });
  const p = r.projects.projects.find((x) => x.id === project);
  return { always: p?.machines ?? [], once: p?.machinesOnce ?? [] };
}

/** The project's settings, at the machines it can use. */
async function openMachines(app: Page) {
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-machines").click();
}

test("a thread asks before it runs on a machine: the Inbox answers, the question folds to the answer, and the project's settings change it", async ({
  app,
  broker,
}) => {
  broker.asksFirst = true;
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const box = await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: tidy the tests");

  // The thread waits and its chat asks: the machine, and three answers with no way to type one.
  const asks = app.getByTestId("question");
  await expect(asks.getByTestId("question-machine")).toHaveText("linux-02, Linux, online");
  await expect(asks.getByTestId("question-option")).toHaveText([
    /^Allow Once/,
    /^Always Allow/,
    /^Don’t Allow/,
  ]);
  await expect(asks.getByTestId("question-text")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");

  // The Inbox has one row for it, open beside the list.
  await app.getByTestId("side-inbox").click();
  const row = app.getByTestId("inbox-row");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Billing web");
  await expect(row).toContainText("Use linux-02 for this project?");
  const open = app.getByTestId("approval-detail");
  await expect(open.getByTestId("item-title")).toHaveText("Use linux-02 for this project?");
  await expect(open.getByTestId("question-machine")).toContainText("online");

  // Don't Allow, then Undo while it still waits: it asks again.
  await open.getByRole("button", { name: /^Don’t Allow/ }).click();
  await expect(app.getByTestId("toast")).toContainText("Not allowed");
  await expect(row).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(row).toHaveCount(1);

  // 1 is Allow Once. When Undo is over the thread runs there, and the project has the machine for that thread.
  await expect(open.getByTestId("question-option")).toHaveCount(3);
  await app.keyboard.press("1");
  await expect(app.getByTestId("toast")).toContainText("Allowed once");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await expect.poll(() => access(broker, p), { timeout: 15_000 }).toEqual({ always: [], once: [box] });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").first().click();
  const feed = app.getByTestId("thread-feed");
  await expect(feed.getByTestId("agent-text").last()).toHaveText("Okay.");

  // The question is a line with its answer now. A press shows what was offered, only to read.
  const asked = feed.getByTestId("question");
  await expect(asked).toHaveAttribute("data-state", "answered");
  await expect(asked.getByTestId("question-answered")).toHaveText("Allow Once");
  const fold = asked.getByTestId("question-fold");
  await expect(fold).toHaveAttribute("aria-expanded", "false");
  await fold.click();
  await expect(fold).toHaveAttribute("aria-expanded", "true");
  await expect(asked.getByText("Always Allow")).toBeVisible();
  await expect(asked.getByTestId("question-option")).toHaveCount(0);

  // The project's settings list the machines: its own is fixed, linux-02 is This thread. Ask takes it back.
  await openMachines(app);
  await expect(app.getByTestId("project-access")).toContainText("Runs this project");
  await expect(app.getByTestId(`access-${box}`)).toHaveValue("once");
  await app.getByTestId(`access-${box}`).selectOption("ask");
  await expect.poll(() => access(broker, p)).toEqual({ always: [], once: [] });

  // The machine's own page lists the projects that can use it.
  await app.goto(`${broker.url}/machines/${box}`);
  await app.getByTestId("machine-reach").click();
  await expect(app.getByTestId("machine-projects")).toContainText("Billing web");
  await expect(app.getByTestId(`access-${p}`)).toHaveValue("ask");
});

const asking = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "use linux-02"],
      steps: [{ mcp: "request_machine", args: { machines: ["linux-02"] } }],
    },
    {
      match: ["decision.answered"],
      steps: [{ mcp: "post_message", args: { text: "Heard. {{env.text}}" } }],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

test("the project asks in the chat, and Always Allow takes your passkey, there and in its settings", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker();
  b.asksFirst = true;
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("claim-passkey").click();
  await page.getByTestId("codes-saved").click();
  await b.adopt(context);
  const p = await b.project("Billing web");
  await b.coordinator(asking);
  const box = await b.machine("linux-02", worker);

  await page.goto(`${b.url}/p/${p}`);
  const say = page.getByRole("textbox", { name: "Message" });
  await say.fill("use linux-02 for the tests");
  await say.press("Enter");
  const card = page.getByTestId("question");
  await expect(card.getByTestId("question-machine")).toContainText("linux-02");
  await expect(card.getByTestId("question-option").first()).toContainText("The next thread only");

  const stepped = page.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await card.getByRole("button", { name: /Always Allow/ }).click();
  await stepped;
  await expect(card.getByTestId("question-answered")).toHaveText("Always Allow");
  await expect(card.getByTestId("question-undo")).toBeVisible();
  await expect(card).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await expect(card.getByTestId("question-undo")).toHaveCount(0);
  await expect.poll(() => access(b, p)).toEqual({ always: [box], once: [] });
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Heard" })).toContainText(
    "linux-02",
  );

  // The settings take it back, and give it again: the passkey you just used still counts for two minutes.
  await openMachines(page);
  await page.getByTestId(`access-${box}`).selectOption("ask");
  await expect.poll(() => access(b, p)).toEqual({ always: [], once: [] });
  await page.getByTestId(`access-${box}`).selectOption("always");
  await expect.poll(() => access(b, p)).toEqual({ always: [box], once: [] });
});
