// Messages between the coordinator and a thread (design system 62 and 67): the chat shows "Sent to <thread>", a line
// that opens in place to the whole message; the thread shows the coordinator's note as a gray bubble and its own
// "Sent to the coordinator" line. An address typed bare is drawn as code that opens it (61). With SHOTS=<dir> it saves pictures.
import { expect, test } from "../../support/stack.ts";

const note =
  "Use the EU rates from `rates.json`.\n\nSign in at https://rates.example.test:8443/setup. Then **re-run** the export.";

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

  // The chat: what the coordinator sent, folded to one line with the message's first words.
  const sent = app.getByTestId("relay-sent");
  await expect(sent).toHaveCount(1, { timeout: 60_000 });
  await expect(sent.locator("summary")).toContainText("Sent to Fix currency rounding");
  await expect(sent.locator("summary")).toContainText("Use the EU rates from rates.json.");
  await expect(sent.getByTestId("relay-body")).toBeHidden();
  await sent.locator("summary").click();
  const body = sent.getByTestId("relay-body");
  await expect(body).toBeVisible();
  await expect(body.locator("code").first()).toHaveText("rates.json");
  await expect(body.locator("strong")).toHaveText("re-run");
  // The bare address is code that opens it, and the full stop after it stays outside.
  const url = body.locator("a.md-url");
  await expect(url).toHaveAttribute("href", "https://rates.example.test:8443/setup");
  await expect(url.locator("code")).toHaveText("https://rates.example.test:8443/setup");
  // The thread's own post still reads in the chat under its name.
  const post = app.getByTestId("thread-post").filter({ hasText: "Rates applied, the export is running." });
  await expect(post).toBeVisible({ timeout: 60_000 });
  // The open message is quoted: the line's size, under the chat's.
  const size = (l: typeof body) => l.evaluate((e) => getComputedStyle(e).fontSize);
  const words = body.locator(".ctext");
  expect(await size(words)).toBe(await size(sent.locator("summary")));
  expect(Number.parseFloat(await size(words))).toBeLessThan(
    Number.parseFloat(await size(post.locator(".ctext"))),
  );

  const dir = process.env.SHOTS;
  if (dir) await app.screenshot({ path: `${dir}/relay-chat.png` });

  // The thread: the coordinator's note, a gray bubble with its words whole, and the thread's own message to it.
  await body.getByRole("button", { name: "Open thread" }).click();
  const pane = app.getByTestId("pane");
  const got = pane.getByTestId("coordinator-note");
  await expect(got).toHaveCount(1);
  await expect(got.locator(".cbub-label")).toHaveText("Coordinator");
  await expect(got).toContainText("Use the EU rates from rates.json.");
  const back = pane.getByTestId("relay-sent");
  await expect(back).toHaveCount(1);
  await expect(back.locator("summary")).toContainText("Sent to the coordinator");
  await back.locator("summary").click();
  await expect(back.getByTestId("relay-body")).toHaveText("Rates applied, the export is running.");
  if (dir) await app.screenshot({ path: `${dir}/relay-thread.png` });
});
