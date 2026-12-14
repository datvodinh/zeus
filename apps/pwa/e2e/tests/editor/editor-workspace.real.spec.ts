import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../../support/stack.ts";

// The real editor server on the agents' trees, by hand: E2E_REAL_EDITOR="code serve-web --accept-server-license-terms"
// (the owner accepts the server's license). VS Code itself must open the daemon's workspace file, name its folder by
// the thread's title and ask nothing on the way: no trust prompt, no welcome page.
test.skip(!process.env.E2E_REAL_EDITOR, "set E2E_REAL_EDITOR to an editor server's command");

test("VS Code's own server opens the thread's tree as a workspace named by its title, asking nothing", async ({
  app,
  broker,
}) => {
  test.setTimeout(300_000);
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.realEditorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await broker.stepUp();
  await threadMenu(app, "thread-editor");
  await expect(app.getByTestId("editor-page")).toBeVisible();
  const inside = app.getByTestId("editor-frame").contentFrame();
  // A first start fetches the server; its waiting page reloads itself until the workbench is there.
  await expect(inside.locator(".monaco-workbench")).toBeVisible({ timeout: 240_000 });
  await expect(inside.locator(".explorer-folders-view")).toBeVisible({ timeout: 60_000 });
  await expect(inside.locator(".part.sidebar")).toContainText("start: fix Safari checkout", {
    timeout: 60_000,
  });
  await expect(inside.locator(".part.sidebar")).toContainText("pay.ts");
  await expect(inside.getByText(/Do you trust the authors/i)).toHaveCount(0);
  await expect(inside.getByText(/Cannot reconnect|could not connect/i)).toHaveCount(0);
  await expect(inside.locator(".tab").filter({ hasText: "Welcome" })).toHaveCount(0);
});
