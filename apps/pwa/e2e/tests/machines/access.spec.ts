import { coordinator, worker } from "../../support/scenarios.ts";
import { type Broker, expect, startThread, test, virtualPasskey } from "../../support/stack.ts";

type Row = { id: string; machines?: string[]; machinesOnce?: string[] };

async function access(b: Broker, project: string): Promise<{ always: string[]; once: string[] }> {
  const r = await b.do<{ projects: { projects: Row[] } }>({ projectList: {} });
  const p = r.projects.projects.find((x) => x.id === project);
  return { always: p?.machines ?? [], once: p?.machinesOnce ?? [] };
}

test("a thread asks before it runs on a machine: the Inbox page answers, the card folds to the answer, and Settings changes it", async ({
  app,
  broker,
}) => {
  broker.asksFirst = true;
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const box = await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: tidy the tests");

  // The thread waits and shows the ask: the machine, and three answers with no way to type one.
  const panel = app.getByTestId("pane").getByTestId("question");
  await expect(panel.getByTestId("question-machine")).toContainText("linux-02");
  await expect(panel.getByTestId("question-machine")).toContainText("Online");
  await expect(panel.getByTestId("question-option")).toHaveText([
    /Allow Once/,
    /Always Allow/,
    /Don't Allow/,
  ]);
  await expect(panel.getByTestId("question-own-words")).toHaveCount(0);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");

  // The Inbox has one row for it, and its page says what the project wants.
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Billing web");
  await expect(row).toContainText("Use linux-02?");
  await expect(row).toContainText("start: tidy the tests");
  await row.click();
  const page = app.getByTestId("machine-page");
  await expect(page.getByTestId("item-title")).toHaveText("Let Billing web use linux-02?");
  await expect(page.getByTestId("machine-status")).toContainText("Online");

  // Don't Allow, then Undo inside the grace period: it still waits.
  await page.getByTestId("machine-deny").click();
  await expect(app.getByTestId("toast")).toContainText("Not allowed");
  await expect(row).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(row).toHaveCount(1);

  // 1 is Allow Once. After the grace period the thread runs there, and the project has the machine for that thread.
  await row.click();
  await expect(page.getByTestId("machine-once")).toBeVisible();
  await app.keyboard.press("1");
  await expect(app.getByTestId("toast")).toContainText("Allowed once");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  await expect.poll(() => access(broker, p)).toEqual({ always: [], once: [box] });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").first().click();
  await expect(app.getByTestId("agent-text").last()).toHaveText("Okay.");

  // The card is one line now: the machine and the answer. A tap shows the options again, read only.
  await expect(panel).toHaveAttribute("data-state", "answered");
  await expect(panel.getByTestId("question-summary")).toHaveText(/linux-02.*Allowed once/);
  await expect(panel.getByTestId("question-option")).toHaveCount(0);
  await panel.getByTestId("question-fold").click();
  await expect(panel.getByTestId("question-option")).toHaveCount(3);
  await expect(panel.getByTestId("question-option").first()).toBeDisabled();
  await panel.getByTestId("question-fold").click();
  await expect(panel.getByTestId("question-option")).toHaveCount(0);

  // Project Settings lists the machines: the coordinator's is fixed, linux-02 is This thread. Ask takes it back.
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("project-name-capsule").click();
  const sheet = app.getByTestId("project-settings");
  await expect(sheet.getByTestId("project-machines")).toContainText("The coordinator runs here");
  await expect(sheet.getByTestId(`access-${box}`)).toHaveValue("once");
  await sheet.getByTestId(`access-${box}`).selectOption("ask");
  await sheet.getByTestId("sheet-primary").click();
  await expect(sheet).toHaveCount(0);
  await expect.poll(() => access(broker, p)).toEqual({ always: [], once: [] });

  // The machine's own page lists the projects that can use it.
  await app.goto(`${broker.url}/machines/${box}`);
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

test("the coordinator asks in the chat, and Always Allow takes your passkey, on the card and in Settings", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker();
  b.asksFirst = true;
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await page.getByTestId("codes-continue").click();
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
  await expect(card.getByTestId("question-answered")).toHaveText("Always allowed");
  await expect(card.getByTestId("question-undo")).toBeVisible();
  await expect(card).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await expect(card.getByTestId("question-undo")).toHaveCount(0);
  await expect.poll(() => access(b, p)).toEqual({ always: [box], once: [] });
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Heard" })).toContainText(
    "linux-02",
  );

  // Settings takes it back, and gives it again: the passkey you just used still counts for two minutes.
  const sheet = page.getByTestId("project-settings");
  const set = async (to: "always" | "ask") => {
    await page.getByTestId("project-name-capsule").click();
    await sheet.getByTestId(`access-${box}`).selectOption(to);
    await sheet.getByTestId("sheet-primary").click();
    await expect(sheet).toHaveCount(0);
  };
  await set("ask");
  await expect.poll(() => access(b, p)).toEqual({ always: [], once: [] });
  await set("always");
  await expect.poll(() => access(b, p)).toEqual({ always: [box], once: [] });
});
