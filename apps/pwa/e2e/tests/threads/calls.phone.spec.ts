import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("phone: the line of steps opens in its place, a step opens its output, and both fold again", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const line = app.getByTestId("calls-line");
  await expect(line).toHaveText("Ran 3 steps", { timeout: 60_000 });
  await expect(app.getByTestId("screen-strip")).toHaveCount(0);
  await line.tap();
  await expect(line).toHaveAttribute("aria-expanded", "true");
  const list = app.getByTestId("calls-list");
  const again = list.getByTestId("call-row").nth(2);
  await expect(again).toContainText("Ran them again");
  await again.tap();
  await expect(list.getByTestId("call-output")).toContainText("40 passed");
  await again.tap();
  await expect(list.getByTestId("call-output")).toHaveCount(0);
  await line.tap();
  await expect(list).toHaveCount(0);
  await expect(line).toHaveAttribute("aria-expanded", "false");
});
