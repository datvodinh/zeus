import { coordinator, screenWorker } from "../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../support/stack.ts";

test("live screen in the strip under the thread's title; open it big, Take Over, drive, Hand Back", async ({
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

  // The Overview's row opens the thread again.
  await app.goto(`${broker.url}/p/${p}/threads`);
  await app.getByTestId("thread-card").first().click();

  await threadMenu(app, "take-over");
  await expect(app).toHaveURL(/\/takeover$/);
  const big = app.getByTestId("live-screen");
  await expect(big).toHaveClass(/drive/);
  await expect(big.locator("img")).toHaveAttribute("src", /^data:image\/jpeg/);
  await big.click({ position: { x: 200, y: 150 } });
  await app.keyboard.type("hi");
  await app.getByTestId("hand-back").click();
  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  // Your steps show in the thread as quiet lines from you.
  await expect(app.getByTestId("thread-feed")).toBeVisible();
});

test("with LiveKit the live screen is WebRTC video, and you still take over through the broker", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker({ livekit: true });
  await b.signIn(context);
  const p = await b.project("Billing web");
  await b.coordinator(coordinator);
  await b.machine("mac-studio", screenWorker);
  await startThread(page, b, p, "start: screen check");

  await page.getByTestId("pane").getByTestId("screen-open").click({ timeout: 60_000 });
  const screen = page.getByTestId("screen-big").getByTestId("live-screen");
  const video = screen.getByTestId("live-video");
  await expect(video).toBeVisible({ timeout: 60_000 });
  await expect
    .poll(() => video.evaluate((v: HTMLVideoElement) => v.videoWidth), { timeout: 30_000 })
    .toBe(1280);
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.videoHeight)).toBe(800);
  await expect(screen).toContainText("LIVE");
  await expect(screen.locator("img")).toHaveCount(0);

  await threadMenu(page, "take-over");
  await expect(page).toHaveURL(/\/takeover$/);
  const big = page.getByTestId("live-screen");
  await expect(big).toHaveClass(/drive/);
  await expect
    .poll(() => big.getByTestId("live-video").evaluate((v: HTMLVideoElement) => v.videoWidth), {
      timeout: 30_000,
    })
    .toBe(1280);
  await big.click({ position: { x: 200, y: 150 } });
  await page.keyboard.type("hi");
  await page.getByTestId("hand-back").click();
  await expect(page).toHaveURL(/\/t\/[^/]+$/);
});

test("when LiveKit can't be reached, the live screen falls back to frames over the socket", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker({ livekitDown: true });
  await b.signIn(context);
  const p = await b.project("Billing web");
  await b.coordinator(coordinator);
  await b.machine("mac-studio", screenWorker);
  await startThread(page, b, p, "start: screen check");

  const screen = page.getByTestId("pane").getByTestId("screen-strip").getByTestId("live-screen");
  await expect(screen.locator("img")).toHaveAttribute("src", /^data:image\/jpeg;base64,/, {
    timeout: 60_000,
  });
  await expect(screen.getByTestId("live-video")).toHaveCount(0);
});
