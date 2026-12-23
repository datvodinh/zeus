import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("a step on a screen shows the screen as it was; without its picture it keeps its words", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen steps");

  const pane = app.getByTestId("pane");
  const line = pane.getByTestId("calls-line");
  await expect(line).toHaveText("Ran 3 steps", { timeout: 60_000 });
  await expect(pane.getByTestId("screen-strip")).toBeVisible();

  const rows = pane.locator('[data-testid="call-row"][data-kind="computer"]');
  await line.click();
  await expect(rows).toHaveText([
    /^Looked at the screen/,
    /^Clicked at 300, 230/,
    /^Typed hello from the agent/,
  ]);
  await rows.nth(1).click();
  const page = pane.getByTestId("call-page");
  await expect(page).toContainText("focus the field");
  const pic = page.getByTestId("step-picture");
  await expect(pic).toHaveAttribute("src", /^\/v1\/threads\/[^/]+\/steps\/\d+$/);
  await expect.poll(() => pic.evaluate((i: HTMLImageElement) => i.naturalWidth)).toBe(1280);

  // A picture that is gone (its blobs deleted) answers 404: the step keeps its words.
  await app.route("**/v1/threads/*/steps/*", (r) =>
    r.fulfill({ status: 404, body: "no screenshot for this step" }),
  );
  await rows.nth(1).click();
  await expect(page).toHaveCount(0);
  await rows.nth(2).click();
  await expect(page).toBeAttached();
  await expect(pic).toHaveCount(0);
});
