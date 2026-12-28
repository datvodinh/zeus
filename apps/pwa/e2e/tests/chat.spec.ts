import { coordinator, worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

test("project chat: you write, the coordinator answers and starts a thread whose row opens it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("project-name-capsule").getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("chat-status")).toHaveText(await broker.repositoryOf(p));

  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: fix Safari checkout");
  await box.press("Enter");
  await expect(app.getByTestId("you-message")).toHaveText("start: fix Safari checkout");
  await expect(box).toHaveValue("");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "On it." })).toBeVisible();

  const row = app.getByTestId("thread-chip").filter({ hasText: "start: fix Safari checkout" });
  await expect(row).toBeVisible();
  // When the thread finishes the coordinator says so. Its line in the chat is its name and nothing more.
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "is done." })).toBeVisible({
    timeout: 60_000,
  });
  await expect(row).toHaveText("start: fix Safari checkout");
  await row.click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("thread-page").getByTestId("title")).toHaveText("start: fix Safari checkout");
});

test("a long chat that opens with a question shows its last line above the question", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill(Array.from({ length: 40 }, (_, i) => `Line ${i + 1}`).join("\n"));
  await box.press("Enter");
  await expect(app.getByTestId("coordinator-message")).toHaveCount(1);
  await box.fill("which account for refunds?");
  await box.press("Enter");
  await expect(app.getByTestId("question-option")).toHaveCount(2);
  await app.reload();
  await expect(app.getByTestId("question-option")).toHaveCount(2);
  const above = async () => {
    const line = await app.getByTestId("you-message").last().boundingBox();
    const asked = await app.getByTestId("question").boundingBox();
    return !!line && !!asked && line.y > 0 && line.y + line.height <= asked.y;
  };
  await app.waitForTimeout(500);
  expect(await above()).toBe(true);
});

test("the coordinator's decision stands over the message box: Undo opens it again, then it is answered once", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("which account for refunds?");
  await box.press("Enter");
  const asked = app.getByTestId("question");
  const options = asked.getByTestId("question-option");
  await expect(asked).toContainText("Which Stripe account is canonical for refunds?");
  await expect(options).toHaveCount(2);
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await expect(app.getByTestId("tail")).toHaveCount(0);

  // Undo inside the 5 seconds opens it again.
  await options.filter({ hasText: "acct_1Nx · US" }).click();
  await expect(asked).toHaveAttribute("data-state", "held");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await asked.getByTestId("question-undo").click();
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await options.filter({ hasText: "acct_9Qa · EU" }).click();
  await expect(asked.getByTestId("question-answered")).toHaveText("acct_9Qa · EU");
  await expect(asked).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Using" })).toContainText("acct_9Qa");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);

  // What was asked and what you said stay as two messages; a press on the question shows what was offered.
  const fold = asked.getByTestId("question-fold");
  await expect(fold).toHaveAttribute("aria-expanded", "false");
  await fold.click();
  await expect(fold).toHaveAttribute("aria-expanded", "true");
  await expect(asked.getByText("acct_1Nx · US")).toBeVisible();
  await expect(options).toHaveCount(0);
});

test("the coordinator names a thread inline: a live tag that opens it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: tagged fix");
  await box.press("Enter");
  const tag = app.getByTestId("coordinator-message").getByTestId("thread-tag");
  await expect(tag).toHaveText("start: tagged fix");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "for you." })).toHaveText(
    /On it\. I started start: tagged fix for you\./,
  );
  await tag.click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("thread-page").getByTestId("title")).toHaveText("start: tagged fix");
});

test("the icons at the edge, the projects by name beside them, and New Project with a look of its own", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.project("Data reports");
  // New Project needs a machine for the coordinator.
  await broker.coordinator(coordinator);
  // With no project opened before on this browser, Home opens the one at the top of the list, the latest one.
  await app.goto(broker.url);
  await app.evaluate(() => localStorage.removeItem("lastProject"));
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  const title = app.getByTestId("project-name-capsule").getByTestId("title");
  await expect(side.getByTestId("project-row").locator(".t-strong")).toHaveText([
    "Data reports",
    "Billing web",
  ]);
  await expect(title).toHaveText("Data reports");
  await expect(side.getByTestId("project-row").first()).toHaveAttribute("aria-current", "page");
  for (const id of [
    "side-chats",
    "side-inbox",
    "side-schedules",
    "side-machines",
    "side-agents",
    "side-keys",
    "side-search",
    "side-account",
  ])
    await expect(app.getByTestId("places").getByTestId(id)).toBeVisible();
  await side.getByTestId("project-row").filter({ hasText: "Billing web" }).click();
  await expect(title).toHaveText("Billing web");

  // The name, a hat and a color for its Glass, then Start; its code is a new repository named after it.
  await app.getByTestId("new-project").click();
  const sheet = app.getByTestId("new-project-sheet");
  await sheet.getByTestId("project-name").fill("Website");
  await expect(sheet.getByTestId("project-code")).toContainText("acme/website");
  await sheet.getByTestId("project-look").click();
  await sheet.getByTestId("look-chef").click();
  await sheet.getByTestId("tint-mint").click();
  await sheet.getByTestId("sheet-back").click();
  await sheet.getByTestId("sheet-primary").click();
  await expect(title).toHaveText("Website");
  await expect(side).toContainText("Website");
  const list = await broker.do<{ projects: { projects: { name: string; avatar: string }[] } }>({
    projectList: {},
  });
  expect(list.projects.projects.find((x) => x.name === "Website")?.avatar).toMatch(/^chef\.mint(\.|$)/);
});

test("the model button in the message box changes the agent and the model of the project's chat", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const model = app.getByTestId("model-capsule");
  await expect(model).toBeVisible();
  await model.click();
  const picks = app.getByTestId("model-popover");
  await expect(picks.getByTestId("model-agent").locator("option")).toHaveText([
    "Claude Code",
    "Codex",
    "OpenCode",
  ]);
  await picks.getByTestId("model-option").filter({ hasText: "Sonnet" }).click();
  await expect(picks).toHaveCount(0);
  await expect(model).toHaveText("Sonnet");
  // The box shows the pick before it is saved, and a page that is left at once can take the request with it.
  const saved = () =>
    broker.do<{ settings: { coordinatorHosts: { model?: string }[] } }>({ settingsGet: {} });
  await expect.poll(async () => (await saved()).settings.coordinatorHosts[0]?.model).toBe("sonnet");
  await app.reload();
  await expect(model).toHaveText("Sonnet");
});
