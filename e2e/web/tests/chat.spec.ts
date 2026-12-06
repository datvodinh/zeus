import { coordinator, worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

test("project chat: you write, the coordinator answers and starts a thread with a live card", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("title")).toHaveText("Billing web");

  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: fix Safari checkout");
  await box.press("Enter");
  await expect(app.getByTestId("you-message")).toHaveText("start: fix Safari checkout");
  await expect(box).toHaveValue("");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "On it." })).toBeVisible();

  // The thread card lands inline, and in the inspector while it works.
  const card = app.getByTestId("thread-chip").filter({ hasText: "start: fix Safari checkout" });
  await expect(card).toBeVisible();
  // When the thread finishes, the coordinator reports and the card shows it is done.
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "is done." })).toBeVisible({ timeout: 60_000 });
  await card.click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("title")).toHaveText("start: fix Safari checkout");
});

test("the coordinator's decision is a question panel: recommended, Undo, then answered once", async ({ app, broker }) => {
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
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "for you." })).toHaveText(/On it\. I started start: tagged fix for you\./);
  await tag.click();
  await expect(app).toHaveURL(/\/t\//);
  await expect(app.getByTestId("title")).toHaveText("start: tagged fix");
});

test("sidebar: projects, sections, new project, and counts", async ({ app, broker }) => {
  await broker.project("Billing web");
  await broker.project("Data reports");
  // New Project needs a computer for the coordinator.
  await broker.coordinator(coordinator);
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  await expect(side).toContainText("Billing web");
  await expect(side).toContainText("Data reports");
  // Home opens the chat of the project at the top of the list, the latest one; its sections are listed under it.
  await expect(app.getByTestId("title")).toHaveText("Data reports");
  for (const s of ["Chat", "Artifacts", "Schedules"]) await expect(side.getByRole("link", { name: s, exact: true })).toBeVisible();
  await side.getByRole("link", { name: "Billing web" }).click();
  await expect(app.getByTestId("title")).toHaveText("Billing web");

  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await app.getByTestId("project-env").selectOption("staging");
  await app.getByTestId("make-repository").click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("title")).toHaveText("Website");
  await expect(side).toContainText("Website");
  const list = await broker.do<{ projects: { projects: { name: string; env: string }[] } }>({ projectList: {} });
  expect(list.projects.projects.find((x) => x.name === "Website")?.env).toBe("staging");
});

test("the model capsule in the chat changes the coordinator's agent and model", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const capsule = app.getByTestId("model-capsule");
  await expect(capsule).toBeVisible();
  await capsule.click();
  await expect(app.getByTestId("model-agent").locator("option")).toHaveText(["Claude Code", "Codex", "OpenCode"]);
  await app.getByTestId("model-option").filter({ hasText: "Sonnet" }).click();
  await expect(capsule).toHaveText("Sonnet");
  await app.goto(`${broker.url}/settings/agents`);
  await expect(app.getByTestId("host").first()).toContainText("Sonnet");
});
