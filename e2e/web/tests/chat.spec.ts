import { coordinator, worker } from "./scenarios.ts";
import { expect, test } from "./stack.ts";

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

test("a decision card answers inline once", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("which account for refunds?");
  await box.press("Enter");
  const d = app.getByTestId("decision");
  await expect(d).toContainText("Which Stripe account is canonical for refunds?");
  // The recommended option is the white one.
  await expect(d.getByRole("button", { name: "acct_1Nx · US" })).toHaveClass(/pri/);
  await d.getByRole("button", { name: "acct_9Qa · EU" }).click();
  await expect(d.getByRole("button", { name: "acct_9Qa · EU" })).toHaveClass(/pri/);
  await expect(d.getByRole("button", { name: "acct_1Nx · US" })).toBeDisabled();
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Using" })).toContainText("acct_9Qa");
});

test("sidebar: actions, projects with icons, project tabs in the toolbar, new project", async ({ app, broker }) => {
  const billing = await broker.project("Billing web");
  await broker.project("Data reports");
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  // Lean sidebar v2.1: actions, then projects only (no sections under them, no thread list).
  for (const a of ["New Project", "Search", "Inbox", "Machines", "Agents", "Credentials"])
    await expect(side.getByRole("link", { name: a, exact: true })).toBeVisible();
  await expect(side.getByTestId("project-row")).toHaveText(["Billing web", "Data reports"]);
  await expect(side.getByTestId("project-row").first().locator("svg")).toBeVisible();
  for (const s of ["Chat", "Threads", "Schedules", "Library"]) await expect(side.getByRole("link", { name: s, exact: true })).toHaveCount(0);
  // Home opens the first project's chat; its pages are tabs centered in the toolbar.
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  const tabs = app.getByTestId("project-tabs");
  await expect(tabs.getByRole("tab", { selected: true })).toHaveText("Chat");
  await tabs.getByRole("tab", { name: "Threads" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${billing}/threads$`));
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  await expect(side.getByTestId("project-row").first()).toHaveAttribute("aria-current", "page");
  // ⌘/Ctrl+3 and 4 switch tabs, 1 goes back to the chat.
  await app.keyboard.press("ControlOrMeta+3");
  await expect(app).toHaveURL(new RegExp(`/p/${billing}/schedules$`));
  await app.keyboard.press("ControlOrMeta+1");
  await expect(app).toHaveURL(new RegExp(`/p/${billing}$`));
  await side.getByRole("link", { name: "Data reports" }).click();
  await expect(app.getByTestId("title")).toHaveText("Data reports");
  // The account menu holds Settings.
  await app.getByTestId("account-menu").click();
  await app.getByTestId("side-settings").click();
  await expect(app).toHaveURL(/\/settings$/);

  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await app.getByTestId("project-env").selectOption("staging");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("title")).toHaveText("Website");
  await expect(side).toContainText("Website");
  const list = await broker.do<{ projects: { projects: { name: string; env: string }[] } }>({ projectList: {} });
  expect(list.projects.projects.find((x) => x.name === "Website")?.env).toBe("staging");
});
