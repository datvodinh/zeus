import { coordinator, screenWorker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("an agent's screen is watched live at the end of its thread, opened big, never taken over", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");

  const strip = app.getByTestId("pane").getByTestId("screen-strip");
  await expect(strip.locator("img")).toHaveAttribute("src", /^data:image\/jpeg;base64,/, { timeout: 60_000 });
  await expect(app.getByTestId("thread-feed").getByTestId("calls-line")).toHaveText("Ran 3 steps");
  await strip.getByTestId("screen-open").click();
  const page = app.getByTestId("desktop-page");
  const screen = page.getByTestId("live-screen");
  await expect(page.getByTestId("title")).toHaveText("mac-studio");
  await expect(screen.locator("img")).toHaveAttribute("src", /^data:image\/jpeg/);

  // A person only watches an agent's own screen: clicking it drives nothing, and nothing offers to take it.
  const url = app.url();
  await screen.click({ position: { x: 200, y: 150 } });
  await expect(app).toHaveURL(url);
  await expect(screen).not.toHaveClass(/drive/);
  await expect(page.getByTestId("desktop-control")).toHaveCount(0);
  await page.getByTestId("desktop-thread").click();
  await expect(app.getByTestId("thread-page")).toBeVisible();
});
