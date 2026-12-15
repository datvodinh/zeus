import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("a computer step in the line of calls shows the screen as it was, Back to Live goes back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen steps");

  const pane = app.getByTestId("pane");
  const line = pane.getByTestId("calls-line");
  await expect(line).toHaveText("Looked at the screen, clicked 1 time, typed 1 time", { timeout: 60_000 });
  await expect(pane.getByTestId("screen-strip")).toBeVisible();

  const panel = app.getByTestId("calls-panel");
  const rows = panel.locator('[data-testid="call-row"][data-kind="computer"]');
  await line.click();
  await expect(rows).toHaveText([
    /Looked at the screen/,
    /Clicked \(300, 230\)/,
    /Typed “hello from the agent”/,
  ]);
  await rows.filter({ hasText: "Clicked (300, 230)" }).click();
  await expect(panel).toHaveCount(0);
  const pic = pane.getByTestId("step-picture");
  await expect(pic).toContainText("Click (300, 230)");
  await expect(pic).toContainText("focus the field");
  await expect(pane.getByTestId("screen-strip")).toHaveCount(0);
  const img = pic.getByRole("img");
  await expect(img).toHaveAttribute("src", /^\/v1\/threads\/[^/]+\/steps\/\d+$/);
  await expect.poll(() => img.evaluate((i: HTMLImageElement) => i.naturalWidth)).toBe(1280);

  await pic.getByTestId("back-to-live").click();
  await expect(pic).toHaveCount(0);
  await expect(pane.getByTestId("screen-strip")).toBeVisible();

  // A picture that is gone (its blobs deleted) answers 404: the step keeps its words.
  await app.route("**/v1/threads/*/steps/*", (r) =>
    r.fulfill({ status: 404, body: "no screenshot for this step" }),
  );
  await line.click();
  await rows.filter({ hasText: "Typed “hello from the agent”" }).click();
  await expect(pic).toContainText("Type “hello from the agent”");
  await expect(pic.getByRole("img")).toHaveCount(0);
});
