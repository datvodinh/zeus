// The wide window as a desk: the projects hide and drag beside the icons, which stay, Inbox is a list beside its item,
// the window answers its keys, and a message under the pointer shows its actions.
import type { Locator } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use(MOVES);

const rect = async (el: Locator) => (await el.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };

test("the projects hide by their button and their key, stay hidden over a reload, and drag between 220 and 340", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(broker.url);
  const side = app.getByTestId("sidebar");
  const width = async () => Math.round((await side.boundingBox())?.width ?? 0);
  await expect(side.getByTestId("project-row")).toContainText("Billing web");
  const whole = await width();

  await app.getByTestId("hide-sidebar").click();
  await expect(side).toBeHidden();
  await expect(app.getByTestId("side-inbox")).toBeVisible();
  await app.reload();
  await expect(app.getByTestId("show-sidebar")).toBeVisible();
  await expect(side).toBeHidden();
  await app.getByTestId("show-sidebar").click();
  await expect(side).toBeVisible();
  await app.keyboard.press("Control+Alt+s");
  await expect(side).toBeHidden();
  await app.keyboard.press("Control+Alt+s");
  await expect(side).toBeVisible();
  await expect.poll(width).toBe(whole);

  const edge = app.getByTestId("side-edge");
  const drag = async (to: number) => {
    await edge.hover({ position: { x: 4, y: 400 } });
    await app.mouse.down();
    await app.mouse.move(to, 400, { steps: 6 });
    await app.mouse.up();
  };
  await drag(344);
  await expect.poll(width).toBe(344);
  await drag(700);
  await expect.poll(width).toBe(whole + 80);
  await drag(20);
  await expect.poll(width).toBe(whole - 40);
  await app.reload();
  await expect(side).toBeVisible();
  await expect.poll(width).toBe(whole - 40);
});

test("Inbox is a list beside the item it has open, in the place of the projects, and the window's keys open Inbox, Machines and the next project", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.project("Docs site");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: push the branch");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  const names = await app.getByTestId("project-row").locator(".t-strong").allInnerTexts();
  expect(names).toHaveLength(2);

  await app.keyboard.press("Control+Shift+I");
  await expect(app).toHaveURL(/\/inbox/);
  const row = app.getByTestId("inbox-row").first();
  const item = app.getByTestId("approval-detail");
  await expect(item.getByTestId("item-title")).toHaveText("Push the branch");
  const list = await row.boundingBox();
  const page = await item.boundingBox();
  expect((list?.x ?? 0) + (list?.width ?? 0)).toBeLessThanOrEqual((page?.x ?? 0) + 1);
  await expect(app.getByTestId("side-projects")).toBeHidden();

  await app.keyboard.press("Control+Shift+M");
  await expect(app).toHaveURL(/\/machines$/);
  // Machines has no list beside it, and nothing to hide.
  await expect(app.getByTestId("sidebar")).toBeHidden();
  await expect(app.getByTestId("hide-sidebar")).toBeHidden();
  // Down and up go through the projects in the order of their list.
  const title = app.getByTestId("project-name-capsule").getByTestId("title");
  for (const [key, name] of [
    ["ArrowDown", names[0]],
    ["ArrowDown", names[1]],
    ["ArrowUp", names[0]],
  ]) {
    await app.keyboard.press(`Control+Alt+${key}`);
    await expect(title).toHaveText(name ?? "");
  }
});

test("a message under the pointer shows its tools, and Reply puts its first line over the message box", async ({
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
  const tools = mine.getByTestId("message-actions");
  await expect(tools).toBeHidden();

  await mine.hover();
  await expect(tools).toBeVisible();
  await expect(tools.getByRole("button")).toHaveCount(4);
  await tools.getByRole("button", { name: "Reply" }).click();
  await expect(app.getByTestId("reply-chip")).toHaveText("Use the EU account for refunds");

  await mine.hover();
  await tools.getByRole("button", { name: "More" }).click();
  await expect(app.getByTestId("message-menu").getByRole("menuitem", { name: "Delete" })).toBeVisible();
});

test("the coordinator's words fill the chat, edge to edge with the message box, one row only as wide as it is, and their tools cover no words", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(
    JSON.stringify({
      rules: [
        {
          match: ["chat.message", "both"],
          steps: [
            { mcp: "post_message", args: { text: "Two things:\n\n- The fee.\n- The receipts." } },
            { mcp: "post_message", args: { text: "On it." } },
          ],
        },
        { match: ["New event"], steps: [{ sleep_ms: 1 }] },
      ],
    }),
  );
  await app.goto(`${broker.url}/p/${p}`);
  const write = app.getByRole("textbox", { name: "Message" });
  await write.fill("Look at both");
  await write.press("Enter");
  const chat = app.getByTestId("chat-feed");
  const asked = chat.getByTestId("you-message");
  const said = chat.getByTestId("coordinator-message").filter({ hasText: "Two things" });
  const row = chat.getByTestId("coordinator-message").filter({ hasText: "On it." });
  await expect(row).toBeVisible();
  const box = app.locator(".page", { has: chat }).locator("form.dock");
  // How far a card's sides are from those of the box.
  const off = async (el: Locator) => {
    const [a, b] = [await rect(el), await rect(box)];
    return Math.round(Math.max(Math.abs(a.x - b.x), Math.abs(a.x + a.width - b.x - b.width)));
  };
  for (const width of [1720, 1360, 1100]) {
    await app.setViewportSize({ width, height: 860 });
    await expect.poll(() => off(said), `the window is ${width} wide`).toBe(0);
    const [wide, one, mine] = [await rect(said), await rect(row), await rect(asked)];
    expect(Math.round(one.x)).toBe(Math.round(wide.x));
    expect(one.width).toBeLessThan(wide.width / 4);
    expect(Math.round(one.height)).toBe(Math.round(mine.height));
  }

  await said.hover();
  const tools = said.getByTestId("message-actions");
  await expect(tools).toBeVisible();
  // Your bubble and the card have 8 of padding, and the tools lie over no more than that.
  const [bar, mine, card] = [await rect(tools), await rect(asked), await rect(said)];
  expect(bar.y).toBeGreaterThanOrEqual(mine.y + mine.height - 8);
  expect(bar.y + bar.height).toBeLessThanOrEqual(card.y + 8);
  expect(bar.x + bar.width).toBeLessThan(card.x + card.width);
});

