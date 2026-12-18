// Artifacts in the web app: a worker thread publishes a doc and a page; the chat's card, the thread's card, the
// Overview's row and chip, See all, and the viewer show them, the page only in its sandbox.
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
    {
      match: ["thread.idle"],
      steps: [{ mcp: "post_message", args: { text: "The plan is up.", artifacts: ["q4-plan"] } }],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

const page = [
  "<!doctype html><title>Board</title><p id=n>0</p><p id=c>?</p>",
  "<form id=f><button id=add>Add</button></form><p id=s>none</p>",
  "<button id=copy>Copy</button><p id=k>none</p>",
  "<form method=post action=/v1/settings><button id=post>Post</button></form>",
  "<script src=app.js></script>",
].join("");
const script = [
  'document.getElementById("n").textContent = 42;',
  'try { document.cookie; document.getElementById("c").textContent = "cookie"; }',
  'catch { document.getElementById("c").textContent = "no cookie"; }',
  'document.getElementById("f").addEventListener("submit", (e) => {',
  '  e.preventDefault(); document.getElementById("s").textContent = "added";',
  "});",
  'document.getElementById("copy").addEventListener("click", () => {',
  '  navigator.clipboard.writeText("42 on the board").then(',
  '    () => { document.getElementById("k").textContent = "copied"; },',
  '    (e) => { document.getElementById("k").textContent = e.name; },',
  "  );",
  "});",
].join("\n");
const write = (path: string, text: string) => `printf '%s\\n' '${text.replaceAll("'", "'\\''")}' > ${path}`;

const worker = JSON.stringify({
  rules: [
    {
      match: ["start: plan"],
      steps: [
        {
          tool: "Bash",
          input: {
            command: `mkdir -p artifacts/q4-plan && ${write("artifacts/q4-plan/index.md", "# Q4 plan\n\nShip on Friday.")}`,
            description: "Draft",
          },
        },
        { mcp: "artifact_publish", args: { path: "artifacts/q4-plan", kind: "doc", title: "Q4 plan" } },
        { text: "Published the plan." },
      ],
    },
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
        { text: "Published the board." },
      ],
    },
  ],
});

test("a doc and a page a thread published show in the chat, the thread, the Overview and the viewer", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  const pane = app.getByTestId("pane");

  await startThread(app, broker, p, "start: plan");
  await expect(pane.getByTestId("artifact-card")).toHaveText("Q4 planDoc · v1");
  const card = app.getByTestId("main").getByTestId("artifact-card");
  await expect(card).toHaveText("Q4 planDoc · v1");
  await card.click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/artifacts/q4-plan$`));
  const doc = pane.getByTestId("artifact-doc");
  await expect(doc.getByRole("heading", { name: "Q4 plan" })).toBeVisible();
  await expect(doc).toContainText("Ship on Friday.");
  await expect(pane.getByTestId("artifact-thread")).toContainText("start: plan");
  await expect(pane.getByTestId("artifact-sandbox")).toHaveCount(0);

  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(pane.getByTestId("artifacts-fold")).toHaveText("Artifacts · 1");
  await expect(pane.getByTestId("artifact-unseen")).toHaveCount(0);
  await expect(pane.getByTestId("artifact-chip")).toHaveText("Q4 plan");

  await startThread(app, broker, p, "start: board");
  await expect(pane.getByTestId("artifact-card")).toHaveText("Release boardPage · v1");
  await app.goto(`${broker.url}/p/${p}/artifacts`);
  const cards = pane.getByTestId("artifact-preview");
  await expect(cards.locator("b")).toHaveText(["Release board", "Q4 plan"]);
  await expect(cards.first().getByTestId("artifact-unseen")).toHaveCount(1);
  await pane.getByRole("button", { name: "Open Release board, updated" }).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/artifacts/board$`));

  const frame = pane.getByTestId("artifact-frame");
  await expect(frame).toHaveAttribute("sandbox", "allow-scripts allow-forms");
  const inside = pane.frameLocator("[data-testid=artifact-frame]");
  await expect(inside.locator("#n")).toHaveText("42");
  await expect(inside.locator("#c")).toHaveText("no cookie");
  await inside.locator("#add").click();
  await expect(inside.locator("#s")).toHaveText("added");
  await app.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await inside.locator("#copy").click();
  await expect(inside.locator("#k")).toHaveText("copied");
  expect(await app.evaluate(() => navigator.clipboard.readText())).toBe("42 on the board");
  const sent: string[] = [];
  app.on("request", (r) => r.method() === "POST" && sent.push(r.url()));
  await inside.locator("#post").click();
  await expect(inside.locator("#s")).toHaveText("added");
  expect(sent.filter((u) => u.includes("/v1/settings"))).toEqual([]);
  await pane.getByTestId("artifact-sandbox").click();
  await expect(app.getByTestId("artifact-about")).toContainText("No internet");
  await app.keyboard.press("Escape");

  await pane.getByRole("button", { name: "Fill the window" }).click();
  await expect(app.getByTestId("artifact-viewer")).toHaveClass("aview full");
  await app.keyboard.press("Escape");
  await expect(app.getByTestId("artifact-viewer")).toHaveClass("aview");
});
