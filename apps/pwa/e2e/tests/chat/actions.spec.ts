// Message actions on a wide window: right-click a message for its menu, then react, reply, edit and delete; the button
// that goes back down; a project's menu. With SHOTS=<dir> it saves pictures.
import type { Page } from "@playwright/test";
import { expect, test } from "../../support/stack.ts";

const shot = async (app: Page, name: string) => {
  if (!process.env.SHOTS) return;
  await app.waitForTimeout(400);
  await app.screenshot({ path: `${process.env.SHOTS}/${name}.png` });
};

async function say(app: Page, text: string) {
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill(text);
  await box.press("Enter");
  await expect(app.getByTestId("you-message").filter({ hasText: new RegExp(`^${text}$`) })).toBeVisible();
  // The bubble can show before the send has landed, and the box takes the next words only after it.
  await expect(box).toHaveValue("");
}

test("right-click your message: react, reply with its line over the box, edit, and delete with Undo", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "3"));
  await say(app, "Use the EU account for refunds");
  await say(app, "And keep the receipts");
  const box = app.getByRole("textbox", { name: "Message" });
  const first = app.getByTestId("you-message").filter({ hasText: "Use the EU account" });

  await first.click({ button: "right" });
  const menu = app.getByTestId("message-menu");
  await expect(menu.getByRole("menuitemcheckbox")).toHaveText(["👍", "❤️", "🎉", "👀", "⚠️"]);
  await expect(menu.getByRole("menuitem")).toHaveText(["Reply", "Copy", "Edit", "Forward…", "Delete"]);
  await shot(app, "web-menu");
  await menu.getByRole("menuitemcheckbox", { name: "👍" }).click();
  await expect(menu).toHaveCount(0);
  await expect(first.getByTestId("reaction")).toHaveText("👍");

  await first.click({ button: "right" });
  await app.getByTestId("message-reply").click();
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");
  await expect(box).toBeFocused();
  await shot(app, "web-reply");
  await box.fill("and the US one for the rest");
  await box.press("Enter");
  const reply = app.getByTestId("you-message").filter({ hasText: "and the US one" });
  await expect(reply.getByTestId("quoted-reply")).toContainText("Use the EU account for refunds");
  await expect(app.getByTestId("reply-chip")).toHaveCount(0);

  await app
    .getByTestId("you-message")
    .filter({ hasText: "And keep the receipts" })
    .click({ button: "right" });
  await app.getByTestId("message-edit").click();
  await expect(app.getByTestId("editing-chip")).toHaveText("Editing");
  await expect(box).toHaveValue("And keep the receipts");
  await box.fill("And keep every receipt");
  await box.press("Enter");
  await expect(app.getByTestId("you-message").filter({ hasText: "And keep every receipt" })).toBeVisible();
  await expect(app.getByTestId("message-marks").filter({ hasText: "Edited" })).toBeVisible();

  await reply.click({ button: "right" });
  await app.getByTestId("message-delete").click();
  await expect(app.getByTestId("deleted-message")).toHaveText("Deleted Undo");
  await expect(app.getByTestId("deleted-message")).toHaveCount(0, { timeout: 10_000 });
  await expect(app.getByTestId("you-message").filter({ hasText: "and the US one" })).toHaveCount(0);
  await app.reload();
  await expect(app.getByTestId("you-message").filter({ hasText: "And keep every receipt" })).toBeVisible();
  await expect(app.getByTestId("you-message").filter({ hasText: "and the US one" })).toHaveCount(0);
});

test("the button that goes down: centered over the box once you are well up, and one press gets all the way", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  for (let i = 1; i <= 22; i++) await say(app, `Note ${i}\nwith a second line`);
  const button = app.getByTestId("scroll-to-bottom");
  await expect(button).not.toHaveClass(/\bon\b/);
  const first = app.getByTestId("you-message").filter({ hasText: /^Note 1\n/ });
  // An answer that lands in the very moment of the scroll takes the list down once more.
  await expect(async () => {
    await first.scrollIntoViewIfNeeded();
    await expect(button).toHaveClass(/\bon\b/, { timeout: 1_000 });
  }).toPass();
  // Measured once it has come in.
  await app.waitForTimeout(500);
  const b = await button.boundingBox();
  const f = await app.getByRole("textbox", { name: "Message" }).locator("xpath=ancestor::form").boundingBox();
  if (!b || !f) throw new Error("no layout");
  expect(Math.abs(b.x + b.width / 2 - (f.x + f.width / 2))).toBeLessThan(2);
  expect(b.y + b.height).toBeLessThan(f.y);
  await shot(app, "web-scroll");
  await button.click();
  await expect(app.getByTestId("you-message").filter({ hasText: "Note 22" })).toBeInViewport();
  await expect(button).not.toHaveClass(/\bon\b/);
});

test("right-click a project in the sidebar: Pin puts it on top", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.project("Payments");
  await app.goto(`${broker.url}/p/${p}`);
  const rows = app.getByTestId("project-row");
  await rows.filter({ hasText: "Billing web" }).click({ button: "right" });
  await expect(app.getByTestId("project-menu").getByRole("menuitem")).toHaveText([
    "Pin",
    "Mute",
    "Settings…",
    "Archive",
  ]);
  await shot(app, "web-project-menu");
  await app.getByTestId("hold-pin-project").click();
  await expect(rows).toHaveText(["Billing web", "Payments"]);
});
