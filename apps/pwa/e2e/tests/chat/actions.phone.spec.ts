// Message actions at phone width: a hold dims the page except the message and opens the glass menu beside it; the
// reply card; pictures for review with SHOTS=<dir>.
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "../../support/stack.ts";

const shot = async (app: Page, name: string) => {
  if (!process.env.SHOTS) return;
  await app.waitForTimeout(400);
  await app.screenshot({ path: `${process.env.SHOTS}/${name}.png` });
};

async function hold(app: Page, el: Locator) {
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

test("hold a message: the page dims around it and the menu opens under it; Reply puts the card in the box", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Use the EU account for refunds");
  await box.press("Enter");
  const msg = app.getByTestId("you-message").filter({ hasText: "Use the EU account" });
  await expect(msg).toBeVisible();
  await hold(app, msg);
  const menu = app.getByTestId("message-menu");
  await expect(menu).toBeVisible();
  await expect(app.locator(".cmenu-hole")).toBeVisible();
  const m = await menu.boundingBox();
  const b = await msg.boundingBox();
  if (!m || !b) throw new Error("no layout");
  expect(m.y).toBeGreaterThan(b.y + b.height);
  await app.waitForTimeout(300);
  await shot(app, "phone-hold");
  await app.getByTestId("message-reply").click();
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");
  await shot(app, "phone-reply");
});
