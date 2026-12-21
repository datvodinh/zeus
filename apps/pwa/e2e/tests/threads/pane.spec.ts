import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("the thread pane's edge drags to resize it, the width is kept, a double click sets it back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  const pane = app.getByTestId("pane");
  const edge = app.getByTestId("pane-edge");
  const width = async () => Math.round((await pane.boundingBox())?.width ?? 0);
  expect(await width()).toBe(400);

  // Hovering waits until the edge takes the pointer: the page's opening transition is over by then.
  await edge.hover({ position: { x: 4, y: 400 } });
  await app.mouse.down();
  await app.mouse.move(1360 - 600, 400, { steps: 6 });
  await app.mouse.up();
  expect(await width()).toBe(600);

  // The main column keeps 400: the pane stops there however far the drag goes.
  await edge.hover({ position: { x: 4, y: 400 } });
  await app.mouse.down();
  await app.mouse.move(20, 400, { steps: 6 });
  await app.mouse.up();
  const widest = await width();
  const main = (await app.getByTestId("main").boundingBox())?.width ?? 0;
  expect(Math.round(main)).toBe(400);

  await app.reload();
  await expect(pane).toBeVisible();
  expect(await width()).toBe(widest);

  await edge.dblclick();
  await expect.poll(width).toBe(400);
});
