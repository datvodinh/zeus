// The phone's tab bar copies the iPhone's: Projects, Inbox, Agenda and Machines as icons with Search beside them;
// a project's threads, files and schedules behind its chat; Connections behind Agents, on Machines.
import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use(MOVES);

test("four tabs as icons with the Inbox's count, and Search beside them", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await app.goto(broker.url);
  const bar = app.getByTestId("tab-bar");
  await expect(bar.getByRole("navigation").getByRole("button")).toHaveCount(4);
  await expect(bar.getByRole("button", { name: "Inbox, 1 waiting" })).toBeVisible();
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await expect(app.getByTestId("open-search")).toBeVisible();

  await bar.getByRole("button", { name: "Agenda" }).tap();
  await expect(app).toHaveURL(/\/schedules$/);
  await expect(app.getByTestId("agenda-empty")).toContainText("Nothing is scheduled");
  await bar.getByRole("button", { name: /^Inbox/ }).tap();
  await expect(app.getByTestId("approval-detail").getByTestId("item-title")).toHaveText("Push the branch");
  await bar.getByRole("button", { name: "Projects" }).tap();
  await expect(app.getByTestId("title")).toHaveText("Projects");
});

test("Search finds projects and threads, and /search opens it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await app.goto(broker.url);
  await app.getByTestId("open-search").tap();
  await expect(app).toHaveURL(/\/search$/);
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
  const field = app.getByRole("searchbox", { name: "Search" });
  await expect(field).toBeFocused();
  await field.fill("data");
  await expect(app.getByTestId("search-project")).toHaveCount(1);
  await expect(app.getByTestId("search-project")).toContainText("Data reports");
  await field.fill("safari");
  await app.getByTestId("search-thread").tap();
  await expect(app.getByTestId("title")).toHaveText("start: fix Safari checkout");

  await app.goto(`${broker.url}/search`);
  await expect(field).toBeFocused();
  await app.getByTestId("search-close").tap();
  await expect(app.getByTestId("tab-bar")).toBeVisible();
});

test("the chat's button opens the project's threads, files and schedules; /library opens Projects", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  const page = app.getByTestId("overview");
  await expect(page.getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
  await expect(page.getByTestId("thread-card")).toContainText("start: fix the button");
  await expect(page.getByRole("button", { name: "New thread" })).toBeVisible();

  await page.getByTestId("overview-files").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  await expect(page.getByTestId("files-root").getByTestId("file-folder")).toHaveText([/^Memory/]);
  await expect(page.getByTestId("add-file")).toHaveCount(1);
  await page.getByTestId("overview-schedules").tap();
  await expect(page.getByTestId("schedules-empty")).toBeVisible();
  await page.getByRole("button", { name: "New Schedule" }).tap();
  await expect(app.getByTestId("new-schedule-sheet")).toBeVisible();
  await app.goto(`${broker.url}/p/${p}/threads`);
  await page.getByTestId("back").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));

  await app.goto(`${broker.url}/library`);
  await expect(app).toHaveURL(new RegExp(`${broker.url}/$`));
  await expect(app.getByTestId("title")).toHaveText("Projects");
});

test("Machines has the machines and the agents, with Connections behind them; Settings has none of these", async ({
  app,
  broker,
}) => {
  await broker.machine("linux-02", worker);
  await broker.project("Billing web");
  await app.goto(broker.url);
  await app.getByTestId("tab-bar").getByRole("button", { name: "Machines" }).tap();
  await expect(app.getByTestId("machine-card").filter({ hasText: "linux-02" })).toBeVisible();
  await app.getByTestId("machines-tab-agents").tap();
  await expect(app).toHaveURL(/\/machines\/agents$/);
  await expect(app.getByTestId("agent-row").filter({ hasText: "Claude Code" })).toBeVisible();
  await app.getByTestId("open-connections").tap();
  await expect(app.getByTestId("title")).toHaveText("Connections");
  await app.getByTestId("back").tap();
  await expect(app).toHaveURL(/\/machines\/agents$/);

  await app.getByTestId("open-settings").tap();
  const settings = app.getByTestId("settings-phone");
  await expect(settings.getByRole("heading", { level: 1 })).toHaveText("Dana");
  for (const page of ["accounts", "notifications", "approvals", "network", "backup", "advanced"])
    await expect(settings.getByTestId(`go-${page}`)).toBeVisible();
  for (const row of ["go-machines", "go-agents", "go-connections"])
    await expect(settings.getByTestId(row)).toHaveCount(0);
  await settings.getByTestId("go-accounts").tap();
  await expect(app.getByTestId("settings-accounts")).toContainText("Passkeys");
});

test("a face comes with its page, and what leaves the top bar leaves no blur over the next one", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(broker.url);
  const face = app.getByTestId("project-card").getByTestId("glass").locator("canvas");
  await expect(face).toHaveCSS("opacity", "1");
  await app.getByTestId("tab-bar").getByRole("button", { name: "Agenda" }).tap();
  await expect(app.getByTestId("agenda-empty")).toBeVisible();
  const seen = await app.evaluate(async () => {
    document.querySelector<HTMLElement>('[data-testid="tab-bar"] [aria-label="Projects"]')?.click();
    await new Promise(requestAnimationFrame);
    return [...document.querySelectorAll('[data-testid="project-card"] canvas')].map(
      (e) => getComputedStyle(e).opacity,
    );
  });
  expect(seen).toEqual(["1"]);

  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("project-name-capsule")).toBeVisible();
  const blur = await app.evaluate(async () => {
    document.querySelector<HTMLElement>('[data-testid="project-name-capsule"]')?.click();
    const old = "::view-transition-old(nav-mid)";
    while (!document.getAnimations().some((a) => (a.effect as KeyframeEffect).pseudoElement === old))
      await new Promise(requestAnimationFrame);
    return getComputedStyle(document.documentElement, "::view-transition-group(nav-mid)").backdropFilter;
  });
  expect(blur).toBe("none");
});

test("a tab's page that was left fades out under the next one, out of reach: no empty frame between them", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("thread-card")).toContainText("start: fix the button");
  const left = await app.evaluate(async () => {
    document.querySelector<HTMLElement>('[data-testid="overview-files"]')?.click();
    await new Promise(requestAnimationFrame);
    await new Promise(requestAnimationFrame);
    const el = document.querySelector<HTMLElement>(".tabbody.left");
    return { words: el?.textContent ?? "", inert: el?.inert, high: el?.offsetHeight ?? 0 };
  });
  expect(left.words).toContain("start: fix the button");
  expect(left.inert).toBe(true);
  expect(left.high).toBeGreaterThan(40);
  await expect(app.locator(".tabbody")).toHaveCount(1);
  await expect(app.getByTestId("files-root")).toBeVisible();
});
