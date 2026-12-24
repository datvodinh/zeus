// Live pages and edits in the web app: a page keeps rows through its bridge, and every open app shows a change at
// once; your edit of a doc is its next version.
import type { Page } from "@playwright/test";
import { expect, startThread, test } from "../../support/stack.ts";

const coordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "start: "],
      steps: [
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code" } },
        },
      ],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

const page = [
  "<!doctype html><title>Board</title><p id=rows>…</p><button id=add>Add</button>",
  "<script src=/lib/bridge.js></script><script src=app.js></script>",
].join("");
const script = [
  "bridge.rows.watch((rows) => {",
  '  document.getElementById("rows").textContent = rows.map((r) => r.key + "=" + JSON.stringify(r.value)).join(",");',
  "});",
  'document.getElementById("add").onclick = () => bridge.rows.put("clicks", 1);',
].join("\n");
const write = (path: string, text: string) => `printf '%s\\n' '${text.replaceAll("'", "'\\''")}' > ${path}`;

const worker = JSON.stringify({
  rules: [
    {
      match: ["start: board"],
      steps: [
        {
          tool: "Bash",
          input: {
            command: `mkdir -p artifacts/board && ${write("artifacts/board/index.html", page)} && ${write("artifacts/board/app.js", script)}`,
            description: "Draft",
          },
        },
        { mcp: "artifact_publish", args: { path: "artifacts/board", kind: "html", title: "Release board" } },
        { mcp: "artifact_rows", args: { artifact: "board", set: { ship: "Friday" } } },
        { text: "Published the board." },
      ],
    },
    {
      match: ["start: notes"],
      steps: [
        {
          tool: "Bash",
          input: {
            command: `mkdir -p artifacts/notes && ${write("artifacts/notes/index.md", "# Notes\n\nShip on Friday.")}`,
            description: "Draft",
          },
        },
        { mcp: "artifact_publish", args: { path: "artifacts/notes", kind: "doc", title: "Notes" } },
        { text: "Published the notes." },
      ],
    },
  ],
});

/** A press on a page inside the frame reaches it once the pane around it has come to rest. */
const settled = (page: Page) =>
  page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== "running"));

test("a live page shows the rows the agent wrote, and a row put in one app shows at once in another", async ({
  app,
  context,
  broker,
}) => {
  const p = await broker.project("Release");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  await startThread(app, broker, p, "start: board");
  await expect(app.getByTestId("pane").getByTestId("artifact-card")).toContainText("Release board");

  await app.goto(`${broker.url}/p/${p}/artifacts/board`);
  const rows = app.getByTestId("pane").frameLocator("[data-testid=artifact-frame]").locator("#rows");
  await expect(rows).toHaveText('ship="Friday"');

  const other = await context.newPage();
  await other.goto(`${broker.url}/p/${p}/artifacts/board`);
  const there = other.getByTestId("pane").frameLocator("[data-testid=artifact-frame]");
  await expect(there.locator("#rows")).toHaveText('ship="Friday"');
  await settled(other);
  await there.locator("#add").click();
  await expect(there.locator("#rows")).toHaveText('clicks=1,ship="Friday"');
  await expect(rows).toHaveText('clicks=1,ship="Friday"');
});

test("your edit of a doc is its next version, which the viewer moves to", async ({ app, broker }) => {
  const p = await broker.project("Notes");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  await startThread(app, broker, p, "start: notes");
  await expect(app.getByTestId("pane").getByTestId("artifact-card")).toContainText("Notes");

  await app.goto(`${broker.url}/p/${p}/artifacts/notes`);
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("artifact-doc")).toContainText("Ship on Friday.");
  await pane.getByTestId("artifact-more").click();
  await app.getByTestId("artifact-edit-open").click();
  const text = app.getByTestId("artifact-edit-text");
  await expect(text).toHaveValue("# Notes\n\nShip on Friday.\n");
  await text.fill("# Notes\n\nShip on Tuesday.\n");
  await app.getByTestId("artifact-edit-save").click();
  await expect(app.getByTestId("artifact-edit")).toHaveCount(0);
  await expect(pane.getByTestId("artifact-version")).toHaveText("v2");
  await expect(pane.getByTestId("artifact-doc")).toContainText("Ship on Tuesday.");
});
