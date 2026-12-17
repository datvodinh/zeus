// The phone: Back is the opening move in reverse, and the message bar is one row at rest and two while you write
// (design system 67).
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("Back plays the move in reverse; the bar folds when you touch outside and keeps your draft", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.locator("html")).toHaveAttribute("data-nav", "push");
  await expect(app.getByTestId("thread-start").getByTestId("you-message")).toHaveText(
    "start: fix Safari checkout",
  );

  // At rest the bar is one row: the model capsule is put away.
  const bar = app.locator("form.composer");
  const field = bar.getByRole("textbox");
  const capsule = bar.getByTestId("model-capsule");
  await expect(bar).not.toHaveClass(/writing/);
  await expect(capsule).toBeHidden();
  const rest = (await bar.boundingBox())?.height ?? 0;

  await field.tap();
  await expect(bar).toHaveClass(/writing/);
  await expect(capsule).toBeVisible();
  await field.fill("a draft");
  await expect.poll(async () => (await bar.boundingBox())?.height ?? 0).toBeGreaterThan(rest + 20);

  await app.getByTestId("thread-feed").tap({ position: { x: 40, y: 200 } });
  await expect(bar).not.toHaveClass(/writing/);
  await expect(field).not.toBeFocused();
  await expect(field).toHaveValue("a draft");
  await expect.poll(async () => (await bar.boundingBox())?.height ?? 0).toBe(rest);
  await field.fill("");

  await app.getByRole("button", { name: "Back" }).click();
  await expect(app.locator("html")).toHaveAttribute("data-nav", "pop");
  await expect(app.getByTestId("title")).toHaveText("Billing web");
});
