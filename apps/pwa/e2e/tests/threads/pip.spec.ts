import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("leaving a working thread with its screen open floats it; a drag settles it in a corner; a click opens the thread", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");
  const thread = new URL(app.url()).pathname;
  const strip = app.getByTestId("pane").getByTestId("screen-strip");
  await expect(strip.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 60_000,
  });
  await strip.getByTestId("screen-open").click();

  // Leaving the thread for the Inbox floats its screen in the top right corner, 306 wide as the Mac's tile.
  await app.getByTestId("sidebar").getByText("Inbox").click();
  const pip = app.getByTestId("pip");
  await expect(pip).toHaveAttribute("data-corner", "tr");
  await expect(pip.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/);
  await expect(pip).toContainText("Typing");
  expect((await pip.boundingBox())?.width).toBe(306);

  // A drag towards the bottom left settles it there.
  const box = (await pip.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
  await app.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await app.mouse.down();
  await app.mouse.move(200, 700, { steps: 8 });
  await app.mouse.up();
  await expect(pip).toHaveAttribute("data-corner", "bl");

  // A click opens the thread again, and the tile goes.
  await pip.click({ position: { x: 150, y: 60 } });
  await expect(app).toHaveURL(new RegExp(`${thread}$`));
  await expect(pip).toHaveCount(0);
});
