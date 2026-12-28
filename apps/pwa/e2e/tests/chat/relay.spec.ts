// Messages between the coordinator and a thread: under the coordinator's words the chat has a line "Told <thread>" that
// opens what was said, the thread shows the coordinator's note, folded when long, and its own "Sent to the project". An address typed bare
// is drawn as code that opens it. With SHOTS=<dir> it saves pictures.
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

test("relays: a line in the chat opens what the coordinator told the thread, and the thread shows both ways", async ({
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

  const chat = app.getByTestId("chat-feed");
  const told = chat.getByTestId("relay-sent");
  const body = chat.getByTestId("relay-body");
  await expect(told).toHaveText("Told Fix currency rounding", { timeout: 60_000 });
  await expect(told).toHaveAttribute("aria-expanded", "false");
  await expect(body).toBeHidden();
  await told.click();
  await expect(body).toBeVisible();
  await expect(body).toContainText("Use the EU rates from rates.json.");
  await expect(body.locator("code").first()).toHaveText("rates.json");
  await expect(body.locator("strong")).toHaveText("re-run");
  // The bare address is code that opens it, and the full stop after it stays outside.
  const url = body.getByRole("link");
  await expect(url).toHaveAttribute("href", "https://rates.example.test:8443/setup");
  await expect(url.locator("code")).toHaveText("https://rates.example.test:8443/setup");
  // The thread's own post reads in the chat under the thread's name.
  const post = chat.getByTestId("thread-post").filter({ hasText: "Rates applied, the export is running." });
  await expect(post).toBeVisible({ timeout: 60_000 });
  await expect(chat.getByTestId("connector").first()).toHaveText("Fix currency rounding");
  const dir = process.env.SHOTS;
  if (dir) await app.screenshot({ path: `${dir}/relay-chat.png` });

  await chat.getByTestId("relay-open").click();
  const thread = app.getByTestId("pane").getByTestId("thread-feed");
  await expect(thread.getByTestId("coordinator-note")).toHaveCount(1);
  await expect(thread.getByTestId("coordinator-note")).toContainText("Use the EU rates from rates.json.");
  const back = thread.getByTestId("relay-sent");
  await expect(back).toHaveText("Sent to the project");
  await back.click();
  await expect(thread.getByTestId("relay-body")).toHaveText("Rates applied, the export is running.");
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
  await app.getByTestId("thread-chip").click({ timeout: 60_000 });

  const note = app.getByTestId("pane").getByTestId("coordinator-note");
  const text = note.getByTestId("note-text");
  const more = note.getByTestId("note-more");
  const height = async () => Math.round((await text.boundingBox())?.height ?? 0);
  await expect(more).toHaveText("More");
  const line = await text.evaluate((el) => Number.parseFloat(getComputedStyle(el).lineHeight));
  const folded = await height();
  expect(folded).toBe(Math.round(line * 6));
  await expect(text).toContainText("Check 14");
  const dir = process.env.SHOTS;
  if (dir) await app.screenshot({ path: `${dir}/note-folded.png` });

  await more.click();
  await expect(more).toHaveText("Less");
  await expect.poll(height).toBeGreaterThan(folded * 2);
  await more.click();
  await expect(more).toHaveText("More");
  await expect.poll(height).toBe(folded);
});
