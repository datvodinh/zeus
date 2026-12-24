import type { Page } from "@playwright/test";
import { coordinator, worker } from "../support/scenarios.ts";
import { type Broker, expect, test } from "../support/stack.ts";

async function newSchedule(app: Page, broker: Broker, project: string, name: string, script: string) {
  await app.goto(`${broker.url}/p/${project}/schedules`);
  await app.getByTestId("new-schedule").click();
  const sheet = app.getByTestId("new-schedule-sheet");
  // The sheet sits over the whole window, not clipped by the pane it was opened from.
  await expect(sheet).toBeInViewport({ ratio: 1 });
  await sheet.getByTestId("schedule-options").click();
  await sheet.getByTestId("schedule-name").fill(name);
  await sheet.getByTestId("schedule-kind").selectOption("script");
  await sheet.getByTestId("schedule-what").fill(script);
  await sheet.getByTestId("schedule-when").selectOption("every");
  await sheet.getByRole("combobox", { name: "Every" }).selectOption("1h");
  await sheet.getByTestId("sheet-primary").click();
}

const pick = async (app: Page, item: string) => {
  await app.getByTestId("schedule-more").click();
  await app.getByTestId(item).click();
};

test("a script schedule: save, Run Now, the run's log, pause and resume, delete", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, [], true);
  await newSchedule(app, broker, p, "Nightly backup", "echo backup-ok && echo 3 files");
  await expect(app.getByTestId("toast")).toContainText("Nightly backup is scheduled");
  const d = app.getByTestId("schedule-detail");
  await expect(d.getByTestId("title")).toHaveText("Nightly backup");
  await expect(d).toContainText("echo backup-ok");

  await d.getByTestId("run-now").click();
  const run = d.getByTestId("run-row").first();
  await expect(run).toBeVisible();
  await run.click();
  const log = app.getByTestId("run-log");
  await expect(log).toContainText("Done", { timeout: 30_000 });
  await expect(log).toContainText("backup-ok");
  await expect(log).toContainText("3 files");
  await log.getByTestId("back").click();

  await pick(app, "pause");
  await expect(d.getByTestId("resume")).toBeVisible();
  // Back in the list, the row's own menu resumes it.
  await d.getByTestId("back").click();
  const row = app.getByTestId("schedule-row");
  await expect(row).toContainText("Paused");
  await row.click({ button: "right" });
  await app.getByTestId("hold-resume").click();
  await expect(row).not.toContainText("Paused");
  await row.click();
  await expect(d.getByTestId("run-now")).toBeVisible();

  // Gone at once; Undo brings it back while it waits.
  await pick(app, "delete");
  await expect(row).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(row).toHaveCount(1);
  await row.click();
  await pick(app, "delete");
  await expect(app.getByTestId("schedules-empty")).toBeVisible();
});

test("a failing script shows its exit code and the project's chat hears about it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, [], true);
  await newSchedule(app, broker, p, "Check links", "echo broken-link >&2; exit 3");
  await app.getByTestId("run-now").click();
  const run = app.getByTestId("run-row").first();
  await expect(run).toContainText("Failed, exit 3", { timeout: 30_000 });
  await run.click();
  await expect(app.getByTestId("run-log")).toContainText("broken-link");
  // The project's chat says so, with the log one press away.
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("chat-feed")).toContainText("Check links failed (exit 3).");
  await app.getByTestId("output-chip").filter({ hasText: "Log" }).last().click();
  await expect(app.getByTestId("run-log")).toContainText("broken-link");
});

test("an hour's mark in the Agenda steps aside only when the time now would stand on it", async ({
  app,
  broker,
}) => {
  await app.clock.setFixedTime(new Date(new Date().setHours(10, 40, 0, 0)));
  const p = await broker.project("Billing web");
  await newSchedule(app, broker, p, "Nightly backup", "echo backup-ok");
  await app.goto(`${broker.url}/schedules`);
  const marks = app.getByTestId("agenda").locator(".thead .track b:not(.is)");
  const shown = () =>
    marks.evaluateAll((all) => all.filter((b) => b.clientWidth > 0).map((b) => b.textContent));
  await expect.poll(shown).toEqual(["12", "6", "6"]);
  await app.setViewportSize({ width: 1900, height: 860 });
  await expect.poll(shown).toEqual(["12", "6", "12", "6"]);
});

// A schedule is a file in the project's repository: saving one in the app commits .zeus/schedules/<name>.yaml to
// the integration branch, pausing it commits its state, and deleting it removes the file.
test("saving, pausing and deleting a schedule commits its file", async ({
  page: app,
  context,
  newBroker,
}) => {
  const broker = await newBroker({ args: ["-pull-poll", "1s"] });
  await broker.signIn(context);
  const p = await broker.project("Billing web");
  const repo = await broker.repositoryOf(p);
  const path = ".zeus/schedules/nightly-backup.yaml";
  const file = () => broker.fileOn(repo, "zeus/integration", path);
  await newSchedule(app, broker, p, "Nightly backup", "echo backup-ok");
  await expect(app.getByTestId("toast")).toContainText("Nightly backup is scheduled");
  await expect.poll(file, { timeout: 20_000 }).toContain("run: echo backup-ok");
  expect(await file()).toContain("every: 1h");

  await pick(app, "pause");
  await expect(app.getByTestId("resume")).toBeVisible();
  await expect.poll(file, { timeout: 20_000 }).toContain("state: paused");

  await pick(app, "delete");
  await expect.poll(file, { timeout: 20_000 }).toBe("");
});
