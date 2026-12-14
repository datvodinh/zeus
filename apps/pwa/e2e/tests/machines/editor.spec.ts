import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu, virtualPasskey } from "../../support/stack.ts";

// The worker's daemon runs a stand-in for VS Code's server (e2e/go/fakes/editor): a page that names itself, shows
// the folder it opened and what came back on a socket it opened to itself.
test("Files shows VS Code on a worker after the passkey, from the editor's own origin; the worker's page opens it too", async ({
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
  const id = await broker.editorMachine("dev-box");
  await app.goto(`${broker.url}/p/${p}/artifacts/files`);
  // The project's folder is what Files shows first; the worker that offers an editor is one tap away.
  await expect(app.getByTestId("files-list")).toBeVisible();
  // An editor is a terminal on the worker: the broker opens one only after the passkey.
  const stepped = app.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await app.getByTestId("files-editor").filter({ hasText: "VS Code on dev-box" }).click();
  await stepped;
  const frame = app.getByTestId("editor-frame");
  await expect(frame).toBeVisible();
  await expect(app.getByTestId("files-list")).toBeHidden();
  const inside = frame.contentFrame();
  await expect(inside.locator("#name")).toContainText("Fake editor");
  // A socket from the page reaches the server on the worker and comes back.
  await expect(inside.locator("#socket")).toHaveText("echo: ping from the page");
  await expect(inside.locator("#folder")).toContainText("/work");

  // The editor is on another origin than the app, and the app's session cookie does not go there.
  const src = (await frame.getAttribute("src")) ?? "";
  expect(new URL(src).origin).not.toBe(new URL(broker.url).origin);
  expect(new URL(src).pathname).toMatch(/^\/e\/[\w-]{40,}\/$/);
  const echoed = await inside.locator("body").evaluate(async () => {
    const r = await fetch(`${location.pathname}echo`, {
      method: "POST",
      body: "from the frame",
      credentials: "include",
    });
    return (await r.json()) as { body: string; cookie: string };
  });
  expect(echoed.body).toBe("from the frame");
  expect(echoed.cookie).toBe("");

  await app.getByRole("button", { name: "Project Folder" }).click();
  await expect(app.getByTestId("files-list")).toBeVisible();
  await expect(frame).toHaveCount(0);

  // From the worker's page: the same editor (one per person, worker and folder), on the whole page.
  await app.goto(`${broker.url}/workers/${id}`);
  await app.getByTestId("machine-editor").click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}/editor$`));
  await expect(app.getByTestId("editor-frame").contentFrame().locator("#name")).toContainText("Fake editor");
});

test("a worker without an editor offers none", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  const id = await broker.machine("plain-box");
  await app.goto(`${broker.url}/p/${p}/artifacts/files`);
  await expect(app.getByTestId("files-list")).toBeVisible();
  await expect(app.getByTestId("files-where")).toHaveCount(0);
  await app.goto(`${broker.url}/workers/${id}`);
  await expect(app.getByTestId("machine-system")).toBeVisible();
  await expect(app.getByTestId("machine-editor")).toHaveCount(0);
});

test("a thread opens its own folder in VS Code on its worker, naming the agent that edits there", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  const thread = new URL(app.url()).pathname.split("/")[2] ?? "";
  // The owner's passkey is on the stack's side: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await threadMenu(app, "thread-editor");
  await expect(app).toHaveURL(new RegExp(`/t/${thread}/editor$`));
  await expect(app.getByText("VS Code on dev-box")).toBeVisible();
  await expect(app.getByTestId("editor-agent")).toContainText("Claude Code");
  const inside = app.getByTestId("editor-frame").contentFrame();
  await expect(inside.locator("#name")).toContainText("Fake editor");
  await expect(inside.locator("#folder")).toContainText(thread);
  await app.getByRole("button", { name: "Back" }).click();
  await expect(app).toHaveURL(new RegExp(`/t/${thread}$`));
});
