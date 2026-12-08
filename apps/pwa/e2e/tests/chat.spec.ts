import { coordinator, worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

test("project chat: you write, the coordinator answers and starts a thread with a live card", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("project-title")).toHaveText("Billing web");
  await expect(app.getByTestId("chat-status")).toContainText("All quiet");

  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: fix Safari checkout");
  await box.press("Enter");
  await expect(app.getByTestId("you-message")).toHaveText("start: fix Safari checkout");
  await expect(box).toHaveValue("");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "On it." })).toBeVisible();

  // The thread lands inline as its connector line, and the status line counts it while it works.
  const card = app.getByTestId("thread-chip").filter({ hasText: "start: fix Safari checkout" });
  await expect(card).toBeVisible();
  // When the thread finishes, the coordinator reports and the card shows it is done.
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "is done." })).toBeVisible({
    timeout: 60_000,
  });
  await card.click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("title")).toHaveText("start: fix Safari checkout");
});

test("the coordinator's decision is a question panel: recommended, Undo, then answered once", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("which account for refunds?");
  await box.press("Enter");
  const d = app.getByTestId("question");
  await expect(d).toContainText("Which Stripe account is canonical for refunds?");
  await expect(d.getByTestId("question-option").first()).toContainText("Recommended");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  // Undo inside the 5 seconds keeps it open.
  await d.getByRole("button", { name: /acct_1Nx · US/ }).click();
  await d.getByTestId("question-undo").click();
  await expect(d).toHaveAttribute("data-state", "open");
  await d.getByRole("button", { name: /acct_9Qa · EU/ }).click();
  await expect(d.getByTestId("question-answered")).toBeVisible();
  await expect(d).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await expect(d.getByRole("button", { name: /acct_9Qa · EU/ })).toHaveAttribute("aria-pressed", "true");
  await expect(d.getByRole("button", { name: /acct_1Nx · US/ })).toBeDisabled();
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Using" })).toContainText("acct_9Qa");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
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
  await expect(app.getByTestId("title")).toHaveText("start: tagged fix");
});

test("sidebar: Inbox, Schedules, Machines, the projects as chat rows, and New Project", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.project("Data reports");
  // New Project needs a computer for the coordinator.
  await broker.coordinator(coordinator);
  // With no project opened before on this browser, Home opens the one at the top of the list, the latest one.
  await app.goto(broker.url);
  await app.evaluate(() => localStorage.removeItem("lastProject"));
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  await expect(side.getByTestId("project-row")).toHaveText([/Data reports/, /Billing web/]);
  await expect(app.getByTestId("project-title")).toHaveText("Data reports");
  await expect(side.getByTestId("project-row").first()).toHaveAttribute("aria-current", "page");
  for (const id of ["side-search", "side-inbox", "side-schedules", "side-machines", "side-account"])
    await expect(side.getByTestId(id)).toBeVisible();
  await side.getByTestId("project-row").filter({ hasText: "Billing web" }).click();
  await expect(app.getByTestId("project-title")).toHaveText("Billing web");

  // New Project: the name, a Mochi and its fill, the repository, then Create.
  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await app.getByTestId("look-chef").click();
  await app.getByTestId("tone-3").click();
  await app.getByTestId("make-repository").click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("project-title")).toHaveText("Website");
  await expect(side).toContainText("Website");
  const list = await broker.do<{ projects: { projects: { name: string; avatar: string }[] } }>({
    projectList: {},
  });
  expect(list.projects.projects.find((x) => x.name === "Website")?.avatar).toBe("chef-3");

  // The capsule opens the project's page, where its environment changes.
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-env").selectOption("staging");
  await expect
    .poll(async () => {
      const l = await broker.do<{ projects: { projects: { name: string; env: string }[] } }>({
        projectList: {},
      });
      return l.projects.projects.find((x) => x.name === "Website")?.env;
    })
    .toBe("staging");
});

test("the model capsule in the chat changes the coordinator's agent and model", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const capsule = app.getByTestId("model-capsule");
  await expect(capsule).toBeVisible();
  await capsule.click();
  await expect(app.getByTestId("model-agent").locator("option")).toHaveText([
    "Claude Code",
    "Codex",
    "OpenCode",
  ]);
  await app.getByTestId("model-option").filter({ hasText: "Sonnet" }).click();
  await expect(capsule).toHaveText("Sonnet");
  await app.goto(`${broker.url}/machines/agents`);
  await expect(app.getByTestId("host").first()).toContainText("Sonnet");
});
