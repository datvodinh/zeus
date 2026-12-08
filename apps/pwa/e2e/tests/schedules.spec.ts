import type { Page } from "@playwright/test";
import { coordinator, worker } from "../support/scenarios.ts";
import { type Broker, expect, test } from "../support/stack.ts";

async function newSchedule(
  app: Page,
  broker: Broker,
  project: string,
  name: string,
  script: string,
  env = "dev",
) {
  await app.goto(`${broker.url}/p/${project}/schedules`);
  await app.getByTestId("new-schedule").click();
  // The sheet sits over the whole window, not clipped by the pane it was opened from.
  await expect(app.getByTestId("schedule-name")).toBeInViewport({ ratio: 1 });
  await app.getByTestId("schedule-name").fill(name);
  await app.getByTestId("schedule-what").fill(script);
  await app.getByTestId("schedule-when").selectOption("every");
  await app.getByRole("combobox", { name: "Every" }).selectOption("1h");
  await app.getByTestId("schedule-env").selectOption(env);
  await app.getByTestId("sheet-primary").click();
}

test("a script schedule: save, Run Now, the run's log, pause and resume, delete", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, "dev", [], true);
  await newSchedule(app, broker, p, "Nightly backup", "echo backup-ok && echo 3 files");
  await expect(app.getByTestId("toast")).toContainText("Schedule saved");
  const d = app.getByTestId("schedule-detail");
  await expect(d).toContainText("Nightly backup");
  await expect(d).toContainText("echo backup-ok");
  await expect(d).toContainText("Dev");
  await expect(app.getByTestId("schedule-row")).toContainText("Nightly backup");

  await app.getByTestId("run-now").click();
  const run = app.getByTestId("run-row").first();
  await expect(run).toContainText("Succeeded", { timeout: 30_000 });
  await run.click();
  await expect(app.getByTestId("run-log")).toContainText("backup-ok");
  await expect(app.getByTestId("run-log")).toContainText("3 files");
  await app.getByRole("button", { name: "Back" }).last().click();

  await app.getByTestId("pause").click();
  await expect(app.getByTestId("resume")).toBeVisible();
  // Back in the Overview, the row's switch resumes it.
  await app.getByTestId("pane").getByRole("button", { name: "Back" }).click();
  const row = app.getByTestId("pane").getByTestId("schedule-row");
  await expect(row).toContainText("Paused");
  await row.getByRole("switch").click();
  await row.click();
  await expect(app.getByTestId("pause")).toBeVisible();

  await app.getByTestId("delete").click();
  await app.getByTestId("delete-confirm").click();
  await expect(app.getByTestId("schedule-row")).toHaveCount(0);
});

test("a failing script shows its exit code and the coordinator hears about it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker, "dev", [], true);
  await newSchedule(app, broker, p, "Check links", "echo broken-link >&2; exit 3");
  await app.getByTestId("run-now").click();
  const run = app.getByTestId("run-row").first();
  await expect(run).toContainText("Failed · exit 3", { timeout: 30_000 });
  await expect(app.getByTestId("schedule-row")).toContainText("Failed");
  await run.click();
  await expect(app.getByTestId("run-log")).toContainText("broken-link");
  // The project chat says so, with the log one tap away.
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("chat-feed")).toContainText("Check links failed (exit 3).");
  await app.getByTestId("output-chip").filter({ hasText: "Log" }).last().click();
  await expect(app.getByTestId("run-log")).toContainText("broken-link");
});

test("a production schedule is active at once and runs", async ({ app, broker }) => {
  const p = await broker.project("Payments", { env: "prod" });
  await broker.coordinator(coordinator);
  await broker.machine("prod-01", worker, "prod", [], true);

  await newSchedule(app, broker, p, "Rotate logs", "echo rotated", "prod");
  await expect(app.getByTestId("toast")).toContainText("Schedule saved");
  await expect(app.getByTestId("schedule-row")).not.toContainText("Waiting for approval");
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0);
  await app.getByTestId("run-now").click();
  await expect(app.getByTestId("run-row").first()).toContainText("Succeeded", { timeout: 30_000 });
});
