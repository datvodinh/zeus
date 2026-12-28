// Message actions on a wide window: right-click a message for its menu, then react, reply, edit and delete; the button
// that goes back down; a project's menu. With SHOTS=<dir> it saves pictures.
import type { Page } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { coordinator } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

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

test("the button that goes down: centered over the box once you are well up, one press gets all the way, and New is for a message alone", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  let late = 0;
  await app.routeWebSocket(/\/v1\//, (page) => {
    page.connectToServer().onMessage((m) => {
      setTimeout(() => page.send(m), late);
    });
  });
  await app.goto(`${broker.url}/p/${p}`);
  for (let i = 1; i <= 22; i++) await say(app, `Note ${i}\nwith a second line`);
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toHaveCount(22);
  const button = app.getByTestId("scroll-to-bottom");
  await expect(button).not.toHaveClass(/\bon\b/);
  // What you have just sent still takes the list down until the wheel has it: the button counts once it stays.
  await app.getByTestId("chat-feed").hover();
  const up = () =>
    expect(async () => {
      await app.mouse.wheel(0, -20_000);
      await app.waitForTimeout(500);
      await expect(button).toHaveClass(/\bon\b/, { timeout: 1 });
    }).toPass();
  await up();
  const b = await button.boundingBox();
  const f = await app.getByRole("textbox", { name: "Message" }).locator("xpath=ancestor::form").boundingBox();
  if (!b || !f) throw new Error("no layout");
  expect(Math.abs(b.x + b.width / 2 - (f.x + f.width / 2))).toBeLessThan(2);
  expect(b.y + b.height).toBeLessThan(f.y);
  await shot(app, "web-scroll");
  await button.click();
  await expect(app.getByTestId("you-message").filter({ hasText: "Note 22" })).toBeInViewport();
  await expect(button).not.toHaveClass(/\bon\b/);

  // On a slow connection your message lands only after you have scrolled up, and it is nothing new to you.
  late = 1500;
  await say(app, "Read it and say nothing");
  const works = app.locator("[data-testid=tail][data-mood]");
  await expect(works).toHaveCount(1);
  await up();
  await expect(works).toHaveCount(0, { timeout: 15_000 });
  await expect(button).toHaveText("");
  await broker.do({ chatSend: { project: p, text: "And one more" } });
  await expect(button).toHaveText("New");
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
  await expect(rows.locator(".t-strong")).toHaveText(["Billing web", "Payments"]);
});
