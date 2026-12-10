import { coordinator, screenWorker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("an agent's screen is watched as frames in the strip under the thread's title, opened big, never taken over", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");

  const strip = app.getByTestId("pane").getByTestId("screen-strip");
  await expect(strip.getByTestId("live-screen").locator("img")).toHaveAttribute(
    "src",
    /^data:image\/jpeg;base64,/,
    { timeout: 60_000 },
  );
  await expect(strip.locator(".stext")).toContainText("Typing");
  // The strip opens the screen big over the conversation.
  await strip.getByTestId("screen-open").click();
  const screen = app.getByTestId("screen-big").getByTestId("live-screen");
  await expect(screen).toContainText("LIVE");
  await expect(screen.locator(".cap")).toContainText("Typing");
  await expect(screen.getByTestId("live-video")).toHaveCount(0);

  // A person only watches an agent's desktop: clicking it drives nothing, and the menu has no Take Over.
  const url = app.url();
  await screen.click({ position: { x: 200, y: 150 } });
  await expect(app).toHaveURL(url);
  await expect(screen).not.toHaveClass(/drive/);
  await app.getByTestId("thread-more").click();
  await expect(app.getByRole("menu")).toBeVisible();
  await expect(app.getByTestId("take-over")).toHaveCount(0);
});
