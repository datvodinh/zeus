import { expect, test } from "../../support/stack.ts";

// The real editor server, by hand: E2E_REAL_EDITOR="code serve-web --accept-server-license-terms" (the owner accepts
// the server's license). The other editor tests use a stand-in; this one shows VS Code's own workbench through the
// broker, its scripts under the editor's origin and its socket to the server on the machine.
test.skip(!process.env.E2E_REAL_EDITOR, "set E2E_REAL_EDITOR to an editor server's command");

test("VS Code's own server opens on a machine through the broker, connected to it", async ({
  app,
  broker,
}) => {
  test.setTimeout(300_000);
  await broker.project("Billing web");
  const id = await broker.realEditorMachine("dev-box");
  await broker.stepUp();
  await app.goto(`${broker.url}/machines/${id}`);
  await app.getByTestId("machine-more").click();
  await app.getByTestId("hold-edit-machine").click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}/editor$`));
  const inside = app.getByTestId("editor-frame").contentFrame();
  // A first start fetches the server; its waiting page reloads itself until the workbench is there.
  await expect(inside.locator(".monaco-workbench")).toBeVisible({ timeout: 240_000 });
  // The explorer lists the machine's folder: the workbench reached the server over its socket.
  await expect(inside.locator(".explorer-folders-view")).toBeVisible({ timeout: 60_000 });
  await expect(inside.locator(".part.sidebar")).toContainText(/work/i);
  await expect(inside.getByText(/Cannot reconnect|could not connect/i)).toHaveCount(0);
});
