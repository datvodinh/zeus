import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use(MOVES);

test("the column's edge drags to resize it, the width is kept, a double click sets it back", async ({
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
  const room = async () => Math.round((await app.getByTestId("main").boundingBox())?.width ?? 0);
  await expect(app.getByTestId("mac-window")).not.toHaveAttribute("data-moving");
  const base = await width();

  await edge.hover({ position: { x: 4, y: 400 } });
  await app.mouse.down();
  await app.mouse.move(1360 - 600, 400, { steps: 6 });
  await app.mouse.up();
  const wider = await width();
  expect(wider).toBeGreaterThan(base + 150);

  // The main column keeps its room: the column stops there however far the drag goes.
  await edge.hover({ position: { x: 4, y: 400 } });
  await app.mouse.down();
  await app.mouse.move(20, 400, { steps: 6 });
  await app.mouse.up();
  const widest = await width();
  expect(widest).toBeGreaterThanOrEqual(wider);
  expect(await room()).toBeGreaterThanOrEqual(400);

  await app.reload();
  await expect(pane).toBeVisible();
  await expect.poll(width).toBe(widest);

  await edge.dblclick();
  await expect.poll(width).toBe(base);
});

// Chat and pane follow the browser's edge by themselves, without the window being rendered at each step.
test("while the browser's window gets narrower no line of a chat is cut off, and once it rests they have all their room", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.getByTestId("mac-window")).not.toHaveAttribute("data-moving");

  const sizes = () =>
    app.getByTestId("main").evaluate((el) => ({
      room: el.clientWidth,
      lines: Number.parseFloat(el.style.getPropertyValue("--goal")),
    }));
  const size = app.viewportSize() ?? { width: 1360, height: 860 };
  for (let by = 12; by <= 240; by += 12) {
    await app.setViewportSize({ ...size, width: size.width - by });
    const { room, lines } = await sizes();
    expect(lines).toBeLessThanOrEqual(room + 8);
  }
  await expect
    .poll(async () => {
      const { room, lines } = await sizes();
      return lines - Math.min(room, 776);
    })
    .toBe(0);
});
