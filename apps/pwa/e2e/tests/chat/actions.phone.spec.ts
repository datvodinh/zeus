// Message actions at phone width: a hold dims the page except the message and opens its menu beside it; Reply puts its
// line over the box. With SHOTS=<dir> it saves pictures.
import type { Page } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { expect, test } from "../../support/stack.ts";
import { hold } from "../../support/touch.ts";

test.use(MOVES);

const shot = async (app: Page, name: string) => {
  if (!process.env.SHOTS) return;
  await app.waitForTimeout(400);
  await app.screenshot({ path: `${process.env.SHOTS}/${name}.png` });
};

test("hold a message: the page dims around it and its menu opens beside it; Reply puts its line over the box", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Use the EU account for refunds");
  await box.press("Enter");
  const mine = app.getByTestId("you-message").filter({ hasText: "Use the EU account" });
  await expect(mine).toBeVisible();
  await hold(app, mine);
  const menu = app.getByTestId("message-menu");
  await expect(menu).toBeVisible();
  await expect(app.locator(".hole")).toBeVisible();
  await expect(app.getByTestId("menu-reactions")).toBeVisible();
  const m = await menu.boundingBox();
  const b = await mine.boundingBox();
  if (!m || !b) throw new Error("no layout");
  expect(m.y >= b.y + b.height || m.y + m.height <= b.y).toBe(true);
  await shot(app, "phone-hold");
  await app.getByTestId("message-reply").tap();
  await expect(menu).toHaveCount(0);
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");
  await shot(app, "phone-reply");
});
