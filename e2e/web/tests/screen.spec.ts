import { coordinator, screenWorker } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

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