test("the chat's title opens the project's settings as a popover under it: nothing is dimmed, Escape closes it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app).toHaveTitle("Billing web");
  const title = app.getByTestId("project-name-capsule");
  await title.click();
  const pop = app.getByRole("dialog", { name: "Billing web, settings" });
  await expect(pop).toBeVisible();
  const at = await title.boundingBox();
  await expect.poll(async () => Math.round((await pop.boundingBox())?.x ?? 0)).toBe(Math.round(at?.x ?? -1));
  expect((await pop.boundingBox())?.y ?? 0).toBeGreaterThan((at?.y ?? 0) + (at?.height ?? 0));
  await expect(app.getByTestId("popover-dim")).toHaveCSS("background-color", "rgba(0, 0, 0, 0)");

  await app.keyboard.press("Escape");
  await expect(pop).toHaveCount(0);
  await app.keyboard.press("Control+i");
  await expect(app.getByTestId("project-settings")).toBeVisible();
  await app.getByTestId("project-name").fill("Billing");
  await app.keyboard.press("Enter");
  await expect(title.getByTestId("title")).toHaveText("Billing");
  await expect(app).toHaveTitle("Billing");
});

test("a thread opens beside the chat in one movement: its page does not come in a second time", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("thread-chip")).toBeVisible();
  const again = await app.evaluate(async () => {
    const moving = document.getElementsByClassName("window")[0] as HTMLElement;
    const came: string[] = [];
    document.addEventListener("animationstart", (e) => {
      if (!moving.dataset.moving && (e.target as Element).closest(".pane")) came.push(e.animationName);
    });
    document.querySelector<HTMLElement>('[data-testid="thread-chip"]')?.click();
    while (!moving.dataset.moving) await new Promise(requestAnimationFrame);
    while (moving.dataset.moving) await new Promise(requestAnimationFrame);
    await new Promise((after) => setTimeout(after, 200));
    return came;
  });
  expect(again).not.toContain("come-x");
});

test("another project fades in over the one before it, which nobody can reach any more, and another place is there at once", async ({
  app,
  broker,
}) => {
  await broker.project("Docs site");
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  const title = app.getByTestId("project-name-capsule").getByTestId("title");
  await expect(title).toHaveText("Billing web");
  for (const [press, before] of [
    ["Docs site", "Billing web"],
    ["Billing web", "Docs site"],
  ] as const) {
    const left = await app.evaluate(async (name) => {
      const rows = [...document.querySelectorAll<HTMLElement>('[data-testid="project-row"]')];
      rows.find((row) => row.ariaLabel?.startsWith(name))?.click();
      await new Promise(requestAnimationFrame);
      await new Promise(requestAnimationFrame);
      const el = document.querySelector<HTMLElement>(".stage > .goes");
      return {
        words: el?.textContent ?? "",
        inert: el?.inert,
        high: el?.querySelector<HTMLElement>(".page")?.offsetHeight,
      };
    }, press);
    expect(left.words).toContain(before);
    expect(left.inert).toBe(true);
    expect(left.high).toBeGreaterThan(400);
    await expect(app.locator(".stage > .place")).toHaveCount(1);
  }
  const pages = await app.evaluate(async () => {
    document.querySelector<HTMLElement>('[data-testid="side-inbox"]')?.click();
    await new Promise(requestAnimationFrame);
    await new Promise(requestAnimationFrame);
    return [...document.querySelectorAll<HTMLElement>(".stage > .place")].map((place) => ({
      inbox: !!place.querySelector('[data-testid="inbox"]'),
      inert: place.inert,
    }));
  });
  expect(pages).toEqual([
    { inbox: true, inert: false },
    { inbox: false, inert: true },
  ]);
  await expect(app).toHaveURL(/\/inbox/);
  await expect(app.locator(".stage > .place")).toHaveCount(1);
});
