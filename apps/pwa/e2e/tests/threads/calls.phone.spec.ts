// The line of calls at phone width: it opens a sheet from the bottom, a row opens the call's page.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("phone: the line of calls opens a sheet, a row opens its page, Back and Close leave", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const line = app.getByTestId("calls-line");
  await expect(line).toHaveText("Ran 2 commands, edited 1 file", { timeout: 60_000 });
  await expect(app.getByTestId("screen-strip")).toHaveCount(0);
  await line.click();
  const panel = app.getByTestId("calls-panel");
  await expect(panel).toHaveAttribute("data-place", "sheet");
  await expect(panel.getByTestId("calls-title")).toHaveText("Ran 2 commands, edited 1 file");
  // It rises from the bottom edge and rests 8 in from the sides and the bottom.
  const rest = async () => {
    const b = (await panel.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
    return [Math.round(b.x), Math.round(b.width), Math.round(b.y + b.height)];
  };
  await expect.poll(rest).toEqual([8, 377, 844]);

  await panel.getByTestId("call-row").nth(2).click();
  await expect(panel.getByTestId("calls-title")).toHaveText("Ran them again");
  await expect(panel.getByTestId("call-output")).toContainText("40 passed");
  await panel.getByTestId("calls-back").click();
  await expect(panel.getByTestId("call-row")).toHaveCount(3);
  await panel.getByTestId("calls-close").click();
  await expect(panel).toHaveCount(0);
  await expect(line).toHaveAttribute("aria-expanded", "false");
});
