// Messages between the coordinator and a thread (design system 68): the chat shows a gray "To <thread>" bubble, two
// lines of it until Show more; the thread shows the coordinator's note, folded when long, and its own "To the
// coordinator" bubble. An address typed bare is drawn as code that opens it (61). With SHOTS=<dir> it saves pictures.
import { expect, test } from "../../support/stack.ts";

const note =
  "Use the EU rates from `rates.json`.\n\nSign in at https://rates.example.test:8443/setup. Then **re-run** the export.\n\nKeep the old export until the new one matches it line for line.\n\nTell me which rows differ before you delete anything.";

const coordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "start:"],
      steps: [
        {
          mcp: "start_thread",
          args: { title: "Fix currency rounding", goal: "{{env.text}}", needs: { kind: "code" } },
        },
        { mcp: "message_thread", args: { thread: "{{last.thread}}", text: note } },
        { mcp: "post_message", args: { text: "On it." } },
      ],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

const worker = JSON.stringify({
  rules: [
    {
      match: ["Use the EU rates"],
      steps: [
        { mcp: "message_coordinator", args: { text: "Rates applied, the export is running." } },
        { text: "Applied." },
      ],
    },
    { match: ["start:"], steps: [{ text: "Looking at the rounding." }] },
  ],
});

test("relays: the chat folds what the coordinator sent, the thread shows it as a bubble and folds its own", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: fix the rounding");
  await box.press("Enter");

  // The chat: what the coordinator sent, a gray bubble that says who it went to, folded to two lines.
  const sent = app.getByTestId("relay-sent");
  await expect(sent).toHaveCount(1, { timeout: 60_000 });
  await expect(sent).toHaveClass(/cbub/);
  await expect(sent.getByTestId("relay-open")).toHaveText(/To Fix currency rounding/);
  const body = sent.getByTestId("relay-body");
  await expect(body).toContainText("Use the EU rates from rates.json.");
  const folded = (await body.boundingBox())?.height ?? 0;
  await sent.getByTestId("relay-more").click();
  await expect(sent.getByTestId("relay-more")).toHaveText("Show less");
  // It opens as a move, so the box is on its way for a moment.
  await expect.poll(async () => (await body.boundingBox())?.height ?? 0).toBeGreaterThan(folded * 2);
  await expect(body.locator("code").first()).toHaveText("rates.json");
  await expect(body.locator("strong")).toHaveText("re-run");
  // The bare address is code that opens it, and the full stop after it stays outside.
  const url = body.locator("a.md-url");
  await expect(url).toHaveAttribute("href", "https://rates.example.test:8443/setup");
  await expect(url.locator("code")).toHaveText("https://rates.example.test:8443/setup");
  // The coordinator's own bubble says who it is from: the project's Mochi and its name.
  const said = app.getByTestId("coordinator-message").filter({ hasText: "On it." });
  await expect(said.getByTestId("coordinator-label")).toHaveText("Coordinator");
  await expect(said.getByTestId("coordinator-label").locator(".avatar img")).toBeVisible();
  // The thread's own post reads in the chat as a gray bubble under its name.
  const post = app.getByTestId("thread-post").filter({ hasText: "Rates applied, the export is running." });
  await expect(post).toBeVisible({ timeout: 60_000 });
  await expect(post.locator(".cbub").getByTestId("connector")).toContainText("Fix currency rounding");
  // The message sent on is said in the chat's own size, in the second text tone.
  const look = (l: typeof body, k: "fontSize" | "color") =>
    l.evaluate((e, key) => getComputedStyle(e)[key], k);
  expect(await look(body, "fontSize")).toBe(await look(post.locator(".ctext"), "fontSize"));
  expect(await look(body, "color")).not.toBe(await look(post.locator(".ctext"), "color"));

  const dir = process.env.SHOTS;
  if (dir) await app.screenshot({ path: `${dir}/relay-chat.png` });

  // The thread: the coordinator's note, a gray bubble with its words whole, and the thread's own message to it.
  await sent.getByTestId("relay-open").click();
  const pane = app.getByTestId("pane");
  const got = pane.getByTestId("coordinator-note");
  await expect(got).toHaveCount(1);
  await expect(got.locator(".cbub-label")).toHaveText("Coordinator");
  await expect(got).toContainText("Use the EU rates from rates.json.");
  const back = pane.getByTestId("relay-sent");
  await expect(back).toHaveCount(1);
  await expect(back.locator(".relay-to")).toHaveText(/To the coordinator/);
  await expect(back.getByTestId("relay-body")).toHaveText("Rates applied, the export is running.");
  if (dir) await app.screenshot({ path: `${dir}/relay-thread.png` });
});

test("a long note from the coordinator is folded in its thread until you ask for the rest", async ({
  app,
  broker,
}) => {
  const long = Array.from(
    { length: 14 },
    (_, i) => `Check ${i + 1}: drag with one finger, pinch with two, and write down what the orbits did.`,
  ).join("\n\n");
  const p = await broker.project("Billing web");
  await broker.coordinator(
    JSON.stringify({
      rules: [
        {
          match: ["chat.message", "start:"],
          steps: [
            {
              mcp: "start_thread",
              args: { title: "Test the gestures", goal: "{{env.text}}", needs: { kind: "code" } },
            },
            { mcp: "message_thread", args: { thread: "{{last.thread}}", text: long } },
            { mcp: "post_message", args: { text: "On it." } },
          ],
        },
        { match: ["New event"], steps: [{ sleep_ms: 1 }] },
      ],
    }),
  );
  await broker.machine(
    "linux-02",
    JSON.stringify({
      rules: [
        { match: ["Check 1:"], steps: [{ text: "Checked." }] },
        { match: ["start:"], steps: [{ text: "Looking at the gestures." }] },
      ],
    }),
  );
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: test the gestures");
  await box.press("Enter");
  await app.getByTestId("relay-open").click({ timeout: 60_000 });

  const note = app.getByTestId("pane").getByTestId("coordinator-note");
  const text = note.getByTestId("note-text");
  const more = note.getByTestId("note-more");
  await expect(more).toHaveText("Show more");
  const line = await text.evaluate((el) => Number.parseFloat(getComputedStyle(el).lineHeight));
  const folded = (await text.boundingBox())?.height ?? 0;
  expect(Math.round(folded)).toBe(Math.round(line * 6));
  await expect(text).toContainText("Check 14");
  const dir = process.env.SHOTS;
  if (dir) await app.screenshot({ path: `${dir}/note-folded.png` });

  await more.click();
  await expect(more).toHaveText("Show less");
  await expect.poll(async () => (await text.boundingBox())?.height ?? 0).toBeGreaterThan(folded * 2);
  await more.click();
  await expect(more).toHaveText("Show more");
  await expect.poll(async () => Math.round((await text.boundingBox())?.height ?? 0)).toBe(Math.round(folded));
});
