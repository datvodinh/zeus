import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use(MOVES);

test("the icons at the edge as on the Mac: Agents and Keys have theirs, Settings opens from the account, old addresses still work", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(broker.url);
  const places = app.getByTestId("places");
  await expect(app.getByTestId("side-projects").getByTestId("project-row")).toContainText("Billing web");

  await places.getByTestId("side-machines").click();
  await expect(app).toHaveURL(/\/machines$/);
  await expect(
    app.getByTestId("machines-page").getByTestId("machine-card").filter({ hasText: "linux-02" }),
  ).toBeVisible();

  // The plus at the window's edge adds a machine.
  await app.getByTestId("machines-page").getByTestId("add-machine").click();
  await expect(app.getByTestId("pair-command")).toBeVisible();
  await app.keyboard.press("Escape");

  await places.getByTestId("side-keys").click();
  await expect(app).toHaveURL(/\/machines\/connections$/);
  await expect(app.getByTestId("connections-empty")).toBeVisible();
  await places.getByTestId("side-agents").click();
  await expect(app).toHaveURL(/\/machines\/agents$/);
  await expect(app.getByTestId("agent-list").getByTestId("agent-row").first()).toBeVisible();

  // Settings opens over the page from the account's face.
  await places.getByTestId("side-account").click();
  await expect(app.getByTestId("settings")).toBeVisible();
  await app.getByTestId("go-appearance").click();
  await expect(app).toHaveURL(/\/settings\/appearance$/);
  await expect(app.getByRole("combobox", { name: "Quiet hours" })).toBeVisible();
  await app.keyboard.press("Escape");
  await expect(app.getByTestId("settings")).toHaveCount(0);
  await expect(app).toHaveURL(/\/machines\/agents$/);

  // Addresses from before open the pages that took their place.
  for (const [old, now] of [
    ["/workers", /\/machines$/],
    ["/connections", /\/machines\/connections$/],
    ["/machines/credentials", /\/machines\/connections$/],
    ["/settings/agents", /\/machines\/agents$/],
  ] as const) {
    await app.goto(`${broker.url}${old}`);
    await expect(app).toHaveURL(now);
  }

  // Add a Machine by its address, on a fresh page: the machines already there don't count as the new one.
  await app.goto(`${broker.url}/machines/new`);
  await expect(app.getByTestId("pair-command")).toBeVisible();
  await expect(app).toHaveURL(/\/machines\/new$/);
});

test("a project's Files stand beside its chat, and its old Outputs and Library addresses open them", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await broker.upload(p, "notes.md", { text: "# Refund rules" });

  await app.goto(`${broker.url}/p/${p}/threads`);
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("thread-card")).toContainText("start: fix the button");
  await app.getByTestId("overview-files").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  await expect(pane.getByTestId("files-root").getByTestId("file-folder").first()).toContainText("From you");
  await expect(app.getByTestId("chat-feed")).toBeVisible();

  for (const old of ["outputs", "library", "artifacts"]) {
    await app.goto(`${broker.url}/p/${p}/${old}`);
    await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
    await expect(app.getByTestId("overview-files")).toHaveAttribute("aria-selected", "true");
  }
});
