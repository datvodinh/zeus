import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("the steps list under the live screen: a computer step shows the screen as it was, Back to Live goes back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen steps");

  const pane = app.getByTestId("pane");
  const rows = pane.locator('[data-testid="step-row"][data-kind="computer"]');
  await expect(rows).toHaveText([/Look at the screen/, /Click \(300, 230\)/, /Type “hello from the agent”/], {
    timeout: 60_000,
  });
  await expect(pane.getByTestId("screen-strip")).toBeVisible();

  await rows.filter({ hasText: "Click (300, 230)" }).click();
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
  await rows.filter({ hasText: "Type “hello from the agent”" }).click();
  await expect(pic).toContainText("Type “hello from the agent”");
  await expect(pic.getByRole("img")).toHaveCount(0);
});
