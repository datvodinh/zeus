// On a phone the editor stands alone: no list of trees or thread beside it, the page is VS Code.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../../support/stack.ts";

test("the editor alone at a phone's width, from the thread's menu", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await broker.stepUp();
  await threadMenu(app, "thread-editor");
  await expect(app.getByTestId("editor-page")).toBeVisible();
  await expect(app.getByTestId("editor-frame").contentFrame().locator("#trees")).toHaveText(
    "start: fix Safari checkout",
  );
  await expect(app.getByTestId("toggle-trees")).toHaveCount(0);
  await expect(app.getByTestId("toggle-thread")).toHaveCount(0);
  await expect(app.getByTestId("trees-panel")).toHaveCount(0);
  await expect(app.getByTestId("tab-bar")).toHaveCount(0);
});
