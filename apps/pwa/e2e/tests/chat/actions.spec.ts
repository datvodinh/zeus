// Message actions on a wide window (design system 45 to 48): right-click a message for the glass menu, then react,
// reply, edit and delete; the scroll-to-bottom button; and pictures for review with SHOTS=<dir>.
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

test("right-click your message: react, reply with a card in the box, edit, and delete with Undo", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "3"));
  await say(app, "Use the EU account for refunds");
  await say(app, "And keep the receipts");
  const first = app.getByTestId("you-message").filter({ hasText: "Use the EU account" });

  await first.click({ button: "right" });
  const menu = app.getByTestId("message-menu");
  await expect(menu.getByRole("menuitem")).toHaveText([
    "👍",
    "❤️",
    "⚠️",
    "🎉",
    "👀",
    "Reply",
    "Copy",
    "Forward",
    "Edit",
    "Delete",
  ]);
  await shot(app, "web-menu");
  await menu.getByRole("menuitem", { name: "👍" }).click();
  await expect(menu).toHaveCount(0);
  await expect(first.getByTestId("reaction")).toHaveText("👍");

  await first.click({ button: "right" });
  await app.getByTestId("message-reply").click();
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");
  await expect(app.getByRole("textbox", { name: "Message" })).toBeFocused();
  await shot(app, "web-reply");
  await app.getByRole("textbox", { name: "Message" }).fill("and the US one for the rest");
  await app.keyboard.press("Enter");
  const reply = app.getByTestId("you-message").filter({ hasText: "and the US one" });
  await expect(reply.getByTestId("quoted-reply")).toContainText("Use the EU account for refunds");
  await expect(app.getByTestId("reply-chip")).toHaveCount(0);

  const second = app.getByTestId("you-message").filter({ hasText: "And keep the receipts" });
  await second.click({ button: "right" });
  await app.getByTestId("message-edit").click();
  const box = app.getByRole("textbox", { name: "Message" });
  await expect(box).toHaveValue("And keep the receipts");
  await box.fill("And keep every receipt");
  await box.press("Enter");
  await expect(app.getByTestId("you-message").filter({ hasText: "And keep every receipt" })).toBeVisible();
  await expect(app.getByTestId("message-marks").filter({ hasText: "Edited" })).toBeVisible();

  await reply.click({ button: "right" });
  await app.getByTestId("message-delete").click();
  await expect(app.getByTestId("deleted-message")).toHaveText("Deleted·Undo");
  await expect(app.getByTestId("deleted-message")).toHaveCount(0, { timeout: 10_000 });
  await expect(app.getByTestId("you-message").filter({ hasText: "and the US one" })).toHaveCount(0);
  await app.reload();
  await expect(app.getByTestId("you-message").filter({ hasText: "And keep every receipt" })).toBeVisible();
  await expect(app.getByTestId("you-message").filter({ hasText: "and the US one" })).toHaveCount(0);
});

test("scroll to bottom: centred over the box once you are well up, and one click gets all the way down", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  for (let i = 1; i <= 22; i++) await say(app, `Note ${i}\nwith a second line`);
  const button = app.getByTestId("scroll-to-bottom");
  await expect(button).not.toHaveClass(/\bon\b/);
  await app.getByTestId("chat-feed").evaluate((el) => {
    el.scrollTop = 0;
  });
  await expect(button).toHaveClass(/\bon\b/);
  // Measured once its fade-in has settled.
  await app.waitForTimeout(300);
  const b = await button.boundingBox();
  const f = await app.locator(".composer").boundingBox();
  if (!b || !f) throw new Error("no layout");
  expect(Math.abs(b.x + b.width / 2 - (f.x + f.width / 2))).toBeLessThan(2);
  expect(Math.round(f.y - (b.y + b.height))).toBe(12);
  await shot(app, "web-scroll");
  await button.click();
  await expect(app.getByTestId("you-message").filter({ hasText: "Note 22" })).toBeInViewport();
  await expect(button).not.toHaveClass(/\bon\b/);
});

test("right-click a project in the sidebar: Pin, Mute, Archive", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.project("Payments");
  await app.goto(`${broker.url}/p/${p}`);
  const row = app.getByTestId("project-row").filter({ hasText: "Payments" });
  await row.click({ button: "right" });
  await expect(app.getByTestId("project-menu").getByRole("menuitem")).toHaveText(["Pin", "Mute", "Archive"]);
  await shot(app, "web-project-menu");
  await app.getByTestId("hold-pin-project").click();
  await expect(app.getByTestId("project-row").first()).toContainText("Payments");
});
