import type { Locator, Page } from "@playwright/test";

/** Nothing moves any more. Playwright waits for an element to rest, but not for the pane around a page in a frame. */
export const settled = (app: Page) =>
  app.waitForFunction(() => document.getAnimations().every((a) => a.playState !== "running"));

/** A finger that rests on it long enough to open its menu. */
export async function hold(app: Page, el: Locator) {
  await el.scrollIntoViewIfNeeded();
  const b = await el.boundingBox();
  if (!b) throw new Error("not laid out");
  const at = {
    pointerType: "touch",
    isPrimary: true,
    clientX: b.x + b.width / 2,
    clientY: b.y + b.height / 2,
  };
  await el.dispatchEvent("pointerdown", at);
  await app.waitForTimeout(600);
  await el.dispatchEvent("pointerup", at);
}
