import { coordinator, screenWorker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("live screen in the inspector; Take Over, drive, Hand Back", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");

  const insp = app.getByTestId("thread-inspector");
  const screen = insp.getByTestId("live-screen");
  await expect(screen.locator("img")).toHaveAttribute("src", /^data:image\/jpeg;base64,/, { timeout: 60_000 });
  await expect(screen).toContainText("LIVE");
  await expect(screen.locator(".cap")).toContainText("Typing");

  // The card in the chat and the Threads grid show the same live face.
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("thread-card").first().locator("img")).toHaveAttribute("src", /^data:image\/jpeg/);
  await app.getByTestId("thread-card").first().click();

  await app.getByTestId("take-over").click();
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

test("with LiveKit the live screen is WebRTC video, and you still take over through the broker", async ({ page, context, newBroker }) => {
  const b = await newBroker({ livekit: true });
  await b.signIn(context);
  const p = await b.project("Billing web");
  await b.coordinator(coordinator);
  await b.machine("mac-studio", screenWorker);
  await startThread(page, b, p, "start: screen check");

  const screen = page.getByTestId("thread-inspector").getByTestId("live-screen");
  const video = screen.getByTestId("live-video");
  await expect(video).toBeVisible({ timeout: 60_000 });
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.videoWidth), { timeout: 30_000 }).toBe(1280);
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.videoHeight)).toBe(800);
  await expect(screen).toContainText("LIVE");
  await expect(screen.locator("img")).toHaveCount(0);

  await page.getByTestId("take-over").click();
  await expect(page).toHaveURL(/\/takeover$/);
  const big = page.getByTestId("live-screen");
  await expect(big).toHaveClass(/drive/);
  await expect.poll(() => big.getByTestId("live-video").evaluate((v: HTMLVideoElement) => v.videoWidth), { timeout: 30_000 }).toBe(1280);
  await big.click({ position: { x: 200, y: 150 } });
  await page.keyboard.type("hi");
  await page.getByTestId("hand-back").click();
  await expect(page).toHaveURL(/\/t\/[^/]+$/);
});

test("when LiveKit can't be reached, the live screen falls back to frames over the socket", async ({ page, context, newBroker }) => {
  const b = await newBroker({ livekitDown: true });
  await b.signIn(context);
  const p = await b.project("Billing web");
  await b.coordinator(coordinator);
  await b.machine("mac-studio", screenWorker);
  await startThread(page, b, p, "start: screen check");

  const screen = page.getByTestId("thread-inspector").getByTestId("live-screen");
  await expect(screen.locator("img")).toHaveAttribute("src", /^data:image\/jpeg;base64,/, { timeout: 60_000 });
  await expect(screen.getByTestId("live-video")).toHaveCount(0);
});
