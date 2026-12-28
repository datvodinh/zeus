// VS Code is for a desk: on a phone neither a thread nor its machine offers it.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("a phone has no VS Code and no code folders, on a thread or on its machine", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const id = await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  // The bar has the machine's screen with its lamp; a tap says its name and opens its page.
  await app.getByTestId("thread-more").tap();
  await expect(app.getByTestId("new-thread")).toBeVisible();
  await expect(app.getByTestId("thread-editor")).toHaveCount(0);
  await app.keyboard.press("Escape");
  await app.getByTestId("thread-machine").tap();
  await expect(app.getByTestId("thread-machine-menu")).toContainText("dev-box");
  await app.getByTestId("open-thread-machine").tap();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  await expect(app.getByTestId("machine-name")).toHaveValue("dev-box");
  await expect(app.getByTestId("machine-settings")).toHaveCount(0);
  await expect(app.getByTestId("machine-checkouts")).toHaveCount(0);
  await expect(app.getByTestId("open-editor")).toHaveCount(0);
});
