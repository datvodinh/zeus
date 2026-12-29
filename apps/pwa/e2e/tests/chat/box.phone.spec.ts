// The message box at phone width: one row at rest, and while you write your words have the whole width with the plus,
// the model by its name and Send under them. The chat's end stays above it, over a keyboard too.
import type { Locator } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

const plan = Array.from({ length: 24 }, (_, i) => `Step ${i + 1} of the plan.`).join("\n\n");
const coordinator = JSON.stringify({
  rules: [{ match: ["chat.message"], steps: [{ text: `${plan}\n\nThat is all.` }] }],
});

const edges = async (of: Locator) => {
  const b = await of.boundingBox();
  if (!b) throw new Error("no layout");
  return { top: b.y, bottom: b.y + b.height, height: b.height };
};

test("the box has two rows with the model's name while you write, and the last message stays above it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const field = app.getByRole("textbox", { name: "Message" });
  await field.fill("What is the plan?");
  await field.press("Enter");
  const last = app.getByText("That is all.");
  const box = app.locator("form.dock");
  const model = app.getByTestId("model-capsule");
  const clear = async () => (await edges(box)).top - (await edges(last)).bottom;

  await field.blur();
  await expect(model).toBeHidden();
  await expect.poll(clear).toBeGreaterThan(0);
  const one = await edges(box);

  await field.tap();
  await expect(model).toHaveText("Default");
  await model.tap();
  await app.getByTestId("model-option").filter({ hasText: "Sonnet" }).tap();
  await expect(app.getByTestId("model-popover")).toHaveCount(0);
  await field.tap();
  await expect(model).toBeVisible();
  await expect(model).toHaveText("Sonnet");
  await expect.poll(async () => (await edges(box)).height).toBeGreaterThan(one.height + 30);
  await expect.poll(clear).toBeGreaterThan(0);

  await app.setViewportSize({ width: 393, height: 516 });
  await expect.poll(async () => (await edges(box)).bottom).toBeLessThanOrEqual(516);
  await expect.poll(clear).toBeGreaterThan(0);

  await field.blur();
  await expect(model).toBeHidden();
  await expect.poll(async () => (await edges(box)).height).toBeCloseTo(one.height, 0);

  const ahead = await box.evaluate(async (box, words) => {
    const last = [...document.querySelectorAll("p")].findLast((p) => p.textContent === words);
    const gap = () => box.getBoundingClientRect().top - (last?.getBoundingClientRect().bottom ?? 0);
    const rests = gap();
    let most = rests;
    document.documentElement.style.setProperty("--keys", "240px");
    const until = performance.now() + 1200;
    while (performance.now() < until) {
      await new Promise(requestAnimationFrame);
      most = Math.max(most, gap());
    }
    return { most: most - rests, ends: gap() - rests };
  }, "That is all.");
  expect(ahead.most).toBeLessThan(8);
  expect(Math.abs(ahead.ends)).toBeLessThan(2);
});
