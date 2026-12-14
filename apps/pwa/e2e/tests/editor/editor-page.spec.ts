// The editor page: VS Code full width on the agents' own trees, from a project's Files or a thread's ··· menu.
// The worker's daemon runs a stand-in for VS Code's server (e2e/go/fakes/editor) that names the workspace's folders.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu, virtualPasskey } from "../../support/stack.ts";

// A turn long enough to see, short enough to wait for.
const slowWorker = JSON.stringify({
  rules: [
    { match: ["start: slow"], steps: [{ text: "Working on it." }, { sleep_ms: 6000 }, { text: "Done." }] },
    { match: [""], steps: [{ text: "Okay." }] },
  ],
});

const threadOf = (url: string) => new URL(url).pathname.split("/")[2] ?? "";

test("Files is a list; Open in Editor asks for the passkey, then opens the trees full width with the Trees panel", async ({
  page,
  context,
  newBroker,
}) => {
  const app = page;
  const broker = await newBroker();
  await virtualPasskey(app);
  await app.goto(`${broker.url}/#setup=${broker.setupToken}`);
  await app.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await app.getByTestId("codes-continue").click();
  await broker.adopt(context);
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");

  await app.goto(`${broker.url}/p/${p}/files`);
  await expect(app.getByTestId("files-list")).toBeVisible();
  await expect(app.getByTestId("editor-frame")).toHaveCount(0);
  const stepped = app.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await app.getByTestId("files-editor").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/editor$`));
  await expect(app.getByTestId("editor-page")).toBeVisible();
  await expect(app.getByTestId("files-list")).toHaveCount(0);
  // No editor before the passkey: the frame comes after the step-up's answer.
  await stepped;
  const frame = app.getByTestId("editor-frame");
  const inside = frame.contentFrame();
  await expect(inside.locator("#trees")).toHaveText("start: fix Safari checkout");
  await expect(app.getByTestId("trees-panel").getByTestId("tree")).toContainText(
    "start: fix Safari checkout",
  );
  await expect(app.getByTestId("tree-away")).toHaveCount(0);

  // Open in New Tab: the same session's address, outside the app.
  const src = (await frame.getAttribute("src")) ?? "";
  const popup = app.waitForEvent("popup");
  await app.getByTestId("editor-new-tab").click();
  const tab = await popup;
  expect(new URL(tab.url()).pathname).toBe(new URL(src).pathname);
  await expect(tab.locator("#trees")).toHaveText("start: fix Safari checkout");
  await tab.close();

  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  await expect(app.getByTestId("files-list")).toBeVisible();
});

test("a thread's ··· menu opens its tree with the conversation beside it; the bar follows the agent's turn", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", slowWorker);
  await startThread(app, broker, p, "start: slow");
  const thread = threadOf(app.url());
  await broker.stepUp();
  await threadMenu(app, "thread-editor");
  await expect(app).toHaveURL(new RegExp(`/t/${thread}/editor$`));
  await expect(app.getByTestId("thread-panel")).toBeVisible();
  await expect(app.getByTestId("thread-panel").getByTestId("title")).toHaveText("start: slow");
  const state = app.getByTestId("editor-state");
  await expect(state).toContainText("read-only until the turn ends");
  const inside = app.getByTestId("editor-frame").contentFrame();
  await expect(inside.locator("#trees")).toHaveText("start: slow");
  await expect(inside.locator("#readonly")).toContainText(thread);
  await expect(state).toContainText("is idle", { timeout: 30_000 });

  await app.getByTestId("toggle-trees").click();
  await expect(app.getByTestId("trees-panel")).toBeVisible();
  await expect(app.getByTestId("thread-panel")).toHaveCount(0);
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/t/${thread}$`));
});
