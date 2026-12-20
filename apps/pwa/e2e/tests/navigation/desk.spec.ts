// The wide window as a desk (design system 03 and 06): the sidebar hides and drags, Inbox is a list beside its item,
// the window answers its keys, and a message under the pointer shows its actions.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("the sidebar hides by its button and its key, stays hidden over a reload, and drags between 200 and 320", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  const width = async () => Math.round((await side.boundingBox())?.width ?? 0);
  await expect(side.getByTestId("project-row")).toContainText("Billing web");
  expect(await width()).toBe(240);

  await app.getByTestId("hide-sidebar").click();
  await expect(side).toBeHidden();
  await app.reload();
  await expect(app.getByTestId("show-sidebar")).toBeVisible();
  await expect(side).toBeHidden();
  await app.getByTestId("show-sidebar").click();
  await expect(side).toBeVisible();
  await app.keyboard.press("Control+Alt+s");
  await expect(side).toBeHidden();
  await app.keyboard.press("Control+Alt+s");
  await expect(side).toBeVisible();

  const edge = app.getByTestId("side-edge");
  const drag = async (to: number) => {
    await edge.hover({ position: { x: 4, y: 400 } });
    await app.mouse.down();
    await app.mouse.move(to, 400, { steps: 6 });
    await app.mouse.up();
  };
  await drag(284);
  expect(await width()).toBeGreaterThan(270);
  expect(await width()).toBeLessThan(300);
  await drag(700);
  expect(await width()).toBe(320);
  await drag(20);
  expect(await width()).toBe(200);
  await app.reload();
  await expect(side).toBeVisible();
  expect(await width()).toBe(200);
});

test("Inbox is a list beside the item it has selected, and the window's keys open Inbox, Machines and the next project", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.project("Docs site");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");

  await app.keyboard.press("Control+Shift+I");
  await expect(app).toHaveURL(/\/inbox/);
  const row = app.getByTestId("inbox-row").first();
  const item = app.getByTestId("approval-detail");
  await expect(item.getByTestId("item-title")).toHaveText("Push the branch");
  const list = await row.boundingBox();
  const page = await item.boundingBox();
  expect((list?.x ?? 0) + (list?.width ?? 0)).toBeLessThanOrEqual((page?.x ?? 0) + 1);
  expect(Math.abs((list?.y ?? 0) - (page?.y ?? 0))).toBeLessThan(80);

  await app.keyboard.press("Control+Shift+M");
  await expect(app).toHaveURL(/\/machines$/);
  await app.keyboard.press("Control+Alt+ArrowDown");
  await expect(app).toHaveURL(/\/p\/[^/]+$/);
  const first = app.url();
  await app.keyboard.press("Control+Alt+ArrowDown");
  await expect(app).not.toHaveURL(first);
  await expect(app).toHaveURL(/\/p\/[^/]+$/);
  await app.keyboard.press("Control+Alt+ArrowUp");
  await expect(app).toHaveURL(first);
});

test("a message under the pointer shows React, Reply, Copy and More, and Reply puts its card in the message box", async ({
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
  const bar = mine.getByTestId("message-actions");
  await expect(bar).toHaveCSS("opacity", "0");

  await mine.hover();
  await expect(bar).toHaveCSS("opacity", "1");
  await expect(bar.getByRole("button")).toHaveCount(4);
  await expect(bar.getByRole("button", { name: "React" })).toBeVisible();
  await bar.getByRole("button", { name: "Reply" }).click();
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");

  await mine.hover();
  await bar.getByTestId("hover-more").click();
  await expect(app.getByTestId("message-menu").getByRole("menuitem", { name: "Delete" })).toBeVisible();
});

test("the chat's title opens Project Settings as a popover under it: nothing is dimmed, Escape closes it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app).toHaveTitle("Billing web");
  const title = app.getByTestId("project-name-capsule");
  await title.click();
  const pop = app.getByRole("dialog", { name: "Project Settings" });
  await expect(pop).toBeVisible();
  await expect(title).toHaveAttribute("aria-expanded", "true");
  const at = await title.boundingBox();
  const box = await pop.boundingBox();
  expect(Math.round(box?.width ?? 0)).toBe(380);
  expect(Math.round(box?.x ?? 0)).toBe(Math.round(at?.x ?? -1));
  expect(box?.y ?? 0).toBeGreaterThan((at?.y ?? 0) + (at?.height ?? 0));
  await expect(app.locator(".mdim")).toHaveCSS("background-color", "rgba(0, 0, 0, 0)");
  await expect(pop.getByTestId("sheet-primary")).toBeInViewport();

  await app.keyboard.press("Escape");
  await expect(pop).toBeHidden();
  await app.keyboard.press("Control+i");
  await expect(pop).toBeVisible();
  await pop.getByTestId("project-name").fill("Billing");
  await pop.getByTestId("sheet-primary").click();
  await expect(pop).toBeHidden();
  await expect(app.getByTestId("project-title")).toHaveText("Billing");
  await expect(app).toHaveTitle("Billing");
});
